package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"go-first-project/config"
	"go-first-project/database"
	"go-first-project/models"
	"go-first-project/utils"
)

// Login returns an http.HandlerFunc that authenticates a user and generates a JWT.
func Login(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input models.LoginInput

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			utils.SendError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		input.Email = strings.TrimSpace(input.Email)
		input.Password = strings.TrimSpace(input.Password)

		if input.Email == "" || input.Password == "" {
			utils.SendError(w, http.StatusBadRequest, "Email and password are required")
			return
		}

		user, err := database.GetUserByEmail(input.Email)
		if err != nil || user.Password != input.Password {
			utils.SendError(w, http.StatusUnauthorized, "Invalid email or password")
			return
		}

		token, err := utils.GenerateJWT(user.ID, user.Email, user.IsShopOwner, cfg.JwtSecret, 24*time.Hour)
		if err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to generate authentication token")
			return
		}

		res := models.LoginResponse{
			Token: token,
			User: models.UserResponse{
				ID:          user.ID,
				FirstName:   user.FirstName,
				LastName:    user.LastName,
				Email:       user.Email,
				IsShopOwner: user.IsShopOwner,
			},
		}

		utils.SendData(w, http.StatusOK, res)
	}
}
