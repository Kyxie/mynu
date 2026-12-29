package mynu

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

type menuInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner bool   `json:"owner"`
}

type memberInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner bool   `json:"owner"`
}

func noMenu(w http.ResponseWriter) {
	http.Error(w, "menu-not-found", 404)
}

func (s *Store) menuList(w http.ResponseWriter, _ *http.Request, u user) {
	rows, err := s.db.Query(`SELECT id, name, owner = ? FROM menus m WHERE owner = ? OR
		EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?) ORDER BY owner = ? DESC, m.rowid`, u.ID, u.ID, u.ID, u.ID)
	if err != nil {
		internalError(w)
		return
	}
	menus, err := collect(rows, func(r *sql.Rows, m *menuInfo) error { return r.Scan(&m.ID, &m.Name, &m.Owner) })
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, menus)
}

func (s *Store) createMenu(w http.ResponseWriter, r *http.Request, u user) {
	name, ok := readMenuName(w, r)
	if !ok {
		return
	}
	m := menuInfo{ID: newID(), Name: name, Owner: true}
	if _, err := s.db.Exec("INSERT INTO menus(id, owner, name) VALUES (?, ?, ?)", m.ID, u.ID, m.Name); err != nil {
		internalError(w)
		return
	}
	writeJSON(w, m)
}

func readMenuName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return "", false
	}
	name := strings.TrimSpace(input.Name)
	if !validName(name) {
		http.Error(w, "invalid-name", 400)
		return "", false
	}
	return name, true
}

func (s *Store) renameMenu(w http.ResponseWriter, r *http.Request, u user) {
	name, ok := readMenuName(w, r)
	if !ok {
		return
	}
	id := r.PathValue("menu")
	result, err := s.db.Exec("UPDATE menus SET name = ? WHERE id = ? AND owner = ?", name, id, u.ID)
	if err != nil {
		internalError(w)
		return
	}
	if n, _ := result.RowsAffected(); n == 0 {
		noMenu(w)
		return
	}
	writeJSON(w, menuInfo{ID: id, Name: name, Owner: true})
}

func menuAccess(tx *sql.Tx, id, userID string) (bool, error) {
	var owner bool
	err := tx.QueryRow(`SELECT owner = ? FROM menus m WHERE id = ? AND
		(owner = ? OR EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?))`, userID, id, userID, userID).Scan(&owner)
	return owner, err
}

func (s *Store) menuMembers(w http.ResponseWriter, r *http.Request, u user) {
	id := r.PathValue("menu")
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	if _, err = menuAccess(tx, id, u.ID); errors.Is(err, sql.ErrNoRows) {
		noMenu(w)
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	rows, err := tx.Query(`SELECT u.id, u.name, m.owner = u.id FROM menus m JOIN users u
		ON m.owner = u.id OR EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = u.id)
		WHERE m.id = ? ORDER BY m.owner = u.id DESC, u.name`, id)
	if err != nil {
		internalError(w)
		return
	}
	members, err := collect(rows, func(r *sql.Rows, m *memberInfo) error { return r.Scan(&m.ID, &m.Name, &m.Owner) })
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, members)
}

func (s *Store) removeMember(w http.ResponseWriter, r *http.Request, u user) {
	if _, err := s.db.Exec(`DELETE FROM members WHERE menu_id = (SELECT id FROM menus WHERE id = ? AND owner = ?)
		AND user_id = ?`, r.PathValue("menu"), u.ID, r.PathValue("member")); err != nil {
		internalError(w)
		return
	}
	w.WriteHeader(204)
}

func (s *Store) deleteMenu(w http.ResponseWriter, r *http.Request, u user) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	id := r.PathValue("menu")
	var owner string
	err = tx.QueryRow("SELECT owner FROM menus WHERE id = ?", id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) || err == nil && owner != u.ID {
		noMenu(w)
		return
	}
	var count int
	if err != nil || tx.QueryRow("SELECT COUNT(*) FROM menus WHERE owner = ?", u.ID).Scan(&count) != nil {
		internalError(w)
		return
	}
	rows, err := tx.Query("SELECT id FROM dishes WHERE menu_id = ?", id)
	if err != nil {
		internalError(w)
		return
	}
	ids, err := collect(rows, func(r *sql.Rows, id *string) error { return r.Scan(id) })
	if err != nil {
		internalError(w)
		return
	}
	var replacement *menuInfo
	_, err = tx.Exec("DELETE FROM menus WHERE id = ?", id)
	if err == nil && count == 1 {
		replacement = &menuInfo{ID: newID(), Owner: true}
		_, err = tx.Exec("INSERT INTO menus(id, owner, name) VALUES (?, ?, '')", replacement.ID, u.ID)
	}
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	for _, id := range ids {
		s.removePhoto(id)
	}
	writeJSON(w, replacement)
}

