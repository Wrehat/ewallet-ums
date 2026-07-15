package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Wrehat/ewallet-ums/internal/domain"
	jwtutil "github.com/Wrehat/ewallet-ums/pkg/jwtUtil"
	"github.com/Wrehat/ewallet-ums/pkg/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func AuthMiddleware(repo domain.UserRepository, jwtSecret []byte, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Warn("authorization header is empty")
			response.JSON(c, http.StatusUnauthorized, "authorization header is required", nil)
			c.Abort()
			return
		}

		tokenString := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		claims, err := jwtutil.ValidateAccessToken(tokenString, jwtSecret)
		if err != nil {
			log.Warn("failed to validate jwt token", zap.Error(err))
			response.JSON(c, http.StatusUnauthorized, "invalid or expired token", nil)
			c.Abort()
			return
		}

		_, err = repo.GetUserSessionByToken(c.Request.Context(), tokenString)
		if err != nil {
			if errors.Is(err, domain.ErrRecordNotFound) {
				log.Warn("session not found (user logged out)", zap.Error(err))
				response.JSON(c, http.StatusUnauthorized, "session is invalid or logged out", nil)
			} else {
				log.Error("failed to query session from DB", zap.Error(err))
				response.JSON(c, http.StatusInternalServerError, "internal server error", nil)
			}
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("token", tokenString)
		c.Next()

	}
}
