package models

import "strings"

var supportedOps = map[string]struct{}{
	"add":  {},
	"sub":  {},
	"mul":  {},
	"div":  {},
	"pow":  {},
	"sqrt": {},
	"pct":  {},
}

func ValidateCalcRequest(req CalcRequest) (string, bool) {
	op := strings.TrimSpace(req.Op)
	if op == "" {
		return "op is required", false
	}
	if req.A == nil {
		return "a is required", false
	}
	if _, ok := supportedOps[op]; !ok {
		return "unsupported op", false
	}
	if op != "sqrt" && req.B == nil {
		return "b is required for this operation", false
	}
	return "", true
}
