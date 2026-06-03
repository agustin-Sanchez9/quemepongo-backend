package services

import (
	"errors"
	"fmt"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
)

// ErrIndexOutOfBounds is returned when the calculated index is outside the forecast data range.
var ErrIndexOutOfBounds = errors.New("index out of bounds for forecast data")

// CalculateClothing determines clothing recommendations based on forecast data at a given index.
func CalculateClothing(forecast *models.Forecast, index int) (models.Response, error) {
	if forecast == nil {
		return models.Response{}, errors.New("forecast is nil")
	}

	if index < 0 || index >= len(forecast.Hourly.Time) {
		return models.Response{}, fmt.Errorf("%w: index=%d, data length=%d", ErrIndexOutOfBounds, index, len(forecast.Hourly.Time))
	}

	// Inicializacion de variables
	sunscreen := 0
	glasses := 0
	umbrella := 0
	hat := 0
	jacket := 0
	hoodie := 0
	tshirt := 0
	pants := 0
	footwear := 0

	/////////////////////////////////////// Determinacion de protector solar ///////////////////////////////////////////////////////////////
	// uv_index > 5
	if forecast.Hourly.Uv_index[index] > 5 && forecast.Hourly.Uv_index[index] < 9 {
		sunscreen = 1
	}
	if forecast.Hourly.Uv_index[index] >= 9 && forecast.Hourly.Uv_index[index] < 14 {
		sunscreen = 2
	}
	if forecast.Hourly.Uv_index[index] >= 14 {
		sunscreen = 3
	}

	/////////////////////////////////////// Determinacion de anteojos y gorro  ///////////////////////////////////////////////////////////////
	// is_day = 1 AND cloud_cover < 20
	if forecast.Hourly.Cloud_cover[index] < 20 && forecast.Hourly.Is_day[index] == 1 {
		glasses = 1
		hat = 1
	}

	/////////////////////////////////////// Determinacion de paraguas y campera ///////////////////////////////////////////////////////////////
	// Paraguas: precipitation_probability > 70 AND precipitation > 4.00
	if forecast.Hourly.Precipitation_probability[index] > 70 && forecast.Hourly.Precipitation[index] > 4 {
		umbrella = 1
	}
	// Campera: precipitation_probability > 70 OR temperature < 10 OR wind_speed > 20
	if forecast.Hourly.Precipitation_probability[index] > 70 || forecast.Hourly.Apparent_temperature[index] < 10 || forecast.Hourly.Wind_speed[index] > 20 {
		jacket = 1
	}

	/////////////////////////////////////// Determinacion de buzo ///////////////////////////////////////////////////////////////
	// temperature < 23
	if forecast.Hourly.Apparent_temperature[index] < 23 {
		hoodie = 1
	}

	/////////////////////////////////////// Determinacion de remera ///////////////////////////////////////////////////////////////
	// temperature > 30 (musculosa)
	if forecast.Hourly.Apparent_temperature[index] > 30 {
		tshirt = 0
	}
	// 10 < temperature < 30 (remera corta)
	if forecast.Hourly.Apparent_temperature[index] > 10 && forecast.Hourly.Apparent_temperature[index] < 30 {
		tshirt = 1
	}
	// temperature < 10 (remera larga)
	if forecast.Hourly.Apparent_temperature[index] < 10 {
		tshirt = 2
	}

	/////////////////////////////////////// Determinacion de pantalones ///////////////////////////////////////////////////////////////
	// temperature > 27 (corto), temperature <= 27 (largo)
	if forecast.Hourly.Apparent_temperature[index] > 27 {
		pants = 0
	} else {
		pants = 1
	}

	/////////////////////////////////////// Determinacion de calzado ///////////////////////////////////////////////////////////////
	// precipitation > 7 (botas)
	if forecast.Hourly.Precipitation[index] > 7 {
		footwear = 2
	} else {
		// temperature > 30 AND precipitation_probability < 20 (calzado abierto)
		if forecast.Hourly.Apparent_temperature[index] > 30 && forecast.Hourly.Precipitation_probability[index] < 20 {
			footwear = 0
		} else {
			footwear = 1
		}
	}

	// Creacion de la respuesta con los valores calculados
	response := models.Response{
		Sunscreen: sunscreen,
		Glasses:   glasses,
		Umbrella:  umbrella,
		Hat:       hat,
		Jacket:    jacket,
		Hoodie:    hoodie,
		Tshirt:    tshirt,
		Pants:     pants,
		Footwear:  footwear,
	}

	return response, nil
}
