package bot

import(
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

func (b *Bot) handleCommand(m *tgbotapi.Message) {
	switch m.Command() {
	case "start":
		msg:=tgbotapi.NewMessage(m.Chat.ID, "Привет! Я погодный бот. Нажми на кнопку, чтобы я узнал погоду там, где ты сейчас.")
		btn:=tgbotapi.NewKeyboardButtonLocation("Узнать погоду")
		keyboard:=tgbotapi.NewReplyKeyboard([]tgbotapi.KeyboardButton{btn})
		keyboard.ResizeKeyboard=true
		msg.ReplyMarkup = keyboard
		b.api.Send(msg)
	}
}

func (b *Bot) handleLocation(m *tgbotapi.Message) {
	lat:= m.Location.Latitude
	lon:=m.Location.Longitude
	report, err:=b.weather.GetWeatherByCoords(lat, lon)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(m.Chat.ID, "Не удалось получить данные по погоде..."))
		return
	}

	b.api.Send(tgbotapi.NewMessage(m.Chat.ID, report))
}
