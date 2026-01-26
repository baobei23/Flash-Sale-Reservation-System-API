package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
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

		roleName, _ := claims["role"].(string)
		roleLevelFloat, _ := claims["role_level"].(float64)
		roleLevel := int(roleLevelFloat)

		user := &repository.User{
			ID: userID,
			Role: repository.Role{
				Name:  roleName,
				Level: roleLevel,
			},
		}

		c.Set("userID", userID)
		setUserInContext(c, user)

		c.Next()
	}
}

func (app *Application) requireRole(roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := getUserFromContext(c)
		if !ok || user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing user context"})
			return
		}

		if user.Role.Name != roleName {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		}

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

func (app *Application) reserveRateLimiterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if app.Config.ReserveLimiter.Enabled {
			allow, retryAfter := app.ReserveLimiter.Allow(c.ClientIP())
			if !allow {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded", "retry_after": retryAfter.String()})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
