package weather

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Service struct {
	apiKey string
}

func NewService(apiKey string) *Service {
	return &Service{
		apiKey: apiKey,
	}
}

type MainWeather struct {
    Temp      float64 `json:"temp"`
    FeelsLike float64 `json:"feels_like"`
}

type WeatherCondition struct {
    Description string `json:"description"`
}

type WeatherResponse struct {
    Main    MainWeather        `json:"main"`
    Weather []WeatherCondition `json:"weather"`
    Name    string             `json:"name"`
}


func (s *Service) GetWeatherByCoords(lat, lon float64) (string, error) {
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&units=metric&appid=%s", lat, lon, s.apiKey)

    resp, err := http.Get(url)
    if err != nil {
        log.Printf("Ошибка запроса: %v", err)
        return "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        log.Printf("OpenWeather вернул ошибку: %d. Проверь подписку на One Call 3.0", resp.StatusCode)
        return "", fmt.Errorf("API error: %d", resp.StatusCode)
    }

    var data WeatherResponse
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        log.Printf("Ошибка парсинга JSON: %v", err)
        return "", err
    }
	desc := "нет описания"
	if len(data.Weather) > 0 {
		desc = data.Weather[0].Description
	}

	// Формируем итоговую строку для бота
	result := fmt.Sprintf("🌍 Место: %s\n🌡 Температура: %.1f°C\n☁️ На улице: %s\n🤔 Ощущается как: %.1f°C", 
		data.Name, 
		data.Main.Temp, 
		desc, 
		data.Main.FeelsLike,
	)

	return result, nil
}
