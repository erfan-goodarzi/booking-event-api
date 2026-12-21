package middlewares

import (
	"net/http"
	"strings"

	"github.com/erfan-goodarzi/booking-event-api/internal/api"
	"github.com/erfan-goodarzi/booking-event-api/pkg/auth"
	"github.com/gin-gonic/gin"
)

func Authenticate(jwtSecret string, response *api.APIResponse) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")

		if token == "" {
			response.RespondAuthError(c, http.StatusUnauthorized, "UNAUTHORIZED")
			return
		}

		id, err := auth.VerifyToken(jwtSecret, token)

		if err != nil {
			response.RespondAuthError(c, http.StatusUnauthorized, "UNAUTHORIZED")
			return
		}

		c.Set("userId", id)
		c.Next()
	}
}
