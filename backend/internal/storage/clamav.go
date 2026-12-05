package storage

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// ScanClamAV sends bytes using clamd's INSTREAM protocol. Uploads are not made
// available until the scanner returns an explicit OK response.
func ScanClamAV(ctx context.Context, address string, data []byte) error {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect to malware scanner: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	if err = writeAll(conn, []byte("zINSTREAM\x00")); err != nil {
		return err
	}
	for offset := 0; offset < len(data); {
		end := min(offset+32*1024, len(data))
		chunk := data[offset:end]
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(chunk)))
		if err = writeAll(conn, size[:]); err != nil {
			return err
		}
		if err = writeAll(conn, chunk); err != nil {
			return err
		}
		offset = end
	}
	var end [4]byte
	if err = writeAll(conn, end[:]); err != nil {
		return err
	}
	response, err := bufio.NewReader(conn).ReadString('\x00')
	if err != nil {
		return err
	}
	response = strings.TrimSpace(strings.TrimSuffix(response, "\x00"))
	if strings.HasSuffix(response, "OK") {
		return nil
	}
	if strings.Contains(response, "FOUND") {
		return errors.New("malware detected in uploaded asset")
	}
	return fmt.Errorf("malware scanner returned an unexpected response")
}

func writeAll(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}
