package bot

import (
	"sync"
	"time"
)

// PendingKind distinguishes what the user's next message means.
type PendingKind int

const (
	// PendingItem is new text for Chapters[Chapter].Items[Item] (admin edit).
	PendingItem PendingKind = iota
	// PendingTitle is the new top-level rules title (admin edit).
	PendingTitle
	// PendingSearch is a search query from the "Найти правило" button (any user).
	PendingSearch
	// PendingNotify is the announcement text in the admin notify flow.
	PendingNotify
	// PendingNotifyConfirm holds a finished announcement draft in Text,
	// awaiting the send confirmation button.
	PendingNotifyConfirm
)

const (
	// searchPendingTTL bounds how long a search prompt swallows the user's
	// next messages; after it the prompt is dropped as if cancelled.
	searchPendingTTL = 10 * time.Minute
	// searchQueryTTL bounds how long "К результатам" can reopen a search.
	searchQueryTTL = 24 * time.Hour
)

// Pending tracks one user waiting to send text next.
type Pending struct {
	Kind    PendingKind
	Chapter int
	Item    int
	ChatID  int64
	// MsgID is the menu message to edit with the outcome (search/notify flows).
	MsgID int
	// Text holds the notification draft in the PendingNotifyConfirm state.
	Text string
}

func (p Pending) isNotify() bool {
	return p.Kind == PendingNotify || p.Kind == PendingNotifyConfirm
}

type timedQuery struct {
	query string
	at    time.Time
}

// Sessions is an in-memory registry of userID -> pending input, plus the
// last search query per user (for the "К результатам" button). Stale search
// state expires so an abandoned prompt cannot capture unrelated messages.
type Sessions struct {
	mu          sync.Mutex
	now         func() time.Time
	pending     map[int64]Pending
	pendingAt   map[int64]time.Time
	searchQuery map[int64]timedQuery
}

// NewSessions creates an empty session registry.
func NewSessions() *Sessions {
	return &Sessions{
		now:         time.Now,
		pending:     make(map[int64]Pending),
		pendingAt:   make(map[int64]time.Time),
		searchQuery: make(map[int64]timedQuery),
	}
}

// Set records that userID must send new text next.
func (s *Sessions) Set(userID int64, p Pending) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[userID] = p
	s.pendingAt[userID] = s.now()
}

// Has reports whether userID has a pending input without consuming it.
func (s *Sessions) Has(userID int64) bool {
	_, ok := s.Peek(userID)
	return ok
}

// Peek returns the pending input without consuming it.
func (s *Sessions) Peek(userID int64) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getLocked(userID)
}

// Take returns and clears the pending input for userID.
func (s *Sessions) Take(userID int64) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.getLocked(userID)
	s.clearLocked(userID)
	return p, ok
}

// getLocked returns the pending input unless it has expired.
func (s *Sessions) getLocked(userID int64) (Pending, bool) {
	p, ok := s.pending[userID]
	if !ok {
		return Pending{}, false
	}
	if p.Kind == PendingSearch && s.now().Sub(s.pendingAt[userID]) > searchPendingTTL {
		s.clearLocked(userID)
		return Pending{}, false
	}
	return p, true
}

func (s *Sessions) clearLocked(userID int64) {
	delete(s.pending, userID)
	delete(s.pendingAt, userID)
}

// Clear drops any pending input for userID.
func (s *Sessions) Clear(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearLocked(userID)
}

// ClearIf drops the pending input only when it matches kind.
func (s *Sessions) ClearIf(userID int64, kind PendingKind) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.pending[userID]; ok && p.Kind == kind {
		s.clearLocked(userID)
	}
}

// SetSearchQuery remembers the user's last search for "К результатам" and
// drops remembered searches that are too old to be useful.
func (s *Sessions) SetSearchQuery(userID int64, query string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for id, tq := range s.searchQuery {
		if now.Sub(tq.at) > searchQueryTTL {
			delete(s.searchQuery, id)
		}
	}
	s.searchQuery[userID] = timedQuery{query: query, at: now}
}

// SearchQuery returns the user's last search query, if any and still fresh.
func (s *Sessions) SearchQuery(userID int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tq, ok := s.searchQuery[userID]
	if !ok || s.now().Sub(tq.at) > searchQueryTTL {
		return "", false
	}
	return tq.query, tq.query != ""
}
