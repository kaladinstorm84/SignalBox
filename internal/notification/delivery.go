package notification

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
)

// Do not include endpoints, transport errors (which may contain credentials),
// response bodies or workflow content in persisted failure messages.
func send(ctx context.Context, cfg *config.Config, d *Delivery) error {
	dest := cfg.NotificationDestinations[d.Destination]
	if dest.Channel != d.Channel {
		return fmt.Errorf("notification destination unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	e := d.Event
	if cfg.NotificationBaseURL != "" {
		e.URL = strings.TrimRight(cfg.NotificationBaseURL, "/") + "/#/exec/" + url.PathEscape(e.Execution)
	}
	text := fmt.Sprintf("SignalBox: %s\nPipeline: %s\nExecution: %s", strings.ReplaceAll(e.Event, "_", " "), e.Pipeline, e.Execution)
	if e.NodeID != "" {
		text += "\nNode: " + e.NodeID
	}
	if e.URL != "" {
		text += "\n" + e.URL
	}
	if d.Channel == "email" {
		return sendEmail(ctx, dest, e, text)
	}
	endpoint, err := url.Parse(os.Getenv(dest.URLEnv))
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" ||
		(endpoint.Scheme != "https" && !(endpoint.Scheme == "http" && localHost(endpoint.Hostname()))) {
		return fmt.Errorf("missing or invalid webhook URL (HTTPS required outside loopback)")
	}
	var payload any = e
	switch d.Channel {
	case "slack":
		payload = map[string]any{"text": text, "mrkdwn": false}
	case "teams":
		payload = map[string]any{"type": "message", "attachments": []any{map[string]any{
			"contentType": "application/vnd.microsoft.card.adaptive",
			"content": map[string]any{"type": "AdaptiveCard", "version": "1.2",
				"body": []any{map[string]any{"type": "TextBlock", "text": text, "wrap": true}}},
		}}}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding notification failed")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("invalid webhook request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", e.ID)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook connection failed")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", res.StatusCode)
	}
	return nil
}

func localHost(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func sendEmail(ctx context.Context, dst config.Destination, e Event, body string) error {
	host, _, err := net.SplitHostPort(dst.SMTPAddr)
	if err != nil {
		return fmt.Errorf("invalid SMTP server address")
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", dst.SMTPAddr)
	if err != nil {
		return fmt.Errorf("SMTP connection failed")
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return fmt.Errorf("setting SMTP deadline failed")
		}
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("SMTP greeting failed")
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("SMTP TLS negotiation failed")
		}
	} else if !localHost(host) || dst.Username != "" {
		return fmt.Errorf("SMTP server requires STARTTLS support")
	}
	if dst.Username != "" {
		password := os.Getenv(dst.PasswordEnv)
		if password == "" || c.Auth(smtp.PlainAuth("", dst.Username, password, host)) != nil {
			return fmt.Errorf("SMTP authentication failed")
		}
	}
	if err := c.Mail(dst.From); err != nil {
		return fmt.Errorf("SMTP sender rejected")
	}
	for _, recipient := range dst.To {
		if err := c.Rcpt(recipient); err != nil {
			return fmt.Errorf("SMTP recipient rejected")
		}
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("SMTP data command failed")
	}
	_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: SignalBox: %s\r\nMessage-ID: <%s@signalbox.local>\r\nDate: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		dst.From, strings.Join(dst.To, ", "), strings.ReplaceAll(e.Event, "_", " "), e.ID, e.CreatedAt.Format(time.RFC1123Z), body)
	if err != nil || w.Close() != nil {
		return fmt.Errorf("SMTP message was not acknowledged")
	}
	return nil
}
