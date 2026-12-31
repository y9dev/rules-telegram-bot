package bot

import (
	"testing"
	"time"
)

func TestPendingSearchExpires(t *testing.T) {
	s := NewSessions()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	s.Set(1, Pending{Kind: PendingSearch, ChatID: 5})
	now = now.Add(searchPendingTTL + time.Second)
	if s.Has(1) {
		t.Fatal("stale search prompt must not capture the next message")
	}
}

func TestPendingAdminEditDoesNotExpire(t *testing.T) {
	s := NewSessions()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	s.Set(1, Pending{Kind: PendingItem})
	now = now.Add(24 * time.Hour)
	if !s.Has(1) {
		t.Fatal("admin edit must stay pending until cancelled")
	}
}

func TestSearchQueryExpires(t *testing.T) {
	s := NewSessions()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	s.SetSearchQuery(1, "спам")
	if q, ok := s.SearchQuery(1); !ok || q != "спам" {
		t.Fatalf("fresh query: %q %v", q, ok)
	}
	now = now.Add(searchQueryTTL + time.Second)
	if _, ok := s.SearchQuery(1); ok {
		t.Fatal("old query must expire")
	}
}
