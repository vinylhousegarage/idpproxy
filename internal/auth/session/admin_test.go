package session

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequireAdmin(t *testing.T) {
	t.Run("allows the configured admin", func(t *testing.T) {
		nextCalled := false

		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set(ContextUserIDKey, "admin-123")
			c.Next()
		})
		router.Use(RequireAdmin("admin-123"))
		router.POST("/clients", func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusNoContent)
		})

		req := httptest.NewRequest(http.MethodPost, "/clients", nil)
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusNoContent, recorder.Code)
		require.True(t, nextCalled)
	})

	t.Run("rejects a non-admin user", func(t *testing.T) {
		nextCalled := false

		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set(ContextUserIDKey, "user-123")
			c.Next()
		})
		router.Use(RequireAdmin("admin-123"))
		router.POST("/clients", func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusNoContent)
		})

		req := httptest.NewRequest(http.MethodPost, "/clients", nil)
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, nextCalled)
	})

	t.Run("rejects a request without a user ID", func(t *testing.T) {
		nextCalled := false

		router := gin.New()
		router.Use(RequireAdmin("admin-123"))
		router.POST("/clients", func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusNoContent)
		})

		req := httptest.NewRequest(http.MethodPost, "/clients", nil)
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.False(t, nextCalled)
	})

	t.Run("rejects requests when admin UID is empty", func(t *testing.T) {
		nextCalled := false

		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set(ContextUserIDKey, "admin-123")
			c.Next()
		})
		router.Use(RequireAdmin(""))
		router.POST("/clients", func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusNoContent)
		})

		req := httptest.NewRequest(http.MethodPost, "/clients", nil)
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.False(t, nextCalled)
	})
}
