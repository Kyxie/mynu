package tests

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/kyxie/mynu"
	"github.com/kyxie/mynu/internal/model"
)

type pushRoundTripper func(*http.Request) (*http.Response, error)

func (f pushRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDishOrderPush(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	original, config, deliver := testStore(t, dataDir, photoDir)
	if err := original.Close(); err != nil {
		t.Fatal(err)
	}
	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	config.VAPIDPublicKey, config.VAPIDPrivateKey = publicKey, privateKey
	s, err := mynu.Open(dataDir, photoDir, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })

	h := s.Handler()
	owner := login(t, h, deliver, adminEmail)
	id := createTestMenu(t, h, owner, "Dinner Club")
	guest := inviteOrderMember(t, h, deliver, id, owner, guestEmail, "Guest")
	path := "/api/menus/" + id
	dish := decode[model.Menu](t, send(t, h, form(t, "POST", path+"/dishes", "Soup", nil), owner, 200)).Dishes[0]
	deviceEndpoint := "https://fcm.googleapis.com/wp/test-owner"
	pushPath := "/api/account/push"

	expect := deviceEndpoint
	deliveries := 0
	responseStatus := http.StatusCreated
	transport := http.DefaultTransport
	http.DefaultTransport = pushRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.String() != expect ||
			r.Header.Get("Content-Encoding") != "aes128gcm" ||
			!strings.HasPrefix(r.Header.Get("Authorization"), "vapid ") {
			t.Error("unexpected Web Push delivery request")
		}
		deliveries++
		return &http.Response{StatusCode: responseStatus, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = transport })

	_, browserKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	subscribe := func(actor *http.Cookie, endpoint string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return call(t, h, "PUT", pushPath, map[string]string{
			"publicKey": publicKey,
			"endpoint":  endpoint,
			"auth":      base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
			"p256dh":    browserKey,
		}, actor, status)
	}
	subscribe(nil, deviceEndpoint, 401)
	subscribe(owner, "https://example.test/test-owner", 400)
	prefs := decode[model.Preferences](t, subscribe(owner, deviceEndpoint, 200))
	if !prefs.Notifications {
		t.Fatal("onboarding did not enable notifications")
	}
	subscribe(guest, "https://web.push.apple.com/test-guest", 200)

	order := func(method, date string) *httptest.ResponseRecorder {
		t.Helper()
		return changeOrder(t, h, method, path+"/orders/"+date+"/lunch/"+dish.ID, guest, 200)
	}
	order("PUT", "2099-04-12")
	order("PUT", "2099-04-12")
	order("DELETE", "2099-04-12")
	if deliveries != 1 {
		t.Fatalf("expected only the first submission to notify the owner, got %d deliveries", deliveries)
	}
	responseStatus = http.StatusGone
	data := decode[model.MenuSnapshot](t, order("PUT", "2099-04-13"))
	if len(data.Orders) != 1 {
		t.Fatal("the order was lost when notification delivery failed")
	}
	order("PUT", "2099-04-14")
	if deliveries != 2 {
		t.Fatal("the expired device received another delivery attempt")
	}

	subscribe(owner, deviceEndpoint, 200)
	r := httptest.NewRequest("DELETE", pushPath, bytes.NewBufferString(`{"disable":true}`))
	prefs = decode[model.Preferences](t, send(t, h, r, owner, 200))
	order("PUT", "2099-04-15")
	if prefs.Notifications || deliveries != 2 {
		t.Fatal("the notification preference did not suppress delivery")
	}
}
