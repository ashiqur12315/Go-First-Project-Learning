package database

import (
	"errors"
	"sync"
)

// ErrUserNotFound is returned when a requested user does not exist.
var ErrUserNotFound = errors.New("user not found")

// User represents a user account in our application.
type User struct {
	ID          int    `json:"id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

var (
	userMu sync.RWMutex
	users  []User
)

// Create is a receiver function on User that assigns a unique ID and appends the user to the slice.
func (u User) Create() User {
	userMu.Lock()
	defer userMu.Unlock()

	if u.ID != 0 {
		return u
	}

	u.ID = len(users) + 1

	users = append(users, u)
	return u
}

// GetUserByEmail searches for a user by their email address.
func GetUserByEmail(email string) (*User, error) {
	userMu.RLock()
	defer userMu.RUnlock()

	for _, u := range users {
		if u.Email == email {
			found := u
			return &found, nil
		}
	}
	return nil, ErrUserNotFound
}

// ResetUsers clears the in-memory users slice (useful for test isolation).
func ResetUsers() {
	userMu.Lock()
	defer userMu.Unlock()
	users = nil
}
