package user

import (
	"encoding/json"
	"net/http"

	"go-first-project/models"
	"go-first-project/utils"
)

// CreateUser handles creating a new user.
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var newUser models.User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	createdUser, err := h.userRepo.Create(newUser)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	utils.SendData(w, http.StatusCreated, createdUser)
}
