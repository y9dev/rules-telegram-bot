package i18n

import (
	"fmt"
	"strings"
)

type DMOutcome int

const (
	DMSent DMOutcome = iota
	DMBlocked
	DMStartNeeded
)

func RulesDMPointer(outcome DMOutcome, botUsername string) Message {
	mention := ""
	if u := strings.TrimSpace(botUsername); u != "" {
		mention = " @" + strings.TrimPrefix(u, "@")
	}
	switch outcome {
	case DMBlocked:
		return Message{Text: fmt.Sprintf("🚫 Вы заблокировали бота, для доступа к правилам - разблокируйте его%s и введите команду еще раз.", mention)}
	case DMStartNeeded:
		if mention != "" {
			return Message{Text: fmt.Sprintf("✉️ Необходимо активировать бота%s командой /start.", mention)}
		}
		return Message{Text: "✉️ Необходимо активировать бота командой /start."}
	default:
		return Message{Text: fmt.Sprintf("📩 Правила отправлены в ЛС с ботом%s.", mention)}
	}
}
