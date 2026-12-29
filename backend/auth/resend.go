package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Mailer func(to string, message Email) error

type Email struct {
	Subject string
	Text    string
	HTML    string
}

func ResendMailer(endpoint, key, from string) Mailer {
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
