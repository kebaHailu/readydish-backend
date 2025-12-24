package service

import (
	"context"
	"errors"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/constants/model"
)

type CartService struct {
	cartPersistence CartPersistenceInterface
	dishPersistence DishPersistenceInterface
}

type CartPersistenceInterface interface {
	GetCartItems(ctx context.Context, userID string) ([]model.CartItem, error)
	UpsertCartItem(ctx context.Context, item *model.CartItem) error
	DeleteCartItem(ctx context.Context, userID, dishID string) error
	ClearCart(ctx context.Context, userID string) error
	GetCartItem(ctx context.Context, userID, dishID string) (*model.CartItem, error)
}

func NewCartService(cartPersistence CartPersistenceInterface, dishPersistence DishPersistenceInterface) *CartService {
	return &CartService{
		cartPersistence: cartPersistence,
		dishPersistence: dishPersistence,
	}
}

func (s *CartService) GetCart(ctx context.Context, userID string) (*dto.CartResponse, error) {
	items, err := s.cartPersistence.GetCartItems(ctx, userID)
	if err != nil {
		return nil, err
	}

	cartItems := make([]dto.CartItemResponse, 0)
	totalPrice := 0.0
	totalItems := 0

	for _, item := range items {
		dish, err := s.dishPersistence.GetByID(ctx, item.DishID)
		if err != nil {
			return nil, err
		}
		if dish == nil || !dish.IsAvailable {
			continue // Skip unavailable dishes
		}

		cartItems = append(cartItems, dto.CartItemResponse{
			Dish: dto.DishResponse{
				ID:          dish.ID,
				Name:        dish.Name,
				Description: dish.Description,
				Price:       dish.Price,
				ImageURL:    dish.ImageURL,
				IsAvailable: dish.IsAvailable,
			},
			Quantity: item.Quantity,
		})

		totalPrice += dish.Price * float64(item.Quantity)
		totalItems += item.Quantity
	}

	return &dto.CartResponse{
		Items:      cartItems,
		TotalItems: totalItems,
		TotalPrice: totalPrice,
	}, nil
}

func (s *CartService) UpdateCart(ctx context.Context, userID string, req *dto.UpdateCartRequest) (*dto.CartResponse, error) {
	// Validate all dishes exist and are available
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
	}

	// Clear existing cart
	if err := s.cartPersistence.ClearCart(ctx, userID); err != nil {
		return nil, err
	}

	// Add new items
	for _, item := range req.Items {
		cartItem := &model.CartItem{
			UserID:   userID,
			DishID:   item.DishID,
			Quantity: item.Quantity,
		}
		if err := s.cartPersistence.UpsertCartItem(ctx, cartItem); err != nil {
			return nil, err
		}
	}

	return s.GetCart(ctx, userID)
}

func (s *CartService) ClearCart(ctx context.Context, userID string) error {
	return s.cartPersistence.ClearCart(ctx, userID)
}
