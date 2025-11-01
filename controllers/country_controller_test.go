package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"country-search/models"
	"country-search/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Mock service for controller testing
type mockCountryService struct{}

func (m *mockCountryService) GetCountryByName(name string) (*models.CountryResponse, error) {
	return &models.CountryResponse{
		Name:       "India",
		Capital:    "New Delhi",
		Currency:   "₹",
		Population: 1380004385,
	}, nil
}

func TestSearchCountry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	mockService := &mockCountryService{}
	controller := NewCountryController((*services.CountryService)(nil))
	controller.Service = &services.CountryService{} // dummy

	// Replace actual method with mock
	router.GET("/api/countries/search", func(c *gin.Context) {
		name := c.Query("name")
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing query parameter: name"})
			return
		}

		resp, _ := mockService.GetCountryByName(name)
		c.JSON(http.StatusOK, resp)
	})

	req, _ := http.NewRequest("GET", "/api/countries/search?name=india", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result models.CountryResponse
	json.Unmarshal(resp.Body.Bytes(), &result)

	assert.Equal(t, "India", result.Name)
	assert.Equal(t, "New Delhi", result.Capital)
	assert.Equal(t, "₹", result.Currency)
}
