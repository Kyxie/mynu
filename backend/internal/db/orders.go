package db

import (
	"database/sql"

	"github.com/kyxie/mynu/internal/model"
)

func (q Queries) DishOrders(menuID string) ([]model.DishOrder, error) {
	rows, err := q.conn.Query(`SELECT o.date, o.slot, o.dish, o.user_id, u.name
		FROM dish_orders o JOIN users u ON u.id = o.user_id
		WHERE o.menu_id = ? ORDER BY o.date, o.slot, o.rowid`, menuID)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, o *model.DishOrder) error {
		return r.Scan(&o.Date, &o.Slot, &o.Dish, &o.UserID, &o.Name)
	})
}

func (q Queries) AddDishOrder(menuID, userID string, meal model.Meal) (bool, error) {
	result, err := q.conn.Exec(`INSERT INTO dish_orders(menu_id, date, slot, dish, user_id)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, menuID, meal.Date, meal.Slot, meal.Dish, userID)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (q Queries) RemoveDishOrder(menuID, userID string, meal model.Meal) error {
	_, err := q.conn.Exec(`DELETE FROM dish_orders WHERE menu_id = ? AND date = ? AND slot = ?
		AND dish = ? AND user_id = ?`, menuID, meal.Date, meal.Slot, meal.Dish, userID)
	return err
}
