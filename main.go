package main
import (
 "log"
 "os"
 "os/signal"
 "syscall"

 "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
 bot, err := tgbotapi.NewBotAPI("9152863729:AAEBkfe7fZHs0dQZXvs5sE6kUfhE3_bERRA")
 if err != nil {
  log.Panic(err)
 }

 bot.Debug = true

 u := tgbotapi.NewUpdate(0)
 u.Timeout = 60

 updates := bot.GetUpdatesChan(u)

 go func() {
  for update := range updates {
   if update.Message == nil {
    continue
   }

   msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Привет! Бот запущен и работает.")
   msg.ReplyToMessageID = update.Message.MessageID

   bot.Send(msg)
  }
 }()

 stop := make(chan os.Signal, 1)
 signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
 <-stop
}
