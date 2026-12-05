package handler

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

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
)

type fakeRegistrationService struct {
	result *client.Client
	err    error

	called      bool
	redirectURI string
}

func (s *fakeRegistrationService) Register(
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

func TestHandler_ServeHTTP(t *testing.T) {
	t.Run("registers a client", func(t *testing.T) {
		registrationService := &fakeRegistrationService{
			result: &client.Client{
				ID:          "client-123",
				RedirectURI: "https://client.example.com/callback",
			},
		}
		h := NewHandler(registrationService)

		form := url.Values{}
		form.Set("redirect_uri", "https://client.example.com/callback")

		req := httptest.NewRequest(
			http.MethodPost,
			"/clients",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		recorder := httptest.NewRecorder()
		h.ServeHTTP(recorder, req)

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
		require.Equal(t, "https://client.example.com/callback", body.RedirectURI)
	})

	t.Run("returns 400 for an invalid redirect URI", func(t *testing.T) {
		registrationService := &fakeRegistrationService{
			err: client.ErrInvalidRedirectURI,
		}
		h := NewHandler(registrationService)

		form := url.Values{}
		form.Set("redirect_uri", "http://client.example.com/callback")

		req := httptest.NewRequest(
			http.MethodPost,
			"/clients",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		recorder := httptest.NewRecorder()
		h.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code)
		require.True(t, registrationService.called)
	})

	t.Run("returns 500 when registration fails", func(t *testing.T) {
		registrationService := &fakeRegistrationService{
			err: errors.New("save failed"),
		}
		h := NewHandler(registrationService)

		form := url.Values{}
		form.Set("redirect_uri", "https://client.example.com/callback")

		req := httptest.NewRequest(
			http.MethodPost,
			"/clients",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		recorder := httptest.NewRecorder()
		h.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.True(t, registrationService.called)
	})
}
