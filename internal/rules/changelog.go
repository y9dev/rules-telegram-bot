package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// ChangeKind classifies one entry of a revision diff.
type ChangeKind string

const (
	ChangeTitleChanged      ChangeKind = "title_changed"
	ChangeChapterAdded      ChangeKind = "chapter_added"
	ChangeChapterRemoved    ChangeKind = "chapter_removed"
	ChangeChapterRenamed    ChangeKind = "chapter_renamed"
	ChangeChapterVisibility ChangeKind = "chapter_visibility"
	ChangeItemAdded         ChangeKind = "item_added"
	ChangeItemRemoved       ChangeKind = "item_removed"
	ChangeItemTextChanged   ChangeKind = "item_text_changed"
	ChangeItemVisibility    ChangeKind = "item_visibility"
)

// Change is one structured diff entry between two Rules snapshots.
// Numbering is positional (the data model has no stable IDs), 1-based in
// the snapshot it describes; ChapterTitle carries the relevant title.
type Change struct {
	Kind         ChangeKind `json:"kind"`
	ChapterNum   int        `json:"chapter_num,omitempty"`
	ItemNum      int        `json:"item_num,omitempty"`
	ChapterTitle string     `json:"chapter_title,omitempty"`
	Old          string     `json:"old,omitempty"`
	New          string     `json:"new,omitempty"`
	Visible      bool       `json:"visible,omitempty"`
}

// Revision is one published changelog entry: when an admin published the
// notification, the text they sent, and what changed since the previous
// publication.
type Revision struct {
	Date    time.Time `json:"date"`
	Note    string    `json:"note"`
	Changes []Change  `json:"changes"`
}

// DiffRules compares base (last published) with cur and returns the changes
// in document order. Chapters and items are aligned by their content (title
// or text) with an LCS, so inserting or deleting an entry does not turn every
// later entry into a change. Unmatched entries between two anchors are paired
// in order as renames or edits; the remainder are reported as added/removed.
func DiffRules(base, cur Rules) []Change {
	var out []Change
	if base.Title != cur.Title {
		out = append(out, Change{Kind: ChangeTitleChanged, Old: base.Title, New: cur.Title})
	}
	for _, st := range alignSteps(len(base.Chapters), len(cur.Chapters), func(i, j int) bool {
		return base.Chapters[i].Title == cur.Chapters[j].Title
	}) {
		switch {
		case st.b >= 0 && st.c >= 0:
			out = append(out, diffChapter(st.c+1, base.Chapters[st.b], cur.Chapters[st.c])...)
		case st.b >= 0:
			ch := base.Chapters[st.b]
			out = append(out, Change{Kind: ChangeChapterRemoved, ChapterNum: st.b + 1, ChapterTitle: ch.Title})
		default:
			ch := cur.Chapters[st.c]
			out = append(out, Change{Kind: ChangeChapterAdded, ChapterNum: st.c + 1, ChapterTitle: ch.Title})
		}
	}
	return out
}

func diffChapter(num int, base, cur Chapter) []Change {
	var out []Change
	if base.Title != cur.Title {
		out = append(out, Change{
			Kind: ChangeChapterRenamed, ChapterNum: num,
			ChapterTitle: cur.Title, Old: base.Title, New: cur.Title,
		})
	}
	if base.Visible != cur.Visible {
		out = append(out, Change{
			Kind: ChangeChapterVisibility, ChapterNum: num,
			ChapterTitle: cur.Title, Visible: cur.Visible,
		})
	}
	for _, st := range alignSteps(len(base.Items), len(cur.Items), func(i, j int) bool {
		return base.Items[i].Text == cur.Items[j].Text
	}) {
		switch {
		case st.b >= 0 && st.c >= 0:
			bi, ci := base.Items[st.b], cur.Items[st.c]
			if bi.Text != ci.Text {
				out = append(out, Change{Kind: ChangeItemTextChanged, ChapterNum: num, ItemNum: st.c + 1, ChapterTitle: cur.Title})
			}
			if bi.Visible != ci.Visible {
				out = append(out, Change{Kind: ChangeItemVisibility, ChapterNum: num, ItemNum: st.c + 1, ChapterTitle: cur.Title, Visible: ci.Visible})
			}
		case st.b >= 0:
			out = append(out, Change{Kind: ChangeItemRemoved, ChapterNum: num, ItemNum: st.b + 1, ChapterTitle: cur.Title})
		default:
			out = append(out, Change{Kind: ChangeItemAdded, ChapterNum: num, ItemNum: st.c + 1, ChapterTitle: cur.Title})
		}
	}
	return out
}

