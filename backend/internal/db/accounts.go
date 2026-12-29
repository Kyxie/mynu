package db

import (
	"database/sql"

	"github.com/kyxie/mynu/auth"
)

func (q Queries) AdminEmail() (string, error) {
	var email string
	err := q.conn.QueryRow("SELECT email FROM users WHERE admin = 1").Scan(&email)
	return email, err
}

func (q Queries) Accounts() ([]auth.Account, error) {
	rows, err := q.conn.Query("SELECT id, email, name, admin FROM users ORDER BY admin DESC, name COLLATE NOCASE, email")
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, account *auth.Account) error {
		return r.Scan(&account.ID, &account.Email, &account.Name, &account.Admin)
	})
}

func (q Queries) Avatar(userID string) (string, error) {
	var avatar string
	err := q.conn.QueryRow(`SELECT COALESCE((SELECT photo_id FROM avatars WHERE user_id = ?), '')`,
		userID).Scan(&avatar)
	return avatar, err
}

func (q Queries) UpdateProfile(userID string, name *string) (string, string, error) {
	var updatedName, avatar string
	err := q.conn.QueryRow(`UPDATE users SET name = COALESCE(?, name) WHERE id = ? RETURNING name,
		COALESCE((SELECT photo_id FROM avatars WHERE user_id = users.id), '')`, name, userID).Scan(&updatedName, &avatar)
	return updatedName, avatar, err
}

func (q Queries) SetAvatar(userID, photoID string) error {
	_, err := q.conn.Exec(`INSERT INTO avatars(user_id, photo_id) VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET photo_id = excluded.photo_id`, userID, photoID)
	return err
}

func (q Queries) AccountPhotos(userID string) ([]string, error) {
	rows, err := q.conn.Query(`SELECT dishes.id FROM dishes JOIN menus ON menus.id = dishes.menu_id WHERE menus.owner = ?
		UNION ALL SELECT photo_id FROM avatars WHERE user_id = ?`, userID, userID)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, id *string) error { return r.Scan(id) })
}

func (q Queries) DeleteAccount(id string) error {
	for _, query := range []string{
		"DELETE FROM members WHERE user_id = ?",
		"DELETE FROM menus WHERE owner = ?",
		"DELETE FROM links WHERE email = (SELECT email FROM users WHERE id = ?)",
		"DELETE FROM users WHERE id = ?",
	} {
		if _, err := q.conn.Exec(query, id); err != nil {
			return err
		}
	}
	return nil
}
