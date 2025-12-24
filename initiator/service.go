package initiator

import (
	"readydish-backend/internal/service"
)

type Services struct {
	Auth  *service.AuthService
	Dish  *service.DishService
	Cart  *service.CartService
	Order *service.OrderService
}

func NewServices(persistence *Persistence, config *Config) *Services {
	authService := service.NewAuthService(persistence.User)
	dishService := service.NewDishService(persistence.Dish)
	cartService := service.NewCartService(persistence.Cart, persistence.Dish)
	orderService := service.NewOrderService(persistence.Order, persistence.Dish, persistence.Cart)

	return &Services{
		Auth:  authService,
		Dish:  dishService,
		Cart:  cartService,
		Order: orderService,
	}
}
