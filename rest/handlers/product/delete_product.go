package product

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"go-first-project/database"
	"go-first-project/utils"
)

// DeleteProduct removes a product by its ID from the database.
func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	err = database.DeleteProduct(id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			utils.SendError(w, http.StatusNotFound, "Product not found")
			return
		}
		utils.SendError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	utils.SendData(w, http.StatusOK, map[string]string{"message": fmt.Sprintf("Product %d deleted successfully", id)})
}
