package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

type owmWeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
}

type WeatherDTO struct {
	City        string  `json:"city"`
	Temp        float64 `json:"temp"`
	Humidity    int     `json:"humidity"`
	WindSpeed   float64 `json:"wind_speed"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
}

func GetWeather() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := os.Getenv("OWM_API_KEY")
		if apiKey == "" {
			http.Error(w, "OWM_API_KEY is not set", http.StatusInternalServerError)
			return
		}

		latStr := r.URL.Query().Get("lat")
		lonStr := r.URL.Query().Get("lon")
		lat, errLat := strconv.ParseFloat(latStr, 64)
		lon, errLon := strconv.ParseFloat(lonStr, 64)
		if errLat != nil || errLon != nil {
			http.Error(w, "invalid lat or lon", http.StatusBadRequest)
			return
		}

		endpoint := fmt.Sprintf(
			"https://api.openweathermap.org/data/2.5/weather?lat=%s&lon=%s&appid=%s&units=metric&lang=ja",
			url.QueryEscape(strconv.FormatFloat(lat, 'f', -1, 64)),
			url.QueryEscape(strconv.FormatFloat(lon, 'f', -1, 64)),
			url.QueryEscape(apiKey),
		)

		resp, err := http.Get(endpoint)
		if err != nil {
			http.Error(w, "failed to request weather api", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, fmt.Sprintf("weather api status: %d", resp.StatusCode), http.StatusBadGateway)
			return
		}

		var owm owmWeatherResponse
		if err := json.NewDecoder(resp.Body).Decode(&owm); err != nil {
			http.Error(w, "failed to decode weather response", http.StatusInternalServerError)
			return
		}

		desc := ""
		icon := ""
		if len(owm.Weather) > 0 {
			desc = owm.Weather[0].Description
			icon = owm.Weather[0].Icon
		}

		out := WeatherDTO{
			City:        owm.Name,
			Temp:        owm.Main.Temp,
			Humidity:    owm.Main.Humidity,
			WindSpeed:   owm.Wind.Speed,
			Description: desc,
			Icon:        icon,
		}

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(out)
	}
}
