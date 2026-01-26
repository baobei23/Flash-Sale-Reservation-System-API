package api

import (
	"net/http"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/gin-gonic/gin"
)

type createItemPayload struct {
	Name        string  `json:"name" binding:"required,min=3"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"required,gte=0"`
}

// CreateItem
//
//	@Summary		Create a new item
//	@Description	Create a new item (admin only)
//	@Tags			items
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		createItemPayload	true	"Item payload"
//	@Success		201		{object}	repository.Item
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		403		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/items [post]
func (app *Application) CreateItem(c *gin.Context) {
	var payload createItemPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item := &repository.Item{
		Name:        payload.Name,
		Description: payload.Description,
		Price:       payload.Price,
		Stock:       payload.Stock,
	}

	if err := app.Services.Items.Create(c.Request.Context(), item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// ListItems
//
//	@Summary		List items
//	@Description	List all items
//	@Tags			items
//	@Produce		json
//	@Success		200	{array}		repository.Item
//	@Failure		500	{object}	error
//	@Router			/items [get]
func (app *Application) ListItems(c *gin.Context) {
	items, err := app.Services.Items.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

// GetItem
//
//	@Summary		Get item detail
//	@Description	Get item detail by ID
//	@Tags			items
//	@Produce		json
//	@Param			id	path		int	true	"Item ID"
//	@Success		200	{object}	repository.Item
//	@Failure		400	{object}	error
//	@Failure		404	{object}	error
//	@Failure		500	{object}	error
//	@Router			/items/{id} [get]
func (app *Application) GetItem(c *gin.Context) {
	itemID, err := parseIDParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := app.Services.Items.GetByID(c.Request.Context(), itemID)
	if err != nil {
		switch err {
		case repository.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, item)
}
