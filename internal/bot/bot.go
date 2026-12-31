package bot

import (
	"context"
	"fmt"
	"log"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"rules-telegram-bot/internal/config"
	"rules-telegram-bot/internal/i18n"
	"rules-telegram-bot/internal/rules"
)

// Admin commands (message text, case-insensitive, trimmed).
const (
	adminPanelText  = "/rules_admin"
	globalToggleTxt = "/rules_toggle"
	adminTitleCmd   = "/admin_title"
	notifyCmdText   = "/rules_notify"
	rulesWord       = "правила"
	rulesWordEn     = "rules"
)

// Handler owns bot dependencies and routing.
type Handler struct {
	bot      *tgbot.Bot
	username string
	cfg      *config.Config
	store    *rules.Store
	history  *rules.HistoryStore
	sessions *Sessions
}

// New builds the Telegram bot and registers all handlers.
//
// Routing uses the library's RegisterHandler functions: the first matching
// handler wins, the default handler fires only when nothing matches.
// Registration order therefore matters: the pending-input matcher goes first
// so the next message from an editing admin is consumed as new item text.
func New(cfg *config.Config, store *rules.Store, history *rules.HistoryStore) (*tgbot.Bot, *Handler, error) {
	if history == nil {
		return nil, nil, fmt.Errorf("create bot: history store is required")
	}
	h := &Handler{cfg: cfg, store: store, history: history, sessions: NewSessions()}
	b, err := tgbot.New(cfg.BotToken,
		tgbot.WithDefaultHandler(h.onDefault),
		tgbot.WithMiddlewares(h.chatGate),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create bot: %w", err)
	}
	h.bot = b
	if me, err := b.GetMe(context.Background()); err == nil {
		h.username = me.Username
	}
	h.registerHandlers(b)
	return b, h, nil
}

// Run starts long polling until ctx is cancelled.
func Run(ctx context.Context, b *tgbot.Bot) {
	b.Start(ctx)
}

func (h *Handler) registerHandlers(b *tgbot.Bot) {
	// Message text handlers (first match wins — order matters).
	b.RegisterHandlerMatchFunc(h.matchPendingInput, h.handlePendingInput)
	b.RegisterHandlerMatchFunc(h.matchAdminPanel, h.handleAdminPanel, h.adminPrivateOnly)
	b.RegisterHandlerMatchFunc(h.matchGlobalToggle, h.handleGlobalToggle, h.requireAdmin)
	b.RegisterHandlerMatchFunc(h.matchAdminTitle, h.handleAdminTitle, h.requireAdmin)
	b.RegisterHandlerMatchFunc(h.matchRulesNotifyCmd, h.handleRulesNotifyCmd, h.adminPrivateOnly)
	b.RegisterHandlerMatchFunc(h.matchRules, h.handleRules)

	// User callbacks.
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "noop", tgbot.MatchTypeExact, h.handleNoop)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserChapter, tgbot.MatchTypePrefix, h.handleUserChapter, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserPage, tgbot.MatchTypePrefix, h.handleUserPage, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserBack, tgbot.MatchTypePrefix, h.handleUserBack, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserSearch, tgbot.MatchTypePrefix, h.handleUserSearch, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserResults, tgbot.MatchTypePrefix, h.handleUserResults, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserHit, tgbot.MatchTypePrefix, h.handleUserHit, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserHistoryPg, tgbot.MatchTypePrefix, h.handleUserHistoryPage, h.dmOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPUserHistory, tgbot.MatchTypePrefix, h.handleUserHistory, h.dmOnly)

	// Admin callbacks. Prefixes are disjoint by construction
	// ("a:del:" never prefixes "a:delok:", etc. — see TestCallbackPrefixesDisjoint).
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminBack, tgbot.MatchTypePrefix, h.handleAdminBack, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminOpen, tgbot.MatchTypePrefix, h.handleAdminOpenChapter, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminPage, tgbot.MatchTypePrefix, h.handleAdminPage, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminVis, tgbot.MatchTypePrefix, h.handleAdminToggleChapter, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminDel, tgbot.MatchTypePrefix, h.handleAdminAskDeleteChapter, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminDelOK, tgbot.MatchTypePrefix, h.handleAdminConfirmDeleteChapter, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminItems, tgbot.MatchTypePrefix, h.handleAdminItemsPage, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminEditItem, tgbot.MatchTypePrefix, h.handleAdminEditItem, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminVisItem, tgbot.MatchTypePrefix, h.handleAdminToggleItem, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminDelItem, tgbot.MatchTypePrefix, h.handleAdminAskDeleteItem, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminDelItemOK, tgbot.MatchTypePrefix, h.handleAdminConfirmDeleteItem, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminNotify, tgbot.MatchTypePrefix, h.handleAdminNotifyOpen, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminNotifyW, tgbot.MatchTypePrefix, h.handleAdminNotifyWrite, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminNotifySend, tgbot.MatchTypePrefix, h.handleAdminNotifySend, h.adminPrivateOnly)
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, i18n.CbPAdminNotifyBack, tgbot.MatchTypePrefix, h.handleAdminNotifyBack, h.adminPrivateOnly)
}

