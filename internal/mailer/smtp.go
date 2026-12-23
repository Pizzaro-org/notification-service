package mailer

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"time"
)

type Client struct{ host, port, user, password string }

func FromEnv() (*Client, error) {
	c := &Client{os.Getenv("EMAIL_HOST"), os.Getenv("EMAIL_PORT"), os.Getenv("EMAIL_USER"), os.Getenv("EMAIL_PASS")}
	port, err := strconv.ParseUint(c.port, 10, 16)
	addr, e := mail.ParseAddress(c.user)
	if err != nil || port == 0 || e != nil || addr.Address != c.user || c.host == "" || c.password == "" {
		return nil, errors.New("invalid SMTP configuration")
	}
	return c, nil
}
func (c *Client) Send(ctx context.Context, to string, message []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	d := net.Dialer{}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(c.host, c.port))
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		return err
	}
	cfg := &tls.Config{ServerName: c.host, MinVersion: tls.VersionTLS12}
	if c.port == "465" {
		conn = tls.Client(conn, cfg)
	}
	s, err := smtp.NewClient(conn, c.host)
	if err != nil {
		return err
	}
	defer s.Close()
	if c.port != "465" {
		if err = s.StartTLS(cfg); err != nil {
			return err
		}
	}
	if err = s.Auth(smtp.PlainAuth("", c.user, c.password, c.host)); err != nil {
		return err
	}
	if err = s.Mail(c.user); err != nil {
		return err
	}
	if err = s.Rcpt(to); err != nil {
		return err
	}
	w, err := s.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write(message); err != nil {
		return err
	}
	return w.Close()
}
