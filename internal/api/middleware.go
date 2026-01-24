package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *Application) RateLimiterMiddleware() gin.HandlerFunc {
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
