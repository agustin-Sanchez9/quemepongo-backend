package models

type Data struct{
	Time                      []string   `json:"time"`
	Precipitation_probability []int      `json:"precipitation_probability"`
	Precipitation             []float32  `json:"precipitation"`
	Temperature               []float32  `json:"temperature_2m"`
	Apparent_temperature      []float32  `json:"apparent_temperature"`
	Cloud_cover               []int      `json:"cloud_cover"`
	Wind_speed                []float32  `json:"wind_speed_10m"`
	Uv_index                  []float32  `json:"uv_index"`
	Is_day                    []int      `json:"is_day"`
}