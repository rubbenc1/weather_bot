package bot

import (
	"log"
	"time"
	"weather_bot/internal/weather"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type Bot struct {
	api *tgbotapi.BotAPI
	weather *weather.Service
}

func New(token string, ws *weather.Service) (*Bot, error) {
	api, err:=tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	return &Bot{
		api: api,
		weather: ws,
	}, nil
}

func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates,_ := b.api.GetUpdatesChan(u)
	time.Sleep(time.Millisecond * 500)
	updates.Clear()

	for update := range updates {
		if update.Message == nil {
			continue
		}
		if update.Message.IsCommand() {
			b.handleCommand(update.Message)
		}else if update.Message.Location != nil {
			log.Printf("Локация: Lat=%f, Lon=%f", update.Message.Location.Latitude, update.Message.Location.Longitude)
			b.handleLocation(update.Message)
		}
	}
}