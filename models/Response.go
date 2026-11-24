package models

// WeatherSummary contains the meteorological context used to generate the clothing recommendation.
type WeatherSummary struct {
	Time                     string  `json:"time"`
	Temperature              float32 `json:"temperature"`
	ApparentTemperature      float32 `json:"apparent_temperature"`
	PrecipitationProbability int     `json:"precipitation_probability"`
	Precipitation            float32 `json:"precipitation"`
	WindSpeed                float32 `json:"wind_speed"`
	CloudCover               int     `json:"cloud_cover"`
	UvIndex                  float32 `json:"uv_index"`
	IsDay                    int     `json:"is_day"`
}

type Response struct {
	Sunscreen      int            `json:"sunscreen"` // 0=no 1=+60min sol 2=+30min sol 3=+10min sol
	Glasses        int            `json:"glasses"`   // 0=no 1=si
	Umbrella       int            `json:"umbrella"`  // 0=no 1=si
	Hat            int            `json:"hat"`       // 0=no 1=si
	Jacket         int            `json:"jacket"`    // 0=no 1=si
	Hoodie         int            `json:"hoodie"`    // 0=no 1=si
	Tshirt         int            `json:"tshirt"`    // 0=musculosa 1=corta 2=larga
	Pants          int            `json:"pants"`     // 0=corto 1=largo
	Footwear       int            `json:"footwear"`  // 0=ojotas 1=zapatillas 2=botas
	WeatherSummary WeatherSummary `json:"weather_summary"`
}