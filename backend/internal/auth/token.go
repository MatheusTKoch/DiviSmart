package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// MaxAge matches AUTH_TOKEN_MAX_AGE in src/auth/token.js (10 hours).
const MaxAge = 10 * time.Hour

// Claims is the JSON payload signed by the Node server.
// Field order is part of the signature: JSON.stringify insertion order.
type Claims struct {
	UserID     int   `json:"userId"`
	IsDemo     bool  `json:"isDemo"`
	CanLogout  bool  `json:"canLogout"`
	CarteiraID *int  `json:"carteiraId"`
	Exp        int64 `json:"exp"`
}

// Create signs a token compatible with src/auth/token.js.
// carteiraID nil is encoded as JSON null, which is what Node does by default.
func Create(secret string, userID int, isDemo, canLogout bool, carteiraID *int, now time.Time, maxAge time.Duration) (string, error) {
	if maxAge <= 0 {
		maxAge = MaxAge
	}
	payload := Claims{
		UserID:     userID,
		IsDemo:     isDemo,
		CanLogout:  canLogout,
		CarteiraID: carteiraID,
		Exp:        now.Add(maxAge).UnixMilli(),
	}
	raw, err := marshalPayload(payload)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	return encoded + "." + sign(secret, encoded), nil
}

// Verify checks the HMAC and rejects tokens whose exp is not strictly in the future.
func Verify(secret, token string, now time.Time) (Claims, bool) {
	payload, signature, ok := strings.Cut(token, ".")
	if !ok || payload == "" || signature == "" || strings.Contains(signature, ".") {
		return Claims{}, false
	}
	expected := sign(secret, payload)
	if len(signature) != len(expected) || !hmac.Equal([]byte(signature), []byte(expected)) {
		return Claims{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return Claims{}, false
	}
	var claims Claims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return Claims{}, false
	}
	if claims.Exp <= now.UnixMilli() {
		return Claims{}, false
	}
	return claims, true
}

// ReadBearer reads "Authorization: Bearer <token>" the same way readAuthToken does.
func ReadBearer(secret, header string, now time.Time) (Claims, bool) {
	if !strings.HasPrefix(header, "Bearer ") {
		return Claims{}, false
	}
	return Verify(secret, strings.TrimPrefix(header, "Bearer "), now)
}

func marshalPayload(payload Claims) ([]byte, error) {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return nil, err
	}
	raw := strings.TrimRight(buf.String(), "\n")
	if raw == "" {
		return nil, errors.New("empty token payload")
	}
	return []byte(raw), nil
}

func sign(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
