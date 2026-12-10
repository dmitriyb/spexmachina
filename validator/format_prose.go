package validator

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// proseSegKind classifies one run of a prose string: plain text, a typed
// link, or a code span.
type proseSegKind int

const (
	segPlain proseSegKind = iota
	segLink
	segCode
)

// proseSeg is one run of a prose string. For a link, ID and Display carry
// its target and optional display text and Text the raw bracket form; for
// plain text and a code span Text is the run itself.
type proseSeg struct {
	Kind    proseSegKind
	Text    string
	ID      string
	Display string
	HasDisp bool
}

// segmentProse splits s into plain runs, [[id]] / [[id|display]] links and
// code spans, left to right. A backtick run opens a code span only when a run
// of the same length closes it; an unmatched run is plain text.
func segmentProse(s string) []proseSeg {
	var segs []proseSeg
	var plain strings.Builder
	flush := func() {
		if plain.Len() > 0 {
			segs = append(segs, proseSeg{Kind: segPlain, Text: plain.String()})
			plain.Reset()
		}
	}
	for i := 0; i < len(s); {
		switch {
		case s[i] == '`':
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if end := findBacktickRun(s, i+n, n); end >= 0 {
				flush()
				segs = append(segs, proseSeg{Kind: segCode, Text: s[i : end+n]})
				i = end + n
				continue
			}
			plain.WriteString(s[i : i+n])
			i += n
		case strings.HasPrefix(s[i:], "[["):
			if m := linkRE.FindStringSubmatchIndex(s[i:]); m != nil && m[0] == 0 {
				flush()
				seg := proseSeg{Kind: segLink, Text: s[i : i+m[1]], ID: s[i+m[2] : i+m[3]]}
				if m[4] >= 0 {
					seg.HasDisp = true
					seg.Display = s[i+m[4] : i+m[5]]
				}
				segs = append(segs, seg)
				i += m[1]
				continue
			}
			plain.WriteByte(s[i])
			i++
		default:
			plain.WriteByte(s[i])
			i++
		}
	}
	flush()
	return segs
}

// findBacktickRun returns the index of the first run of exactly n backticks
// at or after from, or -1.
func findBacktickRun(s string, from, n int) int {
	for i := from; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		if j-i == n {
			return i
		}
		i = j
	}
	return -1
}

var (
	// linkRE matches one bracket link: [[<id>]] or [[<id>|<display>]].
	linkRE = regexp.MustCompile(`\[\[([^\]|]*)(?:\|([^\]]*))?\]\]`)
	// trailingListRE matches a sentence ending in an em dash and a list of
	// links: the shape of a rationale's or a step's trailing list.
	trailingListRE = regexp.MustCompile(`(?s)^(.*\S)(\s+—\s+)((?:\[\[[^\]]*\]\](?:,\s*)?)+)\s*$`)
	// unitItemRE matches a leaf line holding nothing but one link without
	// display text.
	unitItemRE = regexp.MustCompile(`^\s*[-*]\s+\[\[([^\]|]*)\]\]\s*$`)
	// stepRE matches any leaf list line.
	stepRE = regexp.MustCompile(`^\s*[-*]\s+(\S.*)$`)
	// headingRE matches an ATX heading line.
	headingRE = regexp.MustCompile(`^(#{1,6})\s+(.*\S)\s*$`)
	// fileExtRE matches a path-like token ending in a file extension.
	fileExtRE = regexp.MustCompile(`^[A-Za-z0-9_.\-/]*[A-Za-z0-9_\-]+\.[a-z][a-z0-9]{0,5}$`)
)

// splitTrailingList separates a sentence from the " — <links>" list that may
// end it, returning the sentence, the separator and the list; list is "" when
// the text carries none.
func splitTrailingList(text string) (body, sep, list string) {
	m := trailingListRE.FindStringSubmatch(text)
	if m == nil {
		return text, "", ""
	}
	return m[1], m[2], m[3]
}

