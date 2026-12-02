package firestore

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
)

var ErrNotFound = errors.New("client not found")

type Repository struct {
	col *gcpfirestore.CollectionRef
}

type firestoreClient struct {
	RedirectURI string    `firestore:"redirect_uri"`
	CreatedAt   time.Time `firestore:"created_at"`
}

func NewRepository(
	firestoreClient *gcpfirestore.Client,
	collectionName string,
) *Repository {
	return &Repository{
		col: firestoreClient.Collection(collectionName),
	}
}

func (r *Repository) Create(ctx context.Context, c *client.Client) error {
	if c == nil {
		return errors.New("create client: client is nil")
	}
	if err := validateClientID(c.ID); err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	doc := firestoreClient{
		RedirectURI: c.RedirectURI,
		CreatedAt:   c.CreatedAt,
	}

	_, err := r.col.Doc(c.ID).Create(ctx, doc)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	return nil
}

func (r *Repository) GetByID(
	ctx context.Context,
	id string,
) (*client.Client, error) {
	if err := validateClientID(id); err != nil {
		return nil, fmt.Errorf("get client: %w", err)
	}

	snapshot, err := r.col.Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get client: %w", err)
	}

	var doc firestoreClient
	if err := snapshot.DataTo(&doc); err != nil {
		return nil, fmt.Errorf("decode client: %w", err)
	}

	return &client.Client{
		ID:          snapshot.Ref.ID,
		RedirectURI: doc.RedirectURI,
		CreatedAt:   doc.CreatedAt,
	}, nil
}

func validateClientID(id string) error {
	if id == "" || strings.Contains(id, "/") {
		return errors.New("invalid client ID")
	}

	return nil
}
