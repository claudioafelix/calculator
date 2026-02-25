package models

type CalcRequest struct {
	Op string   `json:"op"`
	A  *float64 `json:"a"`
	B  *float64 `json:"b,omitempty"`
}

type CalcResponse struct {
	Result float64 `json:"result"`
}

type ErrorEnvelope struct {
	Error APIError `json:"error"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
