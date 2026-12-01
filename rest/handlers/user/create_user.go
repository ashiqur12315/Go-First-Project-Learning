package user

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go-first-project/database"
	"go-first-project/utils"
)

// CreateUser handles creating a new user.
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var newUser database.User
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newUser)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Invalid Request Data ", http.StatusBadRequest)
		return
	}

	createdUser := newUser.Create()

	utils.SendData(w, http.StatusCreated, createdUser)
}
