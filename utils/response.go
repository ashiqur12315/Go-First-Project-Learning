package utils

import (
	"encoding/json"
	"net/http"
)

// SendData is a reusable utility function that sends standard JSON responses
// with the appropriate Content-Type header and HTTP status code.
// Exported (Capital 'S') so any package across the application can reuse it.
func SendData(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// SendError sends a standard JSON error response with an HTTP status code
// and a message payload in the format {"message": "..."}.
func SendError(w http.ResponseWriter, status int, message string) {
	SendData(w, status, map[string]string{"message": message})
}
