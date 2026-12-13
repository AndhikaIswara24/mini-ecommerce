package main

import (
	"log"
	"net/http"

	"github.com/AndhikaIswara24/mini-ecommerce/internal/handler"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/repository"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/service"
	"github.com/gin-gonic/gin"
)

// main mengonfigurasi server HTTP dan merangkai seluruh dependensi aplikasi.
func main() {
	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/health", func(context *gin.Context) {
		// Endpoint health memungkinkan klien memastikan API dapat dijangkau.
		context.JSON(http.StatusOK, gin.H{
			"name":    "Mini E-Commerce API",
			"version": "v1",
			"docs":    "/api/v1/products",
		})
	})

	productRepository := repository.NewMemoryRepo()
	productService := service.NewProductService(productRepository)
	api := router.Group("/api/v1")
	handler.NewProductHandler(productService).Register(api)

	log.Println("server sedang berjalan di :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("gagal menjalankan server: ", err)
	}
}
