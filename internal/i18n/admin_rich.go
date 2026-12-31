package i18n

import (
	"fmt"
	"html"
	"strings"
	"time"
)

func richParas(text string) string {
	var b strings.Builder
	for _, chunk := range strings.Split(text, "\n\n") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		lines := strings.Split(chunk, "\n")
		for i := range lines {
			lines[i] = html.EscapeString(strings.TrimSpace(lines[i]))
		}
		fmt.Fprintf(&b, "<p>%s</p>", strings.Join(lines, "<br/>"))
	}
	return b.String()
}

func richPagerRow(page, pages int, at func(int) string) string {
	if pages <= 1 {
		return ""
	}
	prev, next := pageNav(page, pages, at)
	var btns []tgButton
	if prev != "" {
		btns = append(btns, tgButton{text: "⬅️", data: prev})
	}
	btns = append(btns, tgButton{text: fmt.Sprintf("%d/%d", page+1, pages), data: CbNoop})
	if next != "" {
		btns = append(btns, tgButton{text: "➡️", data: next})
	}
	return richButtonRow(btns...)
}

func AdminChapterListHTML(globalVisible bool, chapters []AdminChapter, page, pages int, owner int64) string {
	var b strings.Builder
	b.WriteString(centeredHeading("🛠 Выберите действие"))
	if !globalVisible {
		b.WriteString("<p>⚠️ Правила СКРЫТЫ глобально (/rules_toggle чтобы вернуть)</p>")
	}
	if len(chapters) == 0 {
		b.WriteString("<p>Глав пока нет.</p>")
	}
	for _, c := range chapters {
		b.WriteString(richButtonRow(tgButton{
			text: fmt.Sprintf("%d. %s", c.Index+1, c.Title),
			data: CbAdminOpen(c.Index, owner),
		}))
		b.WriteString(richButtonRow(
			tgButton{text: "✏️", data: CbAdminOpen(c.Index, owner)},
			tgButton{text: "🗑", data: CbAdminDeleteChapter(c.Index, owner)},
			tgButton{text: eye(c.Visible), data: CbAdminToggleChapter(c.Index, owner)},
		))
	}
	b.WriteString(richPagerRow(page, pages, func(p int) string { return CbAdminPage(p, owner) }))
	b.WriteString(richButtonRow(tgButton{text: "📢 Уведомление об изменениях", data: CbAdminNotify(owner)}))
	return b.String()
}

func AdminItemListHTML(chIdx int, title string, items []AdminItem, page, pages int, owner int64) string {
	num := chIdx + 1
	var b strings.Builder
	b.WriteString(centeredHeading(fmt.Sprintf("🛠 Глава %d. %s", num, title)))
	b.WriteString("<p>Выберите действие:</p>")
	if len(items) == 0 {
		b.WriteString("<p>Пунктов пока нет.</p>")
	}
	for _, it := range items {
		b.WriteString(richButtonRow(tgButton{
			text: fmt.Sprintf("%d.%d %s", num, it.Index+1, preview(it.Text, 40)),
			data: CbNoop,
		}))
		b.WriteString(richButtonRow(
			tgButton{text: "✏️", data: CbAdminEditItem(chIdx, it.Index, owner)},
			tgButton{text: "🗑", data: CbAdminDeleteItem(chIdx, it.Index, owner)},
			tgButton{text: eye(it.Visible), data: CbAdminToggleItem(chIdx, it.Index, owner)},
		))
	}
	b.WriteString(richPagerRow(page, pages, func(p int) string { return CbAdminItemsPage(chIdx, p, owner) }))
	b.WriteString(richButtonRow(tgButton{text: "⬅️ К главам", data: CbAdminBack(owner)}))
	return b.String()
}

