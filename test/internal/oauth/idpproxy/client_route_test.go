package idpproxy_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	authsession "github.com/vinylhousegarage/idpproxy/internal/auth/session"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
	clienthandler "github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client/handler"
	"github.com/vinylhousegarage/idpproxy/internal/router"
	"github.com/vinylhousegarage/idpproxy/test/routertest"
	"github.com/vinylhousegarage/idpproxy/test/testhelpers"
)

const (
	testAdminUserID = "admin-user-123"
	testRedirectURI = "https://client.example.com/callback"
)

type fakeClientRegistrationService struct {
	result *client.Client
	err    error

	called      bool
	redirectURI string
}

func (s *fakeClientRegistrationService) Register(
	_ context.Context,
	redirectURI string,
) (*client.Client, error) {
	s.called = true
	s.redirectURI = redirectURI

	if s.err != nil {
		return nil, s.err
	}

	return s.result, nil
}

func TestClientRoute(t *testing.T) {
	t.Parallel()

	t.Run("returns 401 without session cookie", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			result: &client.Client{
				ID:          "client-123",
				RedirectURI: testRedirectURI,
			},
		}

		r := newClientRouter(t, registrationService, testAdminUserID)

		req := newClientRequest(testRedirectURI, "")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		require.False(t, registrationService.called)
	})

	t.Run("returns 403 for a non-admin user", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			result: &client.Client{
				ID:          "client-123",
				RedirectURI: testRedirectURI,
			},
		}

		r := newClientRouter(t, registrationService, "user-123")

		req := newClientRequest(testRedirectURI, "session-123")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, registrationService.called)
	})

	t.Run("registers a client for an admin user", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			result: &client.Client{
				ID:          "client-123",
				RedirectURI: testRedirectURI,
			},
		}

		r := newClientRouter(t, registrationService, testAdminUserID)

		req := newClientRequest(testRedirectURI, "session-123")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusCreated, recorder.Code)
		require.True(t, registrationService.called)
		require.Equal(
			t,
			testRedirectURI,
			registrationService.redirectURI,
		)

		var body struct {
			ClientID    string `json:"client_id"`
			RedirectURI string `json:"redirect_uri"`
		}

		err := json.NewDecoder(recorder.Body).Decode(&body)
		require.NoError(t, err)
		require.Equal(t, "client-123", body.ClientID)
		require.Equal(t, testRedirectURI, body.RedirectURI)
	})

	t.Run("returns 400 for an invalid redirect URI", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			err: client.ErrInvalidRedirectURI,
		}

		r := newClientRouter(t, registrationService, testAdminUserID)

		req := newClientRequest(
			"http://client.example.com/callback",
			"session-123",
		)
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code)
		require.True(t, registrationService.called)
	})

	t.Run("returns 500 when registration fails", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			err: errors.New("registration failed"),
		}

		r := newClientRouter(t, registrationService, testAdminUserID)

		req := newClientRequest(testRedirectURI, "session-123")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.True(t, registrationService.called)
	})
}

func newClientRouter(
	t *testing.T,
	registrationService *fakeClientRegistrationService,
	userID string,
) http.Handler {
	t.Helper()

	validator := &testhelpers.MockSessionValidator{
		ValidateFunc: func(
			_ context.Context,
			sessionID string,
		) (*authsession.Session, error) {
			return &authsession.Session{
				SessionID: sessionID,
				UserID:    userID,
				Status:    "active",
			}, nil
		},
	}

	d := routertest.NewMockRouterDeps(zap.NewNop())
	d.AdminUserID = testAdminUserID
	d.SessionValidator = validator
	d.ClientRegistration = clienthandler.NewHandler(registrationService)

	return router.NewRouter(d)
}

func newClientRequest(
	redirectURI string,
	sessionID string,
) *http.Request {
	form := url.Values{}
	form.Set("redirect_uri", redirectURI)

	req := httptest.NewRequest(
		http.MethodPost,
		"/clients",
		strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if sessionID != "" {
		req.AddCookie(&http.Cookie{
			Name:  authsession.SessionCookieName,
			Value: sessionID,
			Path:  "/",
		})
	}

	return req
}
