package api

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func OKResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(APIResponse{
		Status:  http.StatusOK,
		Data:    data,
		Message: "Success",
	})
}

func ErrorResponse(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(APIResponse{
		Status:  status,
		Message: message,
	})
}
