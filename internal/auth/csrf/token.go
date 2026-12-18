package csrf

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

const minSecretBytes = 32

var (
	ErrInvalidSecret  = errors.New("invalid CSRF secret")
	ErrEmptySessionID = errors.New("session ID is empty")
	ErrInvalidToken   = errors.New("invalid CSRF token")
)

func GenerateToken(
	secret []byte,
	sessionID string,
) (string, error) {
	if len(secret) < minSecretBytes {
		return "", ErrInvalidSecret
	}

	if sessionID == "" {
		return "", ErrEmptySessionID
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(sessionID))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func ValidateToken(
	secret []byte,
	sessionID string,
	token string,
) error {
	expected, err := GenerateToken(secret, sessionID)
	if err != nil {
		return err
	}

	if !hmac.Equal([]byte(expected), []byte(token)) {
		return ErrInvalidToken
	}

	return nil
}
