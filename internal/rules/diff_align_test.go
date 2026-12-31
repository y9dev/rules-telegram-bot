package rules

import "testing"

// Deleting or inserting a chapter must not mark every later chapter as changed.
func TestDiffChapterDeletionKeepsOthersStable(t *testing.T) {
	base := Rules{Visible: true, Chapters: []Chapter{
		{Title: "A", Visible: true, Items: []Item{{Text: "a1", Visible: true}}},
		{Title: "B", Visible: true, Items: []Item{{Text: "b1", Visible: true}}},
		{Title: "C", Visible: true, Items: []Item{{Text: "c1", Visible: true}}},
	}}
	cur := Rules{Visible: true, Chapters: []Chapter{base.Chapters[1], base.Chapters[2]}}
	got := DiffRules(base, cur)
	if len(got) != 1 || got[0].Kind != ChangeChapterRemoved || got[0].ChapterTitle != "A" {
		t.Fatalf("only chapter A removal expected, got %+v", got)
	}
}

func TestDiffChapterInsertionKeepsOthersStable(t *testing.T) {
	base := Rules{Visible: true, Chapters: []Chapter{
		{Title: "A", Visible: true, Items: []Item{{Text: "a1", Visible: true}}},
		{Title: "B", Visible: true, Items: []Item{{Text: "b1", Visible: true}}},
	}}
	cur := Rules{Visible: true, Chapters: []Chapter{
		{Title: "NEW", Visible: true, Items: []Item{{Text: "n1", Visible: true}}},
		base.Chapters[0], base.Chapters[1],
	}}
	got := DiffRules(base, cur)
	if len(got) != 1 || got[0].Kind != ChangeChapterAdded || got[0].ChapterNum != 1 {
		t.Fatalf("only NEW addition expected, got %+v", got)
	}
}

func TestDiffItemInsertionKeepsOthersStable(t *testing.T) {
	base := Rules{Visible: true, Chapters: []Chapter{{Title: "A", Visible: true, Items: []Item{
		{Text: "one", Visible: true}, {Text: "two", Visible: true},
	}}}}
	cur := Rules{Visible: true, Chapters: []Chapter{{Title: "A", Visible: true, Items: []Item{
		{Text: "zero", Visible: true}, {Text: "one", Visible: true}, {Text: "two", Visible: true},
	}}}}
	got := DiffRules(base, cur)
	if len(got) != 1 || got[0].Kind != ChangeItemAdded || got[0].ItemNum != 1 {
		t.Fatalf("only item 1 addition expected, got %+v", got)
	}
}
