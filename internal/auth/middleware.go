package auth

import (
	"fmt"
	"net/http"
	"sync"
)

// AuthTransport is an http.RoundTripper that injects Bearer tokens
// and transparently refreshes them when expired.
type AuthTransport struct {
	Base        http.RoundTripper
	Store       TokenStore
	AuthClient  *AuthClient
	ContextName string
	mu          sync.Mutex
}

// NewAuthTransport creates a new auth-injecting transport
func NewAuthTransport(store TokenStore, authClient *AuthClient, contextName string) *AuthTransport {
	return &AuthTransport{
		Base:        http.DefaultTransport,
		Store:       store,
		AuthClient:  authClient,
		ContextName: contextName,
	}
}

func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.getValidToken()
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := t.base().RoundTrip(req)
	if err != nil {
		return nil, err
	}

	// If we get a 401, try refreshing once and retrying
	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()

		t.mu.Lock()
		newToken, refreshErr := t.doRefresh()
		t.mu.Unlock()

		if refreshErr != nil {
			return nil, fmt.Errorf("session expired, please run 'eisapi login'")
		}

		req.Header.Set("Authorization", "Bearer "+newToken)
		return t.base().RoundTrip(req)
	}

	return resp, nil
}

func (t *AuthTransport) base() http.RoundTripper {
	if t.Base != nil {
		return t.Base
	}
	return http.DefaultTransport
}

// getValidToken returns a valid access token, refreshing if needed
func (t *AuthTransport) getValidToken() (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	tokens, err := t.Store.Load(t.ContextName)
	if err != nil {
		return "", fmt.Errorf("loading tokens: %w", err)
	}
	if tokens == nil {
		return "", fmt.Errorf("not authenticated. Run 'eisapi login' first")
	}

	if tokens.IsValid() {
		return tokens.AccessToken, nil
	}

	// Token expired — refresh
	return t.doRefresh()
}

// doRefresh performs the actual token refresh. Must be called with t.mu held.
func (t *AuthTransport) doRefresh() (string, error) {
	tokens, err := t.Store.Load(t.ContextName)
	if err != nil {
		return "", err
	}
	if tokens == nil || tokens.RefreshToken == "" {
		return "", fmt.Errorf("no refresh token available. Run 'eisapi login'")
	}

	resp, err := t.AuthClient.Refresh(tokens.Username, tokens.RefreshToken)
	if err != nil {
		return "", fmt.Errorf("token refresh failed: %w", err)
	}

	expiry, err := ParseJWTExpiry(resp.AccessToken)
	if err != nil {
		return "", fmt.Errorf("parsing refreshed token expiry: %w", err)
	}

	newTokens := &TokenPair{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresAt:    expiry,
		Username:     tokens.Username,
		Permissions:  resp.Permissions,
	}

	// Keep old refresh token if the service didn't return a new one
	if newTokens.RefreshToken == "" {
		newTokens.RefreshToken = tokens.RefreshToken
	}

	if err := t.Store.Save(t.ContextName, newTokens); err != nil {
		return "", fmt.Errorf("saving refreshed tokens: %w", err)
	}

	return newTokens.AccessToken, nil
}
