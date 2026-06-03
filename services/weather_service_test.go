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
					Uv_index:                  []float32{10.0},
					Cloud_cover:               []int{10},
					Is_day:                    []int{1},
					Precipitation_probability: []int{0},
					Precipitation:             []float32{0.0},
					Apparent_temperature:      []float32{32.0},
					Wind_speed:                []float32{10.0},
					Time:                      []string{"2024-01-01T00:00"},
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
			},
		},
		{
			name: "Cold rainy day: Jacket, Hoodie, Long Pants, Boots, Umbrella, Long Tshirt",
			forecast: models.Forecast{
				Hourly: models.Data{
					Uv_index:                  []float32{1.0},
					Cloud_cover:               []int{100},
					Is_day:                    []int{1},
					Precipitation_probability: []int{80},
					Precipitation:             []float32{10.0},
					Apparent_temperature:      []float32{5.0},
					Wind_speed:                []float32{15.0},
					Time:                      []string{"2024-01-01T00:00"},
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
			},
		},
		{
			name: "Windy cool day: Jacket, Hoodie, Short Tshirt, Sneakers",
			forecast: models.Forecast{
				Hourly: models.Data{
					Uv_index:                  []float32{3.0},
					Cloud_cover:               []int{50},
					Is_day:                    []int{1},
					Precipitation_probability: []int{0},
					Precipitation:             []float32{0.0},
					Apparent_temperature:      []float32{18.0},
					Wind_speed:                []float32{25.0},
					Time:                      []string{"2024-01-01T00:00"},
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
			},
		},
		{
			name: "Mild day: No special gear, Short Tshirt, Long Pants",
			forecast: models.Forecast{
				Hourly: models.Data{
					Uv_index:                  []float32{4.0},
					Cloud_cover:               []int{30},
					Is_day:                    []int{1},
					Precipitation_probability: []int{0},
					Precipitation:             []float32{0.0},
					Apparent_temperature:      []float32{24.0},
					Wind_speed:                []float32{5.0},
					Time:                      []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 0,
				Glasses:   0,
				Hat:       0,
				Umbrella:  0,
				Jacket:    0,
				Hoodie:    0, // Temp 24 not < 23
				Tshirt:    1, // 10 < Temp < 30
				Pants:     1, // Temp <= 27
				Footwear:  1,
			},
		},
		{
			name: "Extreme UV",
			forecast: models.Forecast{
				Hourly: models.Data{
					Uv_index:                  []float32{15.0},
					Apparent_temperature:      []float32{20.0},
					Cloud_cover:               []int{100},
					Is_day:                    []int{1},
					Precipitation_probability: []int{0},
					Precipitation:             []float32{0.0},
					Wind_speed:                []float32{0.0},
					Time:                      []string{"2024-01-01T00:00"},
				},
			},
			index: 0,
			expected: models.Response{
				Sunscreen: 3, // UV >= 14
				Hoodie:    1, // Temp 20 <= 23
				Tshirt:    1, // Defaults for others based on 0/empty values
				Pants:     1,
				Footwear:  1,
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
