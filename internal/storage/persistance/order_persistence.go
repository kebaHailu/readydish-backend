package persistance

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"readydish-backend/internal/constants/model"
	"readydish-backend/pkgs/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderPersistence struct {
	db     *pgxpool.Pool
	logger Logger
}

func NewOrderPersistence(db *pgxpool.Pool, logger Logger) *OrderPersistence {
	return &OrderPersistence{db: db, logger: logger}
}

// DeliveryAddressValue implements driver.Valuer for JSON storage
type DeliveryAddressValue struct {
	model.DeliveryAddress
}

func (a DeliveryAddressValue) Value() (driver.Value, error) {
	return json.Marshal(a.DeliveryAddress)
}

func (p *OrderPersistence) Create(ctx context.Context, order *model.Order) error {
	order.ID = utils.GenerateOrderID()
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	deliveryAddrJSON, err := json.Marshal(order.DeliveryAddress)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Marshal delivery address - Error: %v", err)
		return err
	}

	query := `INSERT INTO orders (id, user_id, total_amount, status, delivery_address, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7)`

	p.logger.Infof("DB Query: Create order - OrderID: %s, UserID: %s, TotalAmount: %.2f", order.ID, order.UserID, order.TotalAmount)
	_, err = p.db.Exec(ctx, query, order.ID, order.UserID, order.TotalAmount, string(order.Status), deliveryAddrJSON, order.CreatedAt, order.UpdatedAt)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Create order - OrderID: %s, UserID: %s, Error: %v", order.ID, order.UserID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Order created - OrderID: %s, UserID: %s", order.ID, order.UserID)
	return nil
}

func (p *OrderPersistence) CreateOrderItem(ctx context.Context, item *model.OrderItem) error {
	item.ID = utils.GenerateID()
	item.CreatedAt = time.Now()

	query := `INSERT INTO order_items (id, order_id, dish_id, dish_name, quantity, price, created_at) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7)`

	p.logger.Infof("DB Query: Create order item - OrderID: %s, DishID: %s, Quantity: %d", item.OrderID, item.DishID, item.Quantity)
	_, err := p.db.Exec(ctx, query, item.ID, item.OrderID, item.DishID, item.DishName, item.Quantity, item.Price, item.CreatedAt)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Create order item - OrderID: %s, DishID: %s, Error: %v", item.OrderID, item.DishID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Order item created - OrderID: %s, DishID: %s", item.OrderID, item.DishID)
	return nil
}

func (p *OrderPersistence) GetByID(ctx context.Context, id string) (*model.Order, error) {
	var order model.Order
	var statusStr string
	var deliveryAddrJSON []byte

	query := `SELECT id, user_id, total_amount, status, delivery_address, created_at, updated_at 
			  FROM orders WHERE id = $1`

	p.logger.Infof("DB Query: Get order by ID: %s", id)
	err := p.db.QueryRow(ctx, query, id).Scan(
		&order.ID, &order.UserID, &order.TotalAmount, &statusStr, &deliveryAddrJSON, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.logger.Infof("DB Query: Order not found - ID: %s", id)
			return nil, nil
		}
		p.logger.Errorf("DB Query Failed: Get order by ID - ID: %s, Error: %v", id, err)
		return nil, err
	}

	order.Status = model.OrderStatus(statusStr)
	if err := json.Unmarshal(deliveryAddrJSON, &order.DeliveryAddress); err != nil {
		p.logger.Errorf("DB Query Failed: Unmarshal delivery address - OrderID: %s, Error: %v", id, err)
		return nil, err
	}

	p.logger.Infof("DB Query Success: Order found - ID: %s, UserID: %s, Status: %s", id, order.UserID, order.Status)
	return &order, nil
}

func (p *OrderPersistence) GetOrderItems(ctx context.Context, orderID string) ([]model.OrderItem, error) {
	query := `SELECT id, order_id, dish_id, dish_name, quantity, price, created_at 
			  FROM order_items WHERE order_id = $1 ORDER BY created_at`

	p.logger.Infof("DB Query: Get order items - OrderID: %s", orderID)
	rows, err := p.db.Query(ctx, query, orderID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get order items - OrderID: %s, Error: %v", orderID, err)
		return nil, err
	}
	defer rows.Close()

	var items []model.OrderItem
	for rows.Next() {
		var item model.OrderItem
		err := rows.Scan(&item.ID, &item.OrderID, &item.DishID, &item.DishName, &item.Quantity, &item.Price, &item.CreatedAt)
		if err != nil {
			p.logger.Errorf("DB Query Failed: Scan order item - Error: %v", err)
			return nil, err
		}
		items = append(items, item)
	}

	p.logger.Infof("DB Query Success: Retrieved %d order items - OrderID: %s", len(items), orderID)
	return items, nil
}

