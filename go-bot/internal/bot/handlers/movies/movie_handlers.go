package movies

import (
	"fmt"
	"moviebot/internal/api/tmdb"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type BotContext struct {
	Bot        *tgbotapi.BotAPI
	TMDBClient *tmdb.TMDBClient
}

func HandleMovieCommand(ctx *BotContext, message *tgbotapi.Message) {
	query := message.CommandArguments()
	if query == "" {
		ctx.Bot.Send(tgbotapi.NewMessage(message.Chat.ID, "❌ Вкажіть назву: `/movie Назва`"))
		return
	}

	movie, err := ctx.TMDBClient.SearchMovie(query)
	if err != nil || movie == nil {
		ctx.Bot.Send(tgbotapi.NewMessage(message.Chat.ID, "🔍 Фільм не знайдено."))
		return
	}
	sendMovieResponse(ctx, message.Chat.ID, movie)
}

func sendMovieResponse(ctx *BotContext, chatID int64, movie *tmdb.Movie) {
	year := "N/A"
	if len(movie.ReleaseDate) >= 4 {
		year = movie.ReleaseDate[:4]
	}

	// Заголовок та опис
	caption := fmt.Sprintf("🎬 *%s*\n\n⭐ Рейтинг: %.1f\n📅 Рік: %s\n\n📖 %s",
		movie.Title, movie.VoteAverage, year, movie.Overview)

	// Якщо опис занадто довгий для Telegram (ліміт 1024 символи для фото)
	if len(caption) > 1024 {
		caption = caption[:1021] + "..."
	}

	if movie.PosterPath == "" {
		msg := tgbotapi.NewMessage(chatID, caption)
		msg.ParseMode = "Markdown"
		ctx.Bot.Send(msg)
		return
	}

	photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileURL("https://image.tmdb.org/t/p/w500"+movie.PosterPath))
	photo.Caption = caption
	photo.ParseMode = "Markdown"

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🎬 Більше схожих", fmt.Sprintf("similar_%d", movie.ID)),
		),
	)
	photo.ReplyMarkup = keyboard
	ctx.Bot.Send(photo)
}

func HandleTrendingCommand(ctx *BotContext, message *tgbotapi.Message) {
	moviesList, err := ctx.TMDBClient.GetTrendingMovies()
	if err != nil || len(moviesList) == 0 {
		ctx.Bot.Send(tgbotapi.NewMessage(message.Chat.ID, "😕 Зараз немає популярних фільмів."))
		return
	}
	// Надсилаємо перший популярний фільм
	sendMovieResponse(ctx, message.Chat.ID, &moviesList[0])
}

func HandleSimilarCallback(ctx *BotContext, query *tgbotapi.CallbackQuery) {
	// Важливо відповісти на callback, щоб прибрати "годинник" на кнопці
	ctx.Bot.Send(tgbotapi.NewCallback(query.ID, "Шукаю схожі..."))

	// Тут можна додати виклик API для пошуку схожих
	ctx.Bot.Send(tgbotapi.NewMessage(query.Message.Chat.ID, "⚙️ Функція пошуку схожих у розробці."))
}
