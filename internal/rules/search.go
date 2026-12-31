package rules

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// MaxSearchResults caps the number of hits returned by Search.
const MaxSearchResults = 10

// Hit is one search result: a visible item plus its rank score.
type Hit struct {
	ChapterIdx   int
	ItemIdx      int
	ChapterNum   int // 1-based, stable numbering shown to users
	ItemNum      int // 1-based
	ChapterTitle string
	Text         string
	Score        int
}

// ruleNumberRe matches an explicit item number such as "1.2", "1-2" or
// "пункт 1.2" anywhere in a normalized query.
var ruleNumberRe = regexp.MustCompile(`(?:^|\s)(?:пункт|правило|номер\s+пункта)?\s*(\d+)\s*[.\-]\s*(\d+)\s*(?:$|\s)`)

// chapterNumberRe matches a bare chapter designator: "2", "глава 2", "раздел 2".
var chapterNumberRe = regexp.MustCompile(`^(?:(?:глава|раздел|chapter)\s+)?(\d+)$`)

// searchStopwords are dropped from keyword queries; they carry no signal.
var searchStopwords = map[string]struct{}{
	"а": {}, "в": {}, "во": {}, "и": {}, "к": {}, "на": {}, "не": {}, "о": {},
	"об": {}, "по": {}, "про": {}, "с": {}, "у": {}, "что": {}, "это": {}, "как": {},
	"или": {}, "за": {}, "из": {}, "от": {}, "до": {}, "для": {}, "the": {}, "a": {},
}

// searchAliases maps frequently typed words (incl. common typos and slang)
// to canonical tokens that are added to the query. Key and values are
// already normalized (lowercase, ё → е).
var searchAliases = map[string][]string{
	"оск":            {"оскорбления", "оскорбление", "неуважение"},
	"оскорб":         {"оскорбления", "оскорбление", "неуважение"},
	"оскорбление":    {"оскорбления", "неуважение"},
	"оскорбления":    {"оскорбление", "неуважение"},
	"оскоорбление":   {"оскорбления", "оскорбление", "неуважение"},
	"оскорблять":     {"оскорбления", "оскорбление"},
	"оскорбить":      {"оскорбления", "оскорбление"},
	"оскорбительный": {"оскорбления", "оскорбление"},
	"варн":           {"предупреждение", "предупреждения", "варн"},
	"предупр":        {"предупреждение", "предупреждения"},
	"бан":            {"бан", "банят", "забанен"},
	"мут":            {"мут"},
	"гч":             {"голосовой", "голосовом", "гч"},
	"войс":           {"голосовой", "голосовом", "гч"},
	"спам":           {"спам", "флуд"},
	"флуд":           {"спам", "флуд"},
	"реклама":        {"реклама", "рекламы", "сторонних"},
	"политика":       {"политики", "политике", "религии"},
	"твинк":          {"вторых", "аккаунтов", "основных"},
	"второй":         {"вторых", "аккаунтов"},
	"токсик":         {"токсичное", "токсичный"},
	"угроза":         {"угрозы", "угрожает"},
}

// normalizeSearch lowercases s and folds ё into е so matching is
// case- and ё-insensitive.
func normalizeSearch(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "ё", "е")
}

