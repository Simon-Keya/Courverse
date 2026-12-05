package mailer

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

type SMTPConfig struct {
	Host                     string
	Port                     int
	Username, Password, From string
	RequireTLS               bool
}
type SMTP struct{ Config SMTPConfig }

func (s *SMTP) Validate() error {
	c := s.Config
	if strings.TrimSpace(c.Host) == "" || c.Port < 1 || c.Port > 65535 {
		return errors.New("SMTP_HOST and valid SMTP_PORT are required")
	}
	if _, err := mail.ParseAddress(c.From); err != nil {
		return errors.New("SMTP_FROM must be a valid email address")
	}
	if (c.Username == "") != (c.Password == "") {
		return errors.New("SMTP_USERNAME and SMTP_PASSWORD must be supplied together")
	}
	return nil
}
func (s *SMTP) Send(to, subject, body string) error {
	if err := s.Validate(); err != nil {
		return err
	}
	fromAddr, err := mail.ParseAddress(s.Config.From)
	if err != nil {
		return err
	}
	toAddr, err := mail.ParseAddress(to)
	if err != nil {
		return errors.New("invalid recipient email address")
	}
	address := net.JoinHostPort(s.Config.Host, fmt.Sprint(s.Config.Port))
	var conn net.Conn
	if s.Config.Port == 465 {
		dialer := &net.Dialer{Timeout: 10 * time.Second}
		conn, err = tls.DialWithDialer(dialer, "tcp", address, &tls.Config{ServerName: s.Config.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = net.DialTimeout("tcp", address, 10*time.Second)
	}
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	client, err := smtp.NewClient(conn, s.Config.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer client.Close()
	if s.Config.RequireTLS && s.Config.Port != 465 {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("SMTP server does not advertise STARTTLS")
		}
		if err = client.StartTLS(&tls.Config{ServerName: s.Config.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.Config.Username != "" {
		if err = client.Auth(smtp.PlainAuth("", s.Config.Username, s.Config.Password, s.Config.Host)); err != nil {
			return err
		}
	}
	if err = client.Mail(fromAddr.Address); err != nil {
		return err
	}
	if err = client.Rcpt(toAddr.Address); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s", fromAddr.String(), toAddr.String(), safeHeader(subject), body)
	if _, err = io.WriteString(writer, message); err != nil {
		_ = writer.Close()
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
func safeHeader(v string) string { return strings.NewReplacer("\r", " ", "\n", " ").Replace(v) }
