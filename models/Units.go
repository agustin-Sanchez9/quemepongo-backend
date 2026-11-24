package models

type Units struct {
	Time                     string `json:"time"`
	PrecipitationProbability string `json:"precipitation_probability"`
	Precipitation            string `json:"precipitation"`
	Temperature              string `json:"temperature_2m"`
	ApparentTemperature      string `json:"apparent_temperature"`
	CloudCover               string `json:"cloud_cover"`
	WindSpeed                string `json:"wind_speed_10m"`
	UvIndex                  string `json:"uv_index"`
	IsDay                    string `json:"is_day"`
}