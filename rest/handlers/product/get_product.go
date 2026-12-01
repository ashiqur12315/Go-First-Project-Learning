package product

import (
	"errors"
	"net/http"
	"strconv"

	"go-first-project/database"
	"go-first-project/utils"
)

// GetAllProducts fetches all products from the database.
func (h *Handler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	products := database.GetAllProducts()
	utils.SendData(w, http.StatusOK, products)
}

// GetProductByID retrieves a single product by its ID from the database.
func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := database.GetProductByID(id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			utils.SendError(w, http.StatusNotFound, "Product not found")
			return
		}
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch product")
		return
	}

	utils.SendData(w, http.StatusOK, product)
}
