package api

import (
	"net/http"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/gin-gonic/gin"
)

type reserveItemPayload struct {
	ItemID   int64 `json:"item_id" binding:"required,gt=0"`
	Quantity int   `json:"quantity" binding:"required,gt=0"`
}

// ReserveItem
//
//	@Summary		Reserve an item
//	@Description	Reserve item with limited stock
//	@Tags			reservations
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		reserveItemPayload	true	"Reservation payload"
//	@Success		201		{object}	repository.Reservation
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		409		{object}	error
//	@Failure		429		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/reservations [post]
func (app *Application) ReserveItem(c *gin.Context) {
	user, ok := getUserFromContext(c)
	if !ok || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing user context"})
		return
	}

	var payload reserveItemPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reservation, err := app.Services.Reservations.Reserve(c.Request.Context(), user.ID, payload.ItemID, payload.Quantity)
	if err != nil {
		switch err {
		case repository.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		case repository.ErrInsufficientStock:
			c.JSON(http.StatusConflict, gin.H{"error": "insufficient stock"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, reservation)
}

// CheckoutReservation
//
//	@Summary		Checkout reservation
//	@Description	Checkout a reservation that is still valid
//	@Tags			reservations
//	@Produce		json
//	@Param			id	path		int	true	"Reservation ID"
//	@Success		200	{object}	repository.Reservation
//	@Failure		400	{object}	error
//	@Failure		401	{object}	error
//	@Failure		404	{object}	error
//	@Failure		409	{object}	error
//	@Failure		500	{object}	error
//	@Security		ApiKeyAuth
//	@Router			/reservations/{id}/checkout [post]
func (app *Application) CheckoutReservation(c *gin.Context) {
	user, ok := getUserFromContext(c)
	if !ok || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing user context"})
		return
	}

	reservationID, err := parseIDParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reservation, err := app.Services.Reservations.Checkout(c.Request.Context(), reservationID, user.ID)
	if err != nil {
		switch err {
		case repository.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "reservation not found"})
		case repository.ErrReservationExpired:
			c.JSON(http.StatusConflict, gin.H{"error": "reservation expired"})
		case repository.ErrReservationNotReserved:
			c.JSON(http.StatusConflict, gin.H{"error": "reservation is not reserved"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, reservation)
}

// ListReservations
//
//	@Summary		List reservations
//	@Description	List reservations for user, or all for admin
//	@Tags			reservations
//	@Produce		json
//	@Success		200	{array}		repository.Reservation
//	@Failure		401	{object}	error
//	@Failure		500	{object}	error
//	@Security		ApiKeyAuth
//	@Router			/reservations [get]
func (app *Application) ListReservations(c *gin.Context) {
	user, ok := getUserFromContext(c)
	if !ok || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing user context"})
		return
	}

	var (
		reservations []repository.Reservation
		err          error
	)

	if user.Role.Name == "admin" {
		reservations, err = app.Services.Reservations.ListAll(c.Request.Context())
	} else {
		reservations, err = app.Services.Reservations.ListByUser(c.Request.Context(), user.ID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reservations)
}
