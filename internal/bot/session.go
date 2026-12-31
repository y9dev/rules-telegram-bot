package bot

import "sync"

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

// Sessions is an in-memory registry of userID -> pending input, plus the
// last search query per user (for the "К результатам" button).
type Sessions struct {
	mu          sync.Mutex
	pending     map[int64]Pending
	searchQuery map[int64]string
}

// NewSessions creates an empty session registry.
func NewSessions() *Sessions {
	return &Sessions{
		pending:     make(map[int64]Pending),
		searchQuery: make(map[int64]string),
	}
}

// Set records that userID must send new text next.
func (s *Sessions) Set(userID int64, p Pending) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[userID] = p
}

// Has reports whether userID has a pending input without consuming it.
func (s *Sessions) Has(userID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.pending[userID]
	return ok
}

// Peek returns the pending input without consuming it.
func (s *Sessions) Peek(userID int64) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pending[userID]
	return p, ok
}

// Take returns and clears the pending input for userID.
func (s *Sessions) Take(userID int64) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pending[userID]
	if ok {
		delete(s.pending, userID)
	}
	return p, ok
}

// Clear drops any pending input for userID.
func (s *Sessions) Clear(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, userID)
}

// ClearIf drops the pending input only when it matches kind.
func (s *Sessions) ClearIf(userID int64, kind PendingKind) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.pending[userID]; ok && p.Kind == kind {
		delete(s.pending, userID)
	}
}

// SetSearchQuery remembers the user's last search for "К результатам".
func (s *Sessions) SetSearchQuery(userID int64, query string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.searchQuery[userID] = query
}

// SearchQuery returns the user's last search query, if any.
func (s *Sessions) SearchQuery(userID int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, ok := s.searchQuery[userID]
	return q, ok && q != ""
}
