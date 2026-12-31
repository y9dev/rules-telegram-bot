package i18n

import (
	"strings"
	"testing"
	"time"

	"rules-telegram-bot/internal/rules"
)

const testOwner int64 = 777

func countButtons(m Message) int {
	n := 0
	if m.Markup == nil {
		return 0
	}
	for _, r := range m.Markup.InlineKeyboard {
		n += len(r)
	}
	return n
}

func TestRulesList(t *testing.T) {
	m := RulesList("", []ChapterButton{{Index: 0, Title: "A"}, {Index: 1, Title: "B"}}, 0, 1, testOwner)
	if !strings.HasPrefix(m.Text, DefaultRulesTitle) {
		t.Fatalf("default title missing: %q", m.Text)
	}
	// 2 chapters + history (no search button on the landing anymore).
	if countButtons(m) != 3 {
		t.Fatalf("want 3 buttons, got %d", countButtons(m))
	}
	if got := m.Markup.InlineKeyboard[0][0].CallbackData; got != "u:ch:0:777" {
		t.Fatalf("owner missing in callback: %q", got)
	}
}

func TestRulesListEmpty(t *testing.T) {
	m := RulesList("T", nil, 0, 1, testOwner)
	if !strings.Contains(m.Text, "Пока нет доступных глав") || m.Markup != nil {
		t.Fatalf("got %+v", m)
	}
}

func TestRulesListPaging(t *testing.T) {
	var ch []ChapterButton
	for i := 0; i < 3; i++ {
		ch = append(ch, ChapterButton{Index: i, Title: "C"})
	}
	m := RulesList("T", ch, 1, 3, testOwner)
	if !strings.Contains(m.Text, "Страница 2/3") {
		t.Fatalf("no page suffix: %q", m.Text)
	}
	// 3 chapter rows + history row + 1 nav row (prev + label + next = 3 buttons).
	if countButtons(m) != 7 {
		t.Fatalf("want 7 buttons, got %d", countButtons(m))
	}
}

func TestChapterDetail(t *testing.T) {
	m := ChapterDetail(2, "Mod", []RuleLine{{ChapterNum: 2, ItemNum: 4, Text: "no spam"}}, testOwner)
	if !strings.Contains(m.Text, "📌 2. Mod") || !strings.Contains(m.Text, "2.4 no spam") {
		t.Fatalf("got %q", m.Text)
	}
	if got := m.Markup.InlineKeyboard[0][0].CallbackData; got != "u:back:777" {
		t.Fatalf("owner missing in back button: %q", got)
	}
	empty := ChapterDetail(1, "G", nil, testOwner)
	if !strings.Contains(empty.Text, "Пока нет доступных пунктов") {
		t.Fatalf("got %q", empty.Text)
	}
}

func TestAdminChapterList(t *testing.T) {
	m := AdminChapterList(false, []AdminChapter{{Index: 0, Title: "G", Visible: false}}, 0, 1, testOwner)
	if !strings.Contains(m.Text, "СКРЫТЫ глобально") {
		t.Fatalf("global warning missing: %q", m.Text)
	}
	// title row + action row + notify row.
	if countButtons(m) != 5 {
		t.Fatalf("want 5 buttons, got %d", countButtons(m))
	}
	row := m.Markup.InlineKeyboard[1]
	if row[0].Text != "✏️" || row[1].Text != "🗑" || row[2].Text != "🚫" {
		t.Fatalf("bad action row: %+v", row)
	}
	if got := row[1].CallbackData; got != "a:del:0:777" {
		t.Fatalf("owner missing in callback: %q", got)
	}
}

func TestAdminItemList(t *testing.T) {
	m := AdminItemList(0, "G", true, []AdminItem{{Index: 0, Text: "hello world", Visible: true}}, 0, 1, testOwner)
	if !strings.Contains(m.Text, "🛠 Глава 1. G") {
		t.Fatalf("got %q", m.Text)
	}
	last := m.Markup.InlineKeyboard[len(m.Markup.InlineKeyboard)-1][0]
	if last.Text != "⬅️ К главам" || last.CallbackData != CbAdminBack(testOwner) {
		t.Fatalf("bad back row: %+v", last)
	}
}