// --- middlewares ---

// chatGate is a global middleware: configured chats and private chats
// (DMs with the bot) are served.
func (h *Handler) chatGate(next tgbot.HandlerFunc) tgbot.HandlerFunc {
	return func(ctx context.Context, b *tgbot.Bot, u *models.Update) {
		if !h.isAllowedChat(u) {
			return
		}
		next(ctx, b, u)
	}
}

func (h *Handler) isAllowedChat(u *models.Update) bool {
	chat := h.updateChatID(u)
	if chat == 0 {
		return false
	}
	return h.cfg.IsTargetChat(chat) || h.updateChatType(u) == models.ChatTypePrivate
}

func (h *Handler) updateChatType(u *models.Update) models.ChatType {
	if u.Message != nil {
		return u.Message.Chat.Type
	}
	if u.CallbackQuery != nil && u.CallbackQuery.Message.Message != nil {
		return u.CallbackQuery.Message.Message.Chat.Type
	}
	return ""
}

// requireAdmin is a per-handler middleware for admin-only handlers.
func (h *Handler) requireAdmin(next tgbot.HandlerFunc) tgbot.HandlerFunc {
	return func(ctx context.Context, b *tgbot.Bot, u *models.Update) {
		if !h.cfg.IsAdmin(h.updateUserID(u)) {
			if u.CallbackQuery != nil {
				h.answerCb(ctx, u.CallbackQuery.ID, i18n.AccessDeniedAck())
			} else if chat := h.updateChatID(u); chat != 0 && h.updateChatType(u) == models.ChatTypePrivate {
				// Group chats stay silent: a denial there would spam the chat
				// every time a regular member types an admin command.
				h.sendText(ctx, chat, i18n.AccessDenied().Text)
			}
			return
		}
		next(ctx, b, u)
	}
}

// adminPrivateOnly keeps admin menus out of group chats. An admin pressing
// one in a group gets the panel in their DM and the group gets the pointer.
func (h *Handler) adminPrivateOnly(next tgbot.HandlerFunc) tgbot.HandlerFunc {
	return h.requireAdmin(func(ctx context.Context, b *tgbot.Bot, u *models.Update) {
		if h.updateChatType(u) == models.ChatTypePrivate {
			next(ctx, b, u)
			return
		}
		if u.CallbackQuery != nil {
			h.answerCb(ctx, u.CallbackQuery.ID, "")
		}
		h.openAdminInDM(ctx, h.updateChatID(u), u, h.updateUserID(u))
	})
}

// --- update field helpers ---

func (h *Handler) updateChatID(u *models.Update) int64 {
	if u.Message != nil {
		return u.Message.Chat.ID
	}
	if u.CallbackQuery != nil && u.CallbackQuery.Message.Message != nil {
		return u.CallbackQuery.Message.Message.Chat.ID
	}
	return 0
}

func (h *Handler) updateUserID(u *models.Update) int64 {
	if u.CallbackQuery != nil {
		return u.CallbackQuery.From.ID
	}
	if u.Message != nil && u.Message.From != nil {
		return u.Message.From.ID
	}
	return 0
}

// ownerOf returns the message author who will own the opened menu.
// Menus without an attributable author are not opened at all.
func ownerOf(u *models.Update) (int64, bool) {
	if u.Message == nil || u.Message.From == nil || u.Message.From.ID == 0 {
		return 0, false
	}
	return u.Message.From.ID, true
}

// messageText returns trimmed message text, if any.
func messageText(u *models.Update) (string, bool) {
	if u.Message == nil {
		return "", false
	}
	t := strings.TrimSpace(u.Message.Text)
	if t == "" {
		return "", false
	}
	return t, true
}

// --- message match funcs ---

func (h *Handler) matchPendingInput(u *models.Update) bool {
	if _, ok := messageText(u); !ok {
		return false
	}
	id, ok := ownerOf(u)
	if !ok {
		return false
	}
	pend, ok := h.sessions.Peek(id)
	if !ok {
		return false
	}
	// A pending input only consumes messages in the chat where it started
	// (ChatID == 0 means unscoped, kept for admin edits in tests).
	return pend.ChatID == 0 || pend.ChatID == u.Message.Chat.ID
}

