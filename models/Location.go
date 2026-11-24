package models

// Location represents a single geographical place returned to the client.
type Location struct {
	Name      string  `json:"name"`
	Admin1    string  `json:"admin1"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// GeocodingResponse represents the JSON structure returned by the Open-Meteo Geocoding API.
type GeocodingResponse struct {
	Results []Location `json:"results"`
}
