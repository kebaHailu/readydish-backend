package service

import (
	"context"
	"errors"
	"math"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/constants/model"
)

type DishService struct {
	dishPersistence DishPersistenceInterface
}

type DishPersistenceInterface interface {
	Create(ctx context.Context, dish *model.Dish) error
	GetByID(ctx context.Context, id string) (*model.Dish, error)
	GetAll(ctx context.Context, page, limit int, search string, minPrice, maxPrice *float64, isAvailable *bool) ([]model.Dish, int, error)
	Update(ctx context.Context, dish *model.Dish) error
	Delete(ctx context.Context, id string) error
}

func NewDishService(dishPersistence DishPersistenceInterface) *DishService {
	return &DishService{dishPersistence: dishPersistence}
}

func (s *DishService) GetDish(ctx context.Context, id string) (*dto.DishResponse, error) {
	dish, err := s.dishPersistence.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if dish == nil {
		return nil, errors.New("dish not found")
	}

	return s.toDishResponse(dish), nil
}

func (s *DishService) GetDishes(ctx context.Context, page, limit int, search string, minPrice, maxPrice *float64, isAvailable *bool) (*dto.DishListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	dishes, total, err := s.dishPersistence.GetAll(ctx, page, limit, search, minPrice, maxPrice, isAvailable)
	if err != nil {
		return nil, err
	}

	dishResponses := make([]dto.DishResponse, len(dishes))
	for i, dish := range dishes {
		dishResponses[i] = *s.toDishResponse(&dish)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.DishListResponse{
		Dishes: dishResponses,
		Meta: dto.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *DishService) CreateDish(ctx context.Context, req *dto.CreateDishRequest) (*dto.DishResponse, error) {
	dish := &model.Dish{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		ImageURL:    req.ImageURL,
		IsAvailable: req.IsAvailable,
	}

	if err := s.dishPersistence.Create(ctx, dish); err != nil {
		return nil, err
	}

	return s.toDishResponse(dish), nil
}

func (s *DishService) UpdateDish(ctx context.Context, id string, req *dto.UpdateDishRequest) (*dto.DishResponse, error) {
	// Get existing dish
	dish, err := s.dishPersistence.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if dish == nil {
		return nil, errors.New("dish not found")
	}

	// Update fields
	dish.Name = req.Name
	dish.Description = req.Description
	dish.Price = req.Price
	dish.ImageURL = req.ImageURL
	dish.IsAvailable = req.IsAvailable

	if err := s.dishPersistence.Update(ctx, dish); err != nil {
		return nil, err
	}

	return s.toDishResponse(dish), nil
}

func (s *DishService) DeleteDish(ctx context.Context, id string) error {
	// Check if dish exists
	dish, err := s.dishPersistence.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if dish == nil {
		return errors.New("dish not found")
	}

	return s.dishPersistence.Delete(ctx, id)
}

func (s *DishService) toDishResponse(dish *model.Dish) *dto.DishResponse {
	return &dto.DishResponse{
		ID:          dish.ID,
		Name:        dish.Name,
		Description: dish.Description,
		Price:       dish.Price,
		ImageURL:    dish.ImageURL,
		IsAvailable: dish.IsAvailable,
		CreatedAt:   dish.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   dish.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
