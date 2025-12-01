package bot

import (
	"context"
	"log"
	"strconv"
	"strings"

	"basket-space/internal/models"
	"basket-space/internal/services"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot wraps Telegram bot handlers.
type Bot struct {
	api         *tgbotapi.BotAPI
	userService *services.UserService
	taskService *services.TaskService
}

// New creates a new Bot instance.
func New(token string, userService *services.UserService, taskService *services.TaskService) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	return &Bot{api: api, userService: userService, taskService: taskService}, nil
}

// Run starts listening for bot updates until the context is canceled.
func (b *Bot) Run(ctx context.Context) error {
	log.Printf("Telegram bot authorized as @%s", b.api.Self.UserName)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := b.api.GetUpdatesChan(updateConfig)

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			return ctx.Err()
		case update := <-updates:
			if update.Message == nil {
				continue
			}
			b.handleMessage(update.Message)
		}
	}
}

func (b *Bot) handleMessage(msg *tgbotapi.Message) {
	from := msg.From
	if from == nil {
		return
	}

	user, err := b.userService.FindOrCreateByTelegram(from.ID, from.UserName, from.FirstName, from.LastName)
	if err != nil {
		log.Printf("user upsert failed: %v", err)
		return
	}

	switch {
	case msg.IsCommand():
		b.handleCommand(msg, user)
	case strings.EqualFold(strings.TrimSpace(msg.Text), "check-in") || strings.EqualFold(strings.TrimSpace(msg.Text), "checkin"):
		b.processCheckIn(msg.Chat.ID, user)
	default:
		b.sendMessage(msg.Chat.ID, "Use /start to join or send 'check-in' to keep your streak alive!")
	}
}

func (b *Bot) handleCommand(msg *tgbotapi.Message, user *models.User) {
	switch msg.Command() {
	case "start":
		b.sendMessage(msg.Chat.ID, "Welcome to Basket Space! Send 'check-in' each day to earn points and climb the leaderboard.")
	case "checkin", "check-in":
		b.processCheckIn(msg.Chat.ID, user)
	default:
		b.sendMessage(msg.Chat.ID, "Unknown command. Try /checkin or say 'check-in'.")
	}
}

func (b *Bot) processCheckIn(chatID int64, user *models.User) {
	points, err := b.taskService.CheckIn(user)
	if err != nil {
		if err == services.ErrAlreadyCheckedIn {
			b.sendMessage(chatID, "You've already checked in today. See you tomorrow!")
			return
		}
		b.sendMessage(chatID, "Something went wrong while checking in. Please try again.")
		log.Printf("check-in failed: %v", err)
		return
	}

	message := strings.Builder{}
	message.WriteString("Check-in complete!\n")
	message.WriteString("Points earned: ")
	message.WriteString(strconv.Itoa(points))
	message.WriteString("\n")
	message.WriteString("Total points: ")
	message.WriteString(strconv.Itoa(user.Points))
	message.WriteString("\n")
	message.WriteString("Current streak: ")
	message.WriteString(strconv.Itoa(user.Streak))

	b.sendMessage(chatID, message.String())
}

func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("failed to send message: %v", err)
	}
}
