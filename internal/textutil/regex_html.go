package textutil

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// SearchOptions configures literal or regular-expression search and replace.
type SearchOptions struct {
	Query         string
	Replacement   string
	IsRegex       bool
	CaseSensitive bool
	WholeWord     bool
}

// MatchSnippet represents a single match with surrounding plain-text context.
type MatchSnippet struct {
	Before string `json:"before"`
	Match  string `json:"match"`
	After  string `json:"after"`
}

// CompileSearch compiles a Go RE2 regexp from SearchOptions.
func CompileSearch(opts SearchOptions) (*regexp.Regexp, error) {
	if opts.Query == "" {
		return nil, errors.New("search query cannot be empty")
	}
	pattern := opts.Query
	if !opts.IsRegex {
		pattern = regexp.QuoteMeta(pattern)
	}
	if !opts.CaseSensitive {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regular expression: %w", err)
	}
	return re, nil
}

// FindInHTML returns all matches and context snippets in the HTML text content.
func FindInHTML(rawHTML string, opts SearchOptions) ([]MatchSnippet, error) {
	re, err := CompileSearch(opts)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(rawHTML) == "" {
		return nil, nil
	}

	bodyCtx := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(rawHTML), bodyCtx)
	if err != nil {
		return nil, err
	}

	blocks := collectTextBlocks(nodes)
	var snippets []MatchSnippet
	const ctxRunes = 45

	for _, blk := range blocks {
		text := blk.text()
		if text == "" {
			continue
		}
		locs := filterMatches(text, re.FindAllStringSubmatchIndex(text, -1), opts.WholeWord)
		for _, loc := range locs {
			start, end := loc[0], loc[1]
			if start == end {
				continue
			}
			snippets = append(snippets, MatchSnippet{
				Before: tailRunes(text[:start], ctxRunes),
				Match:  text[start:end],
				After:  headRunes(text[end:], ctxRunes),
			})
		}
	}
	return snippets, nil
}

// ReplaceInHTML performs tag-safe literal or regex replacement across HTML text nodes.
// Inline tags (<b>, <i>, <span>, etc.) are never corrupted, even when a match crosses tag boundaries.
func ReplaceInHTML(rawHTML string, opts SearchOptions) (string, int, error) {
	re, err := CompileSearch(opts)
	if err != nil {
		return rawHTML, 0, err
	}
	if strings.TrimSpace(rawHTML) == "" {
		return rawHTML, 0, nil
	}

	bodyCtx := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(rawHTML), bodyCtx)
	if err != nil {
		return rawHTML, 0, err
	}

	blocks := collectTextBlocks(nodes)
	totalReplaced := 0

	for _, blk := range blocks {
		text := blk.text()
		if text == "" {
			continue
		}
		locs := filterMatches(text, re.FindAllStringSubmatchIndex(text, -1), opts.WholeWord)
		if len(locs) == 0 {
			continue
		}

		// Apply in reverse order so earlier byte offsets remain valid.
		for i := len(locs) - 1; i >= 0; i-- {
			loc := locs[i]
			start, end := loc[0], loc[1]
			if start == end {
				continue
			}
			replacement := opts.Replacement
			if opts.IsRegex {
				replacement = string(re.ExpandString(nil, opts.Replacement, text, loc))
			}
			blk.replaceRange(start, end, replacement)
			totalReplaced++
		}
	}

	if totalReplaced == 0 {
		return rawHTML, 0, nil
	}

	var buf bytes.Buffer
	for _, n := range nodes {
		_ = html.Render(&buf, n)
	}
	return buf.String(), totalReplaced, nil
}

type textSpan struct {
	node  *html.Node
	start int // byte offset in logical block string
	end   int
}

type textBlock struct {
	spans []textSpan
}

func (tb *textBlock) text() string {
	var b strings.Builder
	for _, s := range tb.spans {
		b.WriteString(s.node.Data)
	}
	return b.String()
}

// replaceRange replaces logical byte range [start, end) across one or more text nodes.
// The replacement text is placed into the first overlapping text node, and overlapped suffixes
// in subsequent nodes are trimmed cleanly without removing element tags.
func (tb *textBlock) replaceRange(start, end int, replacement string) {
	inserted := false
	for i := range tb.spans {
		sp := &tb.spans[i]
		if sp.end <= start || sp.start >= end {
			continue
		}
		localStart := start - sp.start
		if localStart < 0 {
			localStart = 0
		}
		localEnd := end - sp.start
		if localEnd > len(sp.node.Data) {
			localEnd = len(sp.node.Data)
		}

		if !inserted {
			sp.node.Data = sp.node.Data[:localStart] + replacement + sp.node.Data[localEnd:]
			inserted = true
		} else {
			sp.node.Data = sp.node.Data[:localStart] + sp.node.Data[localEnd:]
		}
	}
	// Recompute span offsets after mutation
	offset := 0
	for i := range tb.spans {
		tb.spans[i].start = offset
		offset += len(tb.spans[i].node.Data)
		tb.spans[i].end = offset
	}
}

func collectTextBlocks(roots []*html.Node) []*textBlock {
	var blocks []*textBlock
	var current *textBlock
	flush := func() {
		if current != nil && len(current.spans) > 0 {
			offset := 0
			for i := range current.spans {
				current.spans[i].start = offset
				offset += len(current.spans[i].node.Data)
				current.spans[i].end = offset
			}
			blocks = append(blocks, current)
		}
		current = nil
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			if current == nil {
				current = &textBlock{}
			}
			current.spans = append(current.spans, textSpan{node: n})
		case html.ElementNode:
			tag := strings.ToLower(n.Data)
			if dropSubtreeTags[tag] {
				return
			}
			if tag == "br" {
				flush()
				return
			}
			isBlk := blockTags[tag]
			if isBlk {
				flush()
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
			if isBlk {
				flush()
			}
		}
	}
	for _, r := range roots {
		walk(r)
	}
	flush()
	return blocks
}

func filterMatches(text string, locs [][]int, wholeWord bool) [][]int {
	if !wholeWord {
		return locs
	}
	var out [][]int
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		if start > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:start])
			if isWordRune(prev) {
				continue
			}
		}
		if end < len(text) {
			next, _ := utf8.DecodeRuneInString(text[end:])
			if isWordRune(next) {
				continue
			}
		}
		out = append(out, loc)
	}
	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func tailRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return "…" + string(r[len(r)-max:])
}

func headRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
