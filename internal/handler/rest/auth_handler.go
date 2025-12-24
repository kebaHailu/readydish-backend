package rest

import (
	"net/http"

	"readydish-backend/internal/constants/dto"
	"readydish-backend/internal/service"
	"readydish-backend/platform/logger"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
	logger      *logger.Logger
}

func NewAuthHandler(authService *service.AuthService, appLogger *logger.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, logger: appLogger}
}

func (h *AuthHandler) Signup(c *gin.Context) {
	var req dto.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: Signup validation failed - Email: %s, Error: %v", req.Email, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: Signup - Email: %s, Name: %s", req.Email, req.Name)
	user, err := h.authService.Signup(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "email is already registered" {
			h.logger.Errorf("Handler Error: Signup failed - Email already registered: %s", req.Email)
			c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", map[string]string{
				"email": err.Error(),
			}))
			return
		}
		h.logger.Errorf("Handler Error: Signup failed - Email: %s, Error: %v", req.Email, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: Signup completed - UserID: %s, Email: %s", user.ID, user.Email)
	c.JSON(http.StatusCreated, dto.NewSuccessResponse(gin.H{
		"user":    user,
		"message": "Account created successfully",
	}, ""))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: Login validation failed - Email: %s, Error: %v", req.Email, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: Login - Email: %s", req.Email)
	token, user, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Handler Error: Login failed - Invalid credentials for email: %s", req.Email)
		c.JSON(http.StatusUnauthorized, dto.NewErrorResponse("Invalid email or password", nil))
		return
	}

	h.logger.Infof("Handler Success: Login successful - UserID: %s, Email: %s, Role: %s", user.ID, user.Email, user.Role)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(dto.AuthResponse{
		Token: token,
		User:  *user,
	}, ""))
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: ForgotPassword validation failed - Email: %s, Error: %v", req.Email, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: ForgotPassword - Email: %s", req.Email)
	err := h.authService.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		h.logger.Errorf("Handler Error: ForgotPassword failed - Email: %s, Error: %v", req.Email, err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: ForgotPassword completed - Email: %s", req.Email)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{
		"message": "Password reset email sent. Please check your inbox.",
	}, ""))
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorf("Handler Error: ResetPassword validation failed - Error: %v", err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", formatValidationErrors(err)))
		return
	}

	h.logger.Infof("Handler Request: ResetPassword - Token: %s", req.Token)
	err := h.authService.ResetPassword(c.Request.Context(), &req)
	if err != nil {
		h.logger.Errorf("Handler Error: ResetPassword failed - Token: %s, Error: %v", req.Token, err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error(), nil))
		return
	}

	h.logger.Infof("Handler Success: ResetPassword completed - Token: %s", req.Token)
	c.JSON(http.StatusOK, dto.NewSuccessResponse(gin.H{
		"message": "Password reset successfully",
	}, ""))
}
