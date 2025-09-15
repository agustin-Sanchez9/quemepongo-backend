package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
)

func FetchForecast(lat, lon string) (*models.Forecast, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%s&longitude=%s&hourly=precipitation_probability,precipitation,temperature_2m,apparent_temperature,cloud_cover,wind_speed_10m,uv_index,is_day&timezone=auto", lat, lon)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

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