package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// APIError represents an error response from an EIS service
type APIError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	ErrorType  string `json:"error"`
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.ErrorType
	}
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("%s (HTTP %d)", msg, e.StatusCode)
}

// ParseError reads an error response body into an APIError
func ParseError(resp *http.Response) error {
	var apiErr APIError
	apiErr.StatusCode = resp.StatusCode

	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    http.StatusText(resp.StatusCode),
		}
	}

	return &apiErr
}
