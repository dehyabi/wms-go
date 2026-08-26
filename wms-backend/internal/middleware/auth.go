package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	jwtv5 "github.com/golang-jwt/jwt/v5"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/infra/jwt"
)

const (
	UserIDKey = "user_id"
	EmailKey  = "user_email"
	RoleKey   = "user_role"
)

func Auth(jm *jwt.Manager, log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			abortErr(c, apperr.ErrUnauthorized)
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			abortErr(c, apperr.New(http.StatusUnauthorized, "INVALID_AUTH_HEADER", "Authorization header must be 'Bearer <token>'"))
			return
		}
		claims, err := jm.Parse(parts[1], jwt.KindAccess)
		if err != nil {
			log.Debug().Err(err).Msg("token parse failed")
			if errors.Is(err, jwtv5.ErrTokenExpired) {
				abortErr(c, apperr.New(http.StatusUnauthorized, "TOKEN_EXPIRED", "Access token expired"))
				return
			}
			abortErr(c, apperr.New(http.StatusUnauthorized, "INVALID_TOKEN", "Invalid access token"))
			return
		}
		c.Set(UserIDKey, claims.UserID)
		c.Set(EmailKey, claims.Email)
		c.Set(RoleKey, claims.Role)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(RoleKey)
		for _, r := range roles {
			if role == r {
				c.Next()
				return
			}
		}
		abortErr(c, apperr.ErrForbidden)
	}
}

func abortErr(c *gin.Context, e *apperr.Error) {
	c.AbortWithStatusJSON(e.Status, gin.H{
		"code":       e.Code,
		"message":    e.Message,
		"detail":     e.Detail,
		"request_id": c.GetString(RequestIDKey),
	})
}
