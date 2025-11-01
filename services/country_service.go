package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"country-search/models"
	"country-search/transformers"
)

type CountryService struct {
	cache map[string]*models.CountryResponse
	mu    sync.RWMutex
}

func NewCountryService() *CountryService {
	return &CountryService{
		cache: make(map[string]*models.CountryResponse),
	}
}

func (s *CountryService) GetCountryByName(name string) (*models.CountryResponse, error) {
	key := models.CountryCacheKey(strings.ToLower(name))

	// 1️⃣ Check cache
	s.mu.RLock()
	if val, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		fmt.Println("Cache hit for:", name)
		return val, nil
	}
	s.mu.RUnlock()

	// 2️⃣ Call external API
	url := fmt.Sprintf("https://restcountries.com/v3.1/name/%s", name)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call external API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("country not found or API error: %s", resp.Status)
	}

	var apiResp []models.RestCountryAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %v", err)
	}

	if len(apiResp) == 0 {
		return nil, fmt.Errorf("no country data found for %s", name)
	}

	// 3️⃣ Find exact match (case-insensitive)
	var matched *models.RestCountryAPIResponse
	for _, item := range apiResp {
		if strings.EqualFold(item.Name.Common, name) {
			matched = &item
			break
		}
	}

	// If no exact match, fallback to first
	if matched == nil {
		matched = &apiResp[0]
	}

	// 4️⃣ Transform data
	country := transformers.TransformRestCountryToResponse(matched)

	// 5️⃣ Cache the result
	s.mu.Lock()
	s.cache[key] = country
	s.mu.Unlock()

	// 6️⃣ TTL-based cache eviction (optional)
	go func() {
		time.Sleep(10 * time.Minute)
		s.mu.Lock()
		delete(s.cache, key)
		s.mu.Unlock()
	}()

	return country, nil
}