func (h *Handler) matchAdminPanel(u *models.Update) bool {
	if _, ok := ownerOf(u); !ok {
		return false
	}
	t, ok := messageText(u)
	return ok && strings.ToLower(t) == adminPanelText
}

func (h *Handler) matchGlobalToggle(u *models.Update) bool {
	if _, ok := ownerOf(u); !ok {
		return false
	}
	t, ok := messageText(u)
	return ok && strings.ToLower(t) == globalToggleTxt
}

// matchAdminTitle matches "/admin_title" and "/admin_title <new text>".
func (h *Handler) matchAdminTitle(u *models.Update) bool {
	if _, ok := ownerOf(u); !ok {
		return false
	}
	t, ok := messageText(u)
	if !ok {
		return false
	}
	lower := strings.ToLower(t)
	return lower == adminTitleCmd || strings.HasPrefix(lower, adminTitleCmd+" ")
}

// extractRulesQuery parses the rules command and returns the search query
// after it ("" when the bare command was sent). ok is false for anything
// that is not exactly "правила"/"rules"/"/rules"/"/start" (optionally with
// an "@bot" suffix) followed by whitespace.
func extractRulesQuery(text string) (query string, ok bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return "", false
	}
	first, rest := t, ""
	if idx := strings.IndexFunc(t, func(r rune) bool { return r == ' ' || r == '\t' }); idx >= 0 {
		first, rest = t[:idx], strings.TrimSpace(t[idx:])
	}
	lower := strings.ToLower(first)
	switch lower {
	case rulesWord, rulesWordEn, "/rules", "/start":
		return rest, true
	}
	for _, base := range []string{"/rules@", "/start@"} {
		if strings.HasPrefix(lower, base) && len(lower) > len(base) {
			return rest, true
		}
	}
	return "", false
}

func (h *Handler) matchRules(u *models.Update) bool {
	if _, ok := ownerOf(u); !ok {
		return false
	}
	t, ok := messageText(u)
	if !ok {
		return false
	}
	_, matched := extractRulesQuery(t)
	return matched
}

func (h *Handler) matchRulesNotifyCmd(u *models.Update) bool {
	if _, ok := ownerOf(u); !ok {
		return false
	}
	t, ok := messageText(u)
	return ok && strings.ToLower(t) == notifyCmdText
}

// --- message handlers ---

// handlePendingInput consumes the next text message according to the
// pending state: admin edit text, a search query, or a notification draft.
// Registered first so it wins over command handlers while input is pending.
func (h *Handler) handlePendingInput(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	msg := u.Message
	chatID := msg.Chat.ID
	userID, ok := ownerOf(u)
	if !ok {
		return
	}
	text := strings.TrimSpace(msg.Text)

	pend, ok := h.sessions.Take(userID)
	if !ok {
		return
	}
	if lower := strings.ToLower(text); lower == "отмена" || lower == "/cancel" {
		h.cancelPending(ctx, pend, chatID, userID)
		return
	}

	switch pend.Kind {
	case PendingSearch:
		h.sessions.SetSearchQuery(userID, text)
		h.renderSearchResults(ctx, chatID, pend.MsgID, text, userID, pend.MsgID == 0)
		return
	case PendingNotify:
		h.handlePendingNotify(ctx, pend, chatID, userID, text)
		return
	case PendingNotifyConfirm:
		// A draft is waiting for its confirmation button; restore it and
		// remind instead of treating the message as new text.
		h.sessions.Set(userID, pend)
		h.sendText(ctx, chatID, "Сначала нажмите «✅ Отправить во все чаты» или «✏️ Написать заново» под предпросмотром.")
		return
	}

	if !h.cfg.IsAdmin(userID) {
		h.sendText(ctx, chatID, i18n.AccessDenied().Text)
		return
	}
	if pend.Kind == PendingTitle {
		if err := h.store.SetTitle(text); err != nil {
			h.sendText(ctx, chatID, i18n.SaveFailed(err).Text)
			return
		}
		h.sendText(ctx, chatID, i18n.TitleUpdated().Text)
		h.renderAdminChapters(ctx, chatID, 0, 0, true, userID)
		return
	}
	if err := h.store.SetItemText(pend.Chapter, pend.Item, text); err != nil {
		h.sendText(ctx, chatID, i18n.SaveFailed(err).Text)
		return
	}
	h.sendText(ctx, chatID, i18n.ItemUpdated(pend.Chapter+1, pend.Item+1).Text)
	h.renderAdminItems(ctx, chatID, msg.ID, pend.Chapter, 0, true, userID)
}

