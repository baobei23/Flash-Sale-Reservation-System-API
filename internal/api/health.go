package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *Application) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "OK"})
}
