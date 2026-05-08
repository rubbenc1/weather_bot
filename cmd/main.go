package main

import (
	"log"
	"weather_bot/internal/bot"
	"weather_bot/internal/config"
	"weather_bot/internal/weather"
)

func main() {
	cfg:=config.LoadConfig()
	weatherSvc:=weather.NewService(cfg.WEATHER_TOKEN)
	tgBot, err:=bot.New(cfg.API_TOKEN,weatherSvc)
	if err != nil {
		log.Fatal(err)
	}
	tgBot.Start()
}