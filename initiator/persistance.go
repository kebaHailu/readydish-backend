package initiator

import (
	"readydish-backend/internal/storage/persistance"
	"readydish-backend/platform/logger"
)

type Persistence struct {
	User  *persistance.UserPersistence
	Dish  *persistance.DishPersistence
	Order *persistance.OrderPersistence
	Cart  *persistance.CartPersistence
}

func NewPersistence(postgres *Postgres, appLogger *logger.Logger) *Persistence {
	return &Persistence{
		User:  persistance.NewUserPersistence(postgres.DB, appLogger),
		Dish:  persistance.NewDishPersistence(postgres.DB, appLogger),
		Order: persistance.NewOrderPersistence(postgres.DB, appLogger),
		Cart:  persistance.NewCartPersistence(postgres.DB, appLogger),
	}
}
