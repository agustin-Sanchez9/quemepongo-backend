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

// NominatimReverseResponse represents the JSON structure returned by the Nominatim Reverse Geocoding API.
type NominatimReverseResponse struct {
	Name    string           `json:"name"`
	Address NominatimAddress `json:"address"`
}

// NominatimAddress contains the address hierarchy returned by Nominatim.
type NominatimAddress struct {
	City          string `json:"city"`
	Town          string `json:"town"`
	Village       string `json:"village"`
	Suburb        string `json:"suburb"`
	Municipality  string `json:"municipality"`
	CityDistrict  string `json:"city_district"`
	County        string `json:"county"`
	StateDistrict string `json:"state_district"`
	State         string `json:"state"`
	Country       string `json:"country"`
}
