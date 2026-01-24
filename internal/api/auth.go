package api

import (
	"net/http"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type authPayload struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// Register
//
//	@Summary		Register a new user
//	@Description	Register a new user with email and password
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		authPayload	true	"Register payload"
//	@Success		201		{string}	string		"user created successfully"
//	@Failure		409		{object}	error
//	@Failure		500		{object}	error
//	@Router			/auth/register [post]
func (app *Application) Register(c *gin.Context) {
	var payload authPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	user := &repository.User{
		Email:    payload.Email,
		Password: hashedPassword,
	}

	ctx := c.Request.Context()

	err = app.Repository.User.Create(ctx, user)
	if err != nil {
		switch err {
		case repository.ErrDuplicateEmail:
			c.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}
