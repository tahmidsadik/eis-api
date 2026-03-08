package auth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// TokenPair holds the access and refresh tokens from auth service
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	Username     string    `json:"username"`
	Permissions  string    `json:"permissions"`
}

// IsExpired returns true if the access token expires within the buffer period
func (t *TokenPair) IsExpired() bool {
	return time.Now().Add(60 * time.Second).After(t.ExpiresAt)
}

// IsValid returns true if tokens are present and not expired
func (t *TokenPair) IsValid() bool {
	return t.AccessToken != "" && !t.IsExpired()
}

// TimeUntilExpiry returns the duration until the token expires
func (t *TokenPair) TimeUntilExpiry() time.Duration {
	return time.Until(t.ExpiresAt)
}

// ParseJWTExpiry extracts the exp claim from a JWT without signature verification.
// We only need the expiry time — we don't verify the token since we're the consumer, not the resource server.
func ParseJWTExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("invalid JWT: expected 3 parts, got %d", len(parts))
	}

	// Decode the payload (second part)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("decoding JWT payload: %w", err)
	}

	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, fmt.Errorf("parsing JWT claims: %w", err)
	}

	if claims.Exp == 0 {
		return time.Time{}, fmt.Errorf("JWT has no exp claim")
	}

	return time.Unix(claims.Exp, 0), nil
}

// SanitizeUsername replaces special characters in an email to match the
// auth service's cookie key formula: eis_auth.{sanitized_username}
func SanitizeUsername(username string) string {
	r := strings.NewReplacer("@", "", ".", "", "+", "")
	return r.Replace(username)
}

// CookieName returns the auth cookie name for a given username
func CookieName(username string) string {
	return "eis_auth." + SanitizeUsername(username)
}
