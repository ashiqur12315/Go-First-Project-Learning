package repo

import (
	"errors"
	"sync"

	"go-first-project/models"
)

// ErrUserNotFound is returned when a requested user does not exist.
var ErrUserNotFound = errors.New("user not found")

// UserRepo defines the persistence contract for users.
type UserRepo interface {
	Create(u models.User) (models.User, error)
	Find(email string) (*models.User, error)
}

// userRepo is an in-memory implementation of UserRepo.
type userRepo struct {
	mu    sync.RWMutex
	users []models.User
}

// NewUserRepo creates a new in-memory UserRepo.
func NewUserRepo() UserRepo {
	return &userRepo{}
}

func (r *userRepo) Create(u models.User) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if u.ID == 0 {
		u.ID = len(r.users) + 1
	}

	r.users = append(r.users, u)
	return u, nil
}

func (r *userRepo) Find(email string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.Email == email {
			found := u
			return &found, nil
		}
	}
	return nil, ErrUserNotFound
}
