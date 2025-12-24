package persistance

import (
	"context"
	"errors"

	"readydish-backend/internal/constants/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CartPersistence struct {
	db     *pgxpool.Pool
	logger Logger
}

func NewCartPersistence(db *pgxpool.Pool, logger Logger) *CartPersistence {
	return &CartPersistence{db: db, logger: logger}
}

func (p *CartPersistence) GetCartItems(ctx context.Context, userID string) ([]model.CartItem, error) {
	query := `SELECT user_id, dish_id, quantity FROM cart WHERE user_id = $1`

	p.logger.Infof("DB Query: Get cart items - UserID: %s", userID)
	rows, err := p.db.Query(ctx, query, userID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get cart items - UserID: %s, Error: %v", userID, err)
		return nil, err
	}
	defer rows.Close()

	var items []model.CartItem
	for rows.Next() {
		var item model.CartItem
		err := rows.Scan(&item.UserID, &item.DishID, &item.Quantity)
		if err != nil {
			p.logger.Errorf("DB Query Failed: Scan cart item - Error: %v", err)
			return nil, err
		}
		items = append(items, item)
	}

	p.logger.Infof("DB Query Success: Retrieved %d cart items - UserID: %s", len(items), userID)
	return items, nil
}

func (p *CartPersistence) UpsertCartItem(ctx context.Context, item *model.CartItem) error {
	query := `INSERT INTO cart (user_id, dish_id, quantity) 
			  VALUES ($1, $2, $3) 
			  ON CONFLICT (user_id, dish_id) 
			  DO UPDATE SET quantity = $3`

	p.logger.Infof("DB Query: Upsert cart item - UserID: %s, DishID: %s, Quantity: %d", item.UserID, item.DishID, item.Quantity)
	_, err := p.db.Exec(ctx, query, item.UserID, item.DishID, item.Quantity)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Upsert cart item - UserID: %s, DishID: %s, Error: %v", item.UserID, item.DishID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Cart item upserted - UserID: %s, DishID: %s", item.UserID, item.DishID)
	return nil
}

func (p *CartPersistence) DeleteCartItem(ctx context.Context, userID, dishID string) error {
	query := `DELETE FROM cart WHERE user_id = $1 AND dish_id = $2`

	p.logger.Infof("DB Query: Delete cart item - UserID: %s, DishID: %s", userID, dishID)
	_, err := p.db.Exec(ctx, query, userID, dishID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Delete cart item - UserID: %s, DishID: %s, Error: %v", userID, dishID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Cart item deleted - UserID: %s, DishID: %s", userID, dishID)
	return nil
}

func (p *CartPersistence) ClearCart(ctx context.Context, userID string) error {
	query := `DELETE FROM cart WHERE user_id = $1`

	p.logger.Infof("DB Query: Clear cart - UserID: %s", userID)
	_, err := p.db.Exec(ctx, query, userID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Clear cart - UserID: %s, Error: %v", userID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Cart cleared - UserID: %s", userID)
	return nil
}

func (p *CartPersistence) GetCartItem(ctx context.Context, userID, dishID string) (*model.CartItem, error) {
	var item model.CartItem
	query := `SELECT user_id, dish_id, quantity FROM cart WHERE user_id = $1 AND dish_id = $2`

	p.logger.Infof("DB Query: Get cart item - UserID: %s, DishID: %s", userID, dishID)
	err := p.db.QueryRow(ctx, query, userID, dishID).Scan(&item.UserID, &item.DishID, &item.Quantity)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.logger.Infof("DB Query: Cart item not found - UserID: %s, DishID: %s", userID, dishID)
			return nil, nil
		}
		p.logger.Errorf("DB Query Failed: Get cart item - UserID: %s, DishID: %s, Error: %v", userID, dishID, err)
		return nil, err
	}
	p.logger.Infof("DB Query Success: Cart item found - UserID: %s, DishID: %s, Quantity: %d", userID, dishID, item.Quantity)
	return &item, nil
}
