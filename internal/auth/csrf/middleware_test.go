package csrf

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	authsession "github.com/vinylhousegarage/idpproxy/internal/auth/session"
)

func TestRequireCSRF(t *testing.T) {
	t.Parallel()

	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("accepts a valid CSRF token from form", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", token)
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusNoContent, recorder.Code)
		require.True(t, *nextCalled)
	})

	t.Run("accepts a valid CSRF token from header", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", "")
		req.Header.Set("X-CSRF-Token", token)
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusNoContent, recorder.Code)
		require.True(t, *nextCalled)
	})

	t.Run("returns 403 when CSRF token is missing", func(t *testing.T) {
		t.Parallel()

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", "")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("returns 403 when CSRF token is invalid", func(t *testing.T) {
		t.Parallel()

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", "invalid-token")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("returns 403 for a token from another session", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-456")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", token)
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("returns 403 when session cookie is missing", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("", token)
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("returns 403 when session cookie is empty", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("", token)
		req.AddCookie(&http.Cookie{
			Name:  authsession.SessionCookieName,
			Value: "",
			Path:  "/",
		})
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("rejects a CSRF token from query parameters", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", "")
		req.URL.RawQuery = url.Values{
			"csrf_token": {token},
		}.Encode()
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("rejects an invalid header token even with a valid form token", func(t *testing.T) {
		t.Parallel()

		token, err := GenerateToken(secret, "session-123")
		require.NoError(t, err)

		r, nextCalled := newCSRFRouter(secret)

		req := newCSRFRequest("session-123", token)
		req.Header.Set("X-CSRF-Token", "invalid-token")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, *nextCalled)
	})

	t.Run("returns 500 when secret is invalid", func(t *testing.T) {
		t.Parallel()

		r, nextCalled := newCSRFRouter(nil)

		req := newCSRFRequest("session-123", "dummy-token")
		recorder := httptest.NewRecorder()

		r.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.False(t, *nextCalled)
	})
}

func newCSRFRouter(secret []byte) (*gin.Engine, *bool) {
	nextCalled := false

	r := gin.New()

	r.POST(
		"/clients",
		RequireCSRF(secret),
		func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusNoContent)
		},
	)

	return r, &nextCalled
}

func newCSRFRequest(
	sessionID string,
	token string,
) *http.Request {
	form := url.Values{}

	if token != "" {
		form.Set("csrf_token", token)
	}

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
