package controllers

import (
	"net/http"

	"country-search/services"

	"github.com/gin-gonic/gin"
)

type CountryController struct {
	Service *services.CountryService
}

func NewCountryController(service *services.CountryService) *CountryController {
	return &CountryController{Service: service}
}

// GET /api/countries/search?name=<country>
func (cc *CountryController) SearchCountry(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing query parameter: name"})
		return
	}

	country, err := cc.Service.GetCountryByName(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, country)
}
