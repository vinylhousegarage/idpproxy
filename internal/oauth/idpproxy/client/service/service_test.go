package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
)

type fakeClientRepository struct {
	created *client.Client
	err     error
	called  bool
}

func (r *fakeClientRepository) Create(
	_ context.Context,
	c *client.Client,
) error {
	r.called = true

	if r.err != nil {
		return r.err
	}

	copy := *c
	r.created = &copy

	return nil
}

func TestService_Register(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 3, 0, 0, 0, 0, time.UTC)

	t.Run("registers a client", func(t *testing.T) {
		repo := &fakeClientRepository{}

		svc := &Service{
			Repo: repo,
			IDGenerator: func() (string, error) {
				return "client-123", nil
			},
			Now: func() time.Time {
				return now
			},
		}

		got, err := svc.Register(ctx, "https://client.example.com/callback")

		require.NoError(t, err)
		require.Equal(t, &client.Client{
			ID:          "client-123",
			RedirectURI: "https://client.example.com/callback",
			CreatedAt:   now,
		}, got)
		require.True(t, repo.called)
		require.Equal(t, got, repo.created)
	})

	t.Run("rejects an invalid redirect URI", func(t *testing.T) {
		repo := &fakeClientRepository{}
		idGeneratorCalled := false

		svc := &Service{
			Repo: repo,
			IDGenerator: func() (string, error) {
				idGeneratorCalled = true
				return "client-123", nil
			},
			Now: func() time.Time {
				return now
			},
		}

		got, err := svc.Register(ctx, "http://client.example.com/callback")

		require.Nil(t, got)
		require.ErrorIs(t, err, client.ErrInvalidRedirectURI)
		require.False(t, idGeneratorCalled)
		require.False(t, repo.called)
	})

	t.Run("returns an error when client ID generation fails", func(t *testing.T) {
		repo := &fakeClientRepository{}
		generatorErr := errors.New("client ID generation failed")

		svc := &Service{
			Repo: repo,
			IDGenerator: func() (string, error) {
				return "", generatorErr
			},
			Now: func() time.Time {
				return now
			},
		}

		got, err := svc.Register(ctx, "https://client.example.com/callback")

		require.Nil(t, got)
		require.ErrorIs(t, err, generatorErr)
		require.False(t, repo.called)
	})

	t.Run("returns an error when saving fails", func(t *testing.T) {
		saveErr := errors.New("save failed")
		repo := &fakeClientRepository{
			err: saveErr,
		}

		svc := &Service{
			Repo: repo,
			IDGenerator: func() (string, error) {
				return "client-123", nil
			},
			Now: func() time.Time {
				return now
			},
		}

		got, err := svc.Register(ctx, "https://client.example.com/callback")

		require.Nil(t, got)
		require.ErrorIs(t, err, saveErr)
		require.True(t, repo.called)
	})
}
