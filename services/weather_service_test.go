package services

import (
	"testing"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
)

func TestCalculateClothing(t *testing.T) {
	tests := []struct {
		name     string
		forecast models.Forecast
		index    int
		expected models.Response
	}{
		{
			name: "Hot sunny day: Shorts, Musculosa, Open Footwear, Sunscreen, Hat/Glasses",
			forecast: models.Forecast{
				Hourly: models.Data{
					UvIndex:                  []float32{10.0},
					CloudCover:               []int{10},
					IsDay:                    []int{1},
					PrecipitationProbability: []int{0},
					Precipitation:            []float32{0.0},
					Temperature:              []float32{31.0},
					ApparentTemperature:      []float32{32.0},
					WindSpeed:                []float32{10.0},
					Time:                     []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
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
				WeatherSummary: models.WeatherSummary{
					Time:                     "2024-01-01T00:00",
					Temperature:              31.0,
					ApparentTemperature:      32.0,
					PrecipitationProbability: 0,
					Precipitation:            0.0,
					WindSpeed:                10.0,
					CloudCover:               10,
					UvIndex:                  10.0,
					IsDay:                    1,
				},
			},
		},
		{
			name: "Cold rainy day: Jacket, Hoodie, Long Pants, Boots, Umbrella, Long Tshirt",
			forecast: models.Forecast{
				Hourly: models.Data{
					UvIndex:                  []float32{1.0},
					CloudCover:               []int{100},
					IsDay:                    []int{1},
					PrecipitationProbability: []int{80},
					Precipitation:            []float32{10.0},
					Temperature:              []float32{6.0},
					ApparentTemperature:      []float32{5.0},
					WindSpeed:                []float32{15.0},
					Time:                     []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 0,
				Glasses:   0,
				Hat:       0,
				Umbrella:  1, // Prob >= 70 && Precip > 4
				Jacket:    1, // Temp <= 10
				Hoodie:    1, // Temp <= 23
				Tshirt:    2, // Temp < 10 (Larga)
				Pants:     1, // Temp < 25 (Largo)
				Footwear:  2, // Precip > 7 (Botas)
				WeatherSummary: models.WeatherSummary{
					Time:                     "2024-01-01T00:00",
					Temperature:              6.0,
					ApparentTemperature:      5.0,
					PrecipitationProbability: 80,
					Precipitation:            10.0,
					WindSpeed:                15.0,
					CloudCover:               100,
					UvIndex:                  1.0,
					IsDay:                    1,
				},
			},
		},
		{
			name: "Windy cool day: Jacket, Hoodie, Short Tshirt, Sneakers",
			forecast: models.Forecast{
				Hourly: models.Data{
					UvIndex:                  []float32{3.0},
					CloudCover:               []int{50},
					IsDay:                    []int{1},
					PrecipitationProbability: []int{0},
					Precipitation:            []float32{0.0},
					Temperature:              []float32{19.0},
					ApparentTemperature:      []float32{18.0},
					WindSpeed:                []float32{25.0},
					Time:                     []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 0,
				Glasses:   0,
				Hat:       0,
				Umbrella:  0,
				Jacket:    1, // Wind > 20 && Temp <= 20
				Hoodie:    1, // Wind > 20 && Temp <= 25
				Tshirt:    1, // 10 <= Temp < 30 (Corta)
				Pants:     1, // Temp < 25 (Largo)
				Footwear:  1, // Default (Zapatillas)
				WeatherSummary: models.WeatherSummary{
					Time:                     "2024-01-01T00:00",
					Temperature:              19.0,
					ApparentTemperature:      18.0,
					PrecipitationProbability: 0,
					Precipitation:            0.0,
					WindSpeed:                25.0,
					CloudCover:               50,
					UvIndex:                  3.0,
					IsDay:                    1,
				},
			},
		},
		{
			name: "Mild day: No special gear, Short Tshirt, Long Pants",
			forecast: models.Forecast{
				Hourly: models.Data{
					UvIndex:                  []float32{4.0},
					CloudCover:               []int{30},
					IsDay:                    []int{1},
					PrecipitationProbability: []int{0},
					Precipitation:            []float32{0.0},
					Temperature:              []float32{24.0},
					ApparentTemperature:      []float32{24.0},
					WindSpeed:                []float32{5.0},
					Time:                     []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 0,
				Glasses:   0,
				Hat:       0,
				Umbrella:  0,
				Jacket:    0,
				Hoodie:    0, // Temp 24 not <= 23
				Tshirt:    1, // 10 <= Temp < 30
				Pants:     1, // Temp < 25
				Footwear:  1,
				WeatherSummary: models.WeatherSummary{
					Time:                     "2024-01-01T00:00",
					Temperature:              24.0,
					ApparentTemperature:      24.0,
					PrecipitationProbability: 0,
					Precipitation:            0.0,
					WindSpeed:                5.0,
					CloudCover:               30,
					UvIndex:                  4.0,
					IsDay:                    1,
				},
			},
		},
		{
			name: "Extreme UV",
			forecast: models.Forecast{
				Hourly: models.Data{
					UvIndex:                  []float32{15.0},
					Temperature:              []float32{20.0},
					ApparentTemperature:      []float32{20.0},
					CloudCover:               []int{100},
					IsDay:                    []int{1},
					PrecipitationProbability: []int{0},
					Precipitation:            []float32{0.0},
					WindSpeed:                []float32{0.0},
					Time:                     []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 3, // UV >= 14
				Hoodie:    1, // Temp 20 <= 23
				Tshirt:    1, // 10 <= Temp < 30
				Pants:     1,
				Footwear:  1,
				WeatherSummary: models.WeatherSummary{
					Time:                     "2024-01-01T00:00",
					Temperature:              20.0,
					ApparentTemperature:      20.0,
					PrecipitationProbability: 0,
					Precipitation:            0.0,
					WindSpeed:                0.0,
					CloudCover:               100,
					UvIndex:                  15.0,
					IsDay:                    1,
				},
			},
		},
		{
			name: "Boundary values: Temp 10, UV 5, Cloud 20",
			forecast: models.Forecast{
				Hourly: models.Data{
					UvIndex:                  []float32{5.0},
					Temperature:              []float32{10.0},
					ApparentTemperature:      []float32{10.0},
					CloudCover:               []int{20},
					IsDay:                    []int{1},
					PrecipitationProbability: []int{0},
					Precipitation:            []float32{0.0},
					WindSpeed:                []float32{10.0},
					Time:                     []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 1, // UV == 5
				Glasses:   1, // Cloud == 20 && Day
				Hat:       1, // Cloud == 20 && Day
				Umbrella:  0,
				Jacket:    1, // Temp == 10 (<= 10)
				Hoodie:    1, // Temp == 10 (<= 23)
				Tshirt:    1, // Temp == 10 (10 <= Temp < 30)
				Pants:     1, // Temp < 25
				Footwear:  1,
				WeatherSummary: models.WeatherSummary{
					Time:                     "2024-01-01T00:00",
					Temperature:              10.0,
					ApparentTemperature:      10.0,
					PrecipitationProbability: 0,
					Precipitation:            0.0,
					WindSpeed:                10.0,
					CloudCover:               20,
					UvIndex:                  5.0,
					IsDay:                    1,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateClothing(&tt.forecast, tt.index)
			if err != nil {
				t.Fatalf("CalculateClothing() unexpected error: %v", err)
			}
			if got != tt.expected {
				t.Errorf("CalculateClothing() = %+v, want %+v", got, tt.expected)
			}
		})
	}
}

func TestCalculateClothing_IndexOutOfBounds(t *testing.T) {
	forecast := models.Forecast{
		Hourly: models.Data{
			Time: []string{"2024-01-01T00:00"},
		},
	}

	_, err := CalculateClothing(&forecast, 5)
	if err == nil {
		t.Error("expected error for out of bounds index, got nil")
	}
}

func TestCalculateClothing_NilForecast(t *testing.T) {
	_, err := CalculateClothing(nil, 0)
	if err == nil {
		t.Error("expected error for nil forecast, got nil")
	}
}
