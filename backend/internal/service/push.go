package service

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/kyxie/mynu/internal/model"
)

type Push struct {
	publicKey string
	options   webpush.Options
}

func NewPush(publicKey, privateKey, subject string) (Push, error) {
	if publicKey == "" && privateKey == "" {
		return Push{}, nil
	}
	rawPrivate, privateErr := base64.RawURLEncoding.DecodeString(privateKey)
	rawPublic, publicErr := base64.RawURLEncoding.DecodeString(publicKey)
	key, err := ecdh.P256().NewPrivateKey(rawPrivate)
	if privateErr != nil || publicErr != nil || err != nil || !bytes.Equal(key.PublicKey().Bytes(), rawPublic) {
		return Push{}, errors.New("MYNU_VAPID_PUBLIC_KEY and MYNU_VAPID_PRIVATE_KEY must be a matching VAPID key pair")
	}
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return Push{publicKey: publicKey, options: webpush.Options{
		HTTPClient: client, Subscriber: subject, VAPIDPublicKey: publicKey, VAPIDPrivateKey: privateKey,
		TTL: 24 * 60 * 60,
	}}, nil
}

func (s *Service) PushPublicKey() string {
	return s.push.publicKey
}

func validPushSubscription(sub webpush.Subscription) bool {
	if !validPushEndpoint(sub.Endpoint) {
		return false
	}
	auth, err := base64.RawURLEncoding.DecodeString(sub.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(sub.Keys.P256dh)
	if err != nil {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(raw)
	return err == nil
}

func validPushEndpoint(endpoint string) bool {
	if len(endpoint) > 2048 {
		return false
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case host == "fcm.googleapis.com":
		return strings.HasPrefix(u.Path, "/wp/") || strings.HasPrefix(u.Path, "/fcm/send/")
	case host == "updates.push.services.mozilla.com":
		return strings.HasPrefix(u.Path, "/wpush/")
	default:
		return strings.HasSuffix(host, ".push.apple.com") || strings.HasSuffix(host, ".notify.windows.com")
	}
}

func (s *Service) SetPushSubscription(userID, publicKey string, sub webpush.Subscription) (model.Preferences, error) {
	if s.push.publicKey == "" || publicKey != s.push.publicKey {
		return model.Preferences{}, ErrPushUnavailable
	}
	if !validPushSubscription(sub) {
		return model.Preferences{}, ErrInvalidPush
	}
	tx, err := s.db.Begin()
	if err != nil {
		return model.Preferences{}, err
	}
	defer tx.Rollback()
	if err := tx.SavePushSubscription(userID, publicKey, sub); err != nil {
		return model.Preferences{}, err
	}
	on := true
	prefs, err := tx.UpdatePreferences(userID, model.PreferenceChanges{Notifications: &on})
	if err != nil {
		return prefs, err
	}
	return prefs, tx.Commit()
}

func (s *Service) RemovePushSubscription(userID, endpoint string, disable bool) (model.Preferences, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.Preferences{}, err
	}
	defer tx.Rollback()
	if err := tx.RemovePushSubscription(userID, endpoint); err != nil {
		return model.Preferences{}, err
	}
	var prefs model.Preferences
	if disable {
		off := false
		prefs, err = tx.UpdatePreferences(userID, model.PreferenceChanges{Notifications: &off})
	} else {
		prefs, err = tx.Preferences(userID)
	}
	if err != nil {
		return prefs, err
	}
	return prefs, tx.Commit()
}

var orderSlots = map[string][2]string{
	"breakfast": {"breakfast", "早餐"},
	"lunch":     {"lunch", "午餐"},
	"dinner":    {"dinner", "晚餐"},
	"snack":     {"snack", "加餐"},
}

func (s *Service) notifyDishOrder(ctx context.Context, menu model.MenuInfo, requester, dish string, meal model.Meal) {
	if s.push.publicKey == "" {
		return
	}
	devices, err := s.db.MenuOwnerPushDevices(menu.ID, s.push.publicKey)
	if err != nil || len(devices) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	slot := orderSlots[meal.Slot]
	for _, device := range devices {
		if ctx.Err() != nil {
			return
		}
		title := menu.Name
		if title == "" {
			title = "Mynu"
		}
		body := fmt.Sprintf("%s ordered %s for %s on %s.", requester, dish, slot[0], meal.Date)
		if device.Locale == "zh-CN" {
			body = fmt.Sprintf("%s 点了 %s %s的%s。", requester, meal.Date, slot[1], dish)
		}
		payload, err := json.Marshal(struct {
			Title string `json:"title"`
			Body  string `json:"body"`
			URL   string `json:"url"`
		}{title, body, "/#calendar/" + menu.ID + "/" + meal.Date})
		if err != nil {
			continue
		}
		response, err := webpush.SendNotificationWithContext(ctx, payload, &device.Subscription, &s.push.options)
		if err != nil {
			continue
		}
		response.Body.Close()
		if response.StatusCode == http.StatusGone || response.StatusCode == http.StatusNotFound {
			_ = s.db.ExpirePushSubscription(device, s.push.publicKey)
		}
	}
}
