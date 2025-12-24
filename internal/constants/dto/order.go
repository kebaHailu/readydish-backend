package dto

// Order DTOs
type PlaceOrderRequest struct {
	Items           []CartItemRequest      `json:"items" binding:"required,dive"`
	DeliveryAddress DeliveryAddressRequest `json:"deliveryAddress" binding:"required"`
}

type DeliveryAddressRequest struct {
	Street      string `json:"street" binding:"required"`
	City        string `json:"city" binding:"required"`
	State       string `json:"state" binding:"required"`
	ZipCode     string `json:"zipCode" binding:"required"`
	PhoneNumber string `json:"phoneNumber" binding:"required"`
}

type OrderItemResponse struct {
	DishID   string  `json:"dishId"`
	DishName string  `json:"dishName"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type OrderResponse struct {
	ID              string                  `json:"id"`
	UserID          string                  `json:"userId"`
	Items           []OrderItemResponse     `json:"items"`
	TotalAmount     float64                 `json:"totalAmount"`
	Status          string                  `json:"status"`
	DeliveryAddress DeliveryAddressResponse `json:"deliveryAddress"`
	CreatedAt       string                  `json:"createdAt,omitempty"`
	UpdatedAt       string                  `json:"updatedAt,omitempty"`
}

type DeliveryAddressResponse struct {
	Street      string `json:"street"`
	City        string `json:"city"`
	State       string `json:"state"`
	ZipCode     string `json:"zipCode"`
	PhoneNumber string `json:"phoneNumber"`
}

type OrderListResponse struct {
	Orders []OrderResponse `json:"orders"`
	Meta   PaginationMeta  `json:"meta"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
