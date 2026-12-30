package mynu

import (
	"errors"
	"net/mail"
	"net/url"
	"os"
	"strings"

	"github.com/kyxie/mynu/auth"
)

type Config struct {
	AdminEmail      string
	Origin          string
	Secure          bool
	SendMail        auth.Mailer
	ImageAPIBaseURL string
	ImageAPIKey     string
	ImageModel      string
}

func ReadConfig() (Config, error) {
	c := Config{AdminEmail: auth.NormalizeEmail(os.Getenv("MYNU_ADMIN_EMAIL"))}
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
	c.SendMail = auth.ResendMailer("https://api.resend.com/emails", key, from)
	c.ImageAPIBaseURL = strings.TrimSpace(os.Getenv("MYNU_IMAGE_API_BASE_URL"))
	c.ImageAPIKey = strings.TrimSpace(os.Getenv("MYNU_IMAGE_API_KEY"))
	c.ImageModel = strings.TrimSpace(os.Getenv("MYNU_IMAGE_MODEL"))
	return c, nil
}
