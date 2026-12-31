package bot

import (
	"context"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/i18n"
	"rules-telegram-bot/internal/rules"
)

// handleUserSearch opens the search prompt from the "Найти правило" button:
// the menu message becomes the prompt and the user's next message in this
// chat is consumed as the query (see handlePendingInput).
func (h *Handler) handleUserSearch(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	if !h.store.Snapshot().Visible {
		h.answerCb(ctx, cbID, "")
		m := i18n.RulesHidden()
		h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
		return
	}
	h.sessions.Set(presser, Pending{Kind: PendingSearch, ChatID: chatID, MsgID: msgID})
	h.answerCb(ctx, cbID, "Жду запрос")
	m := i18n.SearchPrompt(presser)
	h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
}

// handleUserResults re-renders the results of the presser's last search
// (the "К результатам" button on the single-item screen).
func (h *Handler) handleUserResults(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, _, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	h.answerCb(ctx, cbID, "")
	query, found := h.sessions.SearchQuery(presser)
	if !found {
		h.renderUserChaptersEdit(ctx, chatID, msgID, 0, presser)
		return
	}
	h.renderSearchResults(ctx, chatID, msgID, query, presser, false)
}

// handleUserHit opens one search hit on the single-item screen.
func (h *Handler) handleUserHit(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID, msgID, cbID, body, presser, ok := h.owned(ctx, u)
	if !ok {
		return
	}
	parts := strings.Split(strings.TrimPrefix(body, i18n.CbPUserHit), ":")
	if len(parts) != 2 {
		h.answerCb(ctx, cbID, "Ошибка данных")
		return
	}
	ch, ok1 := parseIndex(parts[0])
	it, ok2 := parseIndex(parts[1])
	if !ok1 || !ok2 {
		h.answerCb(ctx, cbID, "Ошибка данных")
		return
	}
	h.answerCb(ctx, cbID, "")
	h.renderRuleItem(ctx, chatID, msgID, ch, it, presser)
}

// renderSearchResults runs the search over the current snapshot and shows
// the hit list; sendNew sends a fresh message instead of editing msgID.
func (h *Handler) renderSearchResults(ctx context.Context, chatID int64, msgID int, query string, owner int64, sendNew bool) {
	r := h.store.Snapshot()
	if !r.Visible {
		m := i18n.RulesHidden()
		h.sendOrEdit(ctx, chatID, msgID, sendNew, m.Text, m.Markup)
		return
	}
	m := i18n.SearchResultsList(query, searchHitViews(rules.Search(r, query)), owner)
	h.sendOrEdit(ctx, chatID, msgID, sendNew, m.Text, m.Markup)
}

func searchHitViews(hits []rules.Hit) []i18n.SearchHitView {
	views := make([]i18n.SearchHitView, len(hits))
	for i, hit := range hits {
		views[i] = i18n.SearchHitView{
			ChapterIdx: hit.ChapterIdx, ItemIdx: hit.ItemIdx,
			ChapterNum: hit.ChapterNum, ItemNum: hit.ItemNum,
			ChapterTitle: hit.ChapterTitle, Text: hit.Text,
		}
	}
	return views
}

// renderRuleItem shows exactly one visible item (opened from search).
func (h *Handler) renderRuleItem(ctx context.Context, chatID int64, msgID, chIdx, itemIdx int, owner int64) {
	r := h.store.Snapshot()
	if !r.Visible {
		m := i18n.RulesHidden()
		h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
		return
	}
	if chIdx < 0 || chIdx >= len(r.Chapters) || !r.Chapters[chIdx].Visible ||
		itemIdx < 0 || itemIdx >= len(r.Chapters[chIdx].Items) || !r.Chapters[chIdx].Items[itemIdx].Visible {
		m := i18n.ChapterUnavailable()
		h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
		return
	}
	_, hasResults := h.sessions.SearchQuery(owner)
	m := i18n.RuleItemView(chIdx+1, r.Chapters[chIdx].Title, itemIdx+1, r.Chapters[chIdx].Items[itemIdx].Text, owner, hasResults)
	h.editMsg(ctx, chatID, msgID, m.Text, m.Markup)
}
