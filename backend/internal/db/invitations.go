package db

import (
	"database/sql"

	"github.com/kyxie/mynu/internal/model"
)

func (q Queries) RegistrationAllowed(email string, now int64) (bool, error) {
	var approved bool
	err := q.conn.QueryRow(`SELECT EXISTS(
		SELECT 1 FROM links WHERE email = ? AND allows_registration = 1 AND expires > ?
	)`, email, now).Scan(&approved)
	return approved, err
}

func (q Queries) PendingRegistrations(now int64) ([]string, error) {
	rows, err := q.conn.Query(`SELECT DISTINCT l.email FROM links l
		WHERE l.allows_registration = 1 AND l.expires > ?
		AND NOT EXISTS (SELECT 1 FROM users u WHERE u.email = l.email)
		ORDER BY l.email`, now)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, email *string) error { return r.Scan(email) })
}

func (q Queries) RevokeRegistration(email string, now int64) error {
	_, err := q.conn.Exec(`DELETE FROM links WHERE email = ? AND allows_registration = 1 AND expires > ?
		AND NOT EXISTS (SELECT 1 FROM users WHERE email = ?)`, email, now, email)
	return err
}

func (q Queries) RecentInvitations(kind, email string, since int64) (int, error) {
	var recent int
	err := q.conn.QueryRow("SELECT COUNT(*) FROM links WHERE kind = ? AND email = ? AND created > ?",
		kind, email, since).Scan(&recent)
	return recent, err
}

func (q Queries) DeleteExpiredInvitations(now int64) error {
	_, err := q.conn.Exec("DELETE FROM links WHERE expires <= ?", now)
	return err
}

func (q Queries) InsertInvitation(hash string, i model.Invitation, created, expires int64) error {
	_, err := q.conn.Exec(`INSERT INTO links(hash, email, kind, menu_id, allows_registration, created, expires)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, hash, i.Email, i.Kind, i.MenuID, i.CanCreate, created, expires)
	return err
}

func (q Queries) Invitation(hash string, now int64) (model.Invitation, error) {
	var link model.Invitation
	err := q.conn.QueryRow(`
		SELECT l.email, l.kind, l.menu_id, COALESCE(m.name, ''), u.id IS NULL, l.allows_registration
		FROM links l LEFT JOIN menus m ON m.id = l.menu_id
		LEFT JOIN users u ON u.email = l.email
		WHERE l.hash = ? AND l.expires > ? AND l.kind IN ('site', 'menu')`, hash, now).
		Scan(&link.Email, &link.Kind, &link.MenuID, &link.MenuName, &link.NewUser, &link.CanCreate)
	return link, err
}

func (q Queries) DeleteInvitation(hash string) error {
	_, err := q.conn.Exec("DELETE FROM links WHERE hash = ?", hash)
	return err
}

func (q Queries) DeleteRegistrationInvitations(email string) error {
	_, err := q.conn.Exec("DELETE FROM links WHERE email = ? AND kind = 'site'", email)
	return err
}

func (q Queries) IsMenuMember(email, id string) (bool, error) {
	var member bool
	err := q.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM menus m JOIN users u ON u.email = ?
		WHERE m.id = ? AND (m.owner = u.id OR EXISTS(
			SELECT 1 FROM members WHERE menu_id = m.id AND user_id = u.id)))`, email, id).Scan(&member)
	return member, err
}

func (q Queries) PendingMenus(email, userID string, now int64) ([]model.PendingMenu, error) {
	rows, err := q.conn.Query(`SELECT DISTINCT m.id, m.name, x.name FROM links l
		JOIN menus m ON m.id = l.menu_id JOIN users x ON x.id = m.owner
		WHERE l.email = ? AND l.kind = 'menu' AND l.expires > ?
		AND NOT EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?)
		ORDER BY m.name`, email, now, userID)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, m *model.PendingMenu) error {
		return r.Scan(&m.ID, &m.Name, &m.Owner)
	})
}

func (q Queries) PendingMembers(menuID string, now int64) ([]model.Member, error) {
	rows, err := q.conn.Query(`SELECT DISTINCT l.email, COALESCE(u.name, l.email)
		FROM links l LEFT JOIN users u ON u.email = l.email
		WHERE l.menu_id = ? AND l.kind = 'menu' AND l.expires > ?
		AND NOT EXISTS (SELECT 1 FROM members WHERE menu_id = l.menu_id AND user_id = u.id)
		ORDER BY 2, 1`, menuID, now)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, m *model.Member) error {
		m.Pending = true
		return r.Scan(&m.ID, &m.Name)
	})
}

func (q Queries) InsertMember(menuID, userID string) error {
	_, err := q.conn.Exec("INSERT OR IGNORE INTO members(menu_id, user_id) VALUES (?, ?)", menuID, userID)
	return err
}

func (q Queries) DeleteMenuInvitations(menuID, email string) error {
	_, err := q.conn.Exec("DELETE FROM links WHERE menu_id = ? AND email = ?", menuID, email)
	return err
}

func (q Queries) HasMenuInvitation(id, email string, now int64) (bool, error) {
	var exists bool
	err := q.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM links WHERE menu_id = ? AND kind = 'menu' AND email = ? AND expires > ?)`,
		id, email, now).Scan(&exists)
	return exists, err
}
