package user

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

// Login authenticates a user and generates a JWT.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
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

	u, err := database.GetUserByEmail(input.Email)
	if err != nil || u.Password != input.Password {
		utils.SendError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	cfg := config.GetConfig()
	token, err := utils.GenerateJWT(u.ID, u.Email, u.IsShopOwner, cfg.JwtSecret, 24*time.Hour)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate authentication token")
		return
	}

	res := models.LoginResponse{
		Token: token,
		User: models.UserResponse{
			ID:          u.ID,
			FirstName:   u.FirstName,
			LastName:    u.LastName,
			Email:       u.Email,
			IsShopOwner: u.IsShopOwner,
		},
	}

	utils.SendData(w, http.StatusOK, res)
}
