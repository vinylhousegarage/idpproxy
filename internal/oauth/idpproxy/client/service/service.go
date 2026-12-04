package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
)

type Repository interface {
	Create(ctx context.Context, c *client.Client) error
}

type Service struct {
	Repo        Repository
	IDGenerator func() (string, error)
	Now         func() time.Time
}

func (s *Service) Register(
	ctx context.Context,
	redirectURI string,
) (*client.Client, error) {
	if s == nil || s.Repo == nil || s.IDGenerator == nil || s.Now == nil {
		return nil, errors.New("register client: invalid service configuration")
	}

	if err := client.ValidateRedirectURI(redirectURI); err != nil {
		return nil, fmt.Errorf("register client: %w", err)
	}

	id, err := s.IDGenerator()
	if err != nil {
		return nil, fmt.Errorf("generate client ID: %w", err)
	}

	c := &client.Client{
		ID:          id,
		RedirectURI: redirectURI,
		CreatedAt:   s.Now(),
	}

	if err := s.Repo.Create(ctx, c); err != nil {
		return nil, fmt.Errorf("save client: %w", err)
	}

	return c, nil
}
