package bot

import (
	"context"
	"log"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/i18n"
	"rules-telegram-bot/internal/rules"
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

// sendToDM runs send for the user's DM and reports the outcome. Callers post
// the outcome pointer into the group, so content never goes to the group.
func (h *Handler) sendToDM(ctx context.Context, userID int64, send func(context.Context) error) i18n.DMOutcome {
	if h.bot == nil {
		return i18n.DMStartNeeded
	}
	if err := send(ctx); err != nil {
		log.Printf("send to DM %d: %v", userID, err)
		return classifyDMError(err)
	}
	return i18n.DMSent
}

// sendLandingToDM sends the rules landing to the user's DM (rich first, plain
// fallback) and points the group at it.
func (h *Handler) sendLandingToDM(ctx context.Context, groupChatID, userID int64) {
	r := h.store.Snapshot()
	if !r.Visible {
		h.sendText(ctx, groupChatID, i18n.RulesHidden().Text)
		return
	}
	htmlLanding, fallback := h.buildLanding(r, 0, userID)
	outcome := h.sendToDM(ctx, userID, func(ctx context.Context) error {
		_, err := h.bot.SendRichMessage(ctx, &tgbot.SendRichMessageParams{
			ChatID:      userID,
			RichMessage: models.InputRichMessage{HTML: htmlLanding},
		})
		if err == nil || isDMForbidden(err) {
			return err
		}
		log.Printf("send rules rich to DM %d, using plain fallback: %v", userID, err)
		return h.sendMessageTo(ctx, userID, fallback)
	})
	h.sendPointer(ctx, groupChatID, i18n.RulesDMPointer(outcome, h.username))
}

// sendSearchToDM runs a group "правила <query>" and delivers the results to
// the presser's DM, so the group never shows rule text.
func (h *Handler) sendSearchToDM(ctx context.Context, groupChatID, userID int64, query string) {
	r := h.store.Snapshot()
	if !r.Visible {
		h.sendText(ctx, groupChatID, i18n.RulesHidden().Text)
		return
	}
	m := i18n.SearchResultsList(query, searchHitViews(rules.Search(r, query)), userID)
	outcome := h.sendToDM(ctx, userID, func(ctx context.Context) error {
		return h.sendMessageTo(ctx, userID, m)
	})
	h.sendPointer(ctx, groupChatID, i18n.RulesDMPointer(outcome, h.username))
}

// openAdminInDM opens the admin panel (or the notify menu for the
// "/rules_notify" command) in the admin's DM and points the group at it.
func (h *Handler) openAdminInDM(ctx context.Context, groupChatID int64, u *models.Update, adminID int64) {
	var send func(context.Context) error
	if u.Message != nil && strings.EqualFold(strings.TrimSpace(u.Message.Text), notifyCmdText) {
		send = func(ctx context.Context) error {
			changes := describeChanges(h.historyDiff())
			m := i18n.NotifyMenu(changes, len(h.cfg.TargetChatIDs), adminID)
			return h.sendMessageTo(ctx, adminID, m)
		}
	} else {
		send = func(ctx context.Context) error {
			return h.sendMessageTo(ctx, adminID, h.adminPanelMessage(adminID))
		}
	}
	outcome := h.sendToDM(ctx, adminID, send)
	h.sendPointer(ctx, groupChatID, i18n.AdminDMPointer(outcome, h.username))
}

// adminPanelMessage is the plain first page of the admin chapter list, used
// when the admin panel is sent as a fresh DM message.
func (h *Handler) adminPanelMessage(owner int64) i18n.Message {
	r := h.store.Snapshot()
	pages := pageCount(len(r.Chapters), i18n.AdminChaptersPerPage)
	hi := min(len(r.Chapters), i18n.AdminChaptersPerPage)
	chapters := make([]i18n.AdminChapter, 0, hi)
	for ci := 0; ci < hi; ci++ {
		chapters = append(chapters, i18n.AdminChapter{Index: ci, Title: r.Chapters[ci].Title, Visible: r.Chapters[ci].Visible})
	}
	return i18n.AdminChapterList(r.Visible, chapters, 0, pages, owner)
}

// sendMessageTo sends a plain message with its optional keyboard.
func (h *Handler) sendMessageTo(ctx context.Context, chatID int64, m i18n.Message) error {
	params := &tgbot.SendMessageParams{ChatID: chatID, Text: m.Text}
	if m.Markup != nil {
		params.ReplyMarkup = m.Markup
	}
	_, err := h.bot.SendMessage(ctx, params)
	return err
}

// sendPointer posts the DM hint into the group, keeping its link button.
func (h *Handler) sendPointer(ctx context.Context, groupChatID int64, m i18n.Message) {
	if err := h.sendMessageTo(ctx, groupChatID, m); err != nil {
		log.Printf("send DM pointer to %d: %v", groupChatID, err)
	}
}
