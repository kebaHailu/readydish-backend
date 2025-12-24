package middleware

import (
	"net/http"
	"strconv"
	"time"

	"readydish-backend/internal/constants/dto"

	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

var (
	loginLimiter      *limiter.Limiter
	signupLimiter     *limiter.Limiter
	forgotPassLimiter *limiter.Limiter
)

func init() {
	store := memory.NewStore()

	// Login: 5 requests per 15 minutes
	loginLimiter = limiter.New(store, limiter.Rate{
		Period: 15 * time.Minute,
		Limit:  5,
	})

	// Signup: 3 requests per hour
	signupLimiter = limiter.New(store, limiter.Rate{
		Period: 1 * time.Hour,
		Limit:  3,
	})

	// Forgot password: 3 requests per hour
	forgotPassLimiter = limiter.New(store, limiter.Rate{
		Period: 1 * time.Hour,
		Limit:  3,
	})
}

func RateLimitLogin() gin.HandlerFunc {
	return rateLimitMiddleware(loginLimiter, "Too many login attempts. Please try again in 15 minutes.")
}

func RateLimitSignup() gin.HandlerFunc {
	return rateLimitMiddleware(signupLimiter, "Too many signup attempts. Please try again later.")
}

func RateLimitForgotPassword() gin.HandlerFunc {
	return rateLimitMiddleware(forgotPassLimiter, "Too many reset requests. Please try again later.")
}

func rateLimitMiddleware(limiter *limiter.Limiter, errorMessage string) gin.HandlerFunc {
	return func(c *gin.Context) {
		context, err := limiter.Get(c, c.ClientIP())
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.NewErrorResponse("Internal server error", nil))
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", strconv.FormatInt(context.Limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(context.Remaining, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(context.Reset, 10))

		if context.Reached {
			c.JSON(http.StatusTooManyRequests, dto.NewErrorResponse(errorMessage, nil))
			c.Abort()
			return
		}

		c.Next()
	}
}
