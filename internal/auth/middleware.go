package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const principalContextKey = "auth.principal"

// RequireAuth is gin middleware that resolves the session (from the
// __host-session cookie or an Authorization: Bearer token) into a Principal and
// stores it on the context. Requests without a valid session get a 401.
func RequireAuth(service *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
			if cookie, err := c.Cookie("__host-session"); err == nil {
				token = cookie
			}
		}

		principal, err := service.Authenticate(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			return
		}

		c.Set(principalContextKey, principal)
		c.Next()
	}
}

// RequireSuperAdmin must run after RequireAuth: it 403s any principal that
// isn't a platform SuperAdmin.
func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := CurrentPrincipal(c)
		if !ok || !principal.IsSuperAdmin() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "forbidden"})
			return
		}
		c.Next()
	}
}

// CurrentPrincipal returns the authenticated principal set by RequireAuth.
func CurrentPrincipal(c *gin.Context) (*Principal, bool) {
	value, ok := c.Get(principalContextKey)
	if !ok {
		return nil, false
	}
	principal, ok := value.(*Principal)
	return principal, ok
}

func bearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if token, ok := strings.CutPrefix(header, "Bearer "); ok {
		return strings.TrimSpace(token)
	}
	return ""
}
