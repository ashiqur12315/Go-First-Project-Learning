package product

// Handler holds dependencies for product HTTP handlers.
type Handler struct{}

// NewHandler creates a new product Handler instance.
func NewHandler() *Handler {
	return &Handler{}
}
