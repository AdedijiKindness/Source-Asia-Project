package main

import (
	"productCatalog/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	productRoutes := router.Group("/api/v1")
	productRoutes.POST("/products", handlers.AddProduct)
	productRoutes.GET("/products", handlers.FetchProduct)
	productRoutes.POST("/products/:id/media", handlers.UpdateProductMedia)
	router.Run(":8001")
}
