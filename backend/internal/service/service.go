package service

import (
	"encoding/hex"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/db"
)

type Service struct {
	mu       sync.Mutex
	uploadMu sync.Mutex
	db       *db.DB
	photoDir string
	origin   string
	sendMail auth.Mailer
	push     Push
}

func New(db *db.DB, photoDir, origin string, sendMail auth.Mailer, push Push) *Service {
	return &Service{db: db, photoDir: photoDir, origin: origin, sendMail: sendMail, push: push}
}

type Error string

func (e Error) Error() string { return string(e) }

const (
	ErrMenuNotFound       Error = "menu-not-found"
	ErrDishNotFound       Error = "dish-not-found"
	ErrDishInUse          Error = "dish-in-use"
	ErrPhotoNotFound      Error = "photo-not-found"
	ErrInvalidName        Error = "invalid-name"
	ErrInvalidDish        Error = "invalid-dish"
	ErrInvalidMeal        Error = "invalid-meal"
	ErrInvalidPush        Error = "invalid-push-subscription"
	ErrPushUnavailable    Error = "push-unavailable"
	ErrInvalidEmail       Error = "invalid-email"
	ErrSignInRequired     Error = "sign-in-required"
	ErrAdminRequired      Error = "admin-required"
	ErrAdminAccount       Error = "admin-account"
	ErrAccountNotFound    Error = "account-not-found"
	ErrInvalidLink        Error = "invalid-link"
	ErrDifferentAccount   Error = "different-account"
	ErrInvitationRequired Error = "site-invitation-required"
	ErrAlreadyRegistered  Error = "already-registered"
	ErrAlreadyMember      Error = "already-member"
	ErrMailLimit          Error = "try-later"
	ErrDeliveryFailed     Error = "delivery-failed"
	ErrCoverQuota         Error = "cover-quota-exhausted"
	ErrInvalidBackup      Error = "invalid-backup"
	ErrBackupTooLarge     Error = "backup-too-large"
	ErrBackupNotFound     Error = "backup-not-found"
	ErrBackupOffset       Error = "backup-offset"
	ErrBackupPhoto        Error = "backup-photo-missing"
)

func newID() string { return auth.NewToken(16) }

func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func Name(value string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 {
		return "", ErrInvalidName
	}
	return name, nil
}
