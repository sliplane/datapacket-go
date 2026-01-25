package datapacket

import (
	"fmt"
	"strings"
)

type GraphQLError struct {
	Message    string         `json:"message"`
	Path       []any          `json:"path,omitempty"`
	Extensions map[string]any `json:"extensions,omitempty"`
}

func (e GraphQLError) Code() ErrorCode {
	if e.Extensions == nil {
		return ""
	}
	if code, ok := e.Extensions["code"].(string); ok {
		return ErrorCode(code)
	}
	return ""
}

func (e GraphQLError) Error() string {
	if code := e.Code(); code != "" {
		return fmt.Sprintf("%s: %s", code, e.Message)
	}
	return e.Message
}

type APIError struct {
	Errors []GraphQLError `json:"errors"`
}

func (e APIError) Error() string {
	if len(e.Errors) == 0 {
		return "unknown API error"
	}
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}
	var msgs []string
	for _, err := range e.Errors {
		msgs = append(msgs, err.Error())
	}
	return fmt.Sprintf("multiple errors: %s", strings.Join(msgs, "; "))
}

func (e APIError) HasCode(code ErrorCode) bool {
	for _, err := range e.Errors {
		if err.Code() == code {
			return true
		}
	}
	return false
}

func (e APIError) IsNotFound() bool {
	return e.HasCode(ErrorCodeNotFound)
}

func (e APIError) IsNotAuthorized() bool {
	return e.HasCode(ErrorCodeNotAuthorized)
}

func (e APIError) IsValidationFailed() bool {
	return e.HasCode(ErrorCodeValidationFailed)
}

func (e APIError) IsInsufficientCredit() bool {
	return e.HasCode(ErrorCodeInsufficientCreditBalance)
}

func (e APIError) IsOutOfStock() bool {
	return e.HasCode(ErrorCodeOutOfStock)
}

func (e APIError) IsQuotaExceeded() bool {
	return e.HasCode(ErrorCodeDailyProvisioningQuotaExceeded)
}
