package transformers

import "country-search/models"

// Converts external API response → internal simplified model
func TransformRestCountryToResponse(apiResp *models.RestCountryAPIResponse) *models.CountryResponse {
	capital := "N/A"
	if len(apiResp.Capital) > 0 {
		capital = apiResp.Capital[0]
	}

	currencySymbol := "N/A"
	for _, c := range apiResp.Currencies {
		currencySymbol = c.Symbol
		break
	}

	return &models.CountryResponse{
		Name:       apiResp.Name.Common,
		Capital:    capital,
		Currency:   currencySymbol,
		Population: apiResp.Population,
	}
}
