package initiator

import (
	"readydish-backend/internal/handler/rest"
	"readydish-backend/platform/logger"
)

type Handlers struct {
	Auth  *rest.AuthHandler
	Dish  *rest.DishHandler
	Cart  *rest.CartHandler
	Order *rest.OrderHandler
}

func NewHandlers(services *Services, config *Config, appLogger *logger.Logger) *Handlers {
	return &Handlers{
		Auth:  rest.NewAuthHandler(services.Auth, appLogger),
		Dish:  rest.NewDishHandler(services.Dish, appLogger),
		Cart:  rest.NewCartHandler(services.Cart, appLogger),
		Order: rest.NewOrderHandler(services.Order, appLogger),
	}
}
