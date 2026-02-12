package main

import (
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Whisper represents a private message
type Whisper struct {
	Text             string
	SenderID         int64
	ReceiverUsername string
	ReadBy           []int64
}

var (
	whispers   = make(map[string]Whisper)
	whispersMu sync.RWMutex
)

func main() {
	bot, err := tgbotapi.NewBotAPI("API_KEY")
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	u.AllowedUpdates = []string{"inline_query", "callback_query"}

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.InlineQuery != nil {
			handleInlineQuery(bot, update.InlineQuery)
			continue
		}

		if update.CallbackQuery != nil {
			handleCallback(bot, update.CallbackQuery)
			continue
		}
	}
}

func handleInlineQuery(bot *tgbotapi.BotAPI, query *tgbotapi.InlineQuery) {
	parts := strings.Fields(query.Query)
	if len(parts) < 2 || !strings.HasPrefix(parts[0], "@") {
		answerEmpty(bot, query.ID)
		return
	}

	receiverUsername := parts[0]
	text := strings.Join(parts[1:], " ")
	if text == "" {
		answerEmpty(bot, query.ID)
		return
	}

	whisperID := generateWhisperID()

	whispersMu.Lock()
	whispers[whisperID] = Whisper{
		Text:             text,
		SenderID:         query.From.ID,
		ReceiverUsername: receiverUsername,
		ReadBy:           []int64{},
	}
	whispersMu.Unlock()

	article := tgbotapi.NewInlineQueryResultArticle(
		whisperID,
		"Send Whisper to "+receiverUsername,
		"Whisper sent! 👀",
	)
	article.Description = "Private message for " + receiverUsername

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Read Whisper", whisperID),
		),
	)
	article.ReplyMarkup = &keyboard

	answer := tgbotapi.InlineConfig{
		InlineQueryID: query.ID,
		Results:       []interface{}{article},
		IsPersonal:    true,
		CacheTime:     0,
	}

	bot.Request(answer)
}

func handleCallback(bot *tgbotapi.BotAPI, cb *tgbotapi.CallbackQuery) {
	whisperID := cb.Data

	whispersMu.Lock()
	whisper, exists := whispers[whisperID]
	if !exists {
		answerCallback(bot, cb.ID, "Whisper not found or expired!", true)
		whispersMu.Unlock()
		return
	}

	clickerID := cb.From.ID
	clickerUsername := "@" + cb.From.UserName
	if cb.From.UserName == "" {
		clickerUsername = fmt.Sprintf("ID:%d", clickerID)
	}

	// Check if the user is the receiver
	if clickerUsername != whisper.ReceiverUsername {
		answerCallback(bot, cb.ID, "This whisper is not for you!", true)
		whispersMu.Unlock()
		return
	}

	// Check if already read
	for _, id := range whisper.ReadBy {
		if id == clickerID {
			answerCallback(bot, cb.ID, "You have already read this whisper!", true)
			whispersMu.Unlock()
			return
		}
	}

	// Send private message
	privateMsg := tgbotapi.NewMessage(cb.From.ID, "Received Whisper:\n\n"+whisper.Text)
	_, err := bot.Send(privateMsg)
	if err != nil {
		if strings.Contains(err.Error(), "can't initiate conversation") {
			answerCallback(bot, cb.ID, "Please start the bot first (@najva_2_bot)!", true)
		} else {
			answerCallback(bot, cb.ID, "Error sending whisper to private chat!", true)
		}
		whispersMu.Unlock()
		return
	}

	// Mark as read
	whisper.ReadBy = append(whisper.ReadBy, clickerID)
	whispers[whisperID] = whisper

	whispersMu.Unlock()
	answerCallback(bot, cb.ID, "Whisper successfully sent to your private chat!", false)
}

func answerCallback(bot *tgbotapi.BotAPI, id, text string, alert bool) {
	ans := tgbotapi.NewCallback(id, text)
	ans.ShowAlert = alert
	bot.Request(ans)
}

func answerEmpty(bot *tgbotapi.BotAPI, queryID string) {
	bot.Request(tgbotapi.InlineConfig{InlineQueryID: queryID, Results: []interface{}{}, CacheTime: 0})
}

func generateWhisperID() string {
	rand.Seed(time.Now().UnixNano())
	return strconv.FormatInt(time.Now().UnixNano(), 36) + "-" + strconv.Itoa(rand.Intn(99999))
}
