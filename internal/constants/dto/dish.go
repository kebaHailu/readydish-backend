package dto

// Dish DTOs
type DishResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"imageURL"`
	IsAvailable bool    `json:"isAvailable"`
	CreatedAt   string  `json:"createdAt,omitempty"`
	UpdatedAt   string  `json:"updatedAt,omitempty"`
}

type DishListResponse struct {
	Dishes []DishResponse `json:"dishes"`
	Meta   PaginationMeta `json:"meta"`
}

type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

type CreateDishRequest struct {
	Name        string  `json:"name" binding:"required,min=2"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	ImageURL    string  `json:"imageURL" binding:"required"`
	IsAvailable bool    `json:"isAvailable"`
}

type UpdateDishRequest struct {
	Name        string  `json:"name" binding:"required,min=2"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	ImageURL    string  `json:"imageURL" binding:"required"`
	IsAvailable bool    `json:"isAvailable"`
}
