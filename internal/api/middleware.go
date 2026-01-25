package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func (app *Application) authTokenMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header is missing"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header is malformed"})
			return
		}

		token := parts[1]
		jwtToken, err := app.Authenticator.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		claims, ok := jwtToken.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		sub, err := strconv.ParseInt(fmt.Sprintf("%.0f", claims["sub"]), 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
			return
		}
		userID := int64(sub)

		// ctx := c.Request.Context()
		// user, err := app.Repository.User.GetByID(ctx, sub)
		// if err != nil {
		// 	c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		// 	c.Abort()
		// 	return
		// }

		// c.Set("user", user)
		c.Set("userID", userID)

		c.Next()
	}
}

func (app *Application) rateLimiterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if app.Config.RateLimiter.Enabled {
			allow, retryAfter := app.RateLimiter.Allow(c.ClientIP())
			if !allow {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded", "retry_after": retryAfter.String()})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
