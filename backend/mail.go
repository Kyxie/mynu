package mynu

import (
	"errors"
	"fmt"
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
	ImageProvider   string
	ImageAPIBaseURL string
	ImageAPIKey     string
	ImageModel      string
	VAPIDPublicKey  string
	VAPIDPrivateKey string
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

	key, err := configSecret("RESEND_API_KEY", os.Getenv("RESEND_API_KEY"))
	if err != nil {
		return c, err
	}
	from := os.Getenv("MYNU_MAIL_FROM")
	if _, err := mail.ParseAddress(from); key == "" || err != nil {
		return c, errors.New("RESEND_API_KEY and MYNU_MAIL_FROM are required")
	}
	c.SendMail = auth.ResendMailer("https://api.resend.com/emails", key, from)
	c.ImageProvider = strings.TrimSpace(os.Getenv("MYNU_AI_API_PROVIDER"))
	c.ImageAPIBaseURL = configValue("MYNU_AI_API_BASE_URL", "MYNU_IMAGE_API_BASE_URL")
	c.ImageModel = configValue("MYNU_AI_API_MODEL", "MYNU_IMAGE_MODEL")
	c.ImageAPIKey, err = configSecret("MYNU_AI_API_KEY", configValue("MYNU_AI_API_KEY", "MYNU_IMAGE_API_KEY"))
	if err != nil {
		return c, err
	}
	c.VAPIDPublicKey = strings.TrimSpace(os.Getenv("MYNU_VAPID_PUBLIC_KEY"))
	c.VAPIDPrivateKey, err = configSecret("MYNU_VAPID_PRIVATE_KEY", os.Getenv("MYNU_VAPID_PRIVATE_KEY"))
	return c, err
}

func configValue(name, legacy string) string {
	value, set := os.LookupEnv(name)
	if !set {
		value = os.Getenv(legacy)
	}
	return strings.TrimSpace(value)
}

func configSecret(name, value string) (string, error) {
	fileVar := name + "_FILE"
	path := os.Getenv(fileVar)
	if path == "" {
		return strings.TrimSpace(value), nil
	}
	data, err := os.ReadFile(path)
	secret := strings.TrimSpace(string(data))
	if err != nil || secret == "" {
		return "", fmt.Errorf("%s must point to a readable, nonempty secret file", fileVar)
	}
	return secret, nil
}
