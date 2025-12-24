package service

import (
	"context"
	"errors"
	"math"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/constants/model"
	"readydish-backend/pkgs/utils"
)

type OrderService struct {
	orderPersistence OrderPersistenceInterface
	dishPersistence  DishPersistenceInterface
	cartPersistence  CartPersistenceInterface
}

type OrderPersistenceInterface interface {
	Create(ctx context.Context, order *model.Order) error
	CreateOrderItem(ctx context.Context, item *model.OrderItem) error
	GetByID(ctx context.Context, id string) (*model.Order, error)
	GetOrderItems(ctx context.Context, orderID string) ([]model.OrderItem, error)
	GetByUserID(ctx context.Context, userID string, page, limit int, status *string) ([]model.Order, int, error)
	GetAll(ctx context.Context, page, limit int, status *string, userID *string) ([]model.Order, int, error)
	UpdateStatus(ctx context.Context, orderID string, status model.OrderStatus) error
}

func NewOrderService(orderPersistence OrderPersistenceInterface, dishPersistence DishPersistenceInterface, cartPersistence CartPersistenceInterface) *OrderService {
	return &OrderService{
		orderPersistence: orderPersistence,
		dishPersistence:  dishPersistence,
		cartPersistence:  cartPersistence,
	}
}

func (s *OrderService) PlaceOrder(ctx context.Context, userID string, req *dto.PlaceOrderRequest) (*dto.OrderResponse, error) {
	// Validate address
	if !utils.ValidateZipCode(req.DeliveryAddress.ZipCode) {
		return nil, errors.New("invalid zip code format")
	}
	if !utils.ValidatePhoneNumber(req.DeliveryAddress.PhoneNumber) {
		return nil, errors.New("invalid phone number format")
	}

	// Validate items and calculate total
	totalAmount := 0.0
	orderItems := make([]model.OrderItem, 0)

	for _, item := range req.Items {
		dish, err := s.dishPersistence.GetByID(ctx, item.DishID)
		if err != nil {
			return nil, err
		}
		if dish == nil {
			return nil, errors.New("dish not found: " + item.DishID)
		}
		if !dish.IsAvailable {
			return nil, errors.New("dish not available: " + item.DishID)
		}

		itemTotal := dish.Price * float64(item.Quantity)
		totalAmount += itemTotal

		orderItems = append(orderItems, model.OrderItem{
			DishID:   dish.ID,
			DishName: dish.Name,
			Quantity: item.Quantity,
			Price:    dish.Price,
		})
	}

	if len(orderItems) == 0 {
		return nil, errors.New("cart is empty")
	}

	// Create order
	order := &model.Order{
		UserID:      userID,
		TotalAmount: totalAmount,
		Status:      model.OrderStatusPlaced,
		DeliveryAddress: model.DeliveryAddress{
			Street:      req.DeliveryAddress.Street,
			City:        req.DeliveryAddress.City,
			State:       req.DeliveryAddress.State,
			ZipCode:     req.DeliveryAddress.ZipCode,
			PhoneNumber: req.DeliveryAddress.PhoneNumber,
		},
	}

	if err := s.orderPersistence.Create(ctx, order); err != nil {
		return nil, err
	}

	// Create order items
	for i := range orderItems {
		orderItems[i].OrderID = order.ID
		if err := s.orderPersistence.CreateOrderItem(ctx, &orderItems[i]); err != nil {
			return nil, err
		}
	}

	// Clear cart
	if err := s.cartPersistence.ClearCart(ctx, userID); err != nil {
		// Log error but don't fail the order
	}

	return s.toOrderResponse(ctx, order, orderItems)
}

func (s *OrderService) GetOrder(ctx context.Context, orderID, userID string, isAdmin bool) (*dto.OrderResponse, error) {
	order, err := s.orderPersistence.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}

	// Check authorization
	if !isAdmin && order.UserID != userID {
		return nil, errors.New("you don't have permission to view this order")
	}

	items, err := s.orderPersistence.GetOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}

	return s.toOrderResponse(ctx, order, items)
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID string, page, limit int, status *string) (*dto.OrderListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	orders, total, err := s.orderPersistence.GetByUserID(ctx, userID, page, limit, status)
	if err != nil {
		return nil, err
	}

	orderResponses := make([]dto.OrderResponse, 0)
	for _, order := range orders {
		items, err := s.orderPersistence.GetOrderItems(ctx, order.ID)
		if err != nil {
			return nil, err
		}

		orderResp, err := s.toOrderResponse(ctx, &order, items)
		if err != nil {
			return nil, err
		}
		orderResponses = append(orderResponses, *orderResp)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.OrderListResponse{
		Orders: orderResponses,
		Meta: dto.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *OrderService) GetAllOrders(ctx context.Context, page, limit int, status *string, userID *string) (*dto.OrderListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	orders, total, err := s.orderPersistence.GetAll(ctx, page, limit, status, userID)
	if err != nil {
		return nil, err
	}

	orderResponses := make([]dto.OrderResponse, 0)
	for _, order := range orders {
		items, err := s.orderPersistence.GetOrderItems(ctx, order.ID)
		if err != nil {
			return nil, err
		}

		orderResp, err := s.toOrderResponse(ctx, &order, items)
		if err != nil {
			return nil, err
		}
		orderResponses = append(orderResponses, *orderResp)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.OrderListResponse{
		Orders: orderResponses,
		Meta: dto.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID string, status string) (*dto.OrderResponse, error) {
	if !utils.ValidateOrderStatus(status) {
		return nil, errors.New("invalid order status")
	}

	orderStatus := model.OrderStatus(status)
	if err := s.orderPersistence.UpdateStatus(ctx, orderID, orderStatus); err != nil {
		return nil, err
	}

	order, err := s.orderPersistence.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}

	items, err := s.orderPersistence.GetOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}

	return s.toOrderResponse(ctx, order, items)
}

func (s *OrderService) toOrderResponse(ctx context.Context, order *model.Order, items []model.OrderItem) (*dto.OrderResponse, error) {
	itemResponses := make([]dto.OrderItemResponse, len(items))
	for i, item := range items {
		itemResponses[i] = dto.OrderItemResponse{
			DishID:   item.DishID,
			DishName: item.DishName,
			Quantity: item.Quantity,
			Price:    item.Price,
		}
	}

	return &dto.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		Items:       itemResponses,
		TotalAmount: order.TotalAmount,
		Status:      string(order.Status),
		DeliveryAddress: dto.DeliveryAddressResponse{
			Street:      order.DeliveryAddress.Street,
			City:        order.DeliveryAddress.City,
			State:       order.DeliveryAddress.State,
			ZipCode:     order.DeliveryAddress.ZipCode,
			PhoneNumber: order.DeliveryAddress.PhoneNumber,
		},
		CreatedAt: order.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: order.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}
