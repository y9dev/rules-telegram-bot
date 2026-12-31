package bot

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/config"
	"rules-telegram-bot/internal/i18n"
	"rules-telegram-bot/internal/rules"
)

func newRoutingHandler(t *testing.T) *Handler {
	t.Helper()
	p := filepath.Join(t.TempDir(), "rules.json")
	if err := os.WriteFile(p, []byte(`{"title":"T","visible":true,"chapters":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := rules.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	history, err := rules.LoadHistory(filepath.Join(t.TempDir(), "changelog.json"), store.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	return &Handler{
		cfg:      &config.Config{TargetChatIDs: []int64{-100}, AdminIDs: map[int64]struct{}{7: {}}},
		store:    store,
		history:  history,
		sessions: NewSessions(),
	}
}

func msgUpdate(text string, chatID, userID int64) *models.Update {
	return &models.Update{
		Message: &models.Message{
			Text: text,
			Chat: models.Chat{ID: chatID},
			From: &models.User{ID: userID},
		},
	}
}

func TestMatchRules(t *testing.T) {
	h := newRoutingHandler(t)
	cases := map[string]bool{
		"Правила": true, "правила": true, "ПРАВИЛА": true, "  Правила  ": true,
		"rules": true, "Rules": true, "RULES": true,
		"/rules": true, "/start": true, "/rules@mybot": true, "/start@mybot": true,
		// "правила <текст>" is a search command with the same match.
		"правила предупреждение": true, "правила 1.2": true, "rules спам": true,
		"/rules спам": true, "/start оск": true, "/rules@mybot оск": true,
		"/rules_admin": false, "/rules_toggle": false, "/rules_notify": false,
		"правила676767": false, "привет": false, "": false, "правила!": false,
	}
	for text, want := range cases {
		if got := h.matchRules(msgUpdate(text, -100, 5)); got != want {
			t.Errorf("matchRules(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestMatchAdminCodes(t *testing.T) {
	h := newRoutingHandler(t)
	if !h.matchAdminPanel(msgUpdate("/rules_admin", -100, 7)) {
		t.Error("admin panel must match")
	}
	if !h.matchAdminPanel(msgUpdate("/RULES_ADMIN", -100, 7)) {
		t.Error("admin panel must match case-insensitively")
	}
	if h.matchAdminPanel(msgUpdate("/rules_toggle", -100, 7)) {
		t.Error("toggle must not match panel")
	}
	if !h.matchGlobalToggle(msgUpdate("/rules_toggle", -100, 7)) {
		t.Error("global toggle must match")
	}
	if h.matchGlobalToggle(msgUpdate("правила", -100, 7)) {
		t.Error("rules must not match toggle")
	}
	if h.matchGlobalToggle(msgUpdate("/rules_admin", -100, 7)) {
		t.Error("panel must not match toggle")
	}
}

func TestMatchAdminTitle(t *testing.T) {
	h := newRoutingHandler(t)
	for _, text := range []string{"/admin_title", "/ADMIN_TITLE", "/admin_title New title here"} {
		if !h.matchAdminTitle(msgUpdate(text, -100, 7)) {
			t.Errorf("matchAdminTitle(%q) must match", text)
		}
	}
	for _, text := range []string{"/admin_titleX", "/admin", "правила", "/rules"} {
		if h.matchAdminTitle(msgUpdate(text, -100, 7)) {
			t.Errorf("matchAdminTitle(%q) must not match", text)
		}
	}
}

// Pending input is registered first: while an edit is pending it must win
// over command matchers so the next message becomes the new item text.
func TestMatchPendingInputPriority(t *testing.T) {
	h := newRoutingHandler(t)
	u := msgUpdate("Правила", -100, 7)
	if h.matchPendingInput(u) {
		t.Fatal("no session: must not match")
	}
	h.sessions.Set(7, Pending{Kind: PendingItem, Chapter: 0, Item: 0})
	if !h.matchPendingInput(u) {
		t.Fatal("with session: must match even for command text")
	}
	if h.matchPendingInput(msgUpdate("Правила", -100, 9)) {
		t.Fatal("other user: must not match")
	}
}

func TestExtractRulesQuery(t *testing.T) {
	cases := map[string]string{
		"правила":                "",
		"Правила хуй хуй":        "хуй хуй",
		"правила предупреждение": "предупреждение",
		"Правила  1.2":           "1.2",
		"/rules@mybot спам":      "спам",
		"/start":                 "",
	}
	for text, want := range cases {
		got, ok := extractRulesQuery(text)
		if !ok || got != want {
			t.Errorf("extractRulesQuery(%q) = %q, %v; want %q, true", text, got, ok, want)
		}
	}
	for _, text := range []string{"правила676767", "/rules_admin", "/rules_notify", "привет"} {
		if _, ok := extractRulesQuery(text); ok {
			t.Errorf("extractRulesQuery(%q) must not match", text)
		}
	}
}

// A search pending started in one chat must not consume messages elsewhere.
func TestMatchPendingSearchChatScope(t *testing.T) {
	h := newRoutingHandler(t)
	h.sessions.Set(5, Pending{Kind: PendingSearch, ChatID: -100})
	if !h.matchPendingInput(msgUpdate("спам", -100, 5)) {
		t.Fatal("same chat: must match")
	}
	if h.matchPendingInput(msgUpdate("спам", -200, 5)) {
		t.Fatal("other chat: must not match")
	}
	if h.matchPendingInput(msgUpdate("спам", -100, 9)) {
		t.Fatal("other user: must not match")
	}
}

func TestAllowedChats(t *testing.T) {
	h := newRoutingHandler(t)
	// Configured target chat (type unset in helper) is allowed.
	if !h.isAllowedChat(msgUpdate("/start", -100, 5)) {
		t.Fatal("target chat must be allowed")
	}
	// Other group/supergroup is not.
	otherGroup := msgUpdate("/start", -200, 5)
	otherGroup.Message.Chat.Type = models.ChatType("supergroup")
	if h.isAllowedChat(otherGroup) {
		t.Fatal("non-target supergroup must be rejected")
	}
	// DM (private) messages and callbacks are allowed.
	dm := msgUpdate("/start", 5, 5)
	dm.Message.Chat.Type = models.ChatTypePrivate
	if !h.isAllowedChat(dm) {
		t.Fatal("private DM must be allowed")
	}
	dmCb := &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:   "1",
		From: models.User{ID: 5},
		Message: models.MaybeInaccessibleMessage{Message: &models.Message{
			Chat: models.Chat{ID: 5, Type: models.ChatTypePrivate},
		}},
		Data: i18n.CbUserChapter(0, 5),
	}}
	if !h.isAllowedChat(dmCb) {
		t.Fatal("DM callback must be allowed")
	}
}

func TestClassifyDMError(t *testing.T) {
	cases := map[string]i18n.DMOutcome{
		"403 Forbidden: bot was blocked by the user":                 i18n.DMBlocked,
		"403 Forbidden: bot can't initiate conversation with a user": i18n.DMStartNeeded,
		"400 Bad Request: chat not found":                            i18n.DMStartNeeded,
		"network timeout":                                            i18n.DMStartNeeded,
	}
	for msg, want := range cases {
		if got := classifyDMError(errors.New(msg)); got != want {
			t.Errorf("classifyDMError(%q) = %v, want %v", msg, got, want)
		}
	}
	if !isDMForbidden(errors.New("bot can't initiate conversation with a user")) {
		t.Fatal("cant-initiate must be forbidden")
	}
	if isDMForbidden(errors.New("network timeout")) {
		t.Fatal("network error must not be forbidden")
	}
}

// Callback payloads built by i18n must hit exactly one registered prefix.
func TestCallbackPrefixesDisjoint(t *testing.T) {
	const owner int64 = 777
	samples := []string{
		i18n.CbUserChapter(3, owner), i18n.CbUserPage(1, owner), i18n.CbUserBack(owner),
		i18n.CbUserSearch(owner), i18n.CbUserResults(owner), i18n.CbUserHit(1, 2, owner),
		i18n.CbUserHistory(owner), i18n.CbUserHistoryPage(2, owner),
		i18n.CbAdminBack(owner), i18n.CbAdminOpen(0, owner), i18n.CbAdminPage(2, owner),
		i18n.CbAdminToggleChapter(1, owner), i18n.CbAdminDeleteChapter(1, owner),
		i18n.CbAdminDeleteChapterOK(1, owner), i18n.CbAdminItemsPage(1, 2, owner),
		i18n.CbAdminEditItem(1, 2, owner), i18n.CbAdminToggleItem(1, 2, owner),
		i18n.CbAdminDeleteItem(1, 2, owner), i18n.CbAdminDeleteItemOK(1, 2, owner),
		i18n.CbAdminNotify(owner), i18n.CbAdminNotifyWrite(owner),
		i18n.CbAdminNotifySend(owner), i18n.CbAdminNotifyBack(owner),
	}
	for _, s := range samples {
		hits := 0
		for _, p := range i18n.CallbackPrefixes {
			if strings.HasPrefix(s, p) {
				hits++
			}
		}
		if hits != 1 {
			t.Errorf("callback %q matches %d prefixes, want exactly 1", s, hits)
		}
	}
}

// Only the menu owner may press its buttons.
func TestCheckOwner(t *testing.T) {
	body, ok := checkOwner(i18n.CbAdminDeleteItemOK(1, 2, 777), 777)
	if !ok || body != "a:idok:1:2" {
		t.Fatalf("owner must pass: %q %v", body, ok)
	}
	if _, ok := checkOwner(i18n.CbAdminDeleteItemOK(1, 2, 777), 888); ok {
		t.Fatal("foreigner must be rejected")
	}
	for _, bad := range []string{"noop", "u:ch:3", "a:del:1:0"} {
		if _, ok := checkOwner(bad, 777); ok {
			t.Errorf("checkOwner(%q) must fail", bad)
		}
	}
	if _, ok := checkOwner(i18n.CbUserPage(0, 777), 0); ok {
		t.Fatal("zero presser must be rejected")
	}
}
