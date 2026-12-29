package mynu

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

func (s *Store) accountAvatar(w http.ResponseWriter, r *http.Request, u user) {
	if u.Avatar == "" || r.PathValue("id") != u.Avatar {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, s.photoPath(u.Avatar))
}

func (s *Store) updateAccount(w http.ResponseWriter, r *http.Request, u user) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "invalid-form", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	var name *string
	if r.PostForm.Has("name") {
		value := strings.TrimSpace(r.PostForm.Get("name"))
		if !validName(value) {
			http.Error(w, "invalid-name", 400)
			return
		}
		name = &value
	}
	var photo []byte
	f, _, err := r.FormFile("photo")
	if err == nil {
		defer f.Close()
		var ok bool
		photo, ok = readJPEG(w, f, 512)
		if !ok {
			return
		}
	} else if !errors.Is(err, http.ErrMissingFile) {
		http.Error(w, "invalid-photo", 400)
		return
	}
	if name == nil && photo == nil {
		http.Error(w, "invalid-form", 400)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	err = tx.QueryRow(`UPDATE users SET name = COALESCE(?, name) WHERE id = ? RETURNING name,
		COALESCE((SELECT photo_id FROM avatars WHERE user_id = users.id), '')`, name, u.ID).Scan(&u.Name, &u.Avatar)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "sign-in-required", 401)
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	previous := u.Avatar
	if photo != nil {
		u.Avatar = newID()
		if _, err = tx.Exec(`INSERT INTO avatars(user_id, photo_id) VALUES (?, ?)
			ON CONFLICT(user_id) DO UPDATE SET photo_id = excluded.photo_id`, u.ID, u.Avatar); err != nil ||
			s.writePhoto(u.Avatar, photo) != nil {
			internalError(w)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		if photo != nil {
			s.removePhoto(u.Avatar)
		}
		internalError(w)
		return
	}
	if photo != nil && previous != "" {
		s.removePhoto(previous)
	}
	writeJSON(w, u)
}

func (s *Store) deleteAccount(w http.ResponseWriter, _ *http.Request, u user) {
	if u.Admin {
		http.Error(w, "admin-account", 403)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT dishes.id FROM dishes JOIN menus ON menus.id = dishes.menu_id WHERE menus.owner = ?
		UNION ALL SELECT photo_id FROM avatars WHERE user_id = ?`, u.ID, u.ID)
	if err != nil {
		internalError(w)
		return
	}
	photos, err := collect(rows, func(r *sql.Rows, id *string) error { return r.Scan(id) })
	if err != nil {
		internalError(w)
		return
	}
	for _, query := range []string{
		"DELETE FROM members WHERE user_id = ?",
		"DELETE FROM menus WHERE owner = ?",
		"DELETE FROM links WHERE email = (SELECT email FROM users WHERE id = ?)",
		"DELETE FROM users WHERE id = ?",
	} {
		if _, err := tx.Exec(query, u.ID); err != nil {
			internalError(w)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		internalError(w)
		return
	}
	for _, id := range photos {
		s.removePhoto(id)
	}
	s.setSession(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
