package i18n

import (
	"fmt"
	"strings"

	"github.com/go-telegram/bot/models"
)

type DMOutcome int

const (
	DMSent DMOutcome = iota
	DMBlocked
	DMStartNeeded
)

// RulesDMPointer tells the group where the rules went.
func RulesDMPointer(outcome DMOutcome, botUsername string) Message {
	return dmPointer("📩 Правила отправлены в ЛС с ботом", outcome, botUsername)
}

// AdminDMPointer tells the group where the admin menu was sent.
func AdminDMPointer(outcome DMOutcome, botUsername string) Message {
	return dmPointer("🛠 Админ-меню отправлено в ЛС с ботом", outcome, botUsername)
}

// dmPointer builds the group-chat hint. When the DM is not reachable, users
// must act in the private chat, not in the group, so the hint carries a URL
// button that opens the bot directly (t.me deep link starts the DM).
func dmPointer(sentText string, outcome DMOutcome, botUsername string) Message {
	username := strings.TrimPrefix(strings.TrimSpace(botUsername), "@")
	mention := ""
	if username != "" {
		mention = " @" + username
	}
	var text string
	switch outcome {
	case DMBlocked:
		text = "🚫 Вы заблокировали бота. Разблокируйте его в личном чате с ботом и повторите команду здесь."
	case DMStartNeeded:
		text = "✉️ Чтобы получить правила, откройте личный чат с ботом и нажмите «Начать» (/start). В этот чат ничего писать не нужно."
	default:
		return Message{Text: fmt.Sprintf("%s%s.", sentText, mention)}
	}
	if username == "" {
		return Message{Text: text}
	}
	return Message{
		Text: text,
		Markup: markup([]models.InlineKeyboardButton{
			{Text: "✉️ Открыть бота", URL: "https://t.me/" + username + "?start=rules"},
		}),
	}
}
