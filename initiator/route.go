package initiator

import (
	"net/http"

	middleware "readydish-backend/internal/handler/middeleware"
	"readydish-backend/platform/logger"

	"github.com/gin-gonic/gin"
)

type Router struct {
	engine *gin.Engine
}

func NewRouter(handlers *Handlers, config *Config) Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.CORSMiddleware())

	// Request/Response logging middleware
	appLogger := logger.New()
	engine.Use(middleware.RequestLogger(appLogger))

	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": gin.H{},
		})
	})
 
	api := engine.Group("/api/v1")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/signup", middleware.RateLimitSignup(), handlers.Auth.Signup)
			auth.POST("/login", middleware.RateLimitLogin(), handlers.Auth.Login)
			auth.POST("/forgot-password", middleware.RateLimitForgotPassword(), handlers.Auth.ForgotPassword)
			auth.POST("/reset-password", handlers.Auth.ResetPassword)
		}

		// Dish routes (public)
		dishes := api.Group("/dishes")
		{
			dishes.GET("", handlers.Dish.GetDishes)
			dishes.GET("/:id", handlers.Dish.GetDish)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Cart routes
			cart := protected.Group("/cart")
			{
				cart.GET("", handlers.Cart.GetCart)
				cart.PUT("", handlers.Cart.UpdateCart)
				cart.DELETE("", handlers.Cart.ClearCart)
			}

			// Order routes
			orders := protected.Group("/orders")
			{
				orders.POST("", handlers.Order.PlaceOrder)
				orders.GET("", handlers.Order.GetMyOrders)
				orders.GET("/:id", handlers.Order.GetOrder)
			}

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				// Admin dish routes
				adminDishes := admin.Group("/dishes")
				{
					adminDishes.POST("", handlers.Dish.CreateDish)
					adminDishes.PUT("/:id", handlers.Dish.UpdateDish)
					adminDishes.DELETE("/:id", handlers.Dish.DeleteDish)
				}

				// Admin order routes
				adminOrders := admin.Group("/orders")
				{
					adminOrders.GET("", handlers.Order.GetAllOrders)
					adminOrders.PUT("/:id/status", handlers.Order.UpdateOrderStatus)
				}
			}
		}
	}

	return Router{engine: engine}
}

func (r Router) Run(addr string) error {
	return r.engine.Run(addr)
}
