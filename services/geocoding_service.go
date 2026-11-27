package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
)

// SearchLocations queries the Open-Meteo Geocoding API using the default HTTP client.
func SearchLocations(query string) ([]models.Location, error) {
	return SearchLocationsWithClient(defaultHTTPClient, query)
}

// SearchLocationsWithClient queries the Open-Meteo Geocoding API using a provided HTTPClient.
func SearchLocationsWithClient(client HTTPClient, query string) ([]models.Location, error) {
	u, err := url.Parse("https://geocoding-api.open-meteo.com/v1/search")
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("name", query)
	q.Set("count", "5")
	q.Set("language", "es")
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code from geocoding API: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var geoResp models.GeocodingResponse
	if err := json.Unmarshal(data, &geoResp); err != nil {
		return nil, err
	}

	if geoResp.Results == nil {
		return []models.Location{}, nil
	}

	return geoResp.Results, nil
}