// tokenizeSearch splits normalized text into letter/digit tokens.
func tokenizeSearch(s string) []string {
	fields := strings.FieldsFunc(normalizeSearch(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := fields[:0]
	for _, tok := range fields {
		if len([]rune(tok)) >= 2 {
			out = append(out, tok)
		}
	}
	return out
}

// effectiveTokens returns query tokens prepared for matching: stopwords
// removed, aliases expanded, duplicates dropped (stable order).
func effectiveTokens(query string) []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(tok string) {
		if _, ok := seen[tok]; ok {
			return
		}
		seen[tok] = struct{}{}
		out = append(out, tok)
	}
	for _, tok := range tokenizeSearch(query) {
		if _, stop := searchStopwords[tok]; stop {
			continue
		}
		add(tok)
		for _, alias := range searchAliases[tok] {
			add(alias)
		}
	}
	return out
}

func commonPrefixRunes(a, b []rune) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

// levenshtein is the classic edit distance over runes, capped early:
// it returns limit+1 as soon as the distance provably exceeds limit.
func levenshtein(a, b []rune, limit int) int {
	la, lb := len(a), len(b)
	if la-lb > limit || lb-la > limit {
		return limit + 1
	}
	prev := make([]int, lb+1)
	cur := make([]int, lb+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		cur[0] = i
		rowMin := cur[0]
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if cur[j] < rowMin {
				rowMin = cur[j]
			}
		}
		if rowMin > limit {
			return limit + 1
		}
		copy(prev, cur)
	}
	return prev[lb]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// tokenMatchScore scores how well a normalized query token matches a
// normalized text token: exact > substring (оск → оскорбления) > shared
// stem (предупреждение → предупреждения) > typo-tolerant fuzzy match.
func tokenMatchScore(query, text string) int {
	if query == text {
		return 10
	}
	if len([]rune(query)) >= 3 && strings.Contains(text, query) {
		return 8
	}
	if len([]rune(text)) >= 3 && strings.Contains(query, text) {
		return 6
	}
	qr, tr := []rune(query), []rune(text)
	shorter := len(qr)
	if len(tr) < shorter {
		shorter = len(tr)
	}
	if cp := commonPrefixRunes(qr, tr); cp >= 4 && cp >= shorter-1 {
		return 7
	}
	if len(qr) >= 5 && len(tr) >= 4 {
		limit := 1
		if shorter >= 8 {
			limit = 2
		}
		if d := levenshtein(qr, tr, limit); d <= limit {
			if d <= 1 {
				return 5
			}
			return 3
		}
	}
	return 0
}

func bestTokenScore(query string, textTokens []string) int {
	best := 0
	for _, tok := range textTokens {
		if s := tokenMatchScore(query, tok); s > best {
			best = s
			if best == 10 {
				break
			}
		}
	}
	return best
}

func (r Rules) visibleItem(ci, ii int) bool {
	return ci >= 0 && ci < len(r.Chapters) && r.Chapters[ci].Visible &&
		ii >= 0 && ii < len(r.Chapters[ci].Items) && r.Chapters[ci].Items[ii].Visible
}

func (r Rules) hit(ci, ii, score int) Hit {
	return Hit{
		ChapterIdx: ci, ItemIdx: ii,
		ChapterNum: ci + 1, ItemNum: ii + 1,
		ChapterTitle: r.Chapters[ci].Title,
		Text:         r.Chapters[ci].Items[ii].Text,
		Score:        score,
	}
}

// Search finds visible items matching query, best first.
//
// Matching modes, in priority order:
//   - explicit item number ("1.2", "пункт 1.2") jumps straight to that item;
//   - bare chapter number ("2", "глава 2") returns the chapter's items;
//   - otherwise keyword scoring over chapter titles (weighted) and item
//     texts, with alias expansion ("оск" → оскорбления) and typo tolerance.
func Search(r Rules, query string) []Hit {
	normalized := strings.Join(strings.Fields(normalizeSearch(query)), " ")
	if normalized == "" {
		return nil
	}

	// Explicit item number anywhere in the query.
	if m := ruleNumberRe.FindStringSubmatch(normalized); m != nil {
		ch, _ := strconv.Atoi(m[1])
		it, _ := strconv.Atoi(m[2])
		if r.visibleItem(ch-1, it-1) {
			return []Hit{r.hit(ch-1, it-1, 1000)}
		}
		return nil
	}

	// Bare chapter number.
	if m := chapterNumberRe.FindStringSubmatch(normalized); m != nil {
		ch, _ := strconv.Atoi(m[1])
		if ch >= 1 && ch <= len(r.Chapters) && r.Chapters[ch-1].Visible {
			var out []Hit
			for ii := range r.Chapters[ch-1].Items {
				if r.visibleItem(ch-1, ii) {
					out = append(out, r.hit(ch-1, ii, 500))
				}
			}
			return capHits(out)
		}
		return nil
	}

	tokens := effectiveTokens(normalized)
	if len(tokens) == 0 {
		return nil
	}

	var hits []Hit
	for ci, ch := range r.Chapters {
		if !ch.Visible {
			continue
		}
		titleTokens := tokenizeSearch(ch.Title)
		for ii, item := range ch.Items {
			if !item.Visible {
				continue
			}
			score := scoreItem(tokens, titleTokens, item.Text)
			if score > 0 {
				hits = append(hits, r.hit(ci, ii, score))
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		if hits[i].ChapterIdx != hits[j].ChapterIdx {
			return hits[i].ChapterIdx < hits[j].ChapterIdx
		}
		return hits[i].ItemIdx < hits[j].ItemIdx
	})
	return capHits(hits)
}

func capHits(hits []Hit) []Hit {
	if len(hits) > MaxSearchResults {
		return hits[:MaxSearchResults]
	}
	return hits
}

// scoreItem sums per-token best matches over the item text, with bonuses
// for chapter-title matches and matches in the item's first line (where
// most prohibitions are stated).
func scoreItem(tokens, titleTokens []string, text string) int {
	textTokens := tokenizeSearch(text)
	firstLine := text
	if idx := strings.Index(text, "\n"); idx >= 0 {
		firstLine = text[:idx]
	}
	firstTokens := tokenizeSearch(firstLine)

	score := 0
	for _, tok := range tokens {
		score += bestTokenScore(tok, textTokens)
		if bestTokenScore(tok, titleTokens) > 0 {
			score += 15
		}
		if bestTokenScore(tok, firstTokens) > 0 {
			score += 5
		}
	}
	return score
}
