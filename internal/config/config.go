package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	API_TOKEN     string
	WEATHER_TOKEN string
}

func LoadConfig() *Config {
	envPath := "../.env"
	if err:=godotenv.Load(envPath);err!=nil {
		log.Println("No .env file found, using system environment variables")
	}
	return &Config{
		API_TOKEN: os.Getenv("API_TOKEN"),
		WEATHER_TOKEN: os.Getenv("WEATHER_TOKEN"),
	}
}