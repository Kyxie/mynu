package mynu

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const sessionCookie = "mynu_session"
const sessionLifetime = 30 * 24 * time.Hour

type user struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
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
		SELECT users.id, email, name, admin FROM sessions JOIN users ON users.id = user_id
		WHERE hash = ? AND expires > ?`, sha256Hex(cookie.Value), time.Now().Unix()).Scan(&u.ID, &u.Email, &u.Name, &u.Admin)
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
	err := tx.QueryRow(`SELECT COUNT(*) FROM links WHERE kind = ? AND created > ?
		AND (email = ? OR kind = 'login')`, kind, now.Add(-time.Minute).Unix(), email).Scan(&recent)
	if err != nil {
		return "", err
	}
	// Allow a handful of sign-ins per minute across this private service.
	if (kind == "login" && recent >= 10) || (kind != "login" && recent >= 5) {
		return "", errMailLimit
	}
	if kind == "login" {
		var sent bool
		if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM links WHERE kind = 'login' AND email = ? AND created > ?)`,
			email, now.Add(-time.Minute).Unix()).Scan(&sent); err != nil {
			return "", err
		}
		if sent {
			return "", errMailLimit
		}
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

func (s *Store) sendLink(email, token, subject, message string) error {
	return s.config.SendMail(email, subject, message+"\n\n"+s.config.Origin+"/#access/"+token+"\n")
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
	if !exists && email != s.config.AdminEmail {
		w.WriteHeader(202)
		return
	}
	token, err := issueLink(tx, email, "login", nil, false, 20*time.Minute)
	if errors.Is(err, errMailLimit) {
		w.WriteHeader(202)
		return
	}
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	go func() {
		if err := s.sendLink(email, token, "Sign in to Mynu", "Open this link to continue to Mynu. It expires in 20 minutes."); err != nil {
			s.db.Exec("DELETE FROM links WHERE hash = ?", sha256Hex(token))
			log.Print("Could not deliver sign-in email")
		}
	}()
	w.WriteHeader(202)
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
		WHERE l.hash = ? AND l.expires > ?`, sha256Hex(token), time.Now().Unix()).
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
	if link.NewUser && !link.CanCreate && link.Email != s.config.AdminEmail {
		var approved bool
		approved, err = registrationAllowed(tx, link.Email, time.Now().Unix())
		if err != nil {
			internalError(w)
			return
		}
		if !approved {
			http.Error(w, "site-invitation-required", 403)
			return
		}
	}
	if r.URL.Path == "/api/access/preview" {
		writeJSON(w, link)
		return
	}
	var u user
	if link.NewUser {
		name := strings.TrimSpace(input.Name)
		if !validName(name) {
			http.Error(w, "invalid-name", 400)
			return
		}
		u = user{ID: newID(), Email: link.Email, Name: name, Admin: link.Email == s.config.AdminEmail}
		_, err = tx.Exec("INSERT INTO users(id, email, name, admin) VALUES (?, ?, ?, ?)", u.ID, u.Email, u.Name, u.Admin)
		if err == nil {
			menuID := newID()
			_, err = tx.Exec("INSERT INTO menus(id, owner, name) VALUES (?, ?, '')", menuID, u.ID)
			if err == nil && u.Admin {
				err = s.importMenu(tx, menuID)
			}
		}
	} else {
		err = tx.QueryRow("SELECT id, email, name, admin FROM users WHERE email = ?", link.Email).Scan(&u.ID, &u.Email, &u.Name, &u.Admin)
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
	if err == nil {
		_, err = tx.Exec("DELETE FROM sessions WHERE expires <= ?", time.Now().Unix())
	}
	if previous, cookieErr := r.Cookie(sessionCookie); err == nil && cookieErr == nil {
		_, err = tx.Exec("DELETE FROM sessions WHERE hash = ?", sha256Hex(previous.Value))
	}
	session := hex.EncodeToString(randBytes(32))
	if err == nil {
		_, err = tx.Exec("INSERT INTO sessions(hash, user_id, expires) VALUES (?, ?, ?)",
			sha256Hex(session), u.ID, time.Now().Add(sessionLifetime).Unix())
	}
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	s.setSession(w, session, int(sessionLifetime.Seconds()))
	writeJSON(w, struct {
		User   user    `json:"user"`
		MenuID *string `json:"menuId,omitempty"`
	}{u, link.MenuID})
}
