package config

import (
	"encoding/base64"
	"errors"
	"os"
	"strings"
)

const minCSRFHMACKeyBytes = 32

type CSRFConfig struct {
	HMACKey []byte
}

func LoadCSRFConfig() (*CSRFConfig, error) {
	encodedKey := strings.TrimSpace(
		os.Getenv("CSRF_HMAC_KEY_BASE64"),
	)

	if encodedKey == "" {
		return nil, errors.New("CSRF_HMAC_KEY_BASE64 is required")
	}

	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		return nil, errors.New("CSRF_HMAC_KEY_BASE64 must be valid base64")
	}

	if len(key) < minCSRFHMACKeyBytes {
		return nil, errors.New("CSRF HMAC key must be at least 32 bytes")
	}

	return &CSRFConfig{
		HMACKey: key,
	}, nil
}
