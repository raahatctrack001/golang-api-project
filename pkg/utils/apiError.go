package utils

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is the structure of error response
type ErrorResponse struct {
	StatusCode int    `json:"statusCode"` // HTTP status code, not included in JSON	
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Details string `json:"details,omitempty"` // optional (can carry extra info)
}

// SendError sends a standardized error response
func SendError(w http.ResponseWriter, statusCode int, errMsg string, details ...string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		StatusCode: statusCode,
		Success: false,
		Error:   errMsg,
	}

	// If details are provided, include the first one
	if len(details) > 0 {
		response.Details = details[0]
	}

	json.NewEncoder(w).Encode(response)
}
