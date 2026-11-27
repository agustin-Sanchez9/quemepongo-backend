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

// ReverseGeocode queries the Nominatim OpenStreetMap API to resolve coordinates into a Location.
func ReverseGeocode(lat, lon float64) (*models.Location, error) {
	return ReverseGeocodeWithClient(defaultHTTPClient, lat, lon)
}

// ReverseGeocodeWithClient queries the Nominatim OpenStreetMap API using a provided HTTPClient.
func ReverseGeocodeWithClient(client HTTPClient, lat, lon float64) (*models.Location, error) {
	u, err := url.Parse("https://nominatim.openstreetmap.org/reverse")
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("lat", fmt.Sprintf("%.5f", lat))
	q.Set("lon", fmt.Sprintf("%.5f", lon))
	q.Set("format", "jsonv2")
	q.Set("accept-language", "es")
	q.Set("zoom", "14")
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	// Nominatim Usage Policy requires a valid User-Agent header identifying the application.
	req.Header.Set("User-Agent", "QueMePongo/1.0 (https://github.com/agustin-Sanchez9/quemepongo-backend)")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code from reverse geocoding API: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var nomResp models.NominatimReverseResponse
	if err := json.Unmarshal(data, &nomResp); err != nil {
		return nil, err
	}

	addr := nomResp.Address
	locality := firstNonEmpty(
		addr.City,
		addr.Town,
		addr.Village,
		addr.Suburb,
		addr.Municipality,
		addr.CityDistrict,
		addr.County,
		nomResp.Name,
	)

	if locality == "" {
		return nil, fmt.Errorf("could not determine locality name for coordinates")
	}

	admin1 := firstNonEmpty(addr.State, addr.StateDistrict, addr.County)

	return &models.Location{
		Name:      locality,
		Admin1:    admin1,
		Country:   addr.Country,
		Latitude:  lat,
		Longitude: lon,
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
