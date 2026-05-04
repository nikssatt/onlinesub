package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"onlinesub/internal/service"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func trimErrorPrefix(err error) string {
	message := err.Error()
	prefix := service.ErrValidation.Error() + ": "
	return strings.TrimPrefix(message, prefix)
}
