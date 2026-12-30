package db

import (
	"database/sql"
	"encoding/json"

	"github.com/kyxie/mynu/internal/model"
)

const permissionColumns = `COALESCE(p.view_summary, 1), COALESCE(p.view_calendar, 1),
	COALESCE(p.invite_members, x.user_id IS NULL), COALESCE(p.edit_menu, x.user_id IS NULL)`

const menuAccessSelect = `SELECT m.id, m.name, m.owner = viewer.id, ` + permissionColumns + `
	FROM menus m
	JOIN (SELECT ? AS id) viewer
	LEFT JOIN members x ON x.menu_id = m.id AND x.user_id = viewer.id AND viewer.id <> m.owner
	LEFT JOIN member_permissions p ON p.menu_id = x.menu_id AND p.user_id = x.user_id
	WHERE (m.owner = viewer.id OR x.user_id IS NOT NULL)`

func (q Queries) Menus(userID string) ([]model.MenuInfo, error) {
	rows, err := q.conn.Query(menuAccessSelect+` ORDER BY m.owner = viewer.id DESC, m.rowid`, userID)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, m *model.MenuInfo) error { return scanMenuInfo(r, m) })
}

func (q Queries) SelectedMenu(userID string) (string, error) {
	var id string
	err := q.conn.QueryRow(`SELECT COALESCE((SELECT menu_id FROM menu_selections WHERE user_id = ?), '')`,
		userID).Scan(&id)
	return id, err
}

func (q Queries) SelectMenu(userID, menuID string) error {
	_, err := q.conn.Exec(`INSERT INTO menu_selections(user_id, menu_id) VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET menu_id = excluded.menu_id`, userID, menuID)
	return err
}

func (q Queries) InsertMenu(id, owner, name string) error {
	_, err := q.conn.Exec("INSERT INTO menus(id, owner, name) VALUES (?, ?, ?)", id, owner, name)
	return err
}

func (q Queries) RenameMenu(id, name string) error {
	_, err := q.conn.Exec("UPDATE menus SET name = ? WHERE id = ?", name, id)
	return err
}

func (q Queries) OwnedMenuName(id, userID string) (string, error) {
	var name string
	err := q.conn.QueryRow("SELECT name FROM menus WHERE id = ? AND owner = ?", id, userID).Scan(&name)
	return name, err
}

func scanMenuInfo(row interface{ Scan(...any) error }, m *model.MenuInfo) error {
	p := &m.Permissions
	return row.Scan(&m.ID, &m.Name, &m.Owner, &p.ViewSummary, &p.ViewCalendar, &p.InviteMembers, &p.EditMenu)
}

func (q Queries) MenuAccess(id, userID string) (model.MenuInfo, error) {
	var m model.MenuInfo
	err := scanMenuInfo(q.conn.QueryRow(menuAccessSelect+" AND m.id = ?", userID, id), &m)
	return m, err
}

func (q Queries) Members(id string, includePermissions bool) ([]model.Member, error) {
	rows, err := q.conn.Query(`SELECT u.id, u.name, u.id = m.owner, COALESCE(a.photo_id, ''), `+permissionColumns+`
		FROM menus m JOIN users u
		LEFT JOIN members x ON x.menu_id = m.id AND x.user_id = u.id AND u.id <> m.owner
		LEFT JOIN member_permissions p ON p.menu_id = x.menu_id AND p.user_id = x.user_id
		LEFT JOIN avatars a ON a.user_id = u.id
		WHERE m.id = ? AND (u.id = m.owner OR x.user_id IS NOT NULL)
		ORDER BY u.id = m.owner DESC, u.name`, id)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, m *model.Member) error {
		var p model.MenuPermissions
		err := r.Scan(&m.ID, &m.Name, &m.Owner, &m.Avatar, &p.ViewSummary, &p.ViewCalendar, &p.InviteMembers, &p.EditMenu)
		if includePermissions && !m.Owner {
			m.Permissions = &p
		}
		return err
	})
}

