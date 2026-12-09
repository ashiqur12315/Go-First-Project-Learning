package repo

import (
	"errors"

	"github.com/jmoiron/sqlx"

	"go-first-project/models"
)

// ErrUserNotFound is returned when a requested user does not exist.
var ErrUserNotFound = errors.New("user not found")

// UserRepo defines the persistence contract for users.
type UserRepo interface {
	Create(u models.User) (models.User, error)
	Find(email string) (*models.User, error)
}

// userRepo is a PostgreSQL implementation of UserRepo using sqlx.
type userRepo struct {
	db *sqlx.DB
}

// NewUserRepo creates a new PostgreSQL-backed UserRepo.
func NewUserRepo(db *sqlx.DB) UserRepo {
	return &userRepo{
		db: db,
	}
}

// Create inserts a new user into the PostgreSQL users table and returns the created user with its generated ID.
func (r *userRepo) Create(u models.User) (models.User, error) {
	query := `
		INSERT INTO users (
			first_name,
			last_name,
			email,
			password,
			is_shop_owner
		) VALUES (
			$1, $2, $3, $4, $5
		)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		u.FirstName,
		u.LastName,
		u.Email,
		u.Password,
		u.IsShopOwner,
	).Scan(&u.ID)
	if err != nil {
		return models.User{}, err
	}

	return u, nil
}

// Find searches for a user by email (to be migrated to PostgreSQL in the login step).
func (r *userRepo) Find(email string) (*models.User, error) {
	return nil, ErrUserNotFound
}