func TestConfirmDelete(t *testing.T) {
	m := ConfirmDeleteChapter(2, "G", testOwner)
	if !strings.Contains(m.Text, "главу 3. G") {
		t.Fatalf("got %q", m.Text)
	}
	mi := ConfirmDeleteItem(1, 9, testOwner)
	if !strings.Contains(mi.Text, "пункт 2.10") {
		t.Fatalf("got %q", mi.Text)
	}
	// item 9 with 10 per page goes back to page 0.
	if got := mi.Markup.InlineKeyboard[0][1].CallbackData; got != "a:i:1:0:777" {
		t.Fatalf("got %q", got)
	}
}

func TestCallbackConstructors(t *testing.T) {
	cases := map[string]string{
		CbUserChapter(3, testOwner):          "u:ch:3:777",
		CbUserPage(1, testOwner):             "u:pg:1:777",
		CbUserBack(testOwner):                "u:back:777",
		CbAdminOpen(0, testOwner):            "a:open:0:777",
		CbAdminItemsPage(1, 2, testOwner):    "a:i:1:2:777",
		CbAdminEditItem(1, 2, testOwner):     "a:ie:1:2:777",
		CbAdminDeleteItemOK(1, 2, testOwner): "a:idok:1:2:777",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
	for _, c := range []string{CbUserChapter(99, 1234567890), CbAdminDeleteItemOK(99, 99, 1234567890)} {
		if len(c) > 64 {
			t.Errorf("callback %q exceeds 64 bytes", c)
		}
	}
}

func TestOwnerSuffixRoundTrip(t *testing.T) {
	body, owner, ok := SplitOwner(CbAdminToggleItem(4, 5, 12345))
	if !ok || owner != 12345 || body != "a:iv:4:5" {
		t.Fatalf("got %q %d %v", body, owner, ok)
	}
	for _, bad := range []string{"noop", "a:del:1:abc", "a:del:1:0", "a:del:1:-5", "u:back:"} {
		if _, _, ok := SplitOwner(bad); ok {
			t.Errorf("SplitOwner(%q) must fail", bad)
		}
	}
}

func TestCallbackPrefixesDisjoint(t *testing.T) {
	samples := []string{
		CbUserChapter(3, testOwner), CbUserPage(1, testOwner), CbUserBack(testOwner),
		CbUserSearch(testOwner), CbUserResults(testOwner), CbUserHit(1, 2, testOwner),
		CbUserHistory(testOwner), CbUserHistoryPage(2, testOwner),
		CbAdminBack(testOwner), CbAdminOpen(0, testOwner), CbAdminPage(2, testOwner),
		CbAdminToggleChapter(1, testOwner), CbAdminDeleteChapter(1, testOwner),
		CbAdminDeleteChapterOK(1, testOwner), CbAdminItemsPage(1, 2, testOwner),
		CbAdminEditItem(1, 2, testOwner), CbAdminToggleItem(1, 2, testOwner),
		CbAdminDeleteItem(1, 2, testOwner), CbAdminDeleteItemOK(1, 2, testOwner),
		CbAdminNotify(testOwner), CbAdminNotifyWrite(testOwner),
		CbAdminNotifySend(testOwner), CbAdminNotifyBack(testOwner),
	}
	for _, s := range samples {
		hits := 0
		for _, p := range CallbackPrefixes {
			if strings.HasPrefix(s, p) {
				hits++
			}
		}
		if hits != 1 {
			t.Errorf("callback %q matches %d prefixes, want exactly 1", s, hits)
		}
	}
}

func TestPreviewEye(t *testing.T) {
	if preview("hello", 10) != "hello" || preview("hello world foo", 5) != "hell…" {
		t.Fatal("bad preview")
	}
	if eye(true) != "👁" || eye(false) != "🚫" {
		t.Fatal("bad eye")
	}
}

func TestSearchMessages(t *testing.T) {
	prompt := SearchPrompt(testOwner)
	if !strings.Contains(prompt.Text, "Что найти") || prompt.Markup == nil {
		t.Fatalf("prompt: %+v", prompt)
	}
	empty := SearchResultsList("спам", nil, testOwner)
	if !strings.Contains(empty.Text, "ничего не найдено") {
		t.Fatalf("empty: %q", empty.Text)
	}
	hits := SearchResultsList("оск", []SearchHitView{
		{ChapterIdx: 0, ItemIdx: 1, ChapterNum: 1, ItemNum: 2, Text: "Запрещены оскорбления\nНаказания"},
	}, testOwner)
	if !strings.Contains(hits.Text, "оск") || countButtons(hits) != 3 {
		t.Fatalf("hits: %+v buttons=%d", hits, countButtons(hits))
	}
	if got := hits.Markup.InlineKeyboard[0][0].CallbackData; got != CbUserHit(0, 1, testOwner) {
		t.Fatalf("hit callback: %q", got)
	}
	item := RuleItemView(1, "КОНФЛИКТЫ", 2, "Запрещены оскорбления", testOwner, true)
	if !strings.Contains(item.Text, "1.2 Запрещены оскорбления") {
		t.Fatalf("item: %q", item.Text)
	}
	// With results: results-back + chapters-back; without: only chapters.
	if countButtons(item) != 2 {
		t.Fatalf("item buttons=%d", countButtons(item))
	}
	noRes := RuleItemView(1, "C", 1, "x", testOwner, false)
	if countButtons(noRes) != 1 {
		t.Fatalf("noRes buttons=%d", countButtons(noRes))
	}
}

func TestHistoryAndNotifyMessages(t *testing.T) {
	when := time.Date(2026, 12, 29, 13, 25, 0, 0, time.UTC)
	empty := HistoryMessage(nil, 0, 1, testOwner)
	if !strings.Contains(empty.Text, "Пока нет опубликованных") {
		t.Fatalf("empty history: %q", empty.Text)
	}
	hist := HistoryMessage([]RevisionView{
		{Date: when, Note: "Обновили наказания", Changes: []string{"Изменён пункт 1.2"}},
	}, 0, 1, testOwner)
	for _, want := range []string{"29.12.2026", "Обновили наказания", "Изменён пункт 1.2"} {
		if !strings.Contains(hist.Text, want) {
			t.Fatalf("history missing %q: %q", want, hist.Text)
		}
	}

	menu := NotifyMenu([]string{"Изменён пункт 1.2"}, 3, testOwner)
	if !strings.Contains(menu.Text, "TARGET_CHAT_IDS (3)") && !strings.Contains(menu.Text, "Получат чаты: 3") {
		t.Fatalf("menu: %q", menu.Text)
	}
	noChanges := NotifyMenu(nil, 3, testOwner)
	if !strings.Contains(noChanges.Text, "Неопубликованных изменений нет") {
		t.Fatalf("noChanges: %q", noChanges.Text)
	}
	preview := NotifyPreview("Всем привет", 2, 3, testOwner)
	if !strings.Contains(preview.Text, "Всем привет") || countButtons(preview) != 3 {
		t.Fatalf("preview: %+v", preview)
	}
	sent := NotifySent(2, 3, []int64{-1003}, when, testOwner)
	if !strings.Contains(sent.Text, "2 из 3") || !strings.Contains(sent.Text, "-1003") {
		t.Fatalf("sent: %q", sent.Text)
	}
}

func TestDescribeChange(t *testing.T) {
	cases := map[rules.ChangeKind]string{
		rules.ChangeTitleChanged:      "Изменён заголовок",
		rules.ChangeChapterAdded:      "Добавлена глава 2.",
		rules.ChangeChapterRemoved:    "Удалена глава 2.",
		rules.ChangeChapterRenamed:    "переименована",
		rules.ChangeItemAdded:         "Добавлен пункт 2.3",
		rules.ChangeItemRemoved:       "Удалён пункт 2.3",
		rules.ChangeItemTextChanged:   "Изменён пункт 2.3",
		rules.ChangeItemVisibility:    "Скрыт пункт 2.3",
		rules.ChangeChapterVisibility: "Скрыта глава 2.",
	}
	for kind, want := range cases {
		c := rules.Change{
			Kind: kind, ChapterNum: 2, ItemNum: 3, ChapterTitle: "BETA",
			Old: "BETA", New: "GAMMA", Visible: false,
		}
		if got := DescribeChange(c); !strings.Contains(got, want) {
			t.Errorf("%s: got %q want substring %q", kind, got, want)
		}
	}
	shown := DescribeChange(rules.Change{Kind: rules.ChangeItemVisibility, ChapterNum: 1, ItemNum: 3, Visible: true})
	if !strings.Contains(shown, "Показан пункт 1.3") {
		t.Errorf("shown: %q", shown)
	}
}

func TestTitleMessages(t *testing.T) {
	p := EditTitlePrompt("📜 Old")
	if !strings.Contains(p.Text, "новый заголовок") || !strings.Contains(p.Text, "📜 Old") {
		t.Fatalf("got %q", p.Text)
	}
	if TitleUpdated().Text == "" {
		t.Fatal("empty confirmation")
	}
}
