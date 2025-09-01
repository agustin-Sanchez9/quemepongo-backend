package models

type Forecast struct{
	Latitude              float32 `json:"latitude"`
	Longitude             float32 `json:"longitude"`
	Generationtime_ms     float32 `json:"generationtime_ms"`
	Utc_offset_seconds    int     `json:"utc_offset_seconds"`
	Timezone              string  `json:"timezone"`
	Timezone_abbreviation string  `json:"timezone_abbreviation"`
	Elevation             float32 `json:"elevation"`
	Hourly_units          Units   `json:"hourly_units"`
	Hourly                Data    `json:"hourly"`
}