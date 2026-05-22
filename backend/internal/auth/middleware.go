package auth

import (
	"strings"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/httputil"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserID = "userID"
	ContextRole   = "role"
)

func Middleware(s *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// oapi-codegen sets BearerAuthScopes (even as []) on protected operations only.
		if _, exists := c.Get(api.BearerAuthScopes); !exists {
			c.Next()
			return
		}

		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			httputil.Unauthorized(c, "")
			c.Abort()
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := s.ParseAccess(token)
		if err != nil {
			httputil.Unauthorized(c, "")
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, string(claims.Role))
		c.Next()
	}
}

func UserID(c *gin.Context) (string, bool) {
	v, ok := c.Get(ContextUserID)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func RoleFromContext(c *gin.Context) (Role, bool) {
	v, ok := c.Get(ContextRole)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return Role(s), ok
}

func RequireRole(c *gin.Context, role Role) bool {
	r, ok := RoleFromContext(c)
	if !ok || r != role {
		httputil.Forbidden(c, "")
		return false
	}
	return true
}
