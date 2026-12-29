package mynu

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	admin INTEGER NOT NULL DEFAULT 0 CHECK (admin IN (0, 1))
);
CREATE UNIQUE INDEX IF NOT EXISTS one_admin ON users(admin) WHERE admin = 1;
CREATE TABLE IF NOT EXISTS avatars (
	user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	photo_id TEXT NOT NULL UNIQUE
);
CREATE TABLE IF NOT EXISTS menus (
	id TEXT PRIMARY KEY,
	owner TEXT NOT NULL REFERENCES users(id),
	name TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS members (
	menu_id TEXT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
	user_id TEXT NOT NULL REFERENCES users(id),
	PRIMARY KEY (menu_id, user_id)
);
CREATE TABLE IF NOT EXISTS dishes (
	id TEXT PRIMARY KEY,
	menu_id TEXT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	UNIQUE (menu_id, id)
);
CREATE TABLE IF NOT EXISTS meals (
	menu_id TEXT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
	date TEXT NOT NULL,
	slot TEXT NOT NULL,
	dish TEXT NOT NULL,
	PRIMARY KEY (menu_id, date, slot, dish),
	FOREIGN KEY (menu_id, dish) REFERENCES dishes(menu_id, id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS sessions (
	hash TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS login_codes (
	email TEXT PRIMARY KEY REFERENCES users(email) ON DELETE CASCADE,
	hash TEXT NOT NULL,
	created INTEGER NOT NULL,
	expires INTEGER NOT NULL,
	attempts_left INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS links (
	hash TEXT PRIMARY KEY,
	email TEXT NOT NULL,
	kind TEXT NOT NULL CHECK (kind IN ('login', 'site', 'menu')),
	menu_id TEXT REFERENCES menus(id) ON DELETE CASCADE,
	allows_registration INTEGER NOT NULL,
	created INTEGER NOT NULL,
	expires INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS links_email ON links(email, kind);
CREATE INDEX IF NOT EXISTS dishes_menu ON dishes(menu_id);
`

func Open(dataDir, photoDir string, config Config) (*Store, error) {
	for _, dir := range []string{dataDir, photoDir} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
	}
	path := filepath.Join(dataDir, "mynu.db")
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db, dataDir: dataDir, photoDir: photoDir, config: config, codeKey: randBytes(32)}
	if err := s.initializeAdmin(); err != nil {
		db.Close()
		return nil, err
	}
	// Login codes are authenticated with a process-local key.
	if _, err := db.Exec("DELETE FROM login_codes"); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) initializeAdmin() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var email string
	err = tx.QueryRow("SELECT email FROM users WHERE admin = 1").Scan(&email)
	if err == nil {
		if email != s.config.AdminEmail {
			return errors.New("MYNU_ADMIN_EMAIL differs from the existing administrator")
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	menuID, err := createAccount(tx, user{ID: newID(), Email: s.config.AdminEmail, Name: "Administrator", Admin: true})
	if err != nil {
		return err
	}
	if err := s.importMenu(tx, menuID); err != nil {
		return err
	}
	return tx.Commit()
}

// The first administrator owns the former single menu. This runs inside account creation.
func (s *Store) importMenu(tx *sql.Tx, menuID string) error {
	raw, err := os.ReadFile(filepath.Join(s.dataDir, "menu.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var old menu
	if err = json.Unmarshal(raw, &old); err != nil {
		return err
	}
	for i := len(old.Dishes) - 1; i >= 0; i-- {
		d := old.Dishes[i]
		if !validID(d.ID) {
			return errors.New("invalid legacy dish ID")
		}
		if _, err = tx.Exec("INSERT INTO dishes(id, menu_id, name) VALUES (?, ?, ?)", d.ID, menuID, d.Name); err != nil {
			return err
		}
	}
	for _, m := range old.Meals {
		if !m.valid() {
			return errors.New("invalid legacy meal")
		}
		if _, err = tx.Exec("INSERT OR IGNORE INTO meals(menu_id, date, slot, dish) VALUES (?, ?, ?, ?)", menuID, m.Date, m.Slot, m.Dish); err != nil {
			return err
		}
	}
	return nil
}

func collect[T any](rows *sql.Rows, scan func(*sql.Rows, *T) error) ([]T, error) {
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
