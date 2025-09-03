package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"weather/models"

	"github.com/gin-gonic/gin"
)

func GetWeather(c *gin.Context) {
	lat := c.Query("lat")
	lon := c.Query("lon")

	if lat == "" || lon == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "latitude and longitude are required"})
		return
	}

	// Call the weather API
	weatherData, error := getWeatherData(lat, lon, c)
	if error {
		return
	}

	// Less than 70% relative humidity +
	// Temperature of 21°C or more + 8-12mph of sustained wind =
	// Perfect Drying Results in 1 hour
	Washing := ""

	if (weatherData.Current.RelativeHumidity2m < 70) && (weatherData.Current.Temperature2m >= 21) {
		Washing = "Perfect Drying Results in 1 hour"
	} else {
		Washing = "Not Perfect Drying Results in 1 hour"
	}

	now := time.Now()

	// Format the date as "Today, Friday, May 2"
	formattedDate := fmt.Sprintf("Today, %s, %s %d", now.Weekday(), now.Month(), now.Day())

	// Return the weather data as JSON
	c.HTML(200, "weather-card", gin.H{
		"Temperature": weatherData.Current.Temperature2m,
		"Humidity":    weatherData.Current.RelativeHumidity2m,
		"Rain":        weatherData.Current.Rain,
		"Washing":     Washing,
		"Date":        formattedDate,
	})
}

func getWeatherData(lat string, lon string, c *gin.Context) (models.WeatherResponse, bool) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%s&longitude=%s&current=temperature_2m,relative_humidity_2m,rain,weather_code", lat, lon)

	resp, err := http.Get(url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch weather data"})
		return models.WeatherResponse{}, true
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(resp.StatusCode, gin.H{"error": "failed to fetch weather data"})
		return models.WeatherResponse{}, true
	}

	var weatherData models.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse weather data"})
		return models.WeatherResponse{}, true
	}
	return weatherData, false
}