func (q Queries) SaveMemberPermissions(menuID, owner, member string, p model.MenuPermissions) error {
	result, err := q.conn.Exec(`INSERT INTO member_permissions
		(menu_id, user_id, view_summary, view_calendar, invite_members, edit_menu)
		SELECT x.menu_id, x.user_id, ?, ?, ?, ? FROM members x JOIN menus m ON m.id = x.menu_id
		WHERE x.menu_id = ? AND x.user_id = ? AND m.owner = ? AND x.user_id <> m.owner
		ON CONFLICT (menu_id, user_id) DO UPDATE SET
			view_summary = excluded.view_summary, view_calendar = excluded.view_calendar,
			invite_members = excluded.invite_members, edit_menu = excluded.edit_menu`,
		p.ViewSummary, p.ViewCalendar, p.InviteMembers, p.EditMenu, menuID, member, owner)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (q Queries) RemoveMember(menuID, owner, member string) error {
	_, err := q.conn.Exec(`DELETE FROM members WHERE menu_id = ? AND user_id = ?
		AND EXISTS(SELECT 1 FROM menus WHERE id = ? AND owner = ?)`, menuID, member, menuID, owner)
	return err
}

func (q Queries) LeaveMenu(menuID, userID string) error {
	_, err := q.conn.Exec("DELETE FROM members WHERE menu_id = ? AND user_id = ?", menuID, userID)
	return err
}

func (q Queries) MenuPhotos(id string) ([]string, error) {
	rows, err := q.conn.Query("SELECT photo_id FROM menu_photos WHERE menu_id = ? AND photo_id <> ''", id)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, id *string) error { return r.Scan(id) })
}

func (q Queries) DeleteMenu(id string) error {
	_, err := q.conn.Exec("DELETE FROM menus WHERE id = ?", id)
	return err
}

func (q Queries) Menu(id string, includeMeals, owner bool) (model.Menu, error) {
	data := model.Menu{Meals: []model.Meal{}}
	rows, err := q.conn.Query(dishSelect+" WHERE d.menu_id = ? ORDER BY d.rowid DESC", id)
	if err != nil {
		return data, err
	}
	data.Dishes, err = collect(rows, func(r *sql.Rows, d *model.Dish) error { return scanDish(r, d) })
	if !owner {
		for i := range data.Dishes {
			data.Dishes[i].SourcePhoto = ""
			data.Dishes[i].CreatedAt = nil
		}
	}
	if err != nil || !includeMeals {
		return data, err
	}
	rows, err = q.conn.Query(`SELECT m.date, m.slot, m.dish, COALESCE(p.eaten, 0), COALESCE(p.photo_id, '')
		FROM meals m LEFT JOIN meal_details p USING (menu_id, date, slot, dish)
		WHERE m.menu_id = ? ORDER BY m.rowid`, id)
	if err != nil {
		return data, err
	}
	data.Meals, err = collect(rows, func(r *sql.Rows, m *model.Meal) error {
		err := r.Scan(&m.Date, &m.Slot, &m.Dish, &m.Eaten, &m.Photo)
		if !owner {
			m.Photo = ""
		}
		return err
	})
	return data, err
}

func (q Queries) MenuSummary(id string) (model.MenuSummary, error) {
	var data model.MenuSummary
	rows, err := q.conn.Query("SELECT created_at FROM dishes WHERE menu_id = ? AND created_at IS NOT NULL", id)
	if err != nil {
		return data, err
	}
	data.Dishes, err = collect(rows, func(r *sql.Rows, d *model.SummaryDish) error {
		return r.Scan(&d.CreatedAt)
	})
	if err != nil {
		return data, err
	}
	rows, err = q.conn.Query("SELECT DISTINCT date, slot FROM meals WHERE menu_id = ? ORDER BY date, slot", id)
	if err != nil {
		return data, err
	}
	data.Meals, err = collect(rows, func(r *sql.Rows, m *model.SummaryMeal) error {
		return r.Scan(&m.Date, &m.Slot)
	})
	return data, err
}

