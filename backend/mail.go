package mynu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	AdminEmail string
	Origin     string
	Secure     bool
	SendMail   func(to, subject, body string) error
}

func emailAddress(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 254 {
		return ""
	}
	return value
}

func ReadConfig() (Config, error) {
	c := Config{AdminEmail: emailAddress(os.Getenv("MYNU_ADMIN_EMAIL"))}
	origin, err := url.Parse(strings.TrimRight(os.Getenv("MYNU_ORIGIN"), "/"))
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" {
		return c, errors.New("MYNU_ORIGIN must be the public origin")
	}
	c.Origin = origin.String()
	c.Secure = origin.Scheme == "https"
	local := origin.Scheme == "http" && (origin.Hostname() == "localhost" || origin.Hostname() == "127.0.0.1")
	if c.AdminEmail == "" || (!c.Secure && !local) {
		return c, errors.New("MYNU_ADMIN_EMAIL and an HTTPS MYNU_ORIGIN are required")
	}

	key, from := os.Getenv("RESEND_API_KEY"), os.Getenv("MYNU_MAIL_FROM")
	if _, err := mail.ParseAddress(from); key == "" || err != nil {
		return c, errors.New("RESEND_API_KEY and MYNU_MAIL_FROM are required")
	}
	c.SendMail = ResendMailer("https://api.resend.com/emails", key, from)
	return c, nil
}

func ResendMailer(endpoint, key, from string) func(string, string, string) error {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return func(to, subject, body string) error {
		payload, err := json.Marshal(map[string]any{"from": from, "to": []string{to}, "subject": subject, "text": body})
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(context.Background(), "POST", endpoint, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return fmt.Errorf("mail provider returned HTTP %d", res.StatusCode)
		}
		return nil
	}
}
