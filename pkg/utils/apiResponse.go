package utils

import (
	"encoding/json"
	"net/http"
)

// Response structure
type APIResponse struct {
	StatusCode int		`json:"statusCode"`       // HTTP status code, not included in JSON
	Status  string      `json:"status"`  // "success" or "error"
	Message string      `json:"message"` // user-friendly message
	Data    interface{} `json:"data,omitempty"` // optional data
}

// SendJSON sends a JSON response in a consistent format
func SendJSONResponse(w http.ResponseWriter, statusCode int, status string, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		StatusCode: statusCode,
		Status:  status,
		Message: message,
		Data:    data,
	}

	// Encode response
	json.NewEncoder(w).Encode(response)
}
