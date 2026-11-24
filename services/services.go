package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
)

// HTTPClient defines the interface for performing HTTP requests.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

var defaultHTTPClient HTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// FetchForecast fetches the weather forecast for the given coordinates using the default HTTP client.
func FetchForecast(lat, lon string) (*models.Forecast, error) {
	return FetchForecastWithClient(defaultHTTPClient, lat, lon)
}

// FetchForecastWithClient fetches the weather forecast using a provided HTTPClient.
func FetchForecastWithClient(client HTTPClient, lat, lon string) (*models.Forecast, error) {
	u, err := url.Parse("https://api.open-meteo.com/v1/forecast")
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("latitude", lat)
	q.Set("longitude", lon)
	q.Set("hourly", "precipitation_probability,precipitation,temperature_2m,apparent_temperature,cloud_cover,wind_speed_10m,uv_index,is_day")
	q.Set("timezone", "auto")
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
		return nil, fmt.Errorf("unexpected status code from weather API: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var forecast models.Forecast
	if err := json.Unmarshal(data, &forecast); err != nil {
		return nil, err
	}

	return &forecast, nil
}