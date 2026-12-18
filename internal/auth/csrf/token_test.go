package csrf

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateToken(t *testing.T) {
	t.Parallel()

	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("generates a CSRF token", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")

		require.NoError(t, err)
		require.NotEmpty(t, token)

		decoded, err := base64.RawURLEncoding.DecodeString(token)
		require.NoError(t, err)
		require.Len(t, decoded, 32)
	})

	t.Run("generates the same token for the same session", func(t *testing.T) {
		t.Parallel()

		first, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		second, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		require.Equal(t, first, second)
	})

	t.Run("generates different tokens for different sessions", func(t *testing.T) {
		t.Parallel()

		first, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		second, err := GenerateToken(secret, "session-456")
		require.NoError(t, err)

		require.NotEqual(t, first, second)
	})

	t.Run("generates different tokens for different secrets", func(t *testing.T) {
		t.Parallel()

		otherSecret := []byte("abcdef0123456789abcdef0123456789")

		first, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		second, err := GenerateToken(otherSecret, "session-123")
		require.NoError(t, err)

		require.NotEqual(t, first, second)
	})

	t.Run("returns an error when secret is empty", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(nil, "session-123")

		require.ErrorIs(t, err, ErrInvalidSecret)
		require.Empty(t, token)
	})

	t.Run("returns an error when secret is too short", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(
			[]byte(strings.Repeat("a", 31)),
			"session-123",
		)

		require.ErrorIs(t, err, ErrInvalidSecret)
		require.Empty(t, token)
	})

	t.Run("returns an error when session ID is empty", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "")

		require.ErrorIs(t, err, ErrEmptySessionID)
		require.Empty(t, token)
	})
}

func TestValidateToken(t *testing.T) {
	t.Parallel()

	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("accepts a valid CSRF token", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		err = ValidateToken(secret, "session-123", token)

		require.NoError(t, err)
	})

	t.Run("rejects a token from another session", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		err = ValidateToken(secret, "session-456", token)

		require.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("rejects a token generated with another secret", func(t *testing.T) {
		t.Parallel()

		otherSecret := []byte("abcdef0123456789abcdef0123456789")

		token, err := GenerateToken(otherSecret, "session-123")
		require.NoError(t, err)

		err = ValidateToken(secret, "session-123", token)

		require.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("rejects a tampered token", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		decoded, err := base64.RawURLEncoding.DecodeString(token)
		require.NoError(t, err)
		require.Len(t, decoded, 32)

		decoded[0] ^= 0x01

		tamperedToken := base64.RawURLEncoding.EncodeToString(decoded)

		err = ValidateToken(secret, "session-123", tamperedToken)

		require.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("rejects an empty token", func(t *testing.T) {
		t.Parallel()

		err := ValidateToken(secret, "session-123", "")

		require.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("rejects a malformed token", func(t *testing.T) {
		t.Parallel()

		err := ValidateToken(secret, "session-123", "invalid-token!!!")

		require.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("returns an error when secret is empty", func(t *testing.T) {
		t.Parallel()

		err := ValidateToken(nil, "session-123", "dummy-token")

		require.ErrorIs(t, err, ErrInvalidSecret)
	})

	t.Run("returns an error when session ID is empty", func(t *testing.T) {
		t.Parallel()

		err := ValidateToken(secret, "", "dummy-token")

		require.ErrorIs(t, err, ErrEmptySessionID)
	})
}
