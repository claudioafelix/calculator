package http

import (
	"encoding/json"
	"net/http"

	"github.com/felix/calculator/backend/internal/models"
)

const (
	ErrCodeInvalidInput = "INVALID_INPUT"
	ErrCodeDivByZero    = "DIV_BY_ZERO"
	ErrCodeNegativeSqrt = "NEGATIVE_SQRT"
	ErrCodeInternal     = "INTERNAL_ERROR"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeAPIError(w http.ResponseWriter, status int, code, message string, details any) {
	writeJSON(w, status, models.ErrorEnvelope{Error: models.APIError{
		Code:    code,
		Message: message,
		Details: details,
	}})
}