// cancelPending resolves an explicit "отмена" per pending kind: search and
// notify flows return their menu message to the parent screen, plain admin
// edits just confirm the cancellation.
func (h *Handler) cancelPending(ctx context.Context, pend Pending, chatID int64, userID int64) {
	switch {
	case pend.Kind == PendingSearch && pend.MsgID != 0:
		h.renderUserChaptersEdit(ctx, chatID, pend.MsgID, 0, userID)
	case pend.isNotify() && pend.MsgID != 0:
		h.renderNotifyMenu(ctx, chatID, pend.MsgID, false, userID)
	default:
		h.sendText(ctx, chatID, i18n.EditCancelled().Text)
	}
}

func (h *Handler) handleAdminPanel(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	owner, ok := ownerOf(u)
	if !ok {
		return
	}
	h.renderAdminChapters(ctx, u.Message.Chat.ID, 0, 0, true, owner)
}

func (h *Handler) handleGlobalToggle(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID := u.Message.Chat.ID
	now, err := h.store.ToggleGlobalVisible()
	if err != nil {
		h.sendText(ctx, chatID, i18n.ToggleFailed(err).Text)
		return
	}
	h.sendText(ctx, chatID, i18n.GlobalVisibility(now).Text)
}

// handleAdminTitle sets the top-level title: "/admin_title <text>" applies
// immediately, bare "/admin_title" asks for the text via pending input.
func (h *Handler) handleAdminTitle(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	chatID := u.Message.Chat.ID
	userID, ok := ownerOf(u)
	if !ok {
		return
	}
	text := strings.TrimSpace(u.Message.Text)
	rest := ""
	if len(text) > len(adminTitleCmd) {
		rest = strings.TrimSpace(text[len(adminTitleCmd):])
	}
	if rest == "" {
		h.sessions.Set(userID, Pending{Kind: PendingTitle, ChatID: chatID})
		title := h.store.Snapshot().Title
		if !h.sendRich(ctx, chatID, i18n.EditTitlePromptHTML(title)) {
			h.sendText(ctx, chatID, i18n.EditTitlePrompt(title).Text)
		}
		return
	}
	if err := h.store.SetTitle(rest); err != nil {
		h.sendText(ctx, chatID, i18n.SaveFailed(err).Text)
		return
	}
	h.sendText(ctx, chatID, i18n.TitleUpdated().Text)
}

func (h *Handler) handleRulesNotifyCmd(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	owner, ok := ownerOf(u)
	if !ok {
		return
	}
	h.renderNotifyMenu(ctx, u.Message.Chat.ID, 0, true, owner)
}

// handleRules runs a search when the command carries a query. In a group
// both the search and the bare command deliver to the caller's DM, so rule
// text never appears in the chat; in a DM they render right there.
func (h *Handler) handleRules(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	owner, ok := ownerOf(u)
	if !ok {
		return
	}
	chatID := u.Message.Chat.ID
	query, _ := extractRulesQuery(u.Message.Text)
	if h.updateChatType(u) != models.ChatTypePrivate {
		if query != "" {
			h.sessions.SetSearchQuery(owner, query)
			h.sendSearchToDM(ctx, chatID, owner, query)
			return
		}
		h.sendLandingToDM(ctx, chatID, owner)
		return
	}
	if query != "" {
		h.sessions.SetSearchQuery(owner, query)
		h.renderSearchResults(ctx, chatID, 0, query, owner, true)
		return
	}
	h.renderUserChapters(ctx, chatID, 0, true, owner)
}

// dmOnly keeps rules screens out of group chats: a user button pressed in a
// group opens the presser's DM landing and the group gets the DM pointer.
func (h *Handler) dmOnly(next tgbot.HandlerFunc) tgbot.HandlerFunc {
	return func(ctx context.Context, b *tgbot.Bot, u *models.Update) {
		if h.updateChatType(u) == models.ChatTypePrivate {
			next(ctx, b, u)
			return
		}
		h.answerCb(ctx, u.CallbackQuery.ID, "")
		h.sendLandingToDM(ctx, h.updateChatID(u), h.updateUserID(u))
	}
}

// onDefault fires only when no handler matches: dismiss spinner, ignore chatter.
func (h *Handler) onDefault(ctx context.Context, b *tgbot.Bot, u *models.Update) {
	if u.CallbackQuery != nil {
		h.answerCb(ctx, u.CallbackQuery.ID, "")
	}
}

// --- shared send helpers ---

func (h *Handler) sendText(ctx context.Context, chatID int64, text string) {
	_, err := h.bot.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: chatID, Text: text})
	if err != nil {
		log.Printf("send message: %v", err)
	}
}

func (h *Handler) answerCb(ctx context.Context, cbID, text string) {
	_, err := h.bot.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: cbID,
		Text:            text,
	})
	if err != nil {
		log.Printf("answer callback: %v", err)
	}
}
