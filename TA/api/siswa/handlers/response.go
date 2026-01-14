package handlers

import (
	"encoding/json"
	"net/http"
	"TA/api/siswa/models"
)

// Helper function untuk response sukses
func SendSuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	response := models.ApiResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	}
	json.NewEncoder(w).Encode(response)
}

// Helper function untuk response error
func SendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := models.ApiResponse{
		Status:  "error",
		Message: message,
	}
	json.NewEncoder(w).Encode(response)
}