package firestore

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"github.com/stretchr/testify/require"

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
)

func TestRepository_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("saves a client", func(t *testing.T) {
		repository := newTestRepository(t)

		want := &client.Client{
			ID:          "client-123",
			RedirectURI: "https://client.example.com/callback",
			CreatedAt:   time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		}

		err := repository.Create(ctx, want)
		require.NoError(t, err)

		got, err := repository.GetByID(ctx, want.ID)
		require.NoError(t, err)
		require.Equal(t, want, got)
	})

	t.Run("does not overwrite an existing client", func(t *testing.T) {
		repository := newTestRepository(t)

		original := &client.Client{
			ID:          "client-123",
			RedirectURI: "https://client.example.com/callback",
			CreatedAt:   time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		}
		require.NoError(t, repository.Create(ctx, original))

		duplicate := &client.Client{
			ID:          original.ID,
			RedirectURI: "https://other.example.com/callback",
			CreatedAt:   original.CreatedAt,
		}

		err := repository.Create(ctx, duplicate)
		require.Error(t, err)

		got, err := repository.GetByID(ctx, original.ID)
		require.NoError(t, err)
		require.Equal(t, original, got)
	})
}

func TestRepository_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("returns a saved client", func(t *testing.T) {
		repository := newTestRepository(t)

		want := &client.Client{
			ID:          "client-456",
			RedirectURI: "https://app.example.com/oauth/callback",
			CreatedAt:   time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		}
		require.NoError(t, repository.Create(ctx, want))

		got, err := repository.GetByID(ctx, want.ID)

		require.NoError(t, err)
		require.Equal(t, want, got)
	})

	t.Run("returns not found for an unknown client ID", func(t *testing.T) {
		repository := newTestRepository(t)

		got, err := repository.GetByID(ctx, "unknown-client")

		require.Nil(t, got)
		require.ErrorIs(t, err, ErrNotFound)
	})
}

func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST is not set")
	}

	ctx := context.Background()

	projectID := os.Getenv("TEST_FIRESTORE_PROJECT")
	if projectID == "" {
		projectID = "demo-idpproxy"
	}

	firestoreClient, err := gcpfirestore.NewClient(ctx, projectID)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, firestoreClient.Close())
	})

	collectionName := fmt.Sprintf("oauth_clients_test_%d", time.Now().UnixNano())

	return NewRepository(firestoreClient, collectionName)
}
