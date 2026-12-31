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

// DiffRules compares base (last published) with cur (current) positionally
// and returns the list of changes in document order. Chapters/items only
// present on one side are reported as added/removed as a whole.
func DiffRules(base, cur Rules) []Change {
	var out []Change
	if base.Title != cur.Title {
		out = append(out, Change{Kind: ChangeTitleChanged, Old: base.Title, New: cur.Title})
	}
	n := len(base.Chapters)
	if len(cur.Chapters) > n {
		n = len(cur.Chapters)
	}
	for i := 0; i < n; i++ {
		switch {
		case i >= len(base.Chapters):
			ch := cur.Chapters[i]
			out = append(out, Change{Kind: ChangeChapterAdded, ChapterNum: i + 1, ChapterTitle: ch.Title})
		case i >= len(cur.Chapters):
			ch := base.Chapters[i]
			out = append(out, Change{Kind: ChangeChapterRemoved, ChapterNum: i + 1, ChapterTitle: ch.Title})
		default:
			out = append(out, diffChapter(i+1, base.Chapters[i], cur.Chapters[i])...)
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
	n := len(base.Items)
	if len(cur.Items) > n {
		n = len(cur.Items)
	}
	for j := 0; j < n; j++ {
		switch {
		case j >= len(base.Items):
			out = append(out, Change{Kind: ChangeItemAdded, ChapterNum: num, ItemNum: j + 1, ChapterTitle: cur.Title})
		case j >= len(cur.Items):
			out = append(out, Change{Kind: ChangeItemRemoved, ChapterNum: num, ItemNum: j + 1, ChapterTitle: cur.Title})
		default:
			bi, ci := base.Items[j], cur.Items[j]
			if bi.Text != ci.Text {
				out = append(out, Change{Kind: ChangeItemTextChanged, ChapterNum: num, ItemNum: j + 1, ChapterTitle: cur.Title})
			}
			if bi.Visible != ci.Visible {
				out = append(out, Change{Kind: ChangeItemVisibility, ChapterNum: num, ItemNum: j + 1, ChapterTitle: cur.Title, Visible: ci.Visible})
			}
		}
	}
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
