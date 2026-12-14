package config

import (
	"errors"
	"os"
	"strings"
)

type AdminConfig struct {
	UserID string
}

func LoadAdminConfig() (*AdminConfig, error) {
	userID := strings.TrimSpace(os.Getenv("ADMIN_USER_ID"))
	if userID == "" {
		return nil, errors.New("ADMIN_USER_ID is not set")
	}

	return &AdminConfig{
		UserID: userID,
	}, nil
}
