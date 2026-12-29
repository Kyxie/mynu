package db

import (
	"database/sql"

	"github.com/kyxie/mynu/internal/model"
)

func (q Queries) Menus(userID string) ([]model.MenuInfo, error) {
	rows, err := q.conn.Query(`SELECT id, name, owner = ? FROM menus m WHERE owner = ? OR
		EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?) ORDER BY owner = ? DESC, m.rowid`,
		userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, m *model.MenuInfo) error {
		return r.Scan(&m.ID, &m.Name, &m.Owner)
	})
}

func (q Queries) InsertMenu(id, owner, name string) error {
	_, err := q.conn.Exec("INSERT INTO menus(id, owner, name) VALUES (?, ?, ?)", id, owner, name)
	return err
}

func (q Queries) RenameMenu(id, owner, name string) error {
	result, err := q.conn.Exec("UPDATE menus SET name = ? WHERE id = ? AND owner = ?", name, id, owner)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (q Queries) OwnedMenuName(id, userID string) (string, error) {
	var name string
	err := q.conn.QueryRow("SELECT name FROM menus WHERE id = ? AND owner = ?", id, userID).Scan(&name)
	return name, err
}

func (q Queries) MenuAccess(id, userID string) (owner bool, err error) {
	err = q.conn.QueryRow(`SELECT owner = ? FROM menus m WHERE id = ? AND
		(owner = ? OR EXISTS(SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?))`,
		userID, id, userID, userID).Scan(&owner)
	return owner, err
}

func (q Queries) Members(id string) ([]model.Member, error) {
	rows, err := q.conn.Query(`SELECT u.id, u.name, u.id = m.owner
		FROM menus m JOIN users u ON (u.id = m.owner OR EXISTS (
			SELECT 1 FROM members x WHERE x.menu_id = m.id AND x.user_id = u.id))
		WHERE m.id = ? ORDER BY u.id = m.owner DESC, u.name`, id)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, m *model.Member) error {
		return r.Scan(&m.ID, &m.Name, &m.Owner)
	})
}

func (q Queries) RemoveMember(menuID, owner, member string) error {
	_, err := q.conn.Exec(`DELETE FROM members WHERE menu_id = ? AND user_id = ?
		AND EXISTS(SELECT 1 FROM menus WHERE id = ? AND owner = ?)`, menuID, member, menuID, owner)
	return err
}

func (q Queries) OwnedMenuCount(owner string) (int, error) {
	var count int
	err := q.conn.QueryRow("SELECT COUNT(*) FROM menus WHERE owner = ?", owner).Scan(&count)
	return count, err
}

func (q Queries) DishPhotos(id string) ([]string, error) {
	rows, err := q.conn.Query("SELECT id FROM dishes WHERE menu_id = ?", id)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, id *string) error { return r.Scan(id) })
}

func (q Queries) DeleteMenu(id string) error {
	_, err := q.conn.Exec("DELETE FROM menus WHERE id = ?", id)
	return err
}

func (q Queries) Menu(id string, includeMeals bool) (model.Menu, error) {
	data := model.Menu{Meals: []model.Meal{}}
	rows, err := q.conn.Query("SELECT id, name FROM dishes WHERE menu_id = ? ORDER BY rowid DESC", id)
	if err != nil {
		return data, err
	}
	data.Dishes, err = collect(rows, func(r *sql.Rows, d *model.Dish) error { return r.Scan(&d.ID, &d.Name) })
	if err != nil || !includeMeals {
		return data, err
	}
	rows, err = q.conn.Query("SELECT date, slot, dish FROM meals WHERE menu_id = ? ORDER BY rowid", id)
	if err != nil {
		return data, err
	}
	data.Meals, err = collect(rows, func(r *sql.Rows, m *model.Meal) error { return r.Scan(&m.Date, &m.Slot, &m.Dish) })
	return data, err
}

func (q Queries) DishVisible(id, userID string) (bool, error) {
	var visible bool
	err := q.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM dishes d JOIN menus m ON m.id = d.menu_id
		WHERE d.id = ? AND (m.owner = ? OR EXISTS (SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?)))`,
		id, userID, userID).Scan(&visible)
	return visible, err
}

func (q Queries) DishExists(menuID, id string) (bool, error) {
	var exists bool
	err := q.conn.QueryRow("SELECT EXISTS(SELECT 1 FROM dishes WHERE id = ? AND menu_id = ?)", id, menuID).Scan(&exists)
	return exists, err
}

func (q Queries) InsertDish(menuID, id, name string) error {
	_, err := q.conn.Exec("INSERT INTO dishes(id, menu_id, name) VALUES (?, ?, ?)", id, menuID, name)
	return err
}

func (q Queries) RenameDish(id, name string) error {
	_, err := q.conn.Exec("UPDATE dishes SET name = ? WHERE id = ?", name, id)
	return err
}

func (q Queries) DishInUse(menuID, id string) (bool, error) {
	var inUse bool
	err := q.conn.QueryRow("SELECT EXISTS(SELECT 1 FROM meals WHERE menu_id = ? AND dish = ?)", menuID, id).Scan(&inUse)
	return inUse, err
}

func (q Queries) DeleteDish(id string) error {
	_, err := q.conn.Exec("DELETE FROM dishes WHERE id = ?", id)
	return err
}

func (q Queries) AddMeal(menuID string, meal model.Meal) error {
	_, err := q.conn.Exec("INSERT OR IGNORE INTO meals(menu_id, date, slot, dish) VALUES (?, ?, ?, ?)",
		menuID, meal.Date, meal.Slot, meal.Dish)
	return err
}

func (q Queries) RemoveMeal(menuID string, meal model.Meal) error {
	_, err := q.conn.Exec("DELETE FROM meals WHERE menu_id = ? AND date = ? AND slot = ? AND dish = ?",
		menuID, meal.Date, meal.Slot, meal.Dish)
	return err
}
