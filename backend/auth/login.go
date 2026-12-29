package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"
)

const codeLifetime = 10 * time.Minute
const codeCooldown = time.Minute
const codeAttempts = 5

var ErrInvalidCode = errors.New("invalid login code")

func (s *Service) codeHash(email, code string) string {
	mac := hmac.New(sha256.New, s.codeKey)
	mac.Write([]byte(email + "\x00" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

// RequestCode queues a code for a known account when the send limits allow it.
// Unknown addresses and throttled requests return the same result as a send.
func (s *Service) RequestCode(ctx context.Context, address string, resend bool) error {
	email := NormalizeEmail(address)
	if email == "" {
		return ErrInvalidEmail
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var eligible bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM users u WHERE u.email = ?
		AND NOT EXISTS (SELECT 1 FROM blocked_accounts b WHERE b.user_id = u.id))`, email).Scan(&eligible)
	if err != nil || !eligible {
		return err
	}
	now := time.Now()
	var previousHash string
	var sentAt, expires int64
	var attempts int
	err = tx.QueryRow("SELECT hash, created, expires, attempts_left FROM login_codes WHERE email = ?", email).
		Scan(&previousHash, &sentAt, &expires, &attempts)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if (!resend && expires > now.Unix() && attempts > 0) || sentAt > now.Add(-codeCooldown).Unix() {
		return nil
	}
	var recent int
	err = tx.QueryRow("SELECT COUNT(*) FROM login_codes WHERE created > ?", now.Add(-codeCooldown).Unix()).Scan(&recent)
	if err != nil {
		return err
	}
	if recent >= 10 {
		return nil
	}
	var code, hash string
	for {
		number, err := rand.Int(rand.Reader, big.NewInt(1000000))
		if err != nil {
			return err
		}
		code = fmt.Sprintf("%06d", number.Int64())
		hash = s.codeHash(email, code)
		if hash != previousHash {
			break
		}
	}
	created := now.Unix()
	_, err = tx.Exec(`INSERT INTO login_codes(email, hash, created, expires, attempts_left)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT(email) DO UPDATE SET
		hash = excluded.hash, created = excluded.created, expires = excluded.expires, attempts_left = excluded.attempts_left`,
		email, hash, created, now.Add(codeLifetime).Unix(), codeAttempts)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	go func() {
		if err := s.config.SendLoginCode(email, code, codeLifetime); err != nil {
			s.db.Exec("DELETE FROM login_codes WHERE email = ? AND hash = ? AND created = ?", email, hash, created)
			log.Print("Could not deliver login code")
		}
	}()

	return nil
}

type Login struct {
	Account            Account
	Cookie             *http.Cookie
	ResendAfterSeconds int64
}

// VerifyCode consumes a valid code and replaces the session in the same transaction.
func (s *Service) VerifyCode(r *http.Request, address, code string) (Login, error) {
	email, code := NormalizeEmail(address), strings.TrimSpace(code)
	if email == "" || len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		return Login{}, ErrInvalidCode
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		return Login{}, err
	}
	defer tx.Rollback()
	u := Account{Email: email}
	var hash string
	var attempts int
	var sentAt int64
	err = tx.QueryRow(`SELECT u.id, u.name, u.admin, c.hash, c.attempts_left, c.created
		FROM login_codes c JOIN users u ON u.email = c.email
		WHERE c.email = ? AND c.expires > ? AND c.attempts_left > 0`, email, time.Now().Unix()).
		Scan(&u.ID, &u.Name, &u.Admin, &hash, &attempts, &sentAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Login{}, ErrInvalidCode
	}
	if err != nil {
		return Login{}, err
	}
	valid := hmac.Equal([]byte(hash), []byte(s.codeHash(email, code)))
	attempts--
	if valid {
		attempts = 0
	}
	if _, err := tx.Exec("UPDATE login_codes SET attempts_left = ? WHERE email = ?", attempts, email); err != nil {
		return Login{}, err
	}
	var session string
	if valid {
		session, err = s.startSession(tx, r, u.ID)
		if err != nil {
			return Login{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Login{}, err
	}
	if !valid {
		return Login{}, ErrInvalidCode
	}
	remaining := max(0, sentAt+int64(codeCooldown/time.Second)-time.Now().Unix())
	return Login{u, s.cookie(session, int(sessionLifetime.Seconds())), remaining}, nil
}
