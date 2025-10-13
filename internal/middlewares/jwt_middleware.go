package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

type JWTAuthMiddleware struct {
	secret string
}

func NewJWTAuthMiddleware(secret string) *JWTAuthMiddleware {
	return &JWTAuthMiddleware{secret: secret}
}

func (m *JWTAuthMiddleware) VerifyJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Authorization header is required"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(m.secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid token"})
			return
		}

		claims, _ := token.Claims.(jwt.MapClaims)
		user := map[string]string{
			"id":          ExtractClaim(claims, "sub"),
			"email":       ExtractClaim(claims, "email"),
			"role":        ExtractClaim(claims, "role"),
			"username":    ExtractClaim(claims, "username"),
			"merchant_id": ExtractClaim(claims, "merchant_id"),
			"tenant_id":   ExtractClaim(claims, "tenant_id"),
		}

		ctx := context.WithValue(c.Request.Context(), userContextKey{}, user)
		c.Request = c.Request.WithContext(ctx)
		c.Set("user", user)
		c.Next()
	}
}

func (m *JWTAuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]struct{})
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(c *gin.Context) {
		user, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "user context not found"})
			return
		}
		u, _ := user.(map[string]string)
		if _, allowed := roleSet[u["role"]]; !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "access denied"})
			return
		}
		c.Next()
	}
}
