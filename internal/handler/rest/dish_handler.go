package rest

import (
	"net/http"
	"strconv"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/service"
	"readydish-backend/platform/logger"

	"github.com/gin-gonic/gin"
)

type DishHandler struct {
	dishService *service.DishService
	logger      *logger.Logger
}

func NewDishHandler(dishService *service.DishService, appLogger *logger.Logger) *DishHandler {
	return &DishHandler{dishService: dishService, logger: appLogger}
}

func (h *DishHandler) GetDishes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	var minPrice, maxPrice *float64
	if minPriceStr := c.Query("minPrice"); minPriceStr != "" {
		if val, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
			minPrice = &val
		}
	}
	if maxPriceStr := c.Query("maxPrice"); maxPriceStr != "" {
		if val, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
			maxPrice = &val
		}
	}

	var isAvailable *bool
	if isAvailableStr := c.Query("isAvailable"); isAvailableStr != "" {
		if val, err := strconv.ParseBool(isAvailableStr); err == nil {
			isAvailable = &val
		}
	}

	h.logger.Infof("Handler Request: GetDishes - Page: %d, Limit: %d, Search: %s", page, limit, search)
	result, err := h.dishService.GetDishes(c.Request.Context(), page, limit, search, minPrice, maxPrice, isAvailable)
	if err != nil {
		h.logger.Errorf("Handler Error: GetDishes failed - Page: %d, Limit: %d, Error: %v", page, limit, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: GetDishes completed - Found %d dishes", len(result.Dishes))
	c.JSON(http.StatusOK, dto.NewSuccessResponse(result, ""))
}

func (h *DishHandler) GetDish(c *gin.Context) {
	id := c.Param("id")

	h.logger.Infof("Handler Request: GetDish - ID: %s", id)
	dish, err := h.dishService.GetDish(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "dish not found" {
			h.logger.Errorf("Handler Error: GetDish - Dish not found - ID: %s", id)
			c.JSON(http.StatusNotFound, dto.NewErrorResponse("Dish not found", nil))
			return
		}
		h.logger.Errorf("Handler Error: GetDish failed - ID: %s, Error: %v", id, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: GetDish completed - ID: %s, Name: %s", id, dish.Name)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{"dish": dish}, ""))
}

func (h *DishHandler) CreateDish(c *gin.Context) {
	var req dto.CreateDishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: CreateDish validation failed - Error: %v", err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: CreateDish - Name: %s, Price: %.2f", req.Name, req.Price)
	dish, err := h.dishService.CreateDish(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Handler Error: CreateDish failed - Name: %s, Error: %v", req.Name, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: CreateDish completed - ID: %s, Name: %s", dish.ID, dish.Name)
	c.JSON(http.StatusCreated, dto.NewSuccessResponse(gin.H{"dish": dish}, ""))
}

func (h *DishHandler) UpdateDish(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateDishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: UpdateDish validation failed - ID: %s, Error: %v", id, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: UpdateDish - ID: %s, Name: %s", id, req.Name)
	dish, err := h.dishService.UpdateDish(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "dish not found" {
			h.logger.Errorf("Handler Error: UpdateDish - Dish not found - ID: %s", id)
			c.JSON(http.StatusNotFound, dto.NewErrorResponse("Dish not found", nil))
			return
		}
		h.logger.Errorf("Handler Error: UpdateDish failed - ID: %s, Error: %v", id, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: UpdateDish completed - ID: %s, Name: %s", id, dish.Name)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{"dish": dish}, ""))
}

func (h *DishHandler) DeleteDish(c *gin.Context) {
	id := c.Param("id")

	h.logger.Infof("Handler Request: DeleteDish - ID: %s", id)
	err := h.dishService.DeleteDish(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "dish not found" {
			h.logger.Errorf("Handler Error: DeleteDish - Dish not found - ID: %s", id)
			c.JSON(http.StatusNotFound, dto.NewErrorResponse("Dish not found", nil))
			return
		}
		h.logger.Errorf("Handler Error: DeleteDish failed - ID: %s, Error: %v", id, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: DeleteDish completed - ID: %s", id)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{
		"message": "Dish deleted successfully",
	}, ""))
}
