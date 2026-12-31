package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all runtime settings. Secrets come from env only.
type Config struct {
	BotToken      string
	TargetChatIDs []int64
	AdminIDs      map[int64]struct{}
	RulesPath     string
	ChangelogPath string
}

// IsAdmin reports whether userID is in ADMIN_IDS.
func (c *Config) IsAdmin(userID int64) bool {
	_, ok := c.AdminIDs[userID]
	return ok
}

// IsTargetChat reports whether chatID is one of the configured chats.
func (c *Config) IsTargetChat(chatID int64) bool {
	for _, id := range c.TargetChatIDs {
		if id == chatID {
			return true
		}
	}
	return false
}

// Load reads configuration from environment variables.
// Required: BOT_TOKEN, TARGET_CHAT_IDS (comma-separated; legacy TARGET_CHAT_ID
// single value is accepted as fallback). Optional: ADMIN_IDS, RULES_PATH,
// CHANGELOG_PATH.
func Load() (*Config, error) {
	_ = godotenv.Load()

	token := strings.TrimSpace(os.Getenv("BOT_TOKEN"))
	if token == "" {
		return nil, fmt.Errorf("BOT_TOKEN is required")
	}
	chatIDs, err := loadTargetChatIDs()
	if err != nil {
		return nil, err
	}
	admins := make(map[int64]struct{})
	for _, part := range strings.Split(os.Getenv("ADMIN_IDS"), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("ADMIN_IDS entry %q must be integer: %w", part, err)
		}
		admins[id] = struct{}{}
	}
	rulesPath := strings.TrimSpace(os.Getenv("RULES_PATH"))
	if rulesPath == "" {
		rulesPath = "rules.json"
	}
	changelogPath := strings.TrimSpace(os.Getenv("CHANGELOG_PATH"))
	if changelogPath == "" {
		changelogPath = "changelog.json"
	}
	return &Config{
		BotToken:      token,
		TargetChatIDs: chatIDs,
		AdminIDs:      admins,
		RulesPath:     rulesPath,
		ChangelogPath: changelogPath,
	}, nil
}

// loadTargetChatIDs parses TARGET_CHAT_IDS (comma-separated), falling back
// to the legacy single TARGET_CHAT_ID when the plural form is unset.
func loadTargetChatIDs() ([]int64, error) {
	raw := strings.TrimSpace(os.Getenv("TARGET_CHAT_IDS"))
	name := "TARGET_CHAT_IDS"
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("TARGET_CHAT_ID"))
		name = "TARGET_CHAT_ID"
	}
	if raw == "" {
		return nil, fmt.Errorf("TARGET_CHAT_IDS is required (comma-separated chat IDs)")
	}
	seen := make(map[int64]struct{})
	var out []int64
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s entry %q must be integer: %w", name, part, err)
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s must contain at least one chat ID", name)
	}
	return out, nil
}
