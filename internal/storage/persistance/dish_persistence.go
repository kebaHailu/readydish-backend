package persistance

import (
	"context"
	"errors"
	"time"

	"readydish-backend/internal/constants/model"
	"readydish-backend/pkgs/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DishPersistence struct {
	db     *pgxpool.Pool
	logger Logger
}

func NewDishPersistence(db *pgxpool.Pool, logger Logger) *DishPersistence {
	return &DishPersistence{db: db, logger: logger}
}

func (p *DishPersistence) Create(ctx context.Context, dish *model.Dish) error {
	dish.ID = utils.GenerateID()
	dish.CreatedAt = time.Now()
	dish.UpdatedAt = time.Now()

	query := `INSERT INTO dishes (id, name, description, price, image_url, is_available, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	p.logger.Infof("DB Query: Create dish - ID: %s, Name: %s, Price: %.2f", dish.ID, dish.Name, dish.Price)
	_, err := p.db.Exec(ctx, query, dish.ID, dish.Name, dish.Description, dish.Price, dish.ImageURL, dish.IsAvailable, dish.CreatedAt, dish.UpdatedAt)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Create dish - ID: %s, Name: %s, Error: %v", dish.ID, dish.Name, err)
		return err
	}
	p.logger.Infof("DB Query Success: Dish created - ID: %s, Name: %s", dish.ID, dish.Name)
	return nil
}

func (p *DishPersistence) GetByID(ctx context.Context, id string) (*model.Dish, error) {
	var dish model.Dish
	query := `SELECT id, name, description, price, image_url, is_available, created_at, updated_at 
			  FROM dishes WHERE id = $1`

	p.logger.Infof("DB Query: Get dish by ID: %s", id)
	err := p.db.QueryRow(ctx, query, id).Scan(
		&dish.ID, &dish.Name, &dish.Description, &dish.Price, &dish.ImageURL, &dish.IsAvailable, &dish.CreatedAt, &dish.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.logger.Infof("DB Query: Dish not found - ID: %s", id)
			return nil, nil
		}
		p.logger.Errorf("DB Query Failed: Get dish by ID - ID: %s, Error: %v", id, err)
		return nil, err
	}
	p.logger.Infof("DB Query Success: Dish found - ID: %s, Name: %s", id, dish.Name)
	return &dish, nil
}

func (p *DishPersistence) GetAll(ctx context.Context, page, limit int, search string, minPrice, maxPrice *float64, isAvailable *bool) ([]model.Dish, int, error) {
	offset := (page - 1) * limit
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if search != "" {
		whereClause += " AND name ILIKE $" + utils.IntToString(argIndex)
		args = append(args, "%"+search+"%")
		argIndex++
	}

	if minPrice != nil {
		whereClause += " AND price >= $" + utils.IntToString(argIndex)
		args = append(args, *minPrice)
		argIndex++
	}

	if maxPrice != nil {
		whereClause += " AND price <= $" + utils.IntToString(argIndex)
		args = append(args, *maxPrice)
		argIndex++
	}

	if isAvailable != nil {
		whereClause += " AND is_available = $" + utils.IntToString(argIndex)
		args = append(args, *isAvailable)
		argIndex++
	}

	p.logger.Infof("DB Query: Get all dishes - Page: %d, Limit: %d, Search: %s", page, limit, search)

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM dishes " + whereClause
	err := p.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get dishes count - Error: %v", err)
		return nil, 0, err
	}

	// Get dishes
	query := "SELECT id, name, description, price, image_url, is_available, created_at, updated_at FROM dishes " +
		whereClause + " ORDER BY created_at DESC LIMIT $" + utils.IntToString(argIndex) + " OFFSET $" + utils.IntToString(argIndex+1)
	args = append(args, limit, offset)

	rows, err := p.db.Query(ctx, query, args...)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get dishes - Error: %v", err)
		return nil, 0, err
	}
	defer rows.Close()

	var dishes []model.Dish
	for rows.Next() {
		var dish model.Dish
		err := rows.Scan(&dish.ID, &dish.Name, &dish.Description, &dish.Price, &dish.ImageURL, &dish.IsAvailable, &dish.CreatedAt, &dish.UpdatedAt)
		if err != nil {
			p.logger.Errorf("DB Query Failed: Scan dish row - Error: %v", err)
			return nil, 0, err
		}
		dishes = append(dishes, dish)
	}

	p.logger.Infof("DB Query Success: Retrieved %d dishes (Total: %d)", len(dishes), total)
	return dishes, total, nil
}

func (p *DishPersistence) Update(ctx context.Context, dish *model.Dish) error {
	dish.UpdatedAt = time.Now()
	query := `UPDATE dishes SET name = $1, description = $2, price = $3, image_url = $4, is_available = $5, updated_at = $6 WHERE id = $7`

	p.logger.Infof("DB Query: Update dish - ID: %s, Name: %s", dish.ID, dish.Name)
	_, err := p.db.Exec(ctx, query, dish.Name, dish.Description, dish.Price, dish.ImageURL, dish.IsAvailable, dish.UpdatedAt, dish.ID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Update dish - ID: %s, Error: %v", dish.ID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Dish updated - ID: %s, Name: %s", dish.ID, dish.Name)
	return nil
}

func (p *DishPersistence) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM dishes WHERE id = $1`

	p.logger.Infof("DB Query: Delete dish - ID: %s", id)
	_, err := p.db.Exec(ctx, query, id)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Delete dish - ID: %s, Error: %v", id, err)
		return err
	}
	p.logger.Infof("DB Query Success: Dish deleted - ID: %s", id)
	return nil
}
