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

type Logger interface {
	Info(msg string)
	Error(msg string)
	Infof(format string, args ...interface{})
	Errorf(format string, args ...interface{})
}

type UserPersistence struct {
	db     *pgxpool.Pool
	logger Logger
}

func NewUserPersistence(db *pgxpool.Pool, logger Logger) *UserPersistence {
	return &UserPersistence{db: db, logger: logger}
}

func (p *UserPersistence) Create(ctx context.Context, user *model.User) error {
	user.ID = utils.GenerateID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	if user.Role == "" {
		user.Role = "customer"
	}

	query := `INSERT INTO users (id, name, email, password, role, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7)`

	p.logger.Infof("DB Query: Creating user with email: %s, ID: %s", user.Email, user.ID)
	_, err := p.db.Exec(ctx, query, user.ID, user.Name, user.Email, user.Password, user.Role, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Create user - Email: %s, Error: %v", user.Email, err)
		return err
	}
	p.logger.Infof("DB Query Success: User created - Email: %s, ID: %s", user.Email, user.ID)
	return nil
}

func (p *UserPersistence) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	query := `SELECT id, name, email, password, role, created_at, updated_at FROM users WHERE email = $1`

	p.logger.Infof("DB Query: Get user by email: %s", email)
	err := p.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.logger.Infof("DB Query: User not found - Email: %s", email)
			return nil, nil
		}
		p.logger.Errorf("DB Query Failed: Get user by email - Email: %s, Error: %v", email, err)
		return nil, err
	}
	p.logger.Infof("DB Query Success: User found - Email: %s, ID: %s", email, user.ID)
	return &user, nil
}

func (p *UserPersistence) GetByID(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	query := `SELECT id, name, email, password, role, created_at, updated_at FROM users WHERE id = $1`

	p.logger.Infof("DB Query: Get user by ID: %s", id)
	err := p.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.logger.Infof("DB Query: User not found - ID: %s", id)
			return nil, nil
		}
		p.logger.Errorf("DB Query Failed: Get user by ID - ID: %s, Error: %v", id, err)
		return nil, err
	}
	p.logger.Infof("DB Query Success: User found - ID: %s, Email: %s", id, user.Email)
	return &user, nil
}

func (p *UserPersistence) UpdatePassword(ctx context.Context, userID, hashedPassword string) error {
	query := `UPDATE users SET password = $1, updated_at = $2 WHERE id = $3`

	p.logger.Infof("DB Query: Update password for user ID: %s", userID)
	_, err := p.db.Exec(ctx, query, hashedPassword, time.Now(), userID)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Update password - UserID: %s, Error: %v", userID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Password updated - UserID: %s", userID)
	return nil
}

func (p *UserPersistence) CreatePasswordReset(ctx context.Context, reset *model.PasswordReset) error {
	reset.ID = utils.GenerateID()
	reset.CreatedAt = time.Now()
	query := `INSERT INTO password_resets (id, user_id, token, expires_at, used, created_at) 
			  VALUES ($1, $2, $3, $4, $5, $6)`

	p.logger.Infof("DB Query: Create password reset - UserID: %s, Token: %s", reset.UserID, reset.Token)
	_, err := p.db.Exec(ctx, query, reset.ID, reset.UserID, reset.Token, reset.ExpiresAt, reset.Used, reset.CreatedAt)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Create password reset - UserID: %s, Error: %v", reset.UserID, err)
		return err
	}
	p.logger.Infof("DB Query Success: Password reset created - UserID: %s, Token: %s", reset.UserID, reset.Token)
	return nil
}

func (p *UserPersistence) GetPasswordResetByToken(ctx context.Context, token string) (*model.PasswordReset, error) {
	var reset model.PasswordReset
	query := `SELECT id, user_id, token, expires_at, used, created_at FROM password_resets WHERE token = $1 AND used = false`

	p.logger.Infof("DB Query: Get password reset by token: %s", token)
	err := p.db.QueryRow(ctx, query, token).Scan(
		&reset.ID, &reset.UserID, &reset.Token, &reset.ExpiresAt, &reset.Used, &reset.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.logger.Infof("DB Query: Password reset not found or already used - Token: %s", token)
			return nil, nil
		}
		p.logger.Errorf("DB Query Failed: Get password reset by token - Token: %s, Error: %v", token, err)
		return nil, err
	}
	p.logger.Infof("DB Query Success: Password reset found - Token: %s, UserID: %s", token, reset.UserID)
	return &reset, nil
}

func (p *UserPersistence) MarkPasswordResetUsed(ctx context.Context, token string) error {
	query := `UPDATE password_resets SET used = true WHERE token = $1`

	p.logger.Infof("DB Query: Mark password reset as used - Token: %s", token)
	_, err := p.db.Exec(ctx, query, token)
	if err != nil {
		p.logger.Errorf("DB Query Failed: Mark password reset as used - Token: %s, Error: %v", token, err)
		return err
	}
	p.logger.Infof("DB Query Success: Password reset marked as used - Token: %s", token)
	return nil
}