func ConfirmDeleteChapterHTML(idx int, title string, owner int64) string {
	name := fmt.Sprintf("главу %d", idx+1)
	if title != "" {
		name = fmt.Sprintf("главу %d. %s", idx+1, title)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<p>⚠️ Удалить %s?<br/>Действие нельзя отменить.</p>", html.EscapeString(name))
	b.WriteString(richButtonRow(
		tgButton{text: "✅ Да, удалить", data: CbAdminDeleteChapterOK(idx, owner)},
		tgButton{text: "❌ Нет", data: CbAdminBack(owner)},
	))
	return b.String()
}

func ConfirmDeleteItemHTML(chIdx, itemIdx int, owner int64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<p>⚠️ Удалить пункт %d.%d?<br/>Действие нельзя отменить.</p>", chIdx+1, itemIdx+1)
	b.WriteString(richButtonRow(
		tgButton{text: "✅ Да, удалить", data: CbAdminDeleteItemOK(chIdx, itemIdx, owner)},
		tgButton{text: "❌ Нет", data: CbAdminItemsPage(chIdx, itemIdx/ItemsPerPage, owner)},
	))
	return b.String()
}

func EditTitlePromptHTML(current string) string {
	return richParas(EditTitlePrompt(current).Text)
}

func EditItemPromptHTML(chapterNum, itemNum int) string {
	return richParas(EditItemPrompt(chapterNum, itemNum).Text)
}

func NotifyMenuHTML(changes []string, chatCount int, owner int64) string {
	var b strings.Builder
	b.WriteString(centeredHeading("📢 Уведомление об изменениях"))
	if len(changes) == 0 {
		b.WriteString("<p>Неопубликованных изменений нет: текущие правила совпадают с последней публикацией.</p>")
		b.WriteString(richButtonRow(tgButton{text: "⬅️ К главам", data: CbAdminBack(owner)}))
		return b.String()
	}
	fmt.Fprintf(&b, "<p>Автоматически собранные изменения (%d):</p><ul>", len(changes))
	for _, line := range changes {
		fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(line))
	}
	b.WriteString("</ul>")
	fmt.Fprintf(&b, "<p>Получат чаты: %d (TARGET_CHAT_IDS).</p>", chatCount)
	b.WriteString("<p>Нажмите «✏️ Написать уведомление» и пришлите текст следующим сообщением: бот отправит его во все чаты и запишет ревизию в «Что изменилось?».</p>")
	b.WriteString(richButtonRow(tgButton{text: "✏️ Написать уведомление", data: CbAdminNotifyWrite(owner)}))
	b.WriteString(richButtonRow(tgButton{text: "⬅️ К главам", data: CbAdminBack(owner)}))
	return b.String()
}

func NotifyPromptHTML(chatCount int, owner int64) string {
	var b strings.Builder
	b.WriteString("<p>✏️ Пришлите текст уведомления следующим сообщением.</p>")
	fmt.Fprintf(&b, "<p>Его получат все чаты из TARGET_CHAT_IDS (%d).</p>", chatCount)
	b.WriteString("<p>«отмена» — отмена.</p>")
	b.WriteString(richButtonRow(tgButton{text: "❌ Отмена", data: CbAdminNotifyBack(owner)}))
	return b.String()
}

func NotifyPreviewHTML(note string, changeCount, chatCount int, owner int64) string {
	var b strings.Builder
	b.WriteString(centeredHeading("📢 Предпросмотр уведомления"))
	b.WriteString(richParas(note))
	fmt.Fprintf(&b, "<p>—<br/>Изменений в правилах: %d<br/>Получат чаты: %d</p>", changeCount, chatCount)
	b.WriteString(richButtonRow(tgButton{text: "✅ Отправить во все чаты", data: CbAdminNotifySend(owner)}))
	b.WriteString(richButtonRow(
		tgButton{text: "✏️ Написать заново", data: CbAdminNotifyWrite(owner)},
		tgButton{text: "❌ Отмена", data: CbAdminNotifyBack(owner)},
	))
	return b.String()
}

func NotifySentHTML(sent, total int, failed []int64, at time.Time, owner int64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<p>✅ Уведомление отправлено в %d из %d чатов.<br/>Ревизия от %s записана в «Что изменилось?».</p>",
		sent, total, at.Format("02.01.2006, 15:04"))
	if len(failed) > 0 {
		parts := make([]string, len(failed))
		for i, id := range failed {
			parts[i] = fmt.Sprintf("%d", id)
		}
		fmt.Fprintf(&b, "<p>Не удалось отправить: %s</p>", html.EscapeString(strings.Join(parts, ", ")))
	}
	b.WriteString(richButtonRow(tgButton{text: "⬅️ К главам", data: CbAdminBack(owner)}))
	return b.String()
}

func NotifyPublishFailedHTML(sent, total int, err error, owner int64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<p>⚠️ Уведомление отправлено в %d из %d чатов, но ревизию записать не удалось: %s</p>", sent, total, html.EscapeString(err.Error()))
	b.WriteString("<p>Сообщите администратору бота и проверьте файл changelog.</p>")
	b.WriteString(richButtonRow(tgButton{text: "⬅️ К главам", data: CbAdminBack(owner)}))
	return b.String()
}
