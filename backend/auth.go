package mynu

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const sessionCookie = "mynu_session"
const sessionLifetime = 30 * 24 * time.Hour

type user struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Admin  bool   `json:"admin"`
	Avatar string `json:"avatar,omitempty"`
}

type accessLink struct {
	Email     string  `json:"email"`
	Kind      string  `json:"kind"`
	MenuID    *string `json:"-"`
	MenuName  string  `json:"menuName,omitempty"`
	NewUser   bool    `json:"newUser"`
	CanCreate bool    `json:"-"`
}

func sha256Hex(text string) string {
	hash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(hash[:])
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(value); err != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid-form", 400)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}

func internalError(w http.ResponseWriter) {
	http.Error(w, "unavailable", 500)
}

func validName(value string) bool {
	return strings.TrimSpace(value) != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= 80
}

func (s *Store) currentUser(r *http.Request) (user, error) {
	var u user
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return u, sql.ErrNoRows
	}
	err = s.db.QueryRow(`
		SELECT users.id, email, name, admin, COALESCE(avatars.photo_id, '')
		FROM sessions JOIN users ON users.id = sessions.user_id LEFT JOIN avatars ON avatars.user_id = users.id
		WHERE hash = ? AND expires > ?`, sha256Hex(cookie.Value), time.Now().Unix()).Scan(&u.ID, &u.Email, &u.Name, &u.Admin, &u.Avatar)
	return u, err
}

func (s *Store) authenticated(handle func(http.ResponseWriter, *http.Request, user)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			http.Error(w, "sign-in-required", 401)
		case err != nil:
			internalError(w)
		default:
			handle(w, r, u)
		}
	}
}

func (s *Store) setSession(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, Secure: s.config.Secure,
		SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	})
}

func (s *Store) signOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if _, err = s.db.Exec("DELETE FROM sessions WHERE hash = ?", sha256Hex(cookie.Value)); err != nil {
			internalError(w)
			return
		}
	}
	s.setSession(w, "", -1)
	w.WriteHeader(204)
}

func accountExists(tx *sql.Tx, email string) (bool, error) {
	var exists bool
	err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists)
	return exists, err
}

func registrationAllowed(tx *sql.Tx, email string, now int64) (bool, error) {
	var approved bool
	err := tx.QueryRow(`SELECT EXISTS(
		SELECT 1 FROM links WHERE email = ? AND allows_registration = 1 AND expires > ?
	)`, email, now).Scan(&approved)
	return approved, err
}

var errMailLimit = errors.New("mail limit")

func issueLink(tx *sql.Tx, email, kind string, menuID *string, registration bool, lifetime time.Duration) (string, error) {
	now := time.Now()
	var recent int
	err := tx.QueryRow(`SELECT COUNT(*) FROM links WHERE kind = ? AND email = ? AND created > ?`,
		kind, email, now.Add(-time.Minute).Unix()).Scan(&recent)
	if err != nil {
		return "", err
	}
	if recent >= 5 {
		return "", errMailLimit
	}
	if _, err = tx.Exec("DELETE FROM links WHERE expires <= ?", now.Unix()); err != nil {
		return "", err
	}
	token := hex.EncodeToString(randBytes(32))
	_, err = tx.Exec(`INSERT INTO links(hash, email, kind, menu_id, allows_registration, created, expires)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, sha256Hex(token), email, kind, menuID, registration, now.Unix(), now.Add(lifetime).Unix())
	return token, err
}

func randBytes(size int) []byte {
	value := make([]byte, size)
	rand.Read(value)
	return value
}

func lookupLink(tx *sql.Tx, token string) (accessLink, error) {
	var link accessLink
	if len(token) != 64 {
		return link, sql.ErrNoRows
	}
	err := tx.QueryRow(`
		SELECT l.email, l.kind, l.menu_id, COALESCE(m.name, ''), u.id IS NULL, l.allows_registration
		FROM links l LEFT JOIN menus m ON m.id = l.menu_id
		LEFT JOIN users u ON u.email = l.email
		WHERE l.hash = ? AND l.expires > ? AND l.kind IN ('site', 'menu')`, sha256Hex(token), time.Now().Unix()).
		Scan(&link.Email, &link.Kind, &link.MenuID, &link.MenuName, &link.NewUser, &link.CanCreate)
	return link, err
}

func (s *Store) access(w http.ResponseWriter, r *http.Request) {
	var input struct{ Token, Name string }
	if !readJSON(w, r, &input) {
		return
	}
	current, err := s.currentUser(r)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		internalError(w)
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	link, err := lookupLink(tx, input.Token)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "invalid-link", 404)
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	if current.ID != "" && current.Email != link.Email {
		http.Error(w, "different-account", 409)
		return
	}
	if link.NewUser && !link.CanCreate {
		http.Error(w, "site-invitation-required", 403)
		return
	}
	if r.URL.Path == "/api/access/preview" {
		writeJSON(w, link)
		return
	}
	if !link.NewUser && current.ID == "" {
		http.Error(w, "sign-in-required", 401)
		return
	}
	u := current
	if link.NewUser {
		name := strings.TrimSpace(input.Name)
		if !validName(name) {
			http.Error(w, "invalid-name", 400)
			return
		}
		u = user{ID: newID(), Email: link.Email, Name: name}
		_, err = createAccount(tx, u)
	}
	if err == nil && link.MenuID != nil {
		err = joinMenu(tx, *link.MenuID, u)
	}
	if err == nil {
		_, err = tx.Exec("DELETE FROM links WHERE hash = ?", sha256Hex(input.Token))
	}
	if err == nil && link.NewUser {
		_, err = tx.Exec("DELETE FROM links WHERE email = ? AND kind = 'site'", u.Email)
	}
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	writeJSON(w, struct {
		User   user    `json:"user"`
		MenuID *string `json:"menuId,omitempty"`
	}{u, link.MenuID})
}

func createAccount(tx *sql.Tx, u user) (string, error) {
	if _, err := tx.Exec("INSERT INTO users(id, email, name, admin) VALUES (?, ?, ?, ?)", u.ID, u.Email, u.Name, u.Admin); err != nil {
		return "", err
	}
	menuID := newID()
	_, err := tx.Exec("INSERT INTO menus(id, owner, name) VALUES (?, ?, '')", menuID, u.ID)
	return menuID, err
}

func startSession(tx *sql.Tx, r *http.Request, userID string) (string, error) {
	now := time.Now()
	if _, err := tx.Exec("DELETE FROM sessions WHERE expires <= ?", now.Unix()); err != nil {
		return "", err
	}
	if previous, err := r.Cookie(sessionCookie); err == nil {
		if _, err = tx.Exec("DELETE FROM sessions WHERE hash = ?", sha256Hex(previous.Value)); err != nil {
			return "", err
		}
	}
	session := hex.EncodeToString(randBytes(32))
	_, err := tx.Exec("INSERT INTO sessions(hash, user_id, expires) VALUES (?, ?, ?)",
		sha256Hex(session), userID, now.Add(sessionLifetime).Unix())
	return session, err
}
