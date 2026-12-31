package i18n

import (
	"strings"
	"testing"
)

func TestRulesDMPointer(t *testing.T) {
	sent := RulesDMPointer(DMSent, "st_rules_bot")
	if sent.Text != "📩 Правила отправлены в ЛС с ботом @st_rules_bot." {
		t.Fatalf("sent: %q", sent.Text)
	}
	if sent.Markup != nil {
		t.Fatal("sent pointer must not carry a button")
	}

	start := RulesDMPointer(DMStartNeeded, "st_rules_bot")
	if strings.Contains(start.Text, "/start") == false || strings.Contains(start.Text, "ничего писать не нужно") == false {
		t.Fatalf("start hint must tell users to act in the DM: %q", start.Text)
	}
	if start.Markup == nil || len(start.Markup.InlineKeyboard) != 1 {
		t.Fatal("start hint must carry a single open-bot button")
	}
	url := start.Markup.InlineKeyboard[0][0].URL
	if url != "https://t.me/st_rules_bot?start=rules" {
		t.Fatalf("button url: %q", url)
	}

	blocked := RulesDMPointer(DMBlocked, "@st_rules_bot")
	if strings.Contains(blocked.Text, "@@") || blocked.Markup == nil {
		t.Fatalf("blocked: %q", blocked.Text)
	}

	noName := RulesDMPointer(DMStartNeeded, "")
	if noName.Markup != nil || strings.Contains(noName.Text, "t.me") {
		t.Fatalf("no username: no button expected: %+v", noName)
	}
	if got := RulesDMPointer(DMSent, "").Text; got != "📩 Правила отправлены в ЛС с ботом." {
		t.Fatalf("sent noName: %q", got)
	}
}

func TestRulesHiddenText(t *testing.T) {
	if got := RulesHidden().Text; got != "🚫 Правила сейчас недоступны" {
		t.Fatalf("hidden: %q", got)
	}
}
