package auth

import (
	"database/sql"
	"net/http"
	"time"
)

const sessionLifetime = 30 * 24 * time.Hour

func (s *Service) CurrentAccount(r *http.Request) (Account, error) {
	var u Account
	cookie, err := r.Cookie(s.config.CookieName)
	if err != nil {
		return u, sql.ErrNoRows
	}
	err = s.db.QueryRowContext(r.Context(), `
		SELECT users.id, email, name, admin
		FROM sessions JOIN users ON users.id = sessions.user_id
		WHERE hash = ? AND expires > ?`, HashToken(cookie.Value), time.Now().Unix()).Scan(&u.ID, &u.Email, &u.Name, &u.Admin)
	return u, err
}

func (s *Service) cookie(token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: s.config.CookieName, Value: token, Path: "/", HttpOnly: true, Secure: s.config.Secure,
		SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	}
}

func (s *Service) ExpiredCookie() *http.Cookie {
	return s.cookie("", -1)
}

func (s *Service) RevokeSession(r *http.Request) error {
	cookie, err := r.Cookie(s.config.CookieName)
	if err != nil {
		return nil
	}
	_, err = s.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE hash = ?", HashToken(cookie.Value))
	return err
}

// SetAccountBlocked changes sign-in eligibility and revokes existing credentials in one transaction.
func SetAccountBlocked(tx *sql.Tx, userID string, blocked bool) error {
	if !blocked {
		_, err := tx.Exec("DELETE FROM blocked_accounts WHERE user_id = ?", userID)
		return err
	}
	if _, err := tx.Exec("INSERT OR IGNORE INTO blocked_accounts(user_id) VALUES (?)", userID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}
	_, err := tx.Exec("DELETE FROM login_codes WHERE email = (SELECT email FROM users WHERE id = ?)", userID)
	return err
}

func (s *Service) startSession(tx *sql.Tx, r *http.Request, userID string) (string, error) {
	now := time.Now()
	if _, err := tx.Exec("DELETE FROM sessions WHERE expires <= ?", now.Unix()); err != nil {
		return "", err
	}
	if previous, err := r.Cookie(s.config.CookieName); err == nil {
		if _, err = tx.Exec("DELETE FROM sessions WHERE hash = ?", HashToken(previous.Value)); err != nil {
			return "", err
		}
	}
	session := NewToken(32)
	_, err := tx.Exec("INSERT INTO sessions(hash, user_id, expires) VALUES (?, ?, ?)",
		HashToken(session), userID, now.Add(sessionLifetime).Unix())
	return session, err
}
