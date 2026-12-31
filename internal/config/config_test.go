package config

import "testing"

func TestLoadTargetChatIDsPlural(t *testing.T) {
	t.Setenv("BOT_TOKEN", "token")
	t.Setenv("TARGET_CHAT_IDS", " -1001 , -1002,-1001 ")
	t.Setenv("TARGET_CHAT_ID", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.TargetChatIDs) != 2 || cfg.TargetChatIDs[0] != -1001 || cfg.TargetChatIDs[1] != -1002 {
		t.Fatalf("got %v", cfg.TargetChatIDs)
	}
	if !cfg.IsTargetChat(-1002) || cfg.IsTargetChat(-1003) {
		t.Fatal("IsTargetChat mismatch")
	}
	if cfg.ChangelogPath != "changelog.json" {
		t.Fatalf("default changelog path: %q", cfg.ChangelogPath)
	}
}

func TestLoadTargetChatIDLegacyFallback(t *testing.T) {
	t.Setenv("BOT_TOKEN", "token")
	t.Setenv("TARGET_CHAT_IDS", "")
	t.Setenv("TARGET_CHAT_ID", "-1009")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.TargetChatIDs) != 1 || cfg.TargetChatIDs[0] != -1009 {
		t.Fatalf("got %v", cfg.TargetChatIDs)
	}
}

func TestLoadTargetChatIDsInvalid(t *testing.T) {
	t.Setenv("BOT_TOKEN", "token")
	t.Setenv("TARGET_CHAT_IDS", "-1001,abc")
	t.Setenv("TARGET_CHAT_ID", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-integer chat ID")
	}
}
