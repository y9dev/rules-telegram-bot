package i18n

import (
	"strings"
	"testing"
)

func TestRulesLandingHTML(t *testing.T) {
	title := "📋 Правила чата\n\nВступление целиком живёт в главе ОБЩЕЕ."
	htmlOut := RulesLandingHTML(title, []ChapterButton{{Index: 0, Title: "ОБЩЕЕ"}, {Index: 1, Title: "КОНФЛИКТЫ"}}, testOwner)
	for _, want := range []string{
		`<td align="center"><b>📋 Правила чата</b></td>`,
		`type="callback_data"`,
		`data="u:ch:0:777"`,
		`data="u:ch:1:777"`,
		"1. ОБЩЕЕ",
		"2. КОНФЛИКТЫ",
		`data="u:hist:777"`,
	} {
		if !strings.Contains(htmlOut, want) {
			t.Errorf("landing missing %q:\n%s", want, htmlOut)
		}
	}
	// The intro text is not duplicated on the landing, there is no
	// welcome text and no search button.
	if strings.Contains(htmlOut, "Вступление целиком") {
		t.Errorf("intro leaked into landing:\n%s", htmlOut)
	}
	if strings.Contains(htmlOut, "Добро пожаловать") || strings.Contains(htmlOut, "&lt;текст&gt;") {
		t.Errorf("welcome/hint text leaked into landing:\n%s", htmlOut)
	}
	if strings.Contains(htmlOut, CbUserSearch(testOwner)) || strings.Contains(htmlOut, "Найти правило") {
		t.Errorf("search button must not be on the landing:\n%s", htmlOut)
	}
}

func TestRulesLandingHTMLEmptyAndLongTitle(t *testing.T) {
	empty := RulesLandingHTML("", nil, testOwner)
	if !strings.Contains(empty, `<td align="center"><b>`+DefaultRulesTitle+`</b></td>`) {
		t.Fatalf("empty title heading: %s", empty)
	}
	if !strings.Contains(empty, CbUserHistory(testOwner)) {
		t.Fatalf("history button must exist even without chapters: %s", empty)
	}
	long := RulesLandingHTML(strings.Repeat("а", 300), nil, testOwner)
	if !strings.Contains(long, `<td align="center"><b>`+DefaultRulesTitle+`</b></td>`) || strings.Contains(long, strings.Repeat("а", 300)) {
		t.Fatalf("overlong title must fall back to default heading and not render: %.120s", long)
	}
}

func TestChapterRichHTML(t *testing.T) {
	items := []RuleLine{
		{ChapterNum: 1, ItemNum: 1, Text: "Запрещены конфликты\nПодробности пункта.\nНаказания:\n1е нарушение – варн\n2е нарушение – бан"},
		{ChapterNum: 1, ItemNum: 2, Text: "Запрещены оскорбления\nЕщё текст <script>."},
		{ChapterNum: 3, ItemNum: 3, Text: "Однострочный пункт без наказаний"},
		{ChapterNum: 1, ItemNum: 4, Text: "Длинный однострочный пункт про дисциплину в голосовом чате и уважение к администрации"},
	}
	out := ChapterRichHTML(1, "КОНФЛИКТЫ", items, testOwner)
	for _, want := range []string{
		`<td align="center"><b>📌 1. КОНФЛИКТЫ</b></td>`,
		"<details><summary><b>1.1 Запрещены конфликты</b></summary>",
		"<p>Подробности пункта.</p>",
		"<p><b>Наказания:</b></p><ul><li>1е нарушение – варн</li>",
		"<details><summary><b>1.2 Запрещены оскорбления</b></summary>",
		"&lt;script&gt;",
		"<p><b>3.3</b> Однострочный пункт без наказаний</p>",
		// Long one-liner: details with truncated preview summary, full body.
		"<summary><b>1.4 Длинный однострочный пункт",
		"…</b></summary><p>Длинный однострочный пункт про дисциплину в голосовом чате и уважение к администрации</p></details>",
		`data="u:back:777"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("chapter missing %q:\n%s", want, out)
		}
	}
	// Three details blocks (short one-liner is a paragraph), none open.
	if got := strings.Count(out, "<details"); got != 3 {
		t.Errorf("details count=%d, want 3:\n%s", got, out)
	}
	if got := strings.Count(out, "<details open>"); got != 0 {
		t.Errorf("open details count=%d, want 0", got)
	}
	if strings.Contains(out, "<script>") {
		t.Errorf("raw markup leaked:\n%s", out)
	}
}

func TestChapterRichHTMLEmpty(t *testing.T) {
	out := ChapterRichHTML(2, "ПУСТАЯ", nil, testOwner)
	if !strings.Contains(out, "Пока нет доступных пунктов") || strings.Contains(out, "<details") {
		t.Fatalf("empty chapter: %s", out)
	}
}
