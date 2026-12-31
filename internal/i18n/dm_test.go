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
	blocked := RulesDMPointer(DMBlocked, "st_rules_bot")
	wantBlocked := "🚫 Вы заблокировали бота, для доступа к правилам - разблокируйте его @st_rules_bot и введите команду еще раз."
	if blocked.Text != wantBlocked {
		t.Fatalf("blocked: %q", blocked.Text)
	}
	start := RulesDMPointer(DMStartNeeded, "st_rules_bot")
	if start.Text != "✉️ Необходимо активировать бота @st_rules_bot командой /start." {
		t.Fatalf("start: %q", start.Text)
	}
	noName := RulesDMPointer(DMStartNeeded, "")
	if noName.Text != "✉️ Необходимо активировать бота командой /start." {
		t.Fatalf("noName: %q", noName.Text)
	}
	if got := RulesDMPointer(DMSent, "").Text; got != "📩 Правила отправлены в ЛС с ботом." {
		t.Fatalf("sent noName: %q", got)
	}
	if got := RulesDMPointer(DMBlocked, "").Text; !strings.Contains(got, "разблокируйте его и введите") {
		t.Fatalf("blocked noName: %q", got)
	}
	atName := RulesDMPointer(DMStartNeeded, "@st_rules_bot")
	if strings.Contains(atName.Text, "@@") {
		t.Fatalf("double @: %q", atName.Text)
	}
}

func TestRulesHiddenText(t *testing.T) {
	if got := RulesHidden().Text; got != "🚫 Правила сейчас недоступны" {
		t.Fatalf("hidden: %q", got)
	}
}
