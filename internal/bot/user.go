package bot

import (
	"context"
	"log"
	"strconv"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/i18n"
	"rules-telegram-bot/internal/rules"
)

// handleUserChapter opens one chapter from the "u:ch:<idx>:<owner>" button.
func (h *Handler) handleUserChapter(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, data := h.callbackTarget(u)
	presser := h.updateUserID(u)
	body, ok := checkOwner(data, presser)
	if !ok {
		h.answerCb(ctx, cbID, i18n.NotYourMenuAck())
		return
	}
	h.answerCb(ctx, cbID, "")
	idx, ok := parseIndex(strings.TrimPrefix(body, i18n.CbPUserChapter))
	if !ok {
		return
	}
	h.renderUserChapter(ctx, chatID, msgID, idx, presser)
}

// handleUserPage flips the chapter list page from the "u:pg:<n>:<owner>" button.
func (h *Handler) handleUserPage(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, data := h.callbackTarget(u)
	presser := h.updateUserID(u)
	body, ok := checkOwner(data, presser)
	if !ok {
		h.answerCb(ctx, cbID, i18n.NotYourMenuAck())
		return
	}
	h.answerCb(ctx, cbID, "")
	p, _ := strconv.Atoi(strings.TrimPrefix(body, i18n.CbPUserPage))
	h.renderUserChaptersEdit(ctx, chatID, msgID, p, presser)
}

// renderUserChapters sends (sendNew) the rich rules landing: intro title
// plus chapter buttons inside the document. page only affects the plain
// fallback if the Rich API call fails.
func (h *Handler) renderUserChapters(ctx context.Context, chatID int64, page int, sendNew bool, owner int64) {
	h.renderUserLanding(ctx, chatID, 0, page, sendNew, owner)
}

// renderUserLanding renders the landing as rich HTML with a plain
// paged-list fallback.
func (h *Handler) renderUserLanding(ctx context.Context, chatID int64, msgID int, page int, sendNew bool, owner int64) {
	r := h.store.Snapshot()
	if !r.Visible {
		m := i18n.RulesHidden()
		h.sendOrEdit(ctx, chatID, msgID, sendNew, m.Text, m.Markup)
		return
	}
	htmlLanding, fallback := h.buildLanding(r, page, owner)
	h.sendRichOrEdit(ctx, chatID, msgID, sendNew, htmlLanding, fallback)
}

func (h *Handler) buildLanding(r rules.Rules, page int, owner int64) (string, i18n.Message) {
	visible := visibleChapterIdx(r.Chapters)
	btns := make([]i18n.ChapterButton, 0, len(visible))
	for _, ci := range visible {
		btns = append(btns, i18n.ChapterButton{Index: ci, Title: r.Chapters[ci].Title})
	}
	htmlLanding := i18n.RulesLandingHTML(r.Title, btns, owner)
	pages := pageCount(len(visible), i18n.UserChaptersPerPage)
	page = clampPage(page, pages)
	text, markup := rulesListText(r.Title, r.Chapters, visible, page, pages, owner)
	return htmlLanding, i18n.Message{Text: text, Markup: markup}
}

// renderUserChapter shows numbered items of one chapter.
func (h *Handler) renderUserChapter(ctx context.Context, chatID int64, msgID int, chIdx int, owner int64) {
	r := h.store.Snapshot()
	if !r.Visible {
		m := i18n.RulesHidden()
		h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
		return
	}
	if chIdx < 0 || chIdx >= len(r.Chapters) || !r.Chapters[chIdx].Visible {
		m := i18n.ChapterUnavailable()
		h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
		return
	}
	ch := r.Chapters[chIdx]
	var lines []i18n.RuleLine
	for i, it := range ch.Items {
		if !it.Visible {
			continue
		}
		lines = append(lines, i18n.RuleLine{ChapterNum: chIdx + 1, ItemNum: i + 1, Text: it.Text})
	}
	htmlChapter := i18n.ChapterRichHTML(chIdx+1, ch.Title, lines, owner)
	h.sendRichOrEdit(ctx, chatID, msgID, false, htmlChapter, i18n.ChapterDetail(chIdx+1, ch.Title, lines, owner))
}

// renderUserChaptersEdit edits the existing message with the rich landing.
func (h *Handler) renderUserChaptersEdit(ctx context.Context, chatID int64, msgID, page int, owner int64) {
	h.renderUserLanding(ctx, chatID, msgID, page, false, owner)
}

func (h *Handler) sendOrEdit(ctx context.Context, chatID int64, msgID int, sendNew bool, text string, markup *models.InlineKeyboardMarkup) {
	if sendNew {
		params := &tgbot.SendMessageParams{ChatID: chatID, Text: text}
		if markup != nil {
			params.ReplyMarkup = markup
		}
		if _, err := h.bot.SendMessage(ctx, params); err != nil {
			log.Printf("send message: %v", err)
		}
		return
	}
	h.editMsg(ctx, chatID, msgID, text, markup)
}

func (h *Handler) editMsg(ctx context.Context, chatID int64, msgID int, text string, markup *models.InlineKeyboardMarkup) {
	params := &tgbot.EditMessageTextParams{ChatID: chatID, MessageID: msgID, Text: text}
	if markup != nil {
		params.ReplyMarkup = markup
	}
	if _, err := h.bot.EditMessageText(ctx, params); err != nil {
		log.Printf("edit message: %v", err)
	}
}

// --- rich message send/edit with plain fallback ---

// sendRich sends one rich message; reports false (and logs) on failure so
// callers can fall back to the plain rendering via sendRichOrEdit.
func (h *Handler) sendRich(ctx context.Context, chatID int64, htmlBody string) bool {
	if h.bot == nil {
		return false
	}
	_, err := h.bot.SendRichMessage(ctx, &tgbot.SendRichMessageParams{
		ChatID:      chatID,
		RichMessage: models.InputRichMessage{HTML: htmlBody},
	})
	if err != nil {
		log.Printf("send rich message: %v", err)
		return false
	}
	return true
}

func (h *Handler) editRichMsg(ctx context.Context, chatID int64, msgID int, htmlBody string) bool {
	if h.bot == nil || msgID == 0 {
		return false
	}
	_, err := h.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   msgID,
		RichMessage: &models.InputRichMessage{HTML: htmlBody},
	})
	if err != nil {
		log.Printf("edit rich message: %v", err)
		return false
	}
	return true
}

// sendRichOrEdit renders htmlBody as a rich message (send or edit),
// falling back to the plain Message when the Rich API call fails.
func (h *Handler) sendRichOrEdit(ctx context.Context, chatID int64, msgID int, sendNew bool, htmlBody string, fallback i18n.Message) {
	if sendNew {
		if h.sendRich(ctx, chatID, htmlBody) {
			return
		}
	} else if h.editRichMsg(ctx, chatID, msgID, htmlBody) {
		return
	}
	h.sendOrEdit(ctx, chatID, msgID, sendNew, fallback.Text, fallback.Markup)
}
