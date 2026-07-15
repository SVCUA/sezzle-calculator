package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"sezzle-calculator/internal/handlers"
	"sezzle-calculator/internal/services"
)

func main() {

	router := gin.Default()

	router.Use(cors.Default())

	calculatorService := services.NewCalculatorService()

	calculatorHandler := handlers.NewCalculatorHandler(
		calculatorService,
	)

	router.POST(
		"/api/v1/calculate",
		calculatorHandler.Calculate,
	)

	log.Println("Server running on :8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
