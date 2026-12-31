package i18n

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestAdminChapterListHTML(t *testing.T) {
	out := AdminChapterListHTML(false, []AdminChapter{{Index: 0, Title: "ОБЩЕЕ", Visible: true}, {Index: 1, Title: "<b>X</b>", Visible: false}}, 0, 2, testOwner)
	for _, want := range []string{
		`<td align="center"><b>🛠 Выберите действие</b></td>`,
		"Правила СКРЫТЫ глобально",
		`data="a:open:0:777"`,
		`data="a:del:1:777"`,
		`data="a:vis:1:777"`,
		"&lt;b&gt;X&lt;/b&gt;",
		`data="a:pg:1:777"`,
		`data="a:notify:777"`,
		`type="callback_data"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<b>X</b>") {
		t.Errorf("raw markup leaked:\n%s", out)
	}
	empty := AdminChapterListHTML(true, nil, 0, 1, testOwner)
	if !strings.Contains(empty, "Глав пока нет") || !strings.Contains(empty, CbAdminNotify(testOwner)) {
		t.Fatalf("empty: %s", empty)
	}
}

func TestAdminItemListHTML(t *testing.T) {
	out := AdminItemListHTML(1, "КОНФЛИКТЫ", []AdminItem{{Index: 1, Text: "Запрещены оскорбления", Visible: true}}, 0, 1, testOwner)
	for _, want := range []string{
		"🛠 Глава 2. КОНФЛИКТЫ",
		`data="noop"`,
		"2.2 Запрещены оскорбления",
		`data="a:ie:1:1:777"`,
		`data="a:id:1:1:777"`,
		`data="a:iv:1:1:777"`,
		`data="a:back:777"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestConfirmHTML(t *testing.T) {
	ch := ConfirmDeleteChapterHTML(2, "ГОЛОСОВОЙ ЧАТ", testOwner)
	if !strings.Contains(ch, "Удалить главу 3. ГОЛОСОВОЙ ЧАТ?") || !strings.Contains(ch, CbAdminDeleteChapterOK(2, testOwner)) {
		t.Fatalf("chapter confirm: %s", ch)
	}
	it := ConfirmDeleteItemHTML(1, 9, testOwner)
	if !strings.Contains(it, "Удалить пункт 2.10?") || !strings.Contains(it, CbAdminDeleteItemOK(1, 9, testOwner)) || !strings.Contains(it, CbAdminItemsPage(1, 0, testOwner)) {
		t.Fatalf("item confirm: %s", it)
	}
}

func TestNotifyHTML(t *testing.T) {
	menu := NotifyMenuHTML([]string{"Изменён пункт 2.2"}, 2, testOwner)
	for _, want := range []string{"Уведомление об изменениях", "Изменён пункт 2.2", "Получат чаты: 2", CbAdminNotifyWrite(testOwner), CbAdminBack(testOwner)} {
		if !strings.Contains(menu, want) {
			t.Errorf("menu missing %q:\n%s", want, menu)
		}
	}
	empty := NotifyMenuHTML(nil, 2, testOwner)
	if !strings.Contains(empty, "Неопубликованных изменений нет") {
		t.Fatalf("empty menu: %s", empty)
	}
	preview := NotifyPreviewHTML("Первая строка\n\nВторая <b>строка</b>", 3, 2, testOwner)
	if !strings.Contains(preview, "&lt;b&gt;строка&lt;/b&gt;") || !strings.Contains(preview, CbAdminNotifySend(testOwner)) {
		t.Fatalf("preview: %s", preview)
	}
	if strings.Contains(preview, "<b>строка</b>") {
		t.Fatalf("raw markup in preview: %s", preview)
	}
	when := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	sent := NotifySentHTML(1, 2, []int64{-1002}, when, testOwner)
	if !strings.Contains(sent, "1 из 2") || !strings.Contains(sent, "-1002") {
		t.Fatalf("sent: %s", sent)
	}
	failed := NotifyPublishFailedHTML(1, 2, errors.New("disk <full>"), testOwner)
	if !strings.Contains(failed, "&lt;full&gt;") {
		t.Fatalf("failed: %s", failed)
	}
	prompt := NotifyPromptHTML(2, testOwner)
	if !strings.Contains(prompt, CbAdminNotifyBack(testOwner)) {
		t.Fatalf("prompt: %s", prompt)
	}
	if !strings.Contains(EditItemPromptHTML(2, 2), "2.2") || !strings.Contains(EditTitlePromptHTML("Старый"), "Старый") {
		t.Fatal("edit prompts")
	}
}
