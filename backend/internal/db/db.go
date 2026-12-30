package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE UNIQUE INDEX IF NOT EXISTS one_admin ON users(admin) WHERE admin = 1;
CREATE TABLE IF NOT EXISTS account_preferences (
	user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	locale TEXT NOT NULL,
	theme TEXT NOT NULL,
	week_start INTEGER NOT NULL,
	notifications INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS push_subscriptions (
	endpoint TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	public_key TEXT NOT NULL,
	auth TEXT NOT NULL,
	p256dh TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS push_subscriptions_user ON push_subscriptions(user_id, public_key);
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
CREATE TABLE IF NOT EXISTS member_permissions (
	menu_id TEXT NOT NULL,
	user_id TEXT NOT NULL,
	view_summary INTEGER NOT NULL,
	view_calendar INTEGER NOT NULL,
	invite_members INTEGER NOT NULL,
	edit_menu INTEGER NOT NULL,
	PRIMARY KEY (menu_id, user_id),
	FOREIGN KEY (menu_id, user_id) REFERENCES members(menu_id, user_id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS menu_selections (
	user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	menu_id TEXT NOT NULL REFERENCES menus(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS menu_selections_menu ON menu_selections(menu_id);
CREATE TRIGGER IF NOT EXISTS clear_selection_after_leaving
AFTER DELETE ON members BEGIN
	DELETE FROM menu_selections WHERE user_id = old.user_id AND menu_id = old.menu_id;
END;
CREATE TABLE IF NOT EXISTS dishes (
	id TEXT PRIMARY KEY,
	menu_id TEXT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	created_at INTEGER,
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
CREATE TABLE IF NOT EXISTS dish_details (
	dish_id TEXT PRIMARY KEY REFERENCES dishes(id) ON DELETE CASCADE,
	cover_id TEXT NOT NULL,
	details TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS meal_details (
	menu_id TEXT NOT NULL,
	date TEXT NOT NULL,
	slot TEXT NOT NULL,
	dish TEXT NOT NULL,
	eaten INTEGER NOT NULL DEFAULT 0,
	photo_id TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (menu_id, date, slot, dish),
	FOREIGN KEY (menu_id, date, slot, dish) REFERENCES meals(menu_id, date, slot, dish) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS dish_orders (
	menu_id TEXT NOT NULL,
	date TEXT NOT NULL,
	slot TEXT NOT NULL,
	dish TEXT NOT NULL,
	user_id TEXT NOT NULL,
	PRIMARY KEY (menu_id, date, slot, dish, user_id),
	FOREIGN KEY (menu_id, user_id) REFERENCES members(menu_id, user_id) ON DELETE CASCADE,
	FOREIGN KEY (menu_id, dish) REFERENCES dishes(menu_id, id) ON DELETE CASCADE
);
DROP VIEW IF EXISTS menu_photos;
CREATE VIEW menu_photos AS
	SELECT d.menu_id, d.id AS dish, COALESCE(p.cover_id, d.id) AS photo_id, 0 AS private
		FROM dishes d LEFT JOIN dish_details p ON p.dish_id = d.id
	UNION ALL
	SELECT d.menu_id, d.id, a.value, 0
		FROM dishes d JOIN dish_details p ON p.dish_id = d.id
		JOIN json_each(p.details, '$.notePhotos') a
	UNION ALL
	SELECT d.menu_id, d.id, json_extract(p.details, '$.sourcePhoto'), 1
		FROM dishes d JOIN dish_details p ON p.dish_id = d.id
		WHERE json_type(p.details, '$.sourcePhoto') = 'text'
	UNION ALL
	SELECT menu_id, dish, photo_id, 1 FROM meal_details;
CREATE TABLE IF NOT EXISTS links (
	hash TEXT PRIMARY KEY,
	email TEXT NOT NULL,
	kind TEXT NOT NULL CHECK (kind IN ('site', 'menu')),
	menu_id TEXT REFERENCES menus(id) ON DELETE CASCADE,
	allows_registration INTEGER NOT NULL,
	created INTEGER NOT NULL,
	expires INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS links_email ON links(email, kind);
CREATE INDEX IF NOT EXISTS dishes_menu ON dishes(menu_id);
`

type executor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type Queries struct {
	conn executor
}

type DB struct {
	*sql.DB
	Queries
}

type Tx struct {
	*sql.Tx
	Queries
}

func Open(dataDir string) (*DB, error) {
	path := filepath.Join(dataDir, "mynu.db")
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	conn, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	return &DB{DB: conn, Queries: Queries{conn}}, nil
}

func (d *DB) Init() error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	var hasDishCreationTime bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('dishes') WHERE name = 'created_at')").Scan(&hasDishCreationTime); err != nil {
		return err
	}
	if !hasDishCreationTime {
		if _, err := tx.Exec("ALTER TABLE dishes ADD COLUMN created_at INTEGER"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) Begin() (Tx, error) {
	tx, err := d.DB.Begin()
	return Tx{Tx: tx, Queries: Queries{tx}}, err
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
