package rules

import "testing"

func searchFixture() Rules {
	return Rules{
		Visible: true,
		Chapters: []Chapter{
			{Title: "КОНФЛИКТЫ", Visible: true, Items: []Item{
				{Text: "Запрещены любые конфликты.\nНаказания:\n1е нарушение – варн", Visible: true},
				{Text: "Запрещены оскорбления и неуважение.\nНаказания:\n1е нарушение – устное предупреждение", Visible: true},
				{Text: "Скрытый пункт про оскорбления", Visible: false},
			}},
			{Title: "ОБЩЕНИЕ И КОНТЕНТ", Visible: true, Items: []Item{
				{Text: "Запрещён спам\nНаказания:\n1е нарушение – устное предупреждение", Visible: true},
				{Text: "Запрещена реклама сторонних ресурсов", Visible: true},
			}},
			{Title: "СЕКРЕТНАЯ ГЛАВА", Visible: false, Items: []Item{
				{Text: "оскорбления где нельзя", Visible: true},
			}},
		},
	}
}

func hitNums(hits []Hit) []string {
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = string(rune('0'+h.ChapterNum)) + "." + string(rune('0'+h.ItemNum))
	}
	return out
}

func containsHit(hits []Hit, ch, it int) bool {
	for _, h := range hits {
		if h.ChapterNum == ch && h.ItemNum == it {
			return true
		}
	}
	return false
}

func TestSearchByRuleNumber(t *testing.T) {
	r := searchFixture()
	hits := Search(r, "1.2")
	if len(hits) != 1 || hits[0].ChapterNum != 1 || hits[0].ItemNum != 2 {
		t.Fatalf("1.2 => %+v", hits)
	}
	hits = Search(r, "пункт 2.1")
	if len(hits) != 1 || hits[0].ChapterNum != 2 || hits[0].ItemNum != 1 {
		t.Fatalf("пункт 2.1 => %+v", hits)
	}
	// Hidden item / missing item: no hits, no keyword fallback.
	if hits := Search(r, "1.3"); len(hits) != 0 {
		t.Fatalf("hidden 1.3 => %+v", hits)
	}
	if hits := Search(r, "9.9"); len(hits) != 0 {
		t.Fatalf("missing 9.9 => %+v", hits)
	}
}

func TestSearchByChapterNumberAndTitle(t *testing.T) {
	r := searchFixture()
	hits := Search(r, "глава 2")
	if len(hits) != 2 || !containsHit(hits, 2, 1) || !containsHit(hits, 2, 2) {
		t.Fatalf("глава 2 => %+v", hits)
	}
	hits = Search(r, "общение")
	if len(hits) == 0 || hits[0].ChapterNum != 2 {
		t.Fatalf("общение => %+v", hits)
	}
	hits = Search(r, "ГОЛОСОВОЙ") // no such chapter in fixture; falls through to keywords
	if containsHit(hits, 3, 1) {
		t.Fatalf("hidden chapter must never hit: %+v", hits)
	}
}

func TestSearchKeywordsAliasesTypos(t *testing.T) {
	r := searchFixture()
	for _, q := range []string{"оск", "оскорбление", "оскоорбление", "оскорбления"} {
		hits := Search(r, q)
		if len(hits) == 0 || hits[0].ChapterNum != 1 || hits[0].ItemNum != 2 {
			t.Errorf("%q => %+v, want 1.2 first", q, hits)
		}
		for _, h := range hits {
			if h.ItemNum == 3 || h.ChapterNum == 3 {
				t.Errorf("%q leaked hidden hit %+v", q, h)
			}
		}
	}
	// Stem: singular query vs plural/genitive forms in text.
	hits := Search(r, "предупреждение")
	if !containsHit(hits, 1, 2) || !containsHit(hits, 2, 1) {
		t.Fatalf("предупреждение => %+v", hits)
	}
	// ё-insensitivity and case.
	hits = Search(r, "ЗапрЁщён спам")
	if len(hits) == 0 || hits[0].ChapterNum != 2 {
		t.Fatalf("спам => %+v", hits)
	}
}

func TestSearchEmptyAndStopwords(t *testing.T) {
	r := searchFixture()
	for _, q := range []string{"", "   ", "в на и", "про"} {
		if hits := Search(r, q); len(hits) != 0 {
			t.Errorf("Search(%q) = %+v, want none", q, hits)
		}
	}
}

func TestSearchRankingFirstLine(t *testing.T) {
	r := searchFixture()
	hits := Search(r, "конфликты")
	if len(hits) == 0 || hits[0].ChapterNum != 1 || hits[0].ItemNum != 1 {
		t.Fatalf("конфликты => %+v", hits)
	}
	if hits[0].Score <= 0 {
		t.Fatalf("score must be positive: %+v", hits[0])
	}
	_ = hitNums // helper kept for debugging failures
}
