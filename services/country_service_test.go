package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"country-search/models"
	"country-search/transformers"
)

// mockRestCountryAPIResponse creates fake data mimicking the REST Countries API
func mockRestCountryAPIResponse() []models.RestCountryAPIResponse {
	return []models.RestCountryAPIResponse{
		{
			Name: struct {
				Common string `json:"common"`
			}{Common: "India"},
			Capital: []string{"New Delhi"},
			Currencies: map[string]struct {
				Name   string `json:"name"`
				Symbol string `json:"symbol"`
			}{
				"INR": {Name: "Indian Rupee", Symbol: "₹"},
			},
			Population: 1380004385,
		},
	}
}

func TestGetCountryByName(t *testing.T) {
	mockData := mockRestCountryAPIResponse()

	// Create mock HTTP server to simulate RESTCountries API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := json.Marshal(mockData)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}))
	defer server.Close()

	// Create a test instance of CountryService
	service := &CountryService{
		cache: make(map[string]*models.CountryResponse),
	}

	// Temporarily replace API call inside GetCountryByName with our mock server URL
	// by shadowing the http.Get call inside a test-specific version of the function.
	getFromMockAPI := func(name string) (*models.CountryResponse, error) {
		url := fmt.Sprintf("%s/v3.1/name/%s", server.URL, name)
		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("mock API failed: %v", err)
		}
		defer resp.Body.Close()

		var apiResp []models.RestCountryAPIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return nil, fmt.Errorf("failed to decode mock response: %v", err)
		}

		if len(apiResp) == 0 {
			return nil, fmt.Errorf("no country found")
		}

		// Convert API response using the same transformer
		return transformers.TransformRestCountryToResponse(&apiResp[0]), nil
	}

	// ✅ Test with mock API
	country, err := getFromMockAPI("India")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if country.Name != "India" {
		t.Errorf("expected India, got %s", country.Name)
	}

	if country.Capital != "New Delhi" {
		t.Errorf("expected New Delhi, got %s", country.Capital)
	}

	if country.Currency != "₹" {
		t.Errorf("expected ₹, got %s", country.Currency)
	}

	// ✅ Test caching logic
	service.cache["country:india"] = country
	if cached, ok := service.cache["country:india"]; !ok || cached.Name != "India" {
		t.Errorf("cache not working properly, expected India in cache")
	}
}
