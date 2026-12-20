package csrf

import (
	"net/http"

	"github.com/gin-gonic/gin"

	authsession "github.com/vinylhousegarage/idpproxy/internal/auth/session"
)

const (
	headerName = "X-CSRF-Token"
	formName   = "csrf_token"
)

func RequireCSRF(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(secret) < minSecretBytes {
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{"error": "server not ready"},
			)

			return
		}

		cookie, err := c.Request.Cookie(authsession.SessionCookieName)
		if err != nil || cookie == nil || cookie.Value == "" {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{"error": "invalid CSRF token"},
			)

			return
		}

		token := c.GetHeader(headerName)
		if token == "" {
			token = c.PostForm(formName)
		}

		if token == "" {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{"error": "invalid CSRF token"},
			)

			return
		}

		if err := ValidateToken(secret, cookie.Value, token); err != nil {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{"error": "invalid CSRF token"},
			)

			return
		}

		c.Next()
	}
}
