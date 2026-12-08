package user

import "go-first-project/repo"

// Handler holds dependencies for user HTTP handlers.
type Handler struct {
	userRepo repo.UserRepo
}

// NewHandler creates a new user Handler instance with injected repository.
func NewHandler(userRepo repo.UserRepo) *Handler {
	return &Handler{
		userRepo: userRepo,
	}
}
