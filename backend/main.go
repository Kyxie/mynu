package mynu

import (
	"bytes"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"image/jpeg"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed static
var web embed.FS

type dish struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type meal struct {
	Date string `json:"date"`
	Slot string `json:"slot"`
	Dish string `json:"dish"`
}

func (m meal) valid() bool {
	_, err := time.Parse(time.DateOnly, m.Date)
	return err == nil && slices.Contains([]string{"breakfast", "lunch", "dinner", "snack"}, m.Slot)
}

type menu struct {
	Dishes []dish `json:"dishes"`
	Meals  []meal `json:"meals"`
}

type Store struct {
	mu                sync.Mutex
	db                *sql.DB
	dataDir, photoDir string
	config            Config
	codeKey           []byte
}

func newID() string { return hex.EncodeToString(randBytes(16)) }

func validID(id string) bool {
	_, err := hex.DecodeString(id)
	return len(id) == 32 && err == nil
}

func (s *Store) photoPath(id string) string {
	return filepath.Join(s.photoDir, id+".jpg")
}

func (s *Store) writePhoto(id string, data []byte) error {
	path := s.photoPath(id)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		s.removePhoto(id)
	}
	return err
}

func (s *Store) removePhoto(id string) {
	if err := os.Remove(s.photoPath(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Print("Could not remove photo")
	}
}

func (s *Store) Handler() http.Handler {
	// The scratch image has no system MIME database.
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	mime.AddExtensionType(".woff", "font/woff")
	mime.AddExtensionType(".woff2", "font/woff2")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sign-in", s.signIn)
	mux.HandleFunc("POST /api/sign-in/resend", s.signIn)
	mux.HandleFunc("POST /api/sign-in/verify", s.verifyCode)
	mux.HandleFunc("POST /api/sign-out", s.signOut)
	mux.HandleFunc("POST /api/access/preview", s.access)
	mux.HandleFunc("POST /api/access/accept", s.access)
	mux.HandleFunc("GET /api/account", s.authenticated(func(w http.ResponseWriter, _ *http.Request, u user) {
		writeJSON(w, u)
	}))
	mux.HandleFunc("PATCH /api/account", s.authenticated(s.updateAccount))
	mux.HandleFunc("DELETE /api/account", s.authenticated(s.deleteAccount))
	mux.HandleFunc("GET /api/account/avatar/{id}", s.authenticated(s.accountAvatar))
	mux.HandleFunc("POST /api/invitations", s.authenticated(s.invite))
	mux.HandleFunc("GET /api/invitations", s.authenticated(s.pendingMenus))
	mux.HandleFunc("POST /api/invitations/{menu}/accept", s.authenticated(s.acceptMenu))
	mux.HandleFunc("GET /api/menus", s.authenticated(s.menuList))
	mux.HandleFunc("POST /api/menus", s.authenticated(s.createMenu))
	mux.HandleFunc("PATCH /api/menus/{menu}", s.authenticated(s.renameMenu))
	mux.HandleFunc("DELETE /api/menus/{menu}", s.authenticated(s.deleteMenu))
	mux.HandleFunc("GET /api/menus/{menu}/members", s.authenticated(s.menuMembers))
	mux.HandleFunc("DELETE /api/menus/{menu}/members/{member}", s.authenticated(s.removeMember))
	mux.HandleFunc("POST /api/menus/{menu}/invitations", s.authenticated(s.invite))
	mux.HandleFunc("GET /api/menus/{menu}", s.authenticated(s.handleMenu))
	mux.HandleFunc("POST /api/menus/{menu}/dishes", s.authenticated(s.handleMenu))
	mux.HandleFunc("PATCH /api/menus/{menu}/dishes/{id}", s.authenticated(s.handleMenu))
	mux.HandleFunc("DELETE /api/menus/{menu}/dishes/{id}", s.authenticated(s.handleMenu))
	mux.HandleFunc("PUT /api/menus/{menu}/meals/{date}/{slot}/{id}", s.authenticated(s.handleMenu))
	mux.HandleFunc("DELETE /api/menus/{menu}/meals/{date}/{slot}/{id}", s.authenticated(s.handleMenu))
	mux.HandleFunc("GET /api/photos/{id}", s.authenticated(s.photo))
	mux.HandleFunc("GET /api/", http.NotFound)
	assets, _ := fs.Sub(web, "static")
	mux.Handle("GET /", http.FileServerFS(assets))
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
		}
		protected.ServeHTTP(w, r)
	})
}

