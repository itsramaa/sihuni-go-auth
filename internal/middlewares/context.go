package middlewares

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

type userContextKey struct{}

func InjectUserContext(c *gin.Context) context.Context {
	user, ok := c.Get("user")
	if !ok {
		return c.Request.Context()
	}
	userMap, ok := user.(map[string]string)
	if !ok {
		return c.Request.Context()
	}
	return context.WithValue(c.Request.Context(), userContextKey{}, userMap)
}

func GetUserFromContext(ctx context.Context) (map[string]string, bool) {
	user, ok := ctx.Value(userContextKey{}).(map[string]string)
	return user, ok
}

func ExtractClaim(claims jwt.MapClaims, key string) string {
	val, _ := claims[key].(string)
	return val
}
