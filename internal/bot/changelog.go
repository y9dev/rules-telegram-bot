package bot

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/i18n"
	"rules-telegram-bot/internal/rules"
)

// --- user history ("Что изменилось?") ---

func (h *Handler) handleUserHistory(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	h.answerCb(ctx, cbID, "")
	h.renderHistory(ctx, chatID, msgID, 0, presser, false)
}

func (h *Handler) handleUserHistoryPage(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, body, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	h.answerCb(ctx, cbID, "")
	p, _ := strconv.Atoi(strings.TrimPrefix(body, i18n.CbPUserHistoryPg))
	h.renderHistory(ctx, chatID, msgID, p, presser, false)
}

// renderHistory shows one page of published revisions, newest first.
func (h *Handler) renderHistory(ctx context.Context, chatID int64, msgID, page int, owner int64, sendNew bool) {
	r := h.store.Snapshot()
	if !r.Visible {
		m := i18n.RulesHidden()
		h.sendOrEdit(ctx, chatID, msgID, sendNew, m.Text, m.Markup)
		return
	}
	var revisions []rules.Revision
	if h.history != nil {
		revisions = h.history.Revisions()
	}
	pages := pageCount(len(revisions), i18n.HistoryPerPage)
	page = clampPage(page, pages)
	views := make([]i18n.RevisionView, 0, i18n.HistoryPerPage)
	for n := 0; n < i18n.HistoryPerPage; n++ {
		idx := len(revisions) - 1 - (page*i18n.HistoryPerPage + n)
		if idx < 0 {
			break
		}
		rev := revisions[idx]
		views = append(views, i18n.RevisionView{
			Date: rev.Date, Note: rev.Note, Changes: describeChanges(rev.Changes),
		})
	}
	m := i18n.HistoryMessage(views, page, pages, owner)
	h.sendOrEdit(ctx, chatID, msgID, sendNew, m.Text, m.Markup)
}

func describeChanges(changes []rules.Change) []string {
	out := make([]string, len(changes))
	for i, c := range changes {
		out[i] = i18n.DescribeChange(c)
	}
	return out
}

func (h *Handler) historyDiff() []rules.Change {
	if h.history == nil {
		return nil
	}
	return h.history.Diff(h.store.Snapshot())
}

// --- admin notify flow (manual publication) ---

func (h *Handler) handleAdminNotifyOpen(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	h.answerCb(ctx, cbID, "")
	h.renderNotifyMenu(ctx, chatID, msgID, false, presser)
}

// renderNotifyMenu shows the auto-collected diff since the last publication.
func (h *Handler) renderNotifyMenu(ctx context.Context, chatID int64, msgID int, sendNew bool, owner int64) {
	changes := describeChanges(h.historyDiff())
	m := i18n.NotifyMenu(changes, len(h.cfg.TargetChatIDs), owner)
	h.sendRichOrEdit(ctx, chatID, msgID, sendNew, i18n.NotifyMenuHTML(changes, len(h.cfg.TargetChatIDs), owner), m)
}

func (h *Handler) handleAdminNotifyWrite(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	h.sessions.Set(presser, Pending{Kind: PendingNotify, ChatID: chatID, MsgID: msgID})
	h.answerCb(ctx, cbID, "Жду текст уведомления")
	m := i18n.NotifyPrompt(len(h.cfg.TargetChatIDs), presser)
	h.sendRichOrEdit(ctx, chatID, msgID, false, i18n.NotifyPromptHTML(len(h.cfg.TargetChatIDs), presser), m)
}

func (h *Handler) handleAdminNotifyBack(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	if pend, exists := h.sessions.Peek(presser); exists && pend.isNotify() {
		h.sessions.Clear(presser)
	}
	h.answerCb(ctx, cbID, "")
	h.renderNotifyMenu(ctx, chatID, msgID, false, presser)
}

// handlePendingNotify turns the admin's message into a draft and shows the
// preview on the menu message that asked for the text.
func (h *Handler) handlePendingNotify(ctx context.Context, pend Pending, chatID, userID int64, text string) {
	if !h.cfg.IsAdmin(userID) {
		h.sendText(ctx, chatID, i18n.AccessDenied().Text)
		return
	}
	if utf8.RuneCountInString(text) > 4000 {
		h.sessions.Set(userID, pend)
		h.sendText(ctx, chatID, "Текст слишком длинный (максимум ~4000 символов). Пришлите короче или «отмена».")
		return
	}
	h.sessions.Set(userID, Pending{Kind: PendingNotifyConfirm, ChatID: chatID, MsgID: pend.MsgID, Text: text})
	changeCount := len(h.historyDiff())
	m := i18n.NotifyPreview(text, changeCount, len(h.cfg.TargetChatIDs), userID)
	h.sendRichOrEdit(ctx, chatID, pend.MsgID, pend.MsgID == 0, i18n.NotifyPreviewHTML(text, changeCount, len(h.cfg.TargetChatIDs), userID), m)
}

// handleAdminNotifySend broadcasts the draft announcement to every
// configured chat and only then freezes it as a published revision.
func (h *Handler) handleAdminNotifySend(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	// Take (not Peek) so a double press cannot broadcast the draft twice:
	// callbacks run concurrently and the second press finds nothing.
	pend, exists := h.sessions.Take(presser)
	if !exists || pend.Kind != PendingNotifyConfirm || pend.Text == "" {
		if exists {
			h.sessions.Set(presser, pend)
		}
		h.answerCb(ctx, cbID, "Нет готового уведомления")
		h.renderNotifyMenu(ctx, chatID, msgID, false, presser)
		return
	}
	h.answerCb(ctx, cbID, "")

	total := len(h.cfg.TargetChatIDs)
	sent := 0
	var failed []int64
	for _, target := range h.cfg.TargetChatIDs {
		if h.bot == nil {
			failed = append(failed, target)
			continue
		}
		if _, err := h.bot.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: target, Text: pend.Text}); err != nil {
			log.Printf("notify send to chat %d: %v", target, err)
			failed = append(failed, target)
		} else {
			sent++
		}
	}
	if sent == 0 {
		// Nothing announced: keep the draft so the admin can fix the cause
		// (e.g. bot not a member) and retry from the preview.
		h.answerCb(ctx, cbID, "Не удалось отправить ни в один чат")
		h.sessions.Set(presser, pend)
		changeCount := len(h.historyDiff())
		m := i18n.NotifyPreview(pend.Text, changeCount, total, presser)
		h.sendRichOrEdit(ctx, chatID, msgID, false, i18n.NotifyPreviewHTML(pend.Text, changeCount, total, presser), m)
		return
	}

	// The announcement is out; freeze the revision. The draft was already
	// taken above, so a retry cannot broadcast it twice.
	at := time.Now()
	if h.history == nil {
		m := i18n.NotifyPublishFailed(sent, total, errNoHistory, presser)
		h.sendRichOrEdit(ctx, chatID, msgID, false, i18n.NotifyPublishFailedHTML(sent, total, errNoHistory, presser), m)
		return
	}
	if _, _, err := h.history.Publish(h.store.Snapshot(), pend.Text, at); err != nil {
		m := i18n.NotifyPublishFailed(sent, total, err, presser)
		h.sendRichOrEdit(ctx, chatID, msgID, false, i18n.NotifyPublishFailedHTML(sent, total, err, presser), m)
		return
	}
	m := i18n.NotifySent(sent, total, failed, at, presser)
	h.sendRichOrEdit(ctx, chatID, msgID, false, i18n.NotifySentHTML(sent, total, failed, at, presser), m)
}

var errNoHistory = errors.New("история недоступна")
