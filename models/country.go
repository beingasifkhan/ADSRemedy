package models

import "fmt"

// Simplified structure for response
type CountryResponse struct {
	Name       string `json:"name"`
	Capital    string `json:"capital"`
	Currency   string `json:"currency"`
	Population int64  `json:"population"`
}

// Structure as returned by REST Countries API
type RestCountryAPIResponse struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Capital    []string `json:"capital"`
	Currencies map[string]struct {
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
	} `json:"currencies"`
	Population int64 `json:"population"`
}

func CountryCacheKey(name string) string {
	return fmt.Sprintf("country:%s", name)
}
