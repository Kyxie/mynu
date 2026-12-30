package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kyxie/mynu"
)

func TestReadConfigWithSecretFiles(t *testing.T) {
	dir := t.TempDir()
	resend := filepath.Join(dir, "resend_api_key")
	ai := filepath.Join(dir, "ai_api_key")
	if err := os.WriteFile(resend, []byte("test-resend\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ai, []byte("test-ai\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MYNU_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("MYNU_ORIGIN", "https://menu.example.com")
	t.Setenv("MYNU_MAIL_FROM", "menu@example.com")
	t.Setenv("RESEND_API_KEY", "")
	t.Setenv("RESEND_API_KEY_FILE", resend)
	t.Setenv("MYNU_AI_API_PROVIDER", "openai")
	t.Setenv("MYNU_AI_API_BASE_URL", "")
	t.Setenv("MYNU_AI_API_MODEL", "test-model")
	t.Setenv("MYNU_AI_API_KEY", "test-env-key")
	t.Setenv("MYNU_AI_API_KEY_FILE", ai)

	c, err := mynu.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.SendMail == nil || c.ImageAPIKey != "test-ai" || c.ImageProvider != "openai" || c.ImageModel != "test-model" {
		t.Fatal("secret files or AI cover configuration were not loaded")
	}
	store, err := mynu.Open(t.TempDir(), t.TempDir(), c)
	if err != nil {
		t.Fatalf("could not configure OpenAI without a base URL: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MYNU_AI_API_KEY_FILE", filepath.Join(dir, "missing"))
	if _, err := mynu.ReadConfig(); err == nil || !strings.Contains(err.Error(), "MYNU_AI_API_KEY_FILE") {
		t.Fatal("missing AI secret file did not report the configuration error")
	}
}
