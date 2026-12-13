package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadAdminConfig(t *testing.T) {
	t.Run("loads admin user ID", func(t *testing.T) {
		t.Setenv("ADMIN_USER_ID", "admin-user-123")

		cfg, err := LoadAdminConfig()

		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, "admin-user-123", cfg.UserID)
	})

	t.Run("trims surrounding spaces", func(t *testing.T) {
		t.Setenv("ADMIN_USER_ID", "  admin-user-123  ")

		cfg, err := LoadAdminConfig()

		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, "admin-user-123", cfg.UserID)
	})

	t.Run("returns an error when admin user ID is empty", func(t *testing.T) {
		t.Setenv("ADMIN_USER_ID", "")

		cfg, err := LoadAdminConfig()

		require.Nil(t, cfg)
		require.EqualError(t, err, "ADMIN_USER_ID is not set")
	})

	t.Run("returns an error when admin user ID contains only spaces", func(t *testing.T) {
		t.Setenv("ADMIN_USER_ID", "   ")

		cfg, err := LoadAdminConfig()

		require.Nil(t, cfg)
		require.EqualError(t, err, "ADMIN_USER_ID is not set")
	})
}
