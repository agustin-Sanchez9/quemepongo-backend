package models

type Data struct {
	Time                     []string  `json:"time"`
	PrecipitationProbability []int     `json:"precipitation_probability"`
	Precipitation            []float32 `json:"precipitation"`
	Temperature              []float32 `json:"temperature_2m"`
	ApparentTemperature      []float32 `json:"apparent_temperature"`
	CloudCover               []int     `json:"cloud_cover"`
	WindSpeed                []float32 `json:"wind_speed_10m"`
	UvIndex                  []float32 `json:"uv_index"`
	IsDay                    []int     `json:"is_day"`
}