package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

const (
	ErrorCategoryAuth          = "auth"
	ErrorCategoryConfig        = "config"
	ErrorCategoryNetwork       = "network"
	ErrorCategoryTimeout       = "timeout"
	ErrorCategoryAPIValidation = "api-validation"
	ErrorCategoryAPI           = "api"
)

type Error struct {
	Category   string `json:"category"`
	Detail     any    `json:"detail,omitempty"`
	Message    string `json:"message"`
	Operation  string `json:"operation,omitempty"`
	RawBody    string `json:"-"`
	StatusCode int    `json:"status_code,omitempty"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if detail := detailString(e.Detail); detail != "" {
		return fmt.Sprintf("%s: %s", e.Message, detail)
	}
	return e.Message
}

func classifyRequestError(err error, operation string) *Error {
	message := "request failed"

	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		err = urlErr.Err
	}

	if timeout, ok := err.(interface{ Timeout() bool }); ok && timeout.Timeout() {
		return &Error{
			Category:  ErrorCategoryTimeout,
			Message:   message,
			Operation: operation,
		}
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &Error{
			Category:  ErrorCategoryTimeout,
			Message:   message,
			Operation: operation,
		}
	}

	return &Error{
		Category:  ErrorCategoryNetwork,
		Message:   message,
		Operation: operation,
	}
}

func classifyResponseError(statusCode int, body []byte, operation string) *Error {
	category := ErrorCategoryAPI
	switch statusCode {
	case 400, 409, 422:
		category = ErrorCategoryAPIValidation
	case 401, 403:
		category = ErrorCategoryAuth
	case 408:
		category = ErrorCategoryTimeout
	}

	payload := struct {
		Detail any `json:"detail"`
	}{}
	if len(body) > 0 {
		_ = json.Unmarshal(body, &payload)
	}

	return &Error{
		Category:   category,
		Detail:     payload.Detail,
		Message:    fmt.Sprintf("API request failed with HTTP %d", statusCode),
		Operation:  operation,
		RawBody:    strings.TrimSpace(string(body)),
		StatusCode: statusCode,
	}
}

func detailString(detail any) string {
	switch typed := detail.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		body, err := json.Marshal(typed)
		if err != nil {
			return ""
		}
		return string(body)
	}
}

