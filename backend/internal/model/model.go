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

type DirectoryAccount struct {
	auth.Account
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
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner bool   `json:"owner"`
}

type Member struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Owner   bool   `json:"owner"`
	Avatar  string `json:"avatar,omitempty"`
	Pending bool   `json:"pending,omitempty"`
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
