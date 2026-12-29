package mynu

import (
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

func (s *Store) codeHash(email, code string) string {
	mac := hmac.New(sha256.New, s.codeKey)
	mac.Write([]byte(email + "\x00" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) signIn(w http.ResponseWriter, r *http.Request) {
	var input struct{ Email string }
	if !readJSON(w, r, &input) {
		return
	}
	email := emailAddress(input.Email)
	if email == "" {
		http.Error(w, "invalid-email", 400)
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	exists, err := accountExists(tx, email)
	if err != nil {
		internalError(w)
		return
	}
	if !exists {
		w.WriteHeader(202)
		return
	}
	now := time.Now()
	var previousHash string
	var sentAt, expires int64
	var attempts int
	err = tx.QueryRow("SELECT hash, created, expires, attempts_left FROM login_codes WHERE email = ?", email).
		Scan(&previousHash, &sentAt, &expires, &attempts)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		internalError(w)
		return
	}
	resend := r.URL.Path == "/api/sign-in/resend"
	if (!resend && expires > now.Unix() && attempts > 0) || sentAt > now.Add(-codeCooldown).Unix() {
		w.WriteHeader(202)
		return
	}
	var recent int
	err = tx.QueryRow("SELECT COUNT(*) FROM login_codes WHERE created > ?", now.Add(-codeCooldown).Unix()).Scan(&recent)
	if err != nil {
		internalError(w)
		return
	}
	if recent >= 10 {
		w.WriteHeader(202)
		return
	}
	var code, hash string
	for {
		number, err := rand.Int(rand.Reader, big.NewInt(1000000))
		if err != nil {
			internalError(w)
			return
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
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	go func() {
		message := emailContent{
			Subject: "Your Mynu login code",
			Title:   "Your login code",
			Intro:   "Enter this code in Mynu to log in.",
			Code:    code,
			Note:    fmt.Sprintf("This code expires in %d minutes. If you didn’t request it, you can ignore this email.", int(codeLifetime.Minutes())),
		}
		if err := s.sendEmail(email, message); err != nil {
			s.db.Exec("DELETE FROM login_codes WHERE email = ? AND hash = ? AND created = ?", email, hash, created)
			log.Print("Could not deliver login code")
		}
	}()
	w.WriteHeader(202)
}

func (s *Store) verifyCode(w http.ResponseWriter, r *http.Request) {
	var input struct{ Email, Code string }
	if !readJSON(w, r, &input) {
		return
	}
	email, code := emailAddress(input.Email), strings.TrimSpace(input.Code)
	if email == "" || len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		http.Error(w, "invalid-code", 400)
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	u := user{Email: email}
	var hash string
	var attempts int
	var sentAt int64
	err = tx.QueryRow(`SELECT u.id, u.name, u.admin, c.hash, c.attempts_left, c.created
		FROM login_codes c JOIN users u ON u.email = c.email
		WHERE c.email = ? AND c.expires > ? AND c.attempts_left > 0`, email, time.Now().Unix()).
		Scan(&u.ID, &u.Name, &u.Admin, &hash, &attempts, &sentAt)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "invalid-code", 400)
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	valid := hmac.Equal([]byte(hash), []byte(s.codeHash(email, code)))
	attempts--
	if valid {
		attempts = 0
	}
	if _, err := tx.Exec("UPDATE login_codes SET attempts_left = ? WHERE email = ?", attempts, email); err != nil {
		internalError(w)
		return
	}
	var session string
	if valid {
		session, err = startSession(tx, r, u.ID)
	}
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	if !valid {
		http.Error(w, "invalid-code", 400)
		return
	}
	s.setSession(w, session, int(sessionLifetime.Seconds()))
	remaining := max(0, sentAt+int64(codeCooldown/time.Second)-time.Now().Unix())
	writeJSON(w, struct {
		User               user  `json:"user"`
		ResendAfterSeconds int64 `json:"resendAfterSeconds"`
	}{u, remaining})
}
