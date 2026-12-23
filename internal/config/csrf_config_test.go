package config

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadCSRFConfig(t *testing.T) {
	t.Run("loads valid CSRF HMAC key", func(t *testing.T) {
		key := []byte(strings.Repeat("a", 32))
		encodedKey := base64.StdEncoding.EncodeToString(key)

		t.Setenv("CSRF_HMAC_KEY_BASE64", encodedKey)

		cfg, err := LoadCSRFConfig()

		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, key, cfg.HMACKey)
	})

	t.Run("accepts HMAC key longer than 32 bytes", func(t *testing.T) {
		key := []byte(strings.Repeat("a", 64))
		encodedKey := base64.StdEncoding.EncodeToString(key)

		t.Setenv("CSRF_HMAC_KEY_BASE64", encodedKey)

		cfg, err := LoadCSRFConfig()

		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, key, cfg.HMACKey)
	})

	t.Run("trims surrounding whitespace", func(t *testing.T) {
		key := []byte(strings.Repeat("a", 32))
		encodedKey := base64.StdEncoding.EncodeToString(key)

		t.Setenv("CSRF_HMAC_KEY_BASE64", "  "+encodedKey+"  ")

		cfg, err := LoadCSRFConfig()

		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, key, cfg.HMACKey)
	})

	t.Run("returns error when HMAC key is empty", func(t *testing.T) {
		t.Setenv("CSRF_HMAC_KEY_BASE64", "")

		cfg, err := LoadCSRFConfig()

		require.Error(t, err)
		require.Nil(t, cfg)
	})

	t.Run("returns error when HMAC key is whitespace", func(t *testing.T) {
		t.Setenv("CSRF_HMAC_KEY_BASE64", "   ")

		cfg, err := LoadCSRFConfig()

		require.Error(t, err)
		require.Nil(t, cfg)
	})

	t.Run("returns error for invalid base64", func(t *testing.T) {
		t.Setenv("CSRF_HMAC_KEY_BASE64", "invalid-base64!!!")

		cfg, err := LoadCSRFConfig()

		require.Error(t, err)
		require.Nil(t, cfg)
	})

	t.Run("returns error when HMAC key is shorter than 32 bytes", func(t *testing.T) {
		key := []byte(strings.Repeat("a", 31))
		encodedKey := base64.StdEncoding.EncodeToString(key)

		t.Setenv("CSRF_HMAC_KEY_BASE64", encodedKey)

		cfg, err := LoadCSRFConfig()

		require.Error(t, err)
		require.Nil(t, cfg)
		require.NotContains(t, err.Error(), encodedKey)
		require.NotContains(t, err.Error(), string(key))
	})
}
