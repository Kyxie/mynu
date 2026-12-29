package mynu

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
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
	SendMail   func(to string, message Email) error
}

type Email struct {
	Subject string
	Text    string
	HTML    string
}

type emailContent struct {
	Subject, Title, Intro, Code, URL, Action, Note string
}

//go:embed email.html
var emailHTML string

var emailTemplate = template.Must(template.New("email").Parse(emailHTML))

func (s *Store) sendEmail(to string, content emailContent) error {
	var html bytes.Buffer
	if err := emailTemplate.Execute(&html, content); err != nil {
		return err
	}
	sections := []string{content.Title, content.Intro}
	if content.Code != "" {
		sections = append(sections, content.Code)
	}
	if content.URL != "" {
		sections = append(sections, content.Action+"\n"+content.URL)
	}
	sections = append(sections, content.Note)
	return s.config.SendMail(to, Email{Subject: content.Subject, Text: strings.Join(sections, "\n\n") + "\n", HTML: html.String()})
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

func ResendMailer(endpoint, key, from string) func(string, Email) error {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return func(to string, message Email) error {
		payload, err := json.Marshal(map[string]any{
			"from": from, "to": []string{to}, "subject": message.Subject, "text": message.Text, "html": message.HTML,
		})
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
