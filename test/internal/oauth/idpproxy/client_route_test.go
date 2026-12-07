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

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
	clienthandler "github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client/handler"
	"github.com/vinylhousegarage/idpproxy/internal/router"
	"github.com/vinylhousegarage/idpproxy/test/routertest"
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

	t.Run("registers a client", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			result: &client.Client{
				ID:          "client-123",
				RedirectURI: "https://client.example.com/callback",
			},
		}

		d := routertest.NewMockRouterDeps(zap.NewNop())
		d.ClientRegistration = clienthandler.NewHandler(registrationService)
		r := router.NewRouter(d)

		form := url.Values{}
		form.Set("redirect_uri", "https://client.example.com/callback")

		req := httptest.NewRequest(
			http.MethodPost,
			"/clients",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusCreated, recorder.Code)
		require.True(t, registrationService.called)
		require.Equal(
			t,
			"https://client.example.com/callback",
			registrationService.redirectURI,
		)

		var body struct {
			ClientID    string `json:"client_id"`
			RedirectURI string `json:"redirect_uri"`
		}

		err := json.NewDecoder(recorder.Body).Decode(&body)
		require.NoError(t, err)
		require.Equal(t, "client-123", body.ClientID)
		require.Equal(
			t,
			"https://client.example.com/callback",
			body.RedirectURI,
		)
	})

	t.Run("returns 400 for an invalid redirect URI", func(t *testing.T) {
		t.Parallel()

		registrationService := &fakeClientRegistrationService{
			err: client.ErrInvalidRedirectURI,
		}

		d := routertest.NewMockRouterDeps(zap.NewNop())
		d.ClientRegistration = clienthandler.NewHandler(registrationService)
		r := router.NewRouter(d)

		form := url.Values{}
		form.Set("redirect_uri", "http://client.example.com/callback")

		req := httptest.NewRequest(
			http.MethodPost,
			"/clients",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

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

		d := routertest.NewMockRouterDeps(zap.NewNop())
		d.ClientRegistration = clienthandler.NewHandler(registrationService)
		r := router.NewRouter(d)

		form := url.Values{}
		form.Set("redirect_uri", "https://client.example.com/callback")

		req := httptest.NewRequest(
			http.MethodPost,
			"/clients",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.True(t, registrationService.called)
	})
}
