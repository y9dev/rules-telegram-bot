package bot

import (
	"context"
	"log"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/i18n"
)

func classifyDMError(err error) i18n.DMOutcome {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "blocked") {
		return i18n.DMBlocked
	}
	return i18n.DMStartNeeded
}

func isDMForbidden(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "blocked") ||
		strings.Contains(msg, "can't initiate") ||
		strings.Contains(msg, "cant initiate") ||
		strings.Contains(msg, "chat not found")
}

func (h *Handler) sendLandingToDM(ctx context.Context, groupChatID, userID int64) {
	r := h.store.Snapshot()
	if !r.Visible {
		h.sendText(ctx, groupChatID, i18n.RulesHidden().Text)
		return
	}
	htmlLanding, fallback := h.buildLanding(r, 0, userID)
	outcome := i18n.DMSent
	if h.bot == nil {
		outcome = i18n.DMStartNeeded
	} else if _, err := h.bot.SendRichMessage(ctx, &tgbot.SendRichMessageParams{
		ChatID:      userID,
		RichMessage: models.InputRichMessage{HTML: htmlLanding},
	}); err != nil {
		log.Printf("send rules to DM %d: %v", userID, err)
		if isDMForbidden(err) {
			outcome = classifyDMError(err)
		} else if ferr := h.sendLandingFallbackDM(ctx, userID, fallback); ferr != nil {
			log.Printf("send rules fallback to DM %d: %v", userID, ferr)
			outcome = classifyDMError(ferr)
		}
	}
	h.sendText(ctx, groupChatID, i18n.RulesDMPointer(outcome, h.username).Text)
}

func (h *Handler) sendLandingFallbackDM(ctx context.Context, userID int64, fallback i18n.Message) error {
	params := &tgbot.SendMessageParams{ChatID: userID, Text: fallback.Text}
	if fallback.Markup != nil {
		params.ReplyMarkup = fallback.Markup
	}
	_, err := h.bot.SendMessage(ctx, params)
	return err
}
