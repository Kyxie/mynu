package httpapi

import (
	"net/http"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/kyxie/mynu/internal/model"
)

func (s *controller) pushSettings(w http.ResponseWriter, _ *http.Request, _ model.User) {
	writeJSON(w, struct {
		PublicKey string `json:"publicKey"`
	}{s.app.PushPublicKey()})
}

func (s *controller) enablePush(w http.ResponseWriter, r *http.Request, user model.User) {
	var input struct {
		PublicKey string `json:"publicKey"`
		Endpoint  string `json:"endpoint"`
		Auth      string `json:"auth"`
		P256dh    string `json:"p256dh"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	sub := webpush.Subscription{Endpoint: input.Endpoint, Keys: webpush.Keys{Auth: input.Auth, P256dh: input.P256dh}}
	prefs, err := s.app.SetPushSubscription(user.ID, input.PublicKey, sub)
	writeResult(w, prefs, err)
}

func (s *controller) removePush(w http.ResponseWriter, r *http.Request, user model.User) {
	var input struct {
		Endpoint string `json:"endpoint"`
		Disable  bool   `json:"disable"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	prefs, err := s.app.RemovePushSubscription(user.ID, input.Endpoint, input.Disable)
	writeResult(w, prefs, err)
}