func (s *Store) invite(w http.ResponseWriter, r *http.Request, u user) {
	id := r.PathValue("menu")
	if id == "" && !u.Admin {
		http.Error(w, "admin-required", 403)
		return
	}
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
	kind := "site"
	message := emailContent{
		Subject: "You're invited to Mynu",
		Title:   "Join Mynu",
		Intro:   "You’ve been invited to create a Mynu account.",
		Note:    "This invitation expires in 7 days.",
	}
	var menuID *string
	if id != "" {
		kind, menuID = "menu", &id
		var name string
		err = tx.QueryRow("SELECT name FROM menus WHERE id = ? AND owner = ?", id, u.ID).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			noMenu(w)
			return
		}
		if err != nil {
			internalError(w)
			return
		}
		var member bool
		err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM users x WHERE x.email = ? AND
			(x.id = ? OR EXISTS(SELECT 1 FROM members WHERE menu_id = ? AND user_id = x.id)))`,
			email, u.ID, id).Scan(&member)
		if err != nil {
			internalError(w)
			return
		}
		if member {
			http.Error(w, "already-member", 409)
			return
		}
		if !exists && !u.Admin {
			approved, err := registrationAllowed(tx, email, time.Now().Unix())
			if err != nil {
				internalError(w)
				return
			}
			if !approved {
				http.Error(w, "site-invitation-required", 403)
				return
			}
		}
		if name == "" {
			name = "My menu"
		}
		message.Subject = "You're invited to a Mynu menu"
		message.Title = "You’re invited to a menu"
		message.Intro = u.Name + " invited you to join “" + name + "” on Mynu."
	} else if exists {
		http.Error(w, "already-registered", 409)
		return
	}
	registration := !exists && u.Admin
	token, err := issueLink(tx, email, kind, menuID, registration, 7*24*time.Hour)
	if errors.Is(err, errMailLimit) {
		http.Error(w, "try-later", 429)
		return
	}
	if err != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	if registration {
		message.URL = s.config.Origin + "/#access/" + token
		message.Action = "Create account"
		if menuID != nil {
			message.Action = "Create account and join"
		}
	} else {
		message.Intro += " After you log in, open Settings → Join a shared menu to accept."
	}
	if err := s.sendEmail(email, message); err != nil {
		s.db.Exec("DELETE FROM links WHERE hash = ?", sha256Hex(token))
		http.Error(w, "delivery-failed", 502)
		return
	}
	w.WriteHeader(204)
}

type pendingMenu struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

func (s *Store) pendingMenus(w http.ResponseWriter, _ *http.Request, u user) {
	rows, err := s.db.Query(`SELECT DISTINCT m.id, m.name, x.name FROM links l
		JOIN menus m ON m.id = l.menu_id JOIN users x ON x.id = m.owner
		WHERE l.email = ? AND l.kind = 'menu' AND l.expires > ?
		AND NOT EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?)
		ORDER BY m.name`, u.Email, time.Now().Unix(), u.ID)
	if err != nil {
		internalError(w)
		return
	}
	invites, err := collect(rows, func(r *sql.Rows, m *pendingMenu) error { return r.Scan(&m.ID, &m.Name, &m.Owner) })
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, invites)
}

func joinMenu(tx *sql.Tx, id string, u user) error {
	if _, err := tx.Exec("INSERT OR IGNORE INTO members(menu_id, user_id) VALUES (?, ?)", id, u.ID); err != nil {
		return err
	}
	// Consume every outstanding email for this membership so old links cannot restore it.
	_, err := tx.Exec("DELETE FROM links WHERE menu_id = ? AND email = ?", id, u.Email)
	return err
}

func (s *Store) acceptMenu(w http.ResponseWriter, r *http.Request, u user) {
	id := r.PathValue("menu")
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	var exists bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM links WHERE menu_id = ? AND kind = 'menu' AND email = ? AND expires > ?)`,
		id, u.Email, time.Now().Unix()).Scan(&exists)
	if err != nil {
		internalError(w)
		return
	}
	if !exists {
		noMenu(w)
		return
	}
	if joinMenu(tx, id, u) != nil || tx.Commit() != nil {
		internalError(w)
		return
	}
	w.WriteHeader(204)
}
