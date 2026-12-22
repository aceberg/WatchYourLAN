package notify

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"time"

	"github.com/aceberg/WatchYourLAN/internal/conf"
	"github.com/aceberg/WatchYourLAN/internal/models"
)

// SES implicit TLS. Keep device-provided names out of mail headers.
func Unknown(c conf.Config, h models.Host) error {
	addr := net.JoinHostPort(c.SMTPHost, "465")
	tlsConfig := &tls.Config{ServerName: c.SMTPHost, MinVersion: tls.VersionTLS12}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", addr, tlsConfig)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, c.SMTPHost)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Auth(smtp.PlainAuth("", c.User, c.SMTPPassword, c.SMTPHost)); err != nil {
		return err
	}
	if err := client.Mail(c.From); err != nil {
		return err
	}
	if err := client.Rcpt(c.To); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: WatchYourLAN: new device %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nName: %s\r\nIP: %s\r\nMAC: %s\r\nVendor: %s\r\nInterface: %s\r\n", c.From, c.To, h.Mac, h.Name, h.IP, h.Mac, h.Hw, h.Iface)
	if err != nil {
		return err
	}
	return w.Close()
}
