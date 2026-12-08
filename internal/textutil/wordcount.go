package textutil

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	WordCountMode1Word = "hyphenated-contracted-possessive-1-word"
	WordCountMode2Word = "hyphenated-contracted-possessive-2-word"
)

// Counts holds word and character statistics matching original bibisco's algorithm.
type Counts struct {
	Words      int `json:"words"`
	Characters int `json:"characters"`
}

var (
	// Matches WordCharacterCountService.js 1-word mode (hyphenated/contracted/possessive = 1 word),
	// extended with Arabic, Farsi/Persian (incl. ZWNJ half-space \x{200c}), and Hebrew letter/digit ranges.
	reWord1 = regexp.MustCompile(`[a-zA-Z0-9_\-'’\.,\x{00c0}-\x{00d6}\x{00d8}-\x{00f6}\x{00f8}-\x{00ff}\x{0100}-\x{017f}\x{0180}-\x{024f}\x{0370}-\x{0373}\x{0376}-\x{0376}\x{037b}-\x{037d}\x{0388}-\x{03ff}\x{0400}-\x{04FF}\x{05D0}-\x{05EA}\x{05F0}-\x{05F4}\x{0621}-\x{064A}\x{0660}-\x{0669}\x{0671}-\x{06D3}\x{06D5}\x{06EE}-\x{06FF}\x{0750}-\x{077F}\x{08A0}-\x{08FF}\x{200C}\x{FB50}-\x{FDFF}\x{FE70}-\x{FEFF}]+|[\x{4E00}-\x{9FFF}\x{3400}-\x{4dbf}\x{f900}-\x{faff}\x{3040}-\x{309f}\x{ac00}-\x{d7af}]+|\w+`)
	// Matches WordCharacterCountService.js 2-word mode (pre-v3.0 legacy projects),
	// extended with Arabic, Farsi/Persian (incl. ZWNJ half-space \x{200c}), and Hebrew letter/digit ranges.
	reWord2 = regexp.MustCompile(`[a-zA-Z0-9_\x{00c0}-\x{00d6}\x{00d8}-\x{00f6}\x{00f8}-\x{00ff}\x{0100}-\x{017f}\x{0180}-\x{024f}\x{0370}-\x{0373}\x{0376}-\x{0376}\x{037b}-\x{037d}\x{0388}-\x{03ff}\x{0400}-\x{04FF}\x{05D0}-\x{05EA}\x{05F0}-\x{05F4}\x{0621}-\x{064A}\x{0660}-\x{0669}\x{0671}-\x{06D3}\x{06D5}\x{06EE}-\x{06FF}\x{0750}-\x{077F}\x{08A0}-\x{08FF}\x{200C}\x{FB50}-\x{FDFF}\x{FE70}-\x{FEFF}]+|[\x{4E00}-\x{9FFF}\x{3400}-\x{4dbf}\x{f900}-\x{faff}\x{3040}-\x{309f}\x{ac00}-\x{d7af}]+|\w+`)
)

// Count computes words and characters from HTML using the specified mode.
func Count(rawHTML, mode string) Counts {
	plain := StripHTMLToPlainText(rawHTML)
	if plain == "" {
		return Counts{}
	}

	normalized := stripDiacriticsNFD(plain)
	noNewlines := strings.TrimSpace(strings.ReplaceAll(normalized, "\n", ""))
	chars := utf8.RuneCountInString(noNewlines)

	re := reWord1
	if mode == WordCountMode2Word {
		re = reWord2
	}
	matches := re.FindAllString(normalized, -1)
	return Counts{
		Words:      len(matches),
		Characters: chars,
	}
}

func stripDiacriticsNFD(s string) string {
	t := transform.Chain(norm.NFD, transform.RemoveFunc(func(r rune) bool {
		return unicode.Is(unicode.Mn, r)
	}))
	out, _, err := transform.String(t, s)
	if err != nil {
		return s
	}
	return out
}
