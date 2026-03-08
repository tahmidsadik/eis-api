package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// AuthClient handles login, refresh, and logout calls to the auth service
type AuthClient struct {
	BaseURL    string // full base URL including port if local (e.g., http://127.0.0.1:5026)
	HTTPClient *http.Client
}

// NewAuthClient creates an auth client. The baseURL should already be resolved
// for the environment (e.g., "http://127.0.0.1:5026" for local, "https://apiv2-test.emil.de" for test).
func NewAuthClient(baseURL string) *AuthClient {
	baseURL = strings.TrimRight(baseURL, "/")
	return &AuthClient{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{},
	}
}

func (c *AuthClient) authURL(path string) string {
	return fmt.Sprintf("%s/authservice/v1%s", c.BaseURL, path)
}

// LoginResponse is the parsed response from the login endpoint
type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	Permissions  string `json:"permissions"`
	RefreshToken string `json:"-"` // extracted from Set-Cookie
}

// Login authenticates with username and password
func (c *AuthClient) Login(username, password string) (*LoginResponse, error) {
	body := map[string]string{
		"username": username,
		"password": password,
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling login request: %w", err)
	}

	req, err := http.NewRequest("POST", c.authURL("/login"), bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("creating login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseErrorResponse(resp)
	}

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return nil, fmt.Errorf("parsing login response: %w", err)
	}

	// Extract refresh token from Set-Cookie header
	loginResp.RefreshToken = extractRefreshToken(resp, username)

	return &loginResp, nil
}

// RefreshResponse is the parsed response from the refresh endpoint
type RefreshResponse struct {
	AccessToken  string `json:"accessToken"`
	Permissions  string `json:"permissions"`
	RefreshToken string `json:"-"` // extracted from Set-Cookie
}

// Refresh exchanges a refresh token for a new access token
func (c *AuthClient) Refresh(username, refreshToken string) (*RefreshResponse, error) {
	body := map[string]string{
		"username":     username,
		"refreshToken": refreshToken,
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling refresh request: %w", err)
	}

	req, err := http.NewRequest("POST", c.authURL("/refresh-token"), bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("creating refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Add the refresh token cookie (required by auth service)
	req.AddCookie(&http.Cookie{
		Name:  CookieName(username),
		Value: refreshToken,
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseErrorResponse(resp)
	}

	var refreshResp RefreshResponse
	if err := json.NewDecoder(resp.Body).Decode(&refreshResp); err != nil {
		return nil, fmt.Errorf("parsing refresh response: %w", err)
	}

	// Extract new refresh token from Set-Cookie
	refreshResp.RefreshToken = extractRefreshToken(resp, username)

	return &refreshResp, nil
}

// Logout invalidates the session
func (c *AuthClient) Logout(username string) error {
	body := map[string]string{"username": username}
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshaling logout request: %w", err)
	}

	req, err := http.NewRequest("POST", c.authURL("/logout"), bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("creating logout request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()

	// 204 No Content is the expected success response
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return parseErrorResponse(resp)
	}

	return nil
}

// extractRefreshToken pulls the refresh token from the Set-Cookie header
func extractRefreshToken(resp *http.Response, username string) string {
	prefix := CookieName(username)
	for _, cookie := range resp.Cookies() {
		if cookie.Name == prefix {
			return cookie.Value
		}
	}
	// Fallback: scan raw Set-Cookie headers for the prefix
	for _, raw := range resp.Header.Values("Set-Cookie") {
		if strings.HasPrefix(raw, prefix+"=") {
			parts := strings.SplitN(raw, "=", 2)
			if len(parts) == 2 {
				value := strings.SplitN(parts[1], ";", 2)[0]
				return value
			}
		}
	}
	return ""
}

// parseErrorResponse creates an error from a non-success HTTP response
func parseErrorResponse(resp *http.Response) error {
	var errBody struct {
		Message    string `json:"message"`
		Error      string `json:"error"`
		StatusCode int    `json:"statusCode"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	msg := errBody.Message
	if msg == "" {
		msg = errBody.Error
	}
	if msg == "" {
		msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return fmt.Errorf("%s (HTTP %d)", msg, resp.StatusCode)
}