const dishSelect = `SELECT d.id, d.name, d.created_at, COALESCE(p.cover_id, d.id), COALESCE(p.details, '{}')
	FROM dishes d LEFT JOIN dish_details p ON p.dish_id = d.id`

func scanDish(row interface{ Scan(...any) error }, dish *model.Dish) error {
	var details string
	if err := row.Scan(&dish.ID, &dish.Name, &dish.CreatedAt, &dish.Cover, &details); err != nil {
		return err
	}
	return json.Unmarshal([]byte(details), &dish.DishDetails)
}

func (q Queries) Dish(menuID, id string) (model.Dish, error) {
	var dish model.Dish
	err := scanDish(q.conn.QueryRow(dishSelect+" WHERE d.menu_id = ? AND d.id = ?", menuID, id), &dish)
	return dish, err
}

func (q Queries) HasDishDetails(dishID string) (exists bool, err error) {
	err = q.conn.QueryRow("SELECT EXISTS(SELECT 1 FROM dish_details WHERE dish_id = ?)", dishID).Scan(&exists)
	return exists, err
}

func (q Queries) PhotoVisible(id, userID string) (bool, error) {
	var visible bool
	err := q.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM menu_photos p JOIN menus m ON m.id = p.menu_id
		WHERE p.photo_id = ? AND (m.owner = ? OR (p.private = 0 AND EXISTS (
			SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?))))`,
		id, userID, userID).Scan(&visible)
	return visible, err
}

func (q Queries) MenuAvatarVisible(menuID, photoID, viewerID string) (bool, error) {
	var visible bool
	err := q.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM menus m JOIN avatars a ON a.photo_id = ?
		WHERE m.id = ? AND (m.owner = ? OR EXISTS (
			SELECT 1 FROM members WHERE menu_id = m.id AND user_id = ?))
		AND (m.owner = a.user_id OR EXISTS (
			SELECT 1 FROM members WHERE menu_id = m.id AND user_id = a.user_id)))`,
		photoID, menuID, viewerID, viewerID).Scan(&visible)
	return visible, err
}

func (q Queries) InsertDish(menuID, id, name string, createdAt *int64) error {
	_, err := q.conn.Exec("INSERT INTO dishes(id, menu_id, name, created_at) VALUES (?, ?, ?, ?)", id, menuID, name, createdAt)
	return err
}

func (q Queries) SaveDishDetails(dish model.Dish) error {
	details, err := json.Marshal(dish.DishDetails)
	if err != nil {
		return err
	}
	_, err = q.conn.Exec(`INSERT INTO dish_details (dish_id, cover_id, details) VALUES (?, ?, ?)
		ON CONFLICT (dish_id) DO UPDATE SET cover_id = excluded.cover_id, details = excluded.details`,
		dish.ID, dish.Cover, string(details))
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

func (q Queries) MealDetails(menuID string, meal model.Meal) (model.Meal, error) {
	err := q.conn.QueryRow(`SELECT eaten, photo_id FROM meal_details
		WHERE menu_id = ? AND date = ? AND slot = ? AND dish = ?`, menuID, meal.Date, meal.Slot, meal.Dish).
		Scan(&meal.Eaten, &meal.Photo)
	if err == sql.ErrNoRows {
		err = nil
	}
	return meal, err
}

func (q Queries) SaveMealDetails(menuID string, meal model.Meal) error {
	_, err := q.conn.Exec(`INSERT INTO meal_details (menu_id, date, slot, dish, eaten, photo_id) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (menu_id, date, slot, dish) DO UPDATE SET eaten = excluded.eaten, photo_id = excluded.photo_id`,
		menuID, meal.Date, meal.Slot, meal.Dish, meal.Eaten, meal.Photo)
	return err
}

func (q Queries) RemoveMeal(menuID string, meal model.Meal) error {
	_, err := q.conn.Exec("DELETE FROM meals WHERE menu_id = ? AND date = ? AND slot = ? AND dish = ?",
		menuID, meal.Date, meal.Slot, meal.Dish)
	return err
}
