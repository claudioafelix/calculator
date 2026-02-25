package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	httpapi "github.com/felix/calculator/backend/internal/api/http"
	"github.com/felix/calculator/backend/internal/models"
	"github.com/felix/calculator/backend/internal/observability"
)

func TestHealthz(t *testing.T) {
	logger := observability.NewLogger(os.Stdout)
	router := httpapi.NewRouter(logger)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body models.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode health response: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("expected status ok, got %q", body.Status)
	}
}

func TestCalcInvalidPayload(t *testing.T) {
	logger := observability.NewLogger(os.Stdout)
	router := httpapi.NewRouter(logger)

	body := []byte(`{"op":"bad","a":1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calc", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	var got models.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Error.Code != httpapi.ErrCodeInvalidInput {
		t.Fatalf("expected error code %s, got %s", httpapi.ErrCodeInvalidInput, got.Error.Code)
	}
}

func TestCalcDivisionByZero(t *testing.T) {
	logger := observability.NewLogger(os.Stdout)
	router := httpapi.NewRouter(logger)

	body := []byte(`{"op":"div","a":10,"b":0}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calc", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	var got models.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Error.Code != httpapi.ErrCodeDivByZero {
		t.Fatalf("expected error code %s, got %s", httpapi.ErrCodeDivByZero, got.Error.Code)
	}
}
