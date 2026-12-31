package i18n

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/rules"
)

// HistoryPerPage is how many revisions fit one "Что изменилось?" page.
const HistoryPerPage = 3

// DescribeChange renders one structured diff entry as a single line.
func DescribeChange(c rules.Change) string {
	switch c.Kind {
	case rules.ChangeTitleChanged:
		return "Изменён заголовок правил"
	case rules.ChangeChapterAdded:
		return fmt.Sprintf("Добавлена глава %d. %s", c.ChapterNum, c.ChapterTitle)
	case rules.ChangeChapterRemoved:
		return fmt.Sprintf("Удалена глава %d. %s", c.ChapterNum, c.ChapterTitle)
	case rules.ChangeChapterRenamed:
		return fmt.Sprintf("Глава %d переименована: «%s» → «%s»", c.ChapterNum, c.Old, c.New)
	case rules.ChangeChapterVisibility:
		if c.Visible {
			return fmt.Sprintf("Показана глава %d. %s", c.ChapterNum, c.ChapterTitle)
		}
		return fmt.Sprintf("Скрыта глава %d. %s", c.ChapterNum, c.ChapterTitle)
	case rules.ChangeItemAdded:
		return fmt.Sprintf("Добавлен пункт %d.%d", c.ChapterNum, c.ItemNum)
	case rules.ChangeItemRemoved:
		return fmt.Sprintf("Удалён пункт %d.%d", c.ChapterNum, c.ItemNum)
	case rules.ChangeItemTextChanged:
		return fmt.Sprintf("Изменён пункт %d.%d", c.ChapterNum, c.ItemNum)
	case rules.ChangeItemVisibility:
		if c.Visible {
			return fmt.Sprintf("Показан пункт %d.%d", c.ChapterNum, c.ItemNum)
		}
		return fmt.Sprintf("Скрыт пункт %d.%d", c.ChapterNum, c.ItemNum)
	default:
		return "Прочее изменение"
	}
}

// RevisionView is one already-described revision for HistoryMessage.
type RevisionView struct {
	Date    time.Time
	Note    string
	Changes []string
}

// HistoryMessage builds one page of the published changelog (newest first
// is the caller's responsibility).
func HistoryMessage(revisions []RevisionView, page, pages int, owner int64) Message {
	var b strings.Builder
	b.WriteString("🕘 Что изменилось?")
	if len(revisions) == 0 {
		b.WriteString("\n\nПока нет опубликованных изменений.\n" +
			"Когда администратор опубликует обновление правил, оно появится здесь.")
		return Message{
			Text:   b.String(),
			Markup: markup([]models.InlineKeyboardButton{button("⬅️ К главам", CbUserBack(owner))}),
		}
	}
	for _, rev := range revisions {
		fmt.Fprintf(&b, "\n\n📅 %s\n", rev.Date.Format("02.01.2006, 15:04"))
		if strings.TrimSpace(rev.Note) != "" {
			b.WriteString(strings.TrimSpace(rev.Note) + "\n")
		}
		b.WriteString("Изменения:\n")
		for _, line := range rev.Changes {
			b.WriteString("• " + line + "\n")
		}
	}
	prev, next := pageNav(page, pages, func(p int) string { return CbUserHistoryPage(p, owner) })
	rows := [][]models.InlineKeyboardButton{{
		button("⬅️ К главам", CbUserBack(owner)),
	}}
	rows = pager(rows, page, pages, prev, next)
	return Message{Text: strings.TrimSpace(b.String()), Markup: markup(rows...)}
}

// NotifyMenu is the admin's manual publication screen: the automatically
// collected diff plus the action to write the announcement text.
func NotifyMenu(changes []string, chatCount int, owner int64) Message {
	if len(changes) == 0 {
		text := "📢 Уведомление об изменениях\n\n" +
			"Неопубликованных изменений нет: текущие правила совпадают с последней публикацией."
		return Message{
			Text:   text,
			Markup: markup([]models.InlineKeyboardButton{button("⬅️ К главам", CbAdminBack(owner))}),
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "📢 Уведомление об изменениях\n\nАвтоматически собранные изменения (%d):\n", len(changes))
	for _, line := range changes {
		b.WriteString("• " + line + "\n")
	}
	fmt.Fprintf(&b, "\nПолучат чаты: %d (TARGET_CHAT_IDS).\n"+
		"Нажмите «✏️ Написать уведомление» и пришлите текст следующим сообщением: "+
		"бот отправит его во все чаты и запишет ревизию в «Что изменилось?».", chatCount)
	return Message{
		Text: strings.TrimSpace(b.String()),
		Markup: markup(
			[]models.InlineKeyboardButton{button("✏️ Написать уведомление", CbAdminNotifyWrite(owner))},
			[]models.InlineKeyboardButton{button("⬅️ К главам", CbAdminBack(owner))},
		),
	}
}

// NotifyPrompt asks the admin for the announcement text as the next message.
func NotifyPrompt(chatCount int, owner int64) Message {
	text := fmt.Sprintf("✏️ Пришлите текст уведомления следующим сообщением.\n\n"+
		"Его получат все чаты из TARGET_CHAT_IDS (%d).\n«отмена» — отмена.", chatCount)
	return Message{
		Text:   text,
		Markup: markup([]models.InlineKeyboardButton{button("❌ Отмена", CbAdminNotifyBack(owner))}),
	}
}

// NotifyPreview shows the announcement draft before broadcasting.
func NotifyPreview(note string, changeCount, chatCount int, owner int64) Message {
	text := fmt.Sprintf("📢 Предпросмотр уведомления:\n\n%s\n\n—\nИзменений в правилах: %d\nПолучат чаты: %d",
		strings.TrimSpace(note), changeCount, chatCount)
	return Message{
		Text: text,
		Markup: markup(
			[]models.InlineKeyboardButton{button("✅ Отправить во все чаты", CbAdminNotifySend(owner))},
			[]models.InlineKeyboardButton{button("✏️ Написать заново", CbAdminNotifyWrite(owner))},
			[]models.InlineKeyboardButton{button("❌ Отмена", CbAdminNotifyBack(owner))},
		),
	}
}

// NotifyPublishFailed reports a broadcast that went out but whose revision
// could not be persisted (disk error).
func NotifyPublishFailed(sent, total int, err error, owner int64) Message {
	text := fmt.Sprintf("⚠️ Уведомление отправлено в %d из %d чатов, но ревизию записать не удалось: %v\n"+
		"Сообщите администратору бота и проверьте файл changelog.", sent, total, err)
	return Message{
		Text:   text,
		Markup: markup([]models.InlineKeyboardButton{button("⬅️ К главам", CbAdminBack(owner))}),
	}
}

// NotifySent confirms a finished broadcast and the recorded revision.
func NotifySent(sent, total int, failed []int64, at time.Time, owner int64) Message {
	text := fmt.Sprintf("✅ Уведомление отправлено в %d из %d чатов.\n"+
		"Ревизия от %s записана в «Что изменилось?».", sent, total, at.Format("02.01.2006, 15:04"))
	if len(failed) > 0 {
		parts := make([]string, len(failed))
		for i, id := range failed {
			parts[i] = fmt.Sprintf("%d", id)
		}
		text += "\nНе удалось отправить: " + strings.Join(parts, ", ")
	}
	return Message{
		Text:   text,
		Markup: markup([]models.InlineKeyboardButton{button("⬅️ К главам", CbAdminBack(owner))}),
	}
}
