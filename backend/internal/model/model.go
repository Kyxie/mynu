package model

import (
	"slices"
	"time"

	"github.com/kyxie/mynu/auth"
)

type User struct {
	auth.Account
	Avatar string `json:"avatar,omitempty"`
}

type Preferences struct {
	Locale        string `json:"locale"`
	Theme         string `json:"theme"`
	WeekStart     int    `json:"weekStart"`
	Notifications bool   `json:"notifications"`
}

func DefaultPreferences() Preferences {
	return Preferences{Locale: "zh-CN", Theme: "brown", WeekStart: 0}
}

type PreferenceChanges struct {
	Locale        *string `json:"locale"`
	Theme         *string `json:"theme"`
	WeekStart     *int    `json:"weekStart"`
	Notifications *bool   `json:"notifications"`
	Initialize    bool    `json:"initialize"`
}

func (c PreferenceChanges) Valid() bool {
	return (c.Locale != nil || c.Theme != nil || c.WeekStart != nil || c.Notifications != nil) &&
		(c.Locale == nil || *c.Locale == "zh-CN" || *c.Locale == "en") &&
		(c.Theme == nil || slices.Contains([]string{"cream", "brown", "white", "black", "tomato", "dijon", "system", "monochrome"}, *c.Theme)) &&
		(c.WeekStart == nil || *c.WeekStart == 0 || *c.WeekStart == 1)
}

type DirectoryAccount struct {
	User
	Blocked bool `json:"blocked,omitempty"`
}

type Dish struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Cover     string `json:"cover"`
	CreatedAt *int64 `json:"createdAt,omitempty"`
	DishDetails
}

type DishDetails struct {
	Shape       string     `json:"shape,omitempty"`
	Plate       string     `json:"plate,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	Ingredients []string   `json:"ingredients,omitempty"`
	Notes       string     `json:"notes,omitempty"`
	NotePhotos  []string   `json:"notePhotos,omitempty"`
	Crop        *PhotoCrop `json:"crop,omitempty"`
	Generated   bool       `json:"generated,omitempty"`
	SourcePhoto string     `json:"sourcePhoto,omitempty"`
}

type PhotoCrop struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Zoom   float64 `json:"zoom"`
	Aspect float64 `json:"aspect"`
}

type Meal struct {
	Date  string `json:"date"`
	Slot  string `json:"slot"`
	Dish  string `json:"dish"`
	Eaten bool   `json:"eaten,omitempty"`
	Photo string `json:"photo,omitempty"`
}

func (m Meal) Valid() bool {
	_, err := time.Parse(time.DateOnly, m.Date)
	return err == nil && slices.Contains([]string{"breakfast", "lunch", "dinner", "snack"}, m.Slot)
}

type Menu struct {
	Dishes []Dish `json:"dishes"`
	Meals  []Meal `json:"meals"`
}

type MenuInfo struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Owner       bool            `json:"owner"`
	Permissions MenuPermissions `json:"permissions"`
}

type MenuSelection struct {
	MenuID *string    `json:"menuId"`
	Menus  []MenuInfo `json:"menus"`
}

type MenuPermissions struct {
	ViewSummary   bool `json:"viewSummary"`
	ViewCalendar  bool `json:"viewCalendar"`
	InviteMembers bool `json:"inviteMembers"`
	EditMenu      bool `json:"editMenu"`
}

type MenuSnapshot struct {
	Menu
	Permissions MenuPermissions `json:"permissions"`
	Orders      []DishOrder     `json:"orders"`
}

type DishOrder struct {
	Date   string `json:"date"`
	Slot   string `json:"slot"`
	Dish   string `json:"dish"`
	UserID string `json:"userId"`
	Name   string `json:"name"`
}

type SummaryDish struct {
	CreatedAt int64 `json:"createdAt"`
}

type SummaryMeal struct {
	Date string `json:"date"`
	Slot string `json:"slot"`
}

type MenuSummary struct {
	Dishes []SummaryDish `json:"dishes"`
	Meals  []SummaryMeal `json:"meals"`
}

type Member struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Owner       bool             `json:"owner"`
	Avatar      string           `json:"avatar,omitempty"`
	Pending     bool             `json:"pending,omitempty"`
	Permissions *MenuPermissions `json:"permissions,omitempty"`
}

type Invitation struct {
	Email     string  `json:"email"`
	Kind      string  `json:"kind"`
	MenuID    *string `json:"-"`
	MenuName  string  `json:"menuName,omitempty"`
	NewUser   bool    `json:"newUser"`
	CanCreate bool    `json:"-"`
}

type PendingMenu struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

type AccessResult struct {
	User   User    `json:"user"`
	MenuID *string `json:"menuId,omitempty"`
}
