package api

import (
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/gin-gonic/gin"
)

const userContextKey = "user"

func setUserInContext(c *gin.Context, user *repository.User) {
	c.Set(userContextKey, user)
}

func getUserFromContext(c *gin.Context) (*repository.User, bool) {
	value, exists := c.Get(userContextKey)
	if !exists {
		return nil, false
	}

	user, ok := value.(*repository.User)
	return user, ok
}
