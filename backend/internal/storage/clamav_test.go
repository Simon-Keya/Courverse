package storage

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"testing"
)

func fakeClamAV(t *testing.T, response string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		reader := make([]byte, 10)
		if _, err = io.ReadFull(conn, reader); err != nil {
			return
		}
		for {
			var size [4]byte
			if _, err = io.ReadFull(conn, size[:]); err != nil {
				return
			}
			n := binary.BigEndian.Uint32(size[:])
			if n == 0 {
				break
			}
			if _, err = io.CopyN(io.Discard, conn, int64(n)); err != nil {
				return
			}
		}
		_, _ = io.WriteString(conn, response+"\x00")
	}()
	return listener.Addr().String()
}

func TestScanClamAVAcceptsCleanResult(t *testing.T) {
	if err := ScanClamAV(context.Background(), fakeClamAV(t, "stream: OK"), []byte("safe")); err != nil {
		t.Fatalf("expected clean result, got %v", err)
	}
}
func TestScanClamAVRejectsInfectedResult(t *testing.T) {
	if err := ScanClamAV(context.Background(), fakeClamAV(t, "stream: Eicar-Test-Signature FOUND"), []byte("infected")); err == nil {
		t.Fatal("expected infected result to be rejected")
	}
}
