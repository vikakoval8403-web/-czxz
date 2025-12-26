package main

import (
	"log"
	"os"
	"strings"

	"moviebot/internal/api/tmdb"
    "moviebot/internal/bot/handlers/movies"
    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
    "github.com/joho/godotenv"
)

func main() {
	// Завантажуємо .env
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не знайдено, використовуються системні змінні")
	}

	token := os.Getenv("TELEGRAM_TOKEN")
	apiKey := os.Getenv("TMDB_API_KEY")

	if token == "" || apiKey == "" {
		log.Fatal("Помилка: TELEGRAM_TOKEN або TMDB_API_KEY не встановлені!")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal("Помилка ініціалізації бота:", err)
	}

	// Використовуємо змінні з .env для гнучкості
	tmdbClient := tmdb.NewTMDBClient(
		apiKey,
		"https://api.themoviedb.org/3",
		"https://image.tmdb.org/t/p/w500",
	)

	botContext := movies.BotContext{Bot: bot, TMDBClient: tmdbClient}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	log.Printf("Бот @%s запущений...", bot.Self.UserName)

	for update := range updates {
		// Обробка текстових команд
		if update.Message != nil && update.Message.IsCommand() {
			switch update.Message.Command() {
			case "movie":
				movies.HandleMovieCommand(&botContext, update.Message)
			case "trending":
				movies.HandleTrendingCommand(&botContext, update.Message)
			}
		}

		// Обробка кнопок (Callback)
		if update.CallbackQuery != nil && strings.HasPrefix(update.CallbackQuery.Data, "similar_") {
			movies.HandleSimilarCallback(&botContext, update.CallbackQuery)
		}
	}
}