// isWordRune reports whether r continues a word.
func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// wordBoundedAt reports whether s[a:b] sits on word boundaries in s.
func wordBoundedAt(s string, a, b int) bool {
	if a > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:a])
		if isWordRune(r) {
			return false
		}
	}
	if b < len(s) {
		r, _ := utf8.DecodeRuneInString(s[b:])
		if isWordRune(r) {
			return false
		}
	}
	return true
}

// span is a half-open byte range of a plain run.
type span struct{ a, b int }

func overlaps(spans []span, a, b int) bool {
	for _, s := range spans {
		if a < s.b && s.a < b {
			return true
		}
	}
	return false
}

// findWordAll returns the start offsets of every word-bounded occurrence of
// needle in s; fold compares case-insensitively.
func findWordAll(s, needle string, fold bool) []int {
	if needle == "" {
		return nil
	}
	hay, nd := s, needle
	if fold {
		hay, nd = strings.ToLower(s), strings.ToLower(needle)
		if len(hay) != len(s) || len(nd) != len(needle) {
			// Case folding changed the byte length; fall back to an exact
			// search rather than offsets that no longer line up.
			hay, nd = s, needle
		}
	}
	var out []int
	for from := 0; from <= len(hay)-len(nd); {
		i := strings.Index(hay[from:], nd)
		if i < 0 {
			break
		}
		a := from + i
		if wordBoundedAt(s, a, a+len(nd)) {
			out = append(out, a)
		}
		from = a + 1
	}
	return out
}

// wordToken is one maximal run of word runes in a plain run.
type wordToken struct {
	a, b int
	text string
}

func wordTokens(s string) []wordToken {
	var out []wordToken
	start := -1
	for i, r := range s {
		if isWordRune(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			out = append(out, wordToken{start, i, s[start:i]})
			start = -1
		}
	}
	if start >= 0 {
		out = append(out, wordToken{start, len(s), s[start:]})
	}
	return out
}

// isCamelCase reports whether w is a CamelCase word: it starts with an
// uppercase letter and holds a lowercase letter directly followed by an
// uppercase one. An all-capitals acronym, a plural acronym ("APIs") and a
// capitalised word are not.
func isCamelCase(w string) bool {
	rs := []rune(w)
	if len(rs) < 3 || !unicode.IsUpper(rs[0]) {
		return false
	}
	for i := 1; i < len(rs); i++ {
		if unicode.IsUpper(rs[i]) && unicode.IsLower(rs[i-1]) {
			return true
		}
	}
	return false
}

// pathTokens returns the path-like tokens of a plain run: a token ending in
// "/", starting with a dot and holding a "/", or ending in a file extension.
func pathTokens(s string) []string {
	var out []string
	for _, f := range strings.Fields(s) {
		tok := strings.TrimLeft(strings.TrimRight(f, ".,;:!?)]}\"'”’"), "([{\"'“‘")
		if tok == "" || strings.Contains(tok, "://") {
			continue
		}
		switch {
		case strings.HasSuffix(tok, "/") && len(tok) > 1:
		case strings.HasPrefix(tok, ".") && strings.Contains(tok, "/"):
		case fileExtRE.MatchString(tok) && (strings.Contains(tok, "/") || strings.LastIndex(tok, ".") >= 2):
		default:
			continue
		}
		out = append(out, tok)
	}
	return out
}

// normalizeName folds a name for the collision comparison: case and a
// leading article aside.
func normalizeName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, art := range []string{"the ", "an ", "a "} {
		if strings.HasPrefix(s, art) {
			return strings.TrimSpace(s[len(art):])
		}
	}
	return s
}

// wordSet returns the lowercase word set of text, for the similarity report.
func wordSet(text string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		set[w] = true
	}
	return set
}

// jaccard returns |a∩b| / |a∪b|, 0 when both are empty.
func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	inter := 0
	for w := range a {
		if b[w] {
			inter++
		}
	}
	return float64(inter) / float64(len(a)+len(b)-inter)
}
