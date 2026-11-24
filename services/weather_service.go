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

	dataLen := len(forecast.Hourly.Time)
	if index < 0 || index >= dataLen {
		return models.Response{}, fmt.Errorf("%w: index=%d, data length=%d", ErrIndexOutOfBounds, index, dataLen)
	}

	if len(forecast.Hourly.UvIndex) <= index ||
		len(forecast.Hourly.CloudCover) <= index ||
		len(forecast.Hourly.IsDay) <= index ||
		len(forecast.Hourly.PrecipitationProbability) <= index ||
		len(forecast.Hourly.Precipitation) <= index ||
		len(forecast.Hourly.ApparentTemperature) <= index ||
		len(forecast.Hourly.WindSpeed) <= index {
		return models.Response{}, fmt.Errorf("%w: incomplete hourly forecast slices at index=%d", ErrIndexOutOfBounds, index)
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

	uv := forecast.Hourly.UvIndex[index]
	cloudCover := forecast.Hourly.CloudCover[index]
	isDay := forecast.Hourly.IsDay[index]
	precipProb := forecast.Hourly.PrecipitationProbability[index]
	precip := forecast.Hourly.Precipitation[index]
	temp := forecast.Hourly.ApparentTemperature[index]
	wind := forecast.Hourly.WindSpeed[index]

	/////////////////////////////////////// Determinacion de protector solar ///////////////////////////////////////////////////////////////
	// si uv_index entre 5 y 8 recomendar protector si se estara mas de 60min al sol
	if uv >= 5 && uv < 9 {
		sunscreen = 1
	} else if uv >= 9 && uv < 14 {
		// si uv_index entre 9 y 13 recomendar protector si se estara mas de 30min al sol
		sunscreen = 2
	} else if uv >= 14 {
		// si uv_index 14 o mas recomendar protector si se estara mas de 10min al sol
		sunscreen = 3
	}

	/////////////////////////////////////// Determinacion de anteojos y gorro ///////////////////////////////////////////////////////////////
	// si esta nublado en 20% o menos y es de dia recomendar
	if cloudCover <= 20 && isDay == 1 {
		glasses = 1
		hat = 1
	}

	/////////////////////////////////////// Determinacion de paraguas y campera ///////////////////////////////////////////////////////////////
	// Si prob lluvia >= 70% y precipitacion > 4mm recomendar paraguas (y campera si temp <= 20)
	if precipProb >= 70 && precip > 4 {
		umbrella = 1
		if temp <= 20 {
			jacket = 1
		}
	}
	if temp <= 10 {
		jacket = 1
	}
	if wind > 20 && temp <= 20 {
		jacket = 1
	}

	/////////////////////////////////////// Determinacion de buzo ///////////////////////////////////////////////////////////////
	// 23 grados o menos, o viento > 20 km/h con 25 grados o menos
	if temp <= 23 || (wind > 20 && temp <= 25) {
		hoodie = 1
	}

	/////////////////////////////////////// Determinacion de remera ///////////////////////////////////////////////////////////////
	// 30 grados o mas: musculosa (0)
	// Entre 10 y 30 grados: remera corta (1)
	// Menos de 10 grados: remera larga (2)
	if temp >= 30 {
		tshirt = 0
	} else if temp >= 10 {
		tshirt = 1
	} else {
		tshirt = 2
	}

	/////////////////////////////////////// Determinacion de pantalones ///////////////////////////////////////////////////////////////
	// 25 grados o mas recomendar pantalon corto (0), de lo contrario recomendar largo (1)
	if temp >= 25 {
		pants = 0
	} else {
		pants = 1
	}

	/////////////////////////////////////// Determinacion de calzado ///////////////////////////////////////////////////////////////
	// Precipitacion > 7mm: botas (2)
	// Temp > 30 y baja prob de lluvia (< 20%): calzado abierto (0)
	// Caso contrario: zapatillas (1)
	if precip > 7 {
		footwear = 2
	} else if temp > 30 && precipProb < 20 {
		footwear = 0
	} else {
		footwear = 1
	}

	var actualTemp float32
	if len(forecast.Hourly.Temperature) > index {
		actualTemp = forecast.Hourly.Temperature[index]
	} else {
		actualTemp = temp
	}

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
		WeatherSummary: models.WeatherSummary{
			Time:                     forecast.Hourly.Time[index],
			Temperature:              actualTemp,
			ApparentTemperature:      temp,
			PrecipitationProbability: precipProb,
			Precipitation:            precip,
			WindSpeed:                wind,
			CloudCover:               cloudCover,
			UvIndex:                  uv,
			IsDay:                    isDay,
		},
	}

	return response, nil
}
