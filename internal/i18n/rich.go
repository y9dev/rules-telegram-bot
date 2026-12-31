package i18n

import (
	"fmt"
	"html"
	"strings"
	"unicode/utf8"
)

// Rich HTML builders for the two main user screens: the rules landing
// (intro + chapter buttons inside the rich document) and one chapter
// (items as collapsible <details>). All user-controlled text is escaped:
// rule content is free-form admin text and must never become markup.

// splitRichItem separates body lines from the "Наказания:" penalty block.
func splitRichItem(text string) (body []string, penalties []string) {
	lines := strings.Split(text, "\n")
	for i, ln := range lines {
		if strings.TrimSpace(ln) == "Наказания:" {
			for _, pl := range lines[i+1:] {
				if strings.TrimSpace(pl) != "" {
					penalties = append(penalties, strings.TrimSpace(pl))
				}
			}
			return lines[:i], penalties
		}
	}
	return lines, nil
}

type tgButton struct {
	text string
	data string
}

func centeredHeading(text string) string {
	return fmt.Sprintf(`<table><tr><td align="center"><b>%s</b></td></tr></table>`, html.EscapeString(text))
}

func richButtonRow(buttons ...tgButton) string {
	var b strings.Builder
	b.WriteString("<tg-button-row>")
	for _, btn := range buttons {
		fmt.Fprintf(&b, `<tg-button type="callback_data" data="%s">%s</tg-button>`,
			html.EscapeString(btn.data), html.EscapeString(btn.text))
	}
	b.WriteString("</tg-button-row>")
	return b.String()
}

// RulesLandingHTML builds the landing screen for the "правила" command:
// short heading, then one rich button row per chapter (no inline
// keyboard, no pagination) plus the history button.
func RulesLandingHTML(title string, chapters []ChapterButton, owner int64) string {
	var b strings.Builder
	b.WriteString(centeredHeading(landingHeading(title)))
	for _, c := range chapters {
		label := fmt.Sprintf("%d. %s", c.Index+1, c.Title)
		b.WriteString(richButtonRow(tgButton{
			text: label,
			data: CbUserChapter(c.Index, owner),
		}))
	}
	b.WriteString(richButtonRow(tgButton{text: "🕘 Что изменилось?", data: CbUserHistory(owner)}))
	return b.String()
}

// landingHeading returns the first line of title as the h1 when it is a
// reasonably short single line; otherwise the default heading. The intro
// provisions live in the "ОБЩЕЕ" chapter, not in the title.
func landingHeading(title string) string {
	first := strings.TrimSpace(strings.SplitN(strings.TrimSpace(title), "\n", 2)[0])
	if first == "" || utf8.RuneCountInString(first) > 200 {
		return DefaultRulesTitle
	}
	return first
}

// ChapterRichHTML builds one chapter screen with collapsible items and a back button row.
func ChapterRichHTML(chapterNum int, title string, items []RuleLine, owner int64) string {
	var b strings.Builder
	b.WriteString(centeredHeading(fmt.Sprintf("📌 %d. %s", chapterNum, title)))
	if len(items) == 0 {
		b.WriteString("<p>Пока нет доступных пунктов.</p>")
	} else {
		for _, it := range items {
			body, penalties := splitRichItem(it.Text)
			rest := body
			if len(rest) > 0 {
				rest = rest[1:]
			}
			summary := fmt.Sprintf("%d.%d %s", it.ChapterNum, it.ItemNum, firstLineOf(body))
			if !hasNonEmptyLine(rest) && len(penalties) == 0 {
				if utf8.RuneCountInString(firstLineOf(body)) <= 72 {
					fmt.Fprintf(&b, "<p><b>%d.%d</b> %s</p>", it.ChapterNum, it.ItemNum, html.EscapeString(firstLineOf(body)))
					continue
				}
				fmt.Fprintf(&b, "<details><summary><b>%d.%d %s</b></summary><p>%s</p></details>",
					it.ChapterNum, it.ItemNum,
					html.EscapeString(preview(firstLineOf(body), 72)),
					html.EscapeString(firstLineOf(body)))
				continue
			}
			fmt.Fprintf(&b, "<details><summary><b>%s</b></summary>", html.EscapeString(summary))
			for _, ln := range rest {
				if strings.TrimSpace(ln) == "" {
					continue
				}
				fmt.Fprintf(&b, "<p>%s</p>", html.EscapeString(strings.TrimSpace(ln)))
			}
			if len(penalties) > 0 {
				b.WriteString("<p><b>Наказания:</b></p><ul>")
				for _, pl := range penalties {
					fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(pl))
				}
				b.WriteString("</ul>")
			}
			b.WriteString("</details>")
		}
	}
	b.WriteString(richButtonRow(tgButton{text: "⬅️ К главам", data: CbUserBack(owner)}))
	return b.String()
}

func firstLineOf(lines []string) string {
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			return strings.TrimSpace(ln)
		}
	}
	return ""
}

func hasNonEmptyLine(lines []string) bool {
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			return true
		}
	}
	return false
}
