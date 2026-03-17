package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"pos/internal/infrastructure/repository"
	"pos/internal/transport/http/handler"
	"pos/internal/transport/http/middleware"
	"pos/internal/usecase"
)

func RegisterRoutes(r *gin.Engine, db *sql.DB, jwtSecret string) {
	authRepo := repository.NewAuthRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	inventoryRepo := repository.NewInventoryRepository(db)

	authUC := usecase.NewAuthUsecase(authRepo)
	productUC := usecase.NewProductUsecase(productRepo)
	orderUC := usecase.NewOrderUsecase(orderRepo, inventoryRepo)
	inventoryUC := usecase.NewInventoryUsecase(inventoryRepo)

	authHandler := handler.NewAuthHandler(authUC, jwtSecret)
	productHandler := handler.NewProductHandler(productUC)
	orderHandler := handler.NewOrderHandler(orderUC)
	inventoryHandler := handler.NewInventoryHandler(inventoryUC)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", authHandler.Login)
		v1.POST("/auth/register", authHandler.Register)
		v1.GET("/products", productHandler.List)
		v1.GET("/products/:id", productHandler.GetByID)

		secured := v1.Group("")
		secured.Use(middleware.JWTAuth(jwtSecret))
		{
			secured.POST("/products", productHandler.Create)
			secured.PUT("/products/:id", productHandler.Update)
			secured.POST("/orders", orderHandler.Create)
			secured.GET("/orders/:id", orderHandler.GetByID)
			secured.GET("/inventory/:productId", inventoryHandler.GetByProductID)
			secured.POST("/inventory/:productId/adjust", inventoryHandler.Adjust)
		}
	}
}