// alignStep pairs an index of the base list with an index of the current
// list; -1 marks the side that has no counterpart.
type alignStep struct{ b, c int }

// alignSteps aligns two sequences: equal entries (per eq) are matched by a
// longest common subsequence; the unmatched entries between two matches are
// paired in order, and any leftovers become single steps.
func alignSteps(n, m int, eq func(i, j int) bool) []alignStep {
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if eq(i, j) {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []alignStep
	var gapB, gapC []int
	flush := func() {
		k := 0
		for ; k < len(gapB) && k < len(gapC); k++ {
			out = append(out, alignStep{gapB[k], gapC[k]})
		}
		for ; k < len(gapB); k++ {
			out = append(out, alignStep{gapB[k], -1})
		}
		for k = len(gapB); k < len(gapC); k++ {
			out = append(out, alignStep{-1, gapC[k]})
		}
		gapB, gapC = gapB[:0], gapC[:0]
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && eq(i, j) && lcs[i][j] == lcs[i+1][j+1]+1:
			flush()
			out = append(out, alignStep{i, j})
			i++
			j++
		case i < n && (j >= m || lcs[i+1][j] >= lcs[i][j+1]):
			gapB = append(gapB, i)
			i++
		default:
			gapC = append(gapC, j)
			j++
		}
	}
	flush()
	return out
}

// changelogFile is the on-disk shape: the publication baseline plus the
// frozen revision history.
type changelogFile struct {
	Baseline  Rules      `json:"baseline"`
	Revisions []Revision `json:"revisions"`
}

// HistoryStore is a mutex-guarded changelog document backed by a JSON file.
// The baseline is the rules snapshot at the last publication; everything
// after it is unpublished draft visible only through Diff.
type HistoryStore struct {
	mu        sync.RWMutex
	path      string
	baseline  Rules
	revisions []Revision
}

// LoadHistory reads path. A missing file starts a fresh history whose
// baseline is the supplied snapshot (persisted immediately so a restart
// does not silently swallow unpublished changes).
func LoadHistory(path string, baseline Rules) (*HistoryStore, error) {
	s := &HistoryStore{path: path, baseline: cloneRules(baseline), revisions: []Revision{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := s.saveLocked(); err != nil {
				return nil, fmt.Errorf("init changelog: %w", err)
			}
			return s, nil
		}
		return nil, fmt.Errorf("read changelog file: %w", err)
	}
	if len(raw) == 0 {
		if err := s.saveLocked(); err != nil {
			return nil, fmt.Errorf("init changelog: %w", err)
		}
		return s, nil
	}
	var f changelogFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("parse changelog file: %w", err)
	}
	s.baseline = f.Baseline
	s.revisions = f.Revisions
	if s.revisions == nil {
		s.revisions = []Revision{}
	}
	return s, nil
}

func (s *HistoryStore) saveLocked() error {
	return writeJSONAtomic(s.path, changelogFile{Baseline: s.baseline, Revisions: s.revisions})
}

// Diff returns the changes between the last published baseline and cur.
func (s *HistoryStore) Diff(cur Rules) []Change {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return DiffRules(s.baseline, cur)
}

// Revisions returns a copy of the published history, oldest first.
func (s *HistoryStore) Revisions() []Revision {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Revision, len(s.revisions))
	for i, rev := range s.revisions {
		out[i] = rev
		out[i].Changes = append([]Change(nil), rev.Changes...)
	}
	return out
}

// Publish freezes cur as the new baseline and appends a revision with the
// admin's note and the diff against the previous baseline. It returns the
// stored revision and the diff that was recorded.
func (s *HistoryStore) Publish(cur Rules, note string, at time.Time) (Revision, []Change, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changes := DiffRules(s.baseline, cur)
	rev := Revision{Date: at, Note: note, Changes: changes}
	prevBaseline, prevRevisions := s.baseline, s.revisions
	s.baseline = cloneRules(cur)
	s.revisions = append(s.revisions, rev)
	if err := s.saveLocked(); err != nil {
		s.baseline, s.revisions = prevBaseline, prevRevisions
		return Revision{}, nil, err
	}
	return rev, changes, nil
}
