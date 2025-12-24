package dto

// Cart DTOs
type CartItemResponse struct {
	Dish     DishResponse `json:"dish"`
	Quantity int          `json:"quantity"`
}

type CartResponse struct {
	Items      []CartItemResponse `json:"items"`
	TotalItems int                `json:"totalItems"`
	TotalPrice float64            `json:"totalPrice"`
}

type UpdateCartRequest struct {
	Items []CartItemRequest `json:"items" binding:"required,dive"`
}

type CartItemRequest struct {
	DishID   string `json:"dishId" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
}
