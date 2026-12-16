package services

import (
	"testing"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
)

func TestCalculateClothing(t *testing.T) {
	tests := []struct {
		name     string
		weather  models.WeatherSummary
		expected models.Response
	}{
		{
			name: "Hot sunny day: Shorts, Musculosa, Open Footwear, Sunscreen, Hat/Glasses",
			weather: models.WeatherSummary{
				Time: "2024-01-01T00:00", Temperature: 31.0, ApparentTemperature: 32.0,
				PrecipitationProbability: 0, Precipitation: 0.0, WindSpeed: 10.0,
				CloudCover: 10, UvIndex: 10.0, IsDay: 1,
			},
			expected: models.Response{
				Sunscreen: 2, // 9 <= UV < 14
				Glasses:   1, // Cloud <= 20 && Day
				Hat:       1, // Cloud <= 20 && Day
				Umbrella:  0,
				Jacket:    0,
				Hoodie:    0,
				Tshirt:    0, // Temp >= 30 (Musculosa)
				Pants:     0, // Temp >= 25 (Corto)
				Footwear:  0, // Temp > 30 (Abierto)
			},
		},
		{
			name: "Cold rainy day: Jacket, Hoodie, Long Pants, Boots, Umbrella, Long Tshirt",
			weather: models.WeatherSummary{
				Time: "2024-01-01T00:00", Temperature: 6.0, ApparentTemperature: 5.0,
				PrecipitationProbability: 80, Precipitation: 10.0, WindSpeed: 15.0,
				CloudCover: 100, UvIndex: 1.0, IsDay: 1,
			},
			expected: models.Response{
				Umbrella: 1, // Prob >= 70 && Precip > 4
				Jacket:   1, // Temp <= 10
				Hoodie:   1, // Temp <= 23
				Tshirt:   2, // Temp < 10 (Larga)
				Pants:    1, // Temp < 25 (Largo)
				Footwear: 2, // Precip > 7 (Botas)
			},
		},
		{
			name: "Windy cool day: Jacket, Hoodie, Short Tshirt, Sneakers",
			weather: models.WeatherSummary{
				Time: "2024-01-01T00:00", Temperature: 19.0, ApparentTemperature: 18.0,
				PrecipitationProbability: 0, Precipitation: 0.0, WindSpeed: 25.0,
				CloudCover: 50, UvIndex: 3.0, IsDay: 1,
			},
			expected: models.Response{
				Jacket:   1, // Wind > 20 && Temp <= 20
				Hoodie:   1, // Wind > 20 && Temp <= 25
				Tshirt:   1, // 10 <= Temp < 30 (Corta)
				Pants:    1, // Temp < 25 (Largo)
				Footwear: 1, // Default (Zapatillas)
			},
		},
		{
			name: "Mild day: No special gear, Short Tshirt, Long Pants",
			weather: models.WeatherSummary{
				Time: "2024-01-01T00:00", Temperature: 24.0, ApparentTemperature: 24.0,
				PrecipitationProbability: 0, Precipitation: 0.0, WindSpeed: 5.0,
				CloudCover: 30, UvIndex: 4.0, IsDay: 1,
			},
			expected: models.Response{
				Hoodie:   0, // Temp 24 not <= 23
				Tshirt:   1, // 10 <= Temp < 30
				Pants:    1, // Temp < 25
				Footwear: 1,
			},
		},
		{
			name: "Extreme UV",
			weather: models.WeatherSummary{
				Time: "2024-01-01T00:00", Temperature: 20.0, ApparentTemperature: 20.0,
				PrecipitationProbability: 0, Precipitation: 0.0, WindSpeed: 0.0,
				CloudCover: 100, UvIndex: 15.0, IsDay: 1,
			},
			expected: models.Response{
				Sunscreen: 3, // UV >= 14
				Hoodie:    1, // Temp 20 <= 23
				Tshirt:    1, // 10 <= Temp < 30
				Pants:     1,
				Footwear:  1,
			},
		},
		{
			name: "Boundary values: Temp 10, UV 5, Cloud 20",
			weather: models.WeatherSummary{
				Time: "2024-01-01T00:00", Temperature: 10.0, ApparentTemperature: 10.0,
				PrecipitationProbability: 0, Precipitation: 0.0, WindSpeed: 10.0,
				CloudCover: 20, UvIndex: 5.0, IsDay: 1,
			},
			expected: models.Response{
				Sunscreen: 1, // UV == 5
				Glasses:   1, // Cloud == 20 && Day
				Hat:       1, // Cloud == 20 && Day
				Jacket:    1, // Temp == 10 (<= 10)
				Hoodie:    1, // Temp == 10 (<= 23)
				Tshirt:    1, // Temp == 10 (10 <= Temp < 30)
				Pants:     1, // Temp < 25
				Footwear:  1,
			},
		},
		{
			name: "Clear night: no glasses or hat",
			weather: models.WeatherSummary{
				Time: "2024-01-01T23:00", Temperature: 26.0, ApparentTemperature: 26.0,
				PrecipitationProbability: 0, Precipitation: 0.0, WindSpeed: 5.0,
				CloudCover: 0, UvIndex: 0.0, IsDay: 0,
			},
			expected: models.Response{
				Tshirt:   1,
				Pants:    0,
				Footwear: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.expected
			want.WeatherSummary = tt.weather

			got := CalculateClothing(tt.weather)
			if got != want {
				t.Errorf("CalculateClothing() = %+v, want %+v", got, want)
			}
		})
	}
}
