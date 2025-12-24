package model

import "time"

type OrderStatus string

const (
	OrderStatusPlaced         OrderStatus = "placed"
	OrderStatusPreparing      OrderStatus = "preparing"
	OrderStatusReady          OrderStatus = "ready"
	OrderStatusOutForDelivery OrderStatus = "out_for_delivery"
	OrderStatusDelivered      OrderStatus = "delivered"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

type Order struct {
	ID              string          `json:"id" db:"id"`
	UserID          string          `json:"userId" db:"user_id"`
	TotalAmount     float64         `json:"totalAmount" db:"total_amount"`
	Status          OrderStatus     `json:"status" db:"status"`
	DeliveryAddress DeliveryAddress `json:"deliveryAddress" db:"delivery_address"`
	CreatedAt       time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time       `json:"updatedAt" db:"updated_at"`
}

type DeliveryAddress struct {
	Street      string `json:"street" db:"street"`
	City        string `json:"city" db:"city"`
	State       string `json:"state" db:"state"`
	ZipCode     string `json:"zipCode" db:"zip_code"`
	PhoneNumber string `json:"phoneNumber" db:"phone_number"`
}

type OrderItem struct {
	ID        string    `json:"id" db:"id"`
	OrderID   string    `json:"orderId" db:"order_id"`
	DishID    string    `json:"dishId" db:"dish_id"`
	DishName  string    `json:"dishName" db:"dish_name"`
	Quantity  int       `json:"quantity" db:"quantity"`
	Price     float64   `json:"price" db:"price"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

type CartItem struct {
	UserID   string `json:"userId" db:"user_id"`
	DishID   string `json:"dishId" db:"dish_id"`
	Quantity int    `json:"quantity" db:"quantity"`
}
