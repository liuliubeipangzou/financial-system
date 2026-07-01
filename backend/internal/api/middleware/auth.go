package middleware

import (
	"strings"

	"financial-system/backend/internal/config"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/pkg/response"
	"financial-system/backend/internal/pkg/security"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserID = "user_id"
	ContextRoles  = "roles"
)

func Auth(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}
		claims, err := security.ParseJWT(cfg.JWTSecret, strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRoles, claims.Roles)
		c.Next()
	}
}

func RequireRoles(allowed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := c.Get(ContextRoles)
		if !ok {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}
		roles, _ := raw.([]string)
		for _, role := range roles {
			for _, allow := range allowed {
				if role == allow {
					c.Next()
					return
				}
			}
		}
		response.Error(c, apperror.ErrForbidden)
		c.Abort()
	}
}

func UserID(c *gin.Context) *uint64 {
	raw, ok := c.Get(ContextUserID)
	if !ok {
		return nil
	}
	id, ok := raw.(uint64)
	if !ok {
		return nil
	}
	return &id
}
