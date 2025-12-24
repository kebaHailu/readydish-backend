package rest

import (
	"net/http"
	"strconv"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/service"
	"readydish-backend/platform/logger"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
	logger       *logger.Logger
}

func NewOrderHandler(orderService *service.OrderService, appLogger *logger.Logger) *OrderHandler {
	return &OrderHandler{orderService: orderService, logger: appLogger}
}

func (h *OrderHandler) PlaceOrder(c *gin.Context) {
	userID := c.GetString("userID")

	var req dto.PlaceOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: PlaceOrder validation failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: PlaceOrder - UserID: %s, ItemsCount: %d", userID, len(req.Items))
	order, err := h.orderService.PlaceOrder(c.Request.Context(), userID, &req)
	if err != nil {
		if err.Error() == "cart is empty" {
			h.logger.Errorf("Handler Error: PlaceOrder - Cart is empty - UserID: %s", userID)
			c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", map[string]string{
				"items": err.Error(),
			}))
			return
		}
		if err.Error() == "invalid zip code format" || err.Error() == "invalid phone number format" {
			h.logger.Errorf("Handler Error: PlaceOrder - Invalid address - UserID: %s, Error: %v", userID, err)
			c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", map[string]string{
				"deliveryAddress": err.Error(),
			}))
			return
		}
		h.logger.Errorf("Handler Error: PlaceOrder failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: PlaceOrder completed - OrderID: %s, UserID: %s, TotalAmount: %.2f", order.ID, userID, order.TotalAmount)
	c.JSON(http.StatusCreated, dto.NewSuccessResponse(gin.H{"order": order}, ""))
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userID := c.GetString("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	h.logger.Infof("Handler Request: GetMyOrders - UserID: %s, Page: %d, Limit: %d, Status: %s", userID, page, limit, status)
	orders, err := h.orderService.GetUserOrders(c.Request.Context(), userID, page, limit, statusPtr)
	if err != nil {
		h.logger.Errorf("Handler Error: GetMyOrders failed - UserID: %s, Error: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: GetMyOrders completed - UserID: %s, Found %d orders", userID, len(orders.Orders))
	c.JSON(http.StatusOK, dto.NewSuccessResponse(orders, ""))
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderID := c.Param("id")
	userID := c.GetString("userID")
	userRole := c.GetString("userRole")
	isAdmin := userRole == "admin"

	h.logger.Infof("Handler Request: GetOrder - OrderID: %s, UserID: %s, IsAdmin: %v", orderID, userID, isAdmin)
	order, err := h.orderService.GetOrder(c.Request.Context(), orderID, userID, isAdmin)
	if err != nil {
		if err.Error() == "order not found" {
			h.logger.Errorf("Handler Error: GetOrder - Order not found - OrderID: %s", orderID)
			c.JSON(http.StatusNotFound, dto.NewErrorResponse("Order not found", nil))
			return
		}
		if err.Error() == "you don't have permission to view this order" {
			h.logger.Errorf("Handler Error: GetOrder - Permission denied - OrderID: %s, UserID: %s", orderID, userID)
			c.JSON(http.StatusForbidden, dto.NewErrorResponse(err.Error(), nil))
			return
		}
		h.logger.Errorf("Handler Error: GetOrder failed - OrderID: %s, Error: %v", orderID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: GetOrder completed - OrderID: %s, UserID: %s", orderID, userID)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{"order": order}, ""))
}

func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	userID := c.Query("userId")

	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}
	var userIDPtr *string
	if userID != "" {
		userIDPtr = &userID
	}

	adminID := c.GetString("userID")
	h.logger.Infof("Handler Request: GetAllOrders (Admin) - AdminID: %s, Page: %d, Limit: %d, Status: %s, FilterUserID: %s", adminID, page, limit, status, userID)
	orders, err := h.orderService.GetAllOrders(c.Request.Context(), page, limit, statusPtr, userIDPtr)
	if err != nil {
		h.logger.Errorf("Handler Error: GetAllOrders failed - AdminID: %s, Error: %v", adminID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: GetAllOrders completed - AdminID: %s, Found %d orders", adminID, len(orders.Orders))
	c.JSON(http.StatusOK, dto.NewSuccessResponse(orders, ""))
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	orderID := c.Param("id")
	adminID := c.GetString("userID")

	var req dto.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: UpdateOrderStatus validation failed - OrderID: %s, AdminID: %s, Error: %v", orderID, adminID, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: UpdateOrderStatus - OrderID: %s, AdminID: %s, NewStatus: %s", orderID, adminID, req.Status)
	order, err := h.orderService.UpdateOrderStatus(c.Request.Context(), orderID, req.Status)
	if err != nil {
		if err.Error() == "invalid order status" {
			h.logger.Errorf("Handler Error: UpdateOrderStatus - Invalid status - OrderID: %s, Status: %s", orderID, req.Status)
			c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid order status", nil))
			return
		}
		if err.Error() == "order not found" {
			h.logger.Errorf("Handler Error: UpdateOrderStatus - Order not found - OrderID: %s", orderID)
			c.JSON(http.StatusNotFound, dto.NewErrorResponse("Order not found", nil))
			return
		}
		h.logger.Errorf("Handler Error: UpdateOrderStatus failed - OrderID: %s, Error: %v", orderID, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: UpdateOrderStatus completed - OrderID: %s, OldStatus: %s, NewStatus: %s, AdminID: %s", orderID, order.Status, req.Status, adminID)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{
		"order":   order,
		"message": "Order status updated successfully",
	}, ""))
}
