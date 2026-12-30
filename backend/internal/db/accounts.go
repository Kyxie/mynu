package db

import (
	"database/sql"

	"github.com/kyxie/mynu/internal/model"
)

func (q Queries) AdminEmail() (string, error) {
	var email string
	err := q.conn.QueryRow("SELECT email FROM users WHERE admin = 1").Scan(&email)
	return email, err
}

func (q Queries) Accounts() ([]model.DirectoryAccount, error) {
	rows, err := q.conn.Query(`SELECT u.id, u.email, u.name, u.admin, COALESCE(a.photo_id, ''), b.user_id IS NOT NULL
		FROM users u LEFT JOIN blocked_accounts b ON b.user_id = u.id
		LEFT JOIN avatars a ON a.user_id = u.id
		ORDER BY u.admin DESC, u.name COLLATE NOCASE, u.email`)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, account *model.DirectoryAccount) error {
		return r.Scan(&account.ID, &account.Email, &account.Name, &account.Admin, &account.Avatar, &account.Blocked)
	})
}

func (q Queries) IsAdminAccount(id string) (bool, error) {
	var admin bool
	err := q.conn.QueryRow("SELECT admin FROM users WHERE id = ?", id).Scan(&admin)
	return admin, err
}

func (q Queries) Avatar(userID string) (string, error) {
	var avatar string
	err := q.conn.QueryRow(`SELECT COALESCE((SELECT photo_id FROM avatars WHERE user_id = ?), '')`,
		userID).Scan(&avatar)
	return avatar, err
}

func (q Queries) AvatarExists(photoID string) (bool, error) {
	var exists bool
	err := q.conn.QueryRow("SELECT EXISTS(SELECT 1 FROM avatars WHERE photo_id = ?)", photoID).Scan(&exists)
	return exists, err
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
	rows, err := q.conn.Query(`SELECT p.photo_id FROM menu_photos p JOIN menus ON menus.id = p.menu_id
		WHERE menus.owner = ? AND p.photo_id <> ''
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
