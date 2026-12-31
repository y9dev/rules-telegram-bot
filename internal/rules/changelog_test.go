package rules

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func diffFixture() (Rules, Rules) {
	base := Rules{
		Title: "Old title", Visible: true,
		Chapters: []Chapter{
			{Title: "ALPHA", Visible: true, Items: []Item{
				{Text: "one", Visible: true},
				{Text: "two", Visible: true},
			}},
			{Title: "BETA", Visible: true, Items: []Item{
				{Text: "gone soon", Visible: true},
			}},
		},
	}
	cur := Rules{
		Title: "New title", Visible: true,
		Chapters: []Chapter{
			{Title: "ALPHA RENAMED", Visible: false, Items: []Item{
				{Text: "one edited", Visible: true},
				{Text: "two", Visible: false},
				{Text: "three added", Visible: true},
			}},
		},
	}
	return base, cur
}

func TestDiffRules(t *testing.T) {
	base, cur := diffFixture()
	got := DiffRules(base, cur)
	wantKinds := []ChangeKind{
		ChangeTitleChanged,
		ChangeChapterRenamed,
		ChangeChapterVisibility,
		ChangeItemTextChanged,
		ChangeItemVisibility,
		ChangeItemAdded,
		ChangeChapterRemoved,
	}
	if len(got) != len(wantKinds) {
		t.Fatalf("got %d changes: %+v", len(got), got)
	}
	for i, want := range wantKinds {
		if got[i].Kind != want {
			t.Errorf("change %d: got %s want %s (%+v)", i, got[i].Kind, want, got[i])
		}
	}
	// Spot-check coordinates of the item changes in chapter 1.
	if got[3].ChapterNum != 1 || got[3].ItemNum != 1 {
		t.Errorf("text change coords: %+v", got[3])
	}
	if got[5].ItemNum != 3 {
		t.Errorf("added coords: %+v", got[5])
	}
	if got[6].ChapterNum != 2 || got[6].ChapterTitle != "BETA" {
		t.Errorf("removed chapter: %+v", got[6])
	}

	if same := DiffRules(base, base); len(same) != 0 {
		t.Errorf("identical snapshots must diff empty, got %+v", same)
	}
}

func TestHistoryPublishAndReload(t *testing.T) {
	base, cur := diffFixture()
	p := filepath.Join(t.TempDir(), "changelog.json")
	hs, err := LoadHistory(p, base)
	if err != nil {
		t.Fatal(err)
	}
	if diff := hs.Diff(base); len(diff) != 0 {
		t.Fatalf("fresh history diff vs baseline must be empty: %+v", diff)
	}
	if diff := hs.Diff(cur); len(diff) == 0 {
		t.Fatal("fresh history diff vs cur must be non-empty")
	}
	at := time.Date(2026, 12, 29, 13, 25, 0, 0, time.UTC)
	rev, changes, err := hs.Publish(cur, "Обновили правила", at)
	if err != nil {
		t.Fatal(err)
	}
	if rev.Note != "Обновили правила" || len(changes) != 7 || len(rev.Changes) != 7 {
		t.Fatalf("rev=%+v changes=%d", rev, len(changes))
	}
	if !rev.Date.Equal(at) {
		t.Fatalf("date: %v", rev.Date)
	}
	if diff := hs.Diff(cur); len(diff) != 0 {
		t.Fatalf("after publish diff must reset: %+v", diff)
	}

	reloaded, err := LoadHistory(p, Rules{Visible: true})
	if err != nil {
		t.Fatal(err)
	}
	revs := reloaded.Revisions()
	if len(revs) != 1 || revs[0].Note != "Обновили правила" {
		t.Fatalf("reloaded revisions: %+v", revs)
	}
	// Baseline persisted: cur still diffs empty against reloaded store.
	if diff := reloaded.Diff(cur); len(diff) != 0 {
		t.Fatalf("reloaded baseline mismatch: %+v", diff)
	}
	raw, _ := os.ReadFile(p)
	if len(raw) == 0 {
		t.Fatal("changelog file empty")
	}
}
