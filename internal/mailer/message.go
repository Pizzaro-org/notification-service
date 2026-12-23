package mailer

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"time"
)

//go:embed otp.html
var otpHTML string
var layout = template.Must(template.New("otp").Parse(otpHTML))

func part(m *multipart.Writer, kind, text string) error {
	h := textproto.MIMEHeader{}
	h.Set("Content-Type", kind+"; charset=utf-8")
	h.Set("Content-Transfer-Encoding", "quoted-printable")
	p, err := m.CreatePart(h)
	if err != nil {
		return err
	}
	q := quotedprintable.NewWriter(p)
	if _, err = q.Write([]byte(text)); err != nil {
		return err
	}
	return q.Close()
}

func (c *Client) SendOTP(ctx context.Context, email, code string) error {
	var html, msg bytes.Buffer
	if err := layout.Execute(&html, code); err != nil {
		return err
	}
	m := multipart.NewWriter(&msg)
	fmt.Fprintf(&msg, "From: Pizzaro <%s>\r\nTo: <%s>\r\nDate: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n", c.user, email, time.Now().Format(time.RFC1123Z), mime.BEncoding.Encode("utf-8", "Код входа"), m.Boundary())
	if err := part(m, "text/plain", "Ваш код: "+code+"\nДействителен 5 минут."); err != nil {
		return err
	}
	if err := part(m, "text/html", html.String()); err != nil {
		return err
	}
	if err := m.Close(); err != nil {
		return err
	}
	return c.Send(ctx, email, msg.Bytes())
}
