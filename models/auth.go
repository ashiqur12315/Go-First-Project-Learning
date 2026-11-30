package models

// LoginInput represents the payload submitted during user login.
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UserResponse represents safe user data returned in API responses (excluding password).
type UserResponse struct {
	ID          int    `json:"id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

// LoginResponse represents the response payload returned after successful authentication.
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}
