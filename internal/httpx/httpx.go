package httpx

import (
	"encoding/json"
	"net/http"
)

// we're making this to make json and good errr throw for http.Error()
type Code string

const (
	CodeInvalidID        Code = "invalid_id"
	CodeInternalError    Code = "internal_error"
	CodeNotFound         Code = "not_found"
	CodeValidationFailed Code = "validation_failed"
	CodeMalformedJson    Code = "malformed_json"
	CodeUnauthenticated  Code = "unauthenticated"
	CodeForbidden        Code = "forbidden"
	CodeConflict         Code = "conflict"
	CodeRateLimited      Code = "rate_limited"
)

type errorEnvelope struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func Error(w http.ResponseWriter, status int, message string, code Code) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{
		Code:    code,
		Message: message,
	}})
}

func ValidationError(w http.ResponseWriter, status int, message string, code Code, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{
		Code:    code,
		Message: message,
		Field:   field,
	}})
}
