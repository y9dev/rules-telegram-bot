package i18n

import (
	"fmt"
	"strings"

	"github.com/go-telegram/bot/models"
)

// SearchHitView is one search result row (indexes are 0-based).
type SearchHitView struct {
	ChapterIdx   int
	ItemIdx      int
	ChapterNum   int
	ItemNum      int
	ChapterTitle string
	Text         string
}

// SearchPrompt asks for the query as the next message. Pressing
// "К главам" cancels the pending search (handled bot-side).
func SearchPrompt(owner int64) Message {
	text := "🔎 Что найти?\n\n" +
		"Напишите следующим сообщением номер пункта (например, 1.2), " +
		"название раздела или ключевое слово (например, предупреждение или оск).\n" +
		"«отмена» — отмена."
	return Message{
		Text:   text,
		Markup: markup([]models.InlineKeyboardButton{button("⬅️ К главам", CbUserBack(owner))}),
	}
}

// SearchResultsList builds the results screen: one button per hit.
func SearchResultsList(query string, hits []SearchHitView, owner int64) Message {
	shown := preview(query, 60)
	if len(hits) == 0 {
		text := fmt.Sprintf("🔎 По запросу «%s» ничего не найдено.\n\n"+
			"Попробуйте номер пункта (например, 1.2), название раздела или другое слово.", shown)
		return Message{
			Text: text,
			Markup: markup(
				[]models.InlineKeyboardButton{button("🔎 Новый поиск", CbUserSearch(owner))},
				[]models.InlineKeyboardButton{button("⬅️ К главам", CbUserBack(owner))},
			),
		}
	}
	var rows [][]models.InlineKeyboardButton
	for _, h := range hits {
		label := fmt.Sprintf("%d.%d · %s", h.ChapterNum, h.ItemNum, preview(h.Text, 44))
		rows = append(rows, []models.InlineKeyboardButton{
			button(label, CbUserHit(h.ChapterIdx, h.ItemIdx, owner)),
		})
	}
	rows = append(rows, []models.InlineKeyboardButton{button("🔎 Новый поиск", CbUserSearch(owner))})
	rows = append(rows, []models.InlineKeyboardButton{button("⬅️ К главам", CbUserBack(owner))})
	text := fmt.Sprintf("🔎 Результаты по запросу «%s» (%d):\nНажмите на пункт, чтобы открыть его.", shown, len(hits))
	return Message{Text: text, Markup: markup(rows...)}
}

// RuleItemView builds the single-item screen opened from search results.
func RuleItemView(chapterNum int, chapterTitle string, itemNum int, text string, owner int64, hasResults bool) Message {
	body := fmt.Sprintf("📌 %d. %s\n\n%d.%d %s", chapterNum, chapterTitle, chapterNum, itemNum, strings.TrimSpace(text))
	var rows [][]models.InlineKeyboardButton
	if hasResults {
		rows = append(rows, []models.InlineKeyboardButton{button("⬅️ К результатам", CbUserResults(owner))})
	}
	rows = append(rows, []models.InlineKeyboardButton{button("⬅️ К главам", CbUserBack(owner))})
	return Message{Text: body, Markup: markup(rows...)}
}
