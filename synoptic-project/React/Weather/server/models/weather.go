package models

type WeatherResponse struct {
	Current struct {
		Interval           int     `json:"interval"`
		Rain               float64 `json:"rain"`
		RelativeHumidity2m int     `json:"relative_humidity_2m"`
		Temperature2m      float64 `json:"temperature_2m"`
		Time               string  `json:"time"`
		WeatherCode        int     `json:"weather_code"`
	} `json:"current"`
	CurrentUnits struct {
		Interval           string `json:"interval"`
		Rain               string `json:"rain"`
		RelativeHumidity2m string `json:"relative_humidity_2m"`
		Temperature2m      string `json:"temperature_2m"`
		Time               string `json:"time"`
		WeatherCode        string `json:"weather_code"`
	} `json:"current_units"`
	Elevation            float64 `json:"elevation"`
	GenerationTimeMs     float64 `json:"generationtime_ms"`
	Latitude             float64 `json:"latitude"`
	Longitude            float64 `json:"longitude"`
	Timezone             string  `json:"timezone"`
	TimezoneAbbreviation string  `json:"timezone_abbreviation"`
	UtcOffsetSeconds     int     `json:"utc_offset_seconds"`
}

type GeoDataResponse struct {
	City string `json:"city"`
}
