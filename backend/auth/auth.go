// Package auth manages SQLite-backed email-code authentication and account creation.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type Config struct {
	CookieName    string
	Secure        bool
	SendLoginCode func(to, code string, lifetime time.Duration) error
}

type Service struct {
	db      *sql.DB
	config  Config
	codeKey []byte
}

type Account struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

var (
	ErrInvalidEmail = errors.New("invalid email")
	ErrInvalidName  = errors.New("invalid account name")
)

// New initializes authentication tables on the application's SQLite connection.
// Enable foreign keys and serialize writes by using one open connection.
func New(db *sql.DB, config Config) (*Service, error) {
	if config.CookieName == "" || config.SendLoginCode == nil {
		return nil, errors.New("auth requires a cookie name and a login email sender")
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	// Outstanding codes cannot be verified after the process-local key changes.
	if _, err := db.Exec("DELETE FROM login_codes"); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	rand.Read(key)
	return &Service{db: db, config: config, codeKey: key}, nil
}

func NormalizeEmail(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 254 {
		return ""
	}
	return value
}

func AccountExists(tx *sql.Tx, email string) (bool, error) {
	var exists bool
	err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists)
	return exists, err
}

// Register creates a regular account for an email already verified by the caller.
// The caller owns the transaction so it can also consume an invitation and provision app data.
func Register(tx *sql.Tx, verifiedEmail, name string) (Account, error) {
	return CreateAccount(tx, verifiedEmail, name, false)
}

// CreateAccount provisions an account for a trusted caller such as administrator setup.
func CreateAccount(tx *sql.Tx, email, name string, admin bool) (Account, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return Account{}, ErrInvalidEmail
	}
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 {
		return Account{}, ErrInvalidName
	}
	u := Account{ID: NewToken(16), Email: email, Name: name, Admin: admin}
	_, err := tx.Exec("INSERT INTO users(id, email, name, admin) VALUES (?, ?, ?, ?)", u.ID, u.Email, u.Name, u.Admin)
	return u, err
}

// NewToken returns size random bytes encoded in hexadecimal.
func NewToken(size int) string {
	value := make([]byte, size)
	rand.Read(value)
	return hex.EncodeToString(value)
}

// HashToken hashes a high-entropy token for storage.
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