func (s *Store) photo(w http.ResponseWriter, r *http.Request, u user) {
	id := r.PathValue("id")
	var visible bool
	if !validID(id) {
		http.NotFound(w, r)
		return
	}
	err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM dishes d JOIN menus m ON m.id = d.menu_id
		WHERE d.id = ? AND (m.owner = ? OR EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?)))`,
		id, u.ID, u.ID).Scan(&visible)
	if err != nil {
		internalError(w)
		return
	}
	if !visible {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, s.photoPath(id))
}

func readDishForm(w http.ResponseWriter, r *http.Request) (string, []byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		http.Error(w, "invalid-form", 400)
		return "", nil, false
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	if !validName(name) {
		http.Error(w, "invalid-name", 400)
		return "", nil, false
	}
	if r.Method == "PATCH" {
		return name, nil, true
	}
	f, _, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "photo-required", 400)
		return "", nil, false
	}
	defer f.Close()
	photo, ok := readJPEG(w, f, 1920)
	return name, photo, ok
}

func readJPEG(w http.ResponseWriter, f io.Reader, maxSize int) ([]byte, bool) {
	photo, err := io.ReadAll(f)
	cfg, decodeErr := jpeg.DecodeConfig(bytes.NewReader(photo))
	if err != nil || decodeErr != nil || cfg.Width > maxSize || cfg.Height > maxSize {
		http.Error(w, "invalid-photo", 400)
		return nil, false
	}
	if _, err = jpeg.Decode(bytes.NewReader(photo)); err != nil {
		http.Error(w, "invalid-photo", 400)
		return nil, false
	}
	return photo, true
}

func readMenu(tx *sql.Tx, id string, owner bool) (menu, error) {
	data := menu{Meals: []meal{}}
	rows, err := tx.Query("SELECT id, name FROM dishes WHERE menu_id = ? ORDER BY rowid DESC", id)
	if err != nil {
		return data, err
	}
	data.Dishes, err = collect(rows, func(r *sql.Rows, d *dish) error { return r.Scan(&d.ID, &d.Name) })
	if err != nil || !owner {
		return data, err
	}
	rows, err = tx.Query("SELECT date, slot, dish FROM meals WHERE menu_id = ? ORDER BY rowid", id)
	if err != nil {
		return data, err
	}
	data.Meals, err = collect(rows, func(r *sql.Rows, m *meal) error { return r.Scan(&m.Date, &m.Slot, &m.Dish) })
	return data, err
}

func (s *Store) handleMenu(w http.ResponseWriter, r *http.Request, u user) {
	menuID, id := r.PathValue("menu"), r.PathValue("id")
	mutation := r.Method != "GET"
	var name string
	var photo []byte
	if mutation {
		// Serialize changes that touch both SQLite and the photo directory.
		s.mu.Lock()
		defer s.mu.Unlock()
		var owner string
		err := s.db.QueryRow("SELECT owner FROM menus WHERE id = ?", menuID).Scan(&owner)
		if errors.Is(err, sql.ErrNoRows) || err == nil && owner != u.ID {
			noMenu(w)
			return
		}
		if err != nil {
			internalError(w)
			return
		}
		if r.Method == "POST" || r.Method == "PATCH" {
			var ok bool
			name, photo, ok = readDishForm(w, r)
			if !ok {
				return
			}
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	owner, err := menuAccess(tx, menuID, u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		noMenu(w)
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	if id != "" {
		var exists bool
		err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM dishes WHERE id = ? AND menu_id = ?)", id, menuID).Scan(&exists)
		if err != nil {
			internalError(w)
			return
		}
		if !exists {
			http.Error(w, "dish-not-found", 404)
			return
		}
	}
	var created, removed bool
	switch {
	case r.Method == "GET":
	case r.Method == "POST":
		id = newID()
		entry := meal{r.PostFormValue("date"), r.PostFormValue("slot"), id}
		hasMeal := entry.Date != "" || entry.Slot != ""
		if hasMeal && !entry.valid() {
			http.Error(w, "invalid-meal", 400)
			return
		}
		_, err = tx.Exec("INSERT INTO dishes(id, menu_id, name) VALUES (?, ?, ?)", id, menuID, name)
		if err == nil && hasMeal {
			_, err = tx.Exec("INSERT INTO meals(menu_id, date, slot, dish) VALUES (?, ?, ?, ?)", menuID, entry.Date, entry.Slot, id)
		}
		if err == nil {
			err = s.writePhoto(id, photo)
			created = err == nil
		}
	case r.PathValue("slot") != "":
		entry := meal{r.PathValue("date"), r.PathValue("slot"), id}
		if !entry.valid() {
			http.Error(w, "invalid-meal", 400)
			return
		}
		if r.Method == "PUT" {
			_, err = tx.Exec("INSERT OR IGNORE INTO meals(menu_id, date, slot, dish) VALUES (?, ?, ?, ?)", menuID, entry.Date, entry.Slot, id)
		} else {
			_, err = tx.Exec("DELETE FROM meals WHERE menu_id = ? AND date = ? AND slot = ? AND dish = ?", menuID, entry.Date, entry.Slot, id)
		}
	case r.Method == "PATCH":
		_, err = tx.Exec("UPDATE dishes SET name = ? WHERE id = ?", name, id)
	case r.Method == "DELETE":
		var inUse bool
		err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM meals WHERE menu_id = ? AND dish = ?)", menuID, id).Scan(&inUse)
		if err == nil && inUse {
			http.Error(w, "dish-in-use", 409)
			return
		}
		if err == nil {
			_, err = tx.Exec("DELETE FROM dishes WHERE id = ?", id)
			removed = true
		}
	}
	var data menu
	if err == nil {
		data, err = readMenu(tx, menuID, owner)
	}
	if err != nil || tx.Commit() != nil {
		if created {
			s.removePhoto(id)
		}
		internalError(w)
		return
	}
	if removed {
		s.removePhoto(id)
	}
	writeJSON(w, data)
}
