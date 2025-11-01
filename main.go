package main

import (
	"country-search/controllers"
	"country-search/services"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Initialize layers
	countryService := services.NewCountryService()
	countryController := controllers.NewCountryController(countryService)

	//Routes
	// api := r.Group("/api")
	// {
	// 	api.GET("/countries/search", countryController.SearchCountry)
	// }

	r.GET("api/countries/search", countryController.SearchCountry)

	// Run server
	r.Run(":8080")
	fmt.Println("Server is running.....")
}
