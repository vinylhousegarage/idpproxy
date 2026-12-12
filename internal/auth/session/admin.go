package session

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireAdmin(adminUID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if adminUID == "" {
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{"error": "server not ready"},
			)

			return
		}

		userID, ok := c.Get(ContextUserIDKey)
		if !ok || userID != adminUID {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{"error": "forbidden"},
			)

			return
		}

		c.Next()
	}
}
