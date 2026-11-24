package models

type Forecast struct {
	Latitude             float32 `json:"latitude"`
	Longitude            float32 `json:"longitude"`
	GenerationtimeMs     float32 `json:"generationtime_ms"`
	UtcOffsetSeconds     int     `json:"utc_offset_seconds"`
	Timezone             string  `json:"timezone"`
	TimezoneAbbreviation string  `json:"timezone_abbreviation"`
	Elevation            float32 `json:"elevation"`
	HourlyUnits          Units   `json:"hourly_units"`
	Hourly               Data    `json:"hourly"`
}