func (p *OrderPersistence) GetByUserID(ctx context.Context, userID string, page, limit int, status *string) ([]model.Order, int, error) {
	offset := (page - 1) * limit
	whereClause := "WHERE user_id = $1"
	args := []interface{}{userID}
	argIndex := 2

	if status != nil {
		whereClause += " AND status = $" + utils.IntToString(argIndex)
		args = append(args, *status)
		argIndex++
	}

	p.logger.Infof("DB Query: Get orders by user ID - UserID: %s, Page: %d, Limit: %d, Status: %v", userID, page, limit, status)

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM orders " + whereClause
	err := p.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get orders count - UserID: %s, Error: %v", userID, err)
		return nil, 0, err
	}

	// Get orders
	query := "SELECT id, user_id, total_amount, status, delivery_address, created_at, updated_at FROM orders " +
		whereClause + " ORDER BY created_at DESC LIMIT $" + utils.IntToString(argIndex) + " OFFSET $" + utils.IntToString(argIndex+1)
	args = append(args, limit, offset)

	rows, err := p.db.Query(ctx, query, args...)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get orders - UserID: %s, Error: %v", userID, err)
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var order model.Order
		var statusStr string
		var deliveryAddrJSON []byte

		err := rows.Scan(&order.ID, &order.UserID, &order.TotalAmount, &statusStr, &deliveryAddrJSON, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			p.logger.Errorf("DB Query Failed: Scan order row - Error: %v", err)
			return nil, 0, err
		}

		order.Status = model.OrderStatus(statusStr)
		if err := json.Unmarshal(deliveryAddrJSON, &order.DeliveryAddress); err != nil {
			p.logger.Errorf("DB Query Failed: Unmarshal delivery address - OrderID: %s, Error: %v", order.ID, err)
			return nil, 0, err
		}

		orders = append(orders, order)
	}

	p.logger.Infof("DB Query Success: Retrieved %d orders (Total: %d) - UserID: %s", len(orders), total, userID)
	return orders, total, nil
}

func (p *OrderPersistence) GetAll(ctx context.Context, page, limit int, status *string, userID *string) ([]model.Order, int, error) {
	offset := (page - 1) * limit
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if status != nil {
		whereClause += " AND status = $" + utils.IntToString(argIndex)
		args = append(args, *status)
		argIndex++
	}

	if userID != nil {
		whereClause += " AND user_id = $" + utils.IntToString(argIndex)
		args = append(args, *userID)
		argIndex++
	}

	p.logger.Infof("DB Query: Get all orders (Admin) - Page: %d, Limit: %d, Status: %v, FilterUserID: %v", page, limit, status, userID)

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM orders " + whereClause
	err := p.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get all orders count - Error: %v", err)
		return nil, 0, err
	}

	// Get orders
	query := "SELECT id, user_id, total_amount, status, delivery_address, created_at, updated_at FROM orders " +
		whereClause + " ORDER BY created_at DESC LIMIT $" + utils.IntToString(argIndex) + " OFFSET $" + utils.IntToString(argIndex+1)
	args = append(args, limit, offset)

	rows, err := p.db.Query(ctx, query, args...)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Get all orders - Error: %v", err)
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var order model.Order
		var statusStr string
		var deliveryAddrJSON []byte

		err := rows.Scan(&order.ID, &order.UserID, &order.TotalAmount, &statusStr, &deliveryAddrJSON, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			p.logger.Errorf("DB Query Failed: Scan order row - Error: %v", err)
			return nil, 0, err
		}

		order.Status = model.OrderStatus(statusStr)
		if err := json.Unmarshal(deliveryAddrJSON, &order.DeliveryAddress); err != nil {
			p.logger.Errorf("DB Query Failed: Unmarshal delivery address - OrderID: %s, Error: %v", order.ID, err)
			return nil, 0, err
		}

		orders = append(orders, order)
	}

	p.logger.Infof("DB Query Success: Retrieved %d orders (Total: %d)", len(orders), total)
	return orders, total, nil
}

func (p *OrderPersistence) UpdateStatus(ctx context.Context, orderID string, status model.OrderStatus) error {
	query := `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`

	p.logger.Infof("DB Query: Update order status - OrderID: %s, New Status: %s", orderID, string(status))
	_, err := p.db.Exec(ctx, query, string(status), time.Now(), orderID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Update order status - OrderID: %s, Status: %s, Error: %v", orderID, string(status), err)
		return err
	}
	p.logger.Infof("DB Query Success: Order status updated - OrderID: %s, Status: %s", orderID, string(status))
	return nil
}
