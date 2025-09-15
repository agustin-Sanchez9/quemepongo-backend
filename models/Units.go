package models

type Units struct{
	Time                      string `json:"time"`
	Precipitation_probability string `json:"precipitation_probability"`
	Precipitation             string `json:"precipitation"`
	Temperature               string `json:"temperature_2m"`
	Apparent_temperature      string `json:"apparent_temperature"`
	Cloud_cover               string `json:"cloud_cover"`
	Wind_speed                string `json:"wind_speed_10m"`
	Uv_index                  string `json:"uv_index"`
	Is_day                    string `json:"is_day"`
}