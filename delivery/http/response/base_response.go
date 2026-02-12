package response

import (
	"encoding/json"
	"net/http"
)

// BaseResponse represents the standard API response structure
type BaseResponse struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
}

// ErrorResponse represents the standard API error response structure
type ErrorResponse struct {
	StatusCode   int    `json:"status_code"`
	ErrorMessage string `json:"error_message"`
}

// WriteJSON writes a JSON response to the ResponseWriter
func WriteJSON(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	response := BaseResponse{
		StatusCode: statusCode,
		Message:    message,
		Data:       data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// WriteError writes an error response to the ResponseWriter
func WriteError(w http.ResponseWriter, statusCode int, errorMessage string) {
	response := ErrorResponse{
		StatusCode:   statusCode,
		ErrorMessage: errorMessage,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// WriteSuccess writes a success response with data
func WriteSuccess(w http.ResponseWriter, message string, data interface{}) {
	WriteJSON(w, http.StatusOK, message, data)
}

// WriteCreated writes a created response with data
func WriteCreated(w http.ResponseWriter, message string, data interface{}) {
	WriteJSON(w, http.StatusCreated, message, data)
}
