package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/felix/calculator/backend/internal/calc"
	"github.com/felix/calculator/backend/internal/models"
	"github.com/felix/calculator/backend/internal/observability"
)

type Handlers struct {
	logger observability.Logger
}

func NewHandlers(logger observability.Logger) *Handlers {
	return &Handlers{logger: logger}
}

func (h *Handlers) Healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, models.HealthResponse{Status: "ok"})
}

func (h *Handlers) Calc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req models.CalcRequest
	if err := dec.Decode(&req); err != nil {
		h.logger.Error("calc request decode failed", map[string]any{"error": err.Error()})
		writeAPIError(w, http.StatusBadRequest, ErrCodeInvalidInput, "invalid JSON payload", err.Error())
		return
	}

	if err := ensureSingleJSON(dec); err != nil {
		h.logger.Error("calc request contains multiple json values", map[string]any{"error": err.Error()})
		writeAPIError(w, http.StatusBadRequest, ErrCodeInvalidInput, "invalid JSON payload", err.Error())
		return
	}

	if msg, ok := models.ValidateCalcRequest(req); !ok {
		h.logger.Error("calc request validation failed", map[string]any{"error": msg})
		writeAPIError(w, http.StatusBadRequest, ErrCodeInvalidInput, msg, nil)
		return
	}

	result, err := calc.Execute(req)
	if err != nil {
		h.handleCalcError(w, err)
		return
	}

	h.logger.Info("calc request accepted", map[string]any{"op": req.Op})
	writeJSON(w, http.StatusOK, models.CalcResponse{Result: result})
}

func (h *Handlers) handleCalcError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, calc.ErrDivisionByZero):
		writeAPIError(w, http.StatusBadRequest, ErrCodeDivByZero, "division by zero", nil)
	case errors.Is(err, calc.ErrNegativeSqrt):
		writeAPIError(w, http.StatusBadRequest, ErrCodeNegativeSqrt, "sqrt of negative number", nil)
	case errors.Is(err, calc.ErrUnsupportedOp):
		writeAPIError(w, http.StatusBadRequest, ErrCodeInvalidInput, "unsupported op", nil)
	default:
		h.logger.Error("calc execution failed", map[string]any{"error": err.Error()})
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternal, "internal server error", nil)
	}
}

func ensureSingleJSON(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	return errors.New("multiple JSON values are not allowed")
}
