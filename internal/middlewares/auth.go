package middlewares

import (
	"net/http"
	"strings"

	"github.com/erfan-goodarzi/booking-event-api/internal/api"
	"github.com/erfan-goodarzi/booking-event-api/internal/config"
	"github.com/erfan-goodarzi/booking-event-api/pkg/apiUtils"
	"github.com/gin-gonic/gin"
)

var response api.APIResponse

func Authenticate(c *gin.Context) {
	auth := c.GetHeader("Authorization")
	token := strings.TrimPrefix(auth, "Bearer ")

	if token == "" {
		response.RespondAuthError(c, http.StatusUnauthorized, "UNAUTHORIZED")
		return
	}

	id, err := apiUtils.VerifyToken(config.Load().JWTSecret, token)

	if err != nil {
		response.RespondAuthError(c, http.StatusUnauthorized, "UNAUTHORIZED")
		return
	}

	c.Set("userId", id)
	c.Next()
}
