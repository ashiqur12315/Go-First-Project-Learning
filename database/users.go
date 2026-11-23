package database

// User represents a user account in our application.
type User struct {
	ID          int    `json:"id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

var users []User

// Create is a receiver function on User that assigns a unique ID and appends the user to the slice.
func (u User) Create() User {
	if u.ID != 0 {
		return u
	}

	u.ID = len(users) + 1

	users = append(users, u)
	return u
}

// ResetUsers clears the in-memory users slice (useful for test isolation).
func ResetUsers() {
	users = nil
}
