package user

// Handler holds dependencies for user HTTP handlers.
type Handler struct{}

// NewHandler creates a new user Handler instance.
func NewHandler() *Handler {
	return &Handler{}
}
