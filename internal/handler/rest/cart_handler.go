package rest

import (
	"net/http"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/service"
	"readydish-backend/platform/logger"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	cartService *service.CartService
	logger      *logger.Logger
}

func NewCartHandler(cartService *service.CartService, appLogger *logger.Logger) *CartHandler {
	return &CartHandler{cartService: cartService, logger: appLogger}
}

func (h *CartHandler) GetCart(c *gin.Context) {
	userID := c.GetString("userID")

	h.logger.Infof("Handler Request: GetCart - UserID: %s", userID)
	cart, err := h.cartService.GetCart(c.Request.Context(), userID)
	if err != nil {
		h.logger.Errorf("Handler Error: GetCart failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: GetCart completed - UserID: %s, TotalItems: %d, TotalPrice: %.2f", userID, cart.TotalItems, cart.TotalPrice)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{"cart": cart}, ""))
}

func (h *CartHandler) UpdateCart(c *gin.Context) {
	userID := c.GetString("userID")

	var req dto.UpdateCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: UpdateCart validation failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: UpdateCart - UserID: %s, ItemsCount: %d", userID, len(req.Items))
	cart, err := h.cartService.UpdateCart(c.Request.Context(), userID, &req)
	if err != nil {
		if err.Error() == "dish not found" || err.Error() == "dish not available" {
			h.logger.Errorf("Handler Error: UpdateCart - Invalid items - UserID: %s, Error: %v", userID, err)
			c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid cart items", map[string]string{
				"items": err.Error(),
			}))
			return
		}
		h.logger.Errorf("Handler Error: UpdateCart failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: UpdateCart completed - UserID: %s, TotalItems: %d, TotalPrice: %.2f", userID, cart.TotalItems, cart.TotalPrice)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{"cart": cart}, ""))
}

func (h *CartHandler) ClearCart(c *gin.Context) {
	userID := c.GetString("userID")

	h.logger.Infof("Handler Request: ClearCart - UserID: %s", userID)
	if err := h.cartService.ClearCart(c.Request.Context(), userID); err != nil {
		h.logger.Errorf("Handler Error: ClearCart failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: ClearCart completed - UserID: %s", userID)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{
		"message": "Cart cleared successfully",
	}, ""))
}
