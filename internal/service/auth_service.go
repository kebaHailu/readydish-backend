package service

import (
	"context"
	"errors"
	"time"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/constants/model"
	"readydish-backend/pkgs/utils"
)

type AuthService struct {
	userPersistence UserPersistenceInterface
}

type UserPersistenceInterface interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id string) (*model.User, error)
	UpdatePassword(ctx context.Context, userID, hashedPassword string) error
	CreatePasswordReset(ctx context.Context, reset *model.PasswordReset) error
	GetPasswordResetByToken(ctx context.Context, token string) (*model.PasswordReset, error)
	MarkPasswordResetUsed(ctx context.Context, token string) error
}

func NewAuthService(userPersistence UserPersistenceInterface) *AuthService {
	return &AuthService{userPersistence: userPersistence}
}

func (s *AuthService) Signup(ctx context.Context, req *dto.SignupRequest) (*dto.UserResponse, error) {
	// Check if user exists
	existing, err := s.userPersistence.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email is already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     "customer",
	}

	if err := s.userPersistence.Create(ctx, user); err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *dto.LoginRequest) (string, *dto.UserResponse, error) {
	user, err := s.userPersistence.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, errors.New("invalid email or password")
	}

	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return "", nil, errors.New("invalid email or password")
	}

	token, err := utils.GenerateJWT(user.ID, user.Email, user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, &dto.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}, nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.userPersistence.GetByEmail(ctx, email)
	if err != nil {
		return err
	}

	// Return success even if user doesn't exist (security best practice)
	if user == nil {
		return nil
	}

	// Generate reset token
	token := utils.GenerateID()
	reset := &model.PasswordReset{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Used:      false,
	}

	return s.userPersistence.CreatePasswordReset(ctx, reset)
	// In production, send email here
}

func (s *AuthService) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	reset, err := s.userPersistence.GetPasswordResetByToken(ctx, req.Token)
	if err != nil {
		return err
	}
	if reset == nil {
		return errors.New("invalid or expired reset token")
	}

	if reset.ExpiresAt.Before(time.Now()) {
		return errors.New("invalid or expired reset token")
	}

	if reset.Used {
		return errors.New("reset token has already been used")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	if err := s.userPersistence.UpdatePassword(ctx, reset.UserID, hashedPassword); err != nil {
		return err
	}

	// Mark token as used
	return s.userPersistence.MarkPasswordResetUsed(ctx, req.Token)
}
