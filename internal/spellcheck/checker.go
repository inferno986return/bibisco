package spellcheck

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Checker provides fast pure-Go spellchecking using Bibisco's .bibidic dictionaries
// overlaid with a project's custom SQLite dictionary.
type Checker struct {
	mu           sync.RWMutex
	searchDirs   []string
	language     string
	exact        map[string]struct{}
	lower        map[string]string // lowercase -> canonical casing
	byLen        map[int][]string  // length-bucketed lowercase words for suggestions
	projectWords map[string]struct{}
}

func NewChecker(searchDirs ...string) *Checker {
	return &Checker{
		searchDirs:   searchDirs,
		exact:        make(map[string]struct{}),
		lower:        make(map[string]string),
		byLen:        make(map[int][]string),
		projectWords: make(map[string]struct{}),
	}
}

// LoadLanguage loads <lang>.zip from configured dictionary directories if not already active.
func (c *Checker) LoadLanguage(lang string) error {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		lang = "en-us"
	}

	c.mu.RLock()
	if c.language == lang && len(c.exact) > 0 {
		c.mu.RUnlock()
		return nil
	}
	dirs := append([]string(nil), c.searchDirs...)
	c.mu.RUnlock()

	var zipPath string
	candidates := []string{lang}
	if lang == "en" {
		candidates = append(candidates, "en-gb", "en-us")
	} else if lang == "es" {
		candidates = append(candidates, "es-es")
	} else if lang == "no" {
		candidates = append(candidates, "nb-no")
	}

	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for _, cand := range candidates {
			p := filepath.Join(dir, cand+".zip")
			if _, err := os.Stat(p); err == nil {
				zipPath = p
				break
			}
		}
		if zipPath != "" {
			break
		}
	}
	if zipPath == "" {
		// Graceful fallback when dictionary archive is absent
		c.mu.Lock()
		c.language = lang
		c.exact = make(map[string]struct{})
		c.lower = make(map[string]string)
		c.byLen = make(map[int][]string)
		c.mu.Unlock()
		return nil
	}

	words, err := LoadBibidicZip(zipPath)
	if err != nil {
		return err
	}

	exact := make(map[string]struct{}, len(words))
	lower := make(map[string]string, len(words))
	byLen := make(map[int][]string, 32)

	for _, w := range words {
		exact[w] = struct{}{}
		lw := strings.ToLower(w)
		if _, exists := lower[lw]; !exists {
			lower[lw] = w
			rlen := len([]rune(lw))
			byLen[rlen] = append(byLen[rlen], lw)
		}
	}

	c.mu.Lock()
	c.language = lang
	c.exact = exact
	c.lower = lower
	c.byLen = byLen
	c.mu.Unlock()
	return nil
}

// SetProjectDictionary replaces the active project's custom words.
func (c *Checker) SetProjectDictionary(words []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.projectWords = make(map[string]struct{}, len(words))
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w != "" {
			c.projectWords[w] = struct{}{}
			c.projectWords[strings.ToLower(w)] = struct{}{}
		}
	}
}

// AddProjectWord adds a word immediately to the in-memory project dictionary.
func (c *Checker) AddProjectWord(word string) {
	word = strings.TrimSpace(word)
	if word == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.projectWords[word] = struct{}{}
	c.projectWords[strings.ToLower(word)] = struct{}{}
}

// Loaded returns true if a base language dictionary is currently loaded.
func (c *Checker) Loaded() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.exact) > 0
}

// IsMisspelled returns true if word is not in the loaded dictionary or project dictionary.
func (c *Checker) IsMisspelled(word string) bool {
	w := strings.TrimSpace(strings.ReplaceAll(word, "’", "'"))
	if w == "" || isNumericToken(w) {
		return false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.exact) == 0 {
		return false
	}
	if _, ok := c.projectWords[w]; ok {
		return false
	}
	lw := strings.ToLower(w)
	if _, ok := c.projectWords[lw]; ok {
		return false
	}
	if _, ok := c.exact[w]; ok {
		return false
	}
	if _, ok := c.lower[lw]; ok {
		return false
	}
	return true
}

// Suggest returns up to maxSuggestions spelling suggestions (Damerau-Levenshtein distance <= 2),
// preserving initial capitalization of the input word.
func (c *Checker) Suggest(word string, maxSuggestions int) []string {
	if maxSuggestions <= 0 {
		maxSuggestions = 5
	}
	w := strings.TrimSpace(strings.ReplaceAll(word, "’", "'"))
	if w == "" {
		return nil
	}
	lw := strings.ToLower(w)
	target := []rune(lw)
	tlen := len(target)
	if tlen == 0 {
		return nil
	}
	upperFirst := isFirstUpper(w)

	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.exact) == 0 {
		return nil
	}

	type cand struct {
		word string
		dist int
	}
	var best []cand
	maxDist := 2
	if tlen <= 3 {
		maxDist = 1
	}

	for l := tlen - maxDist; l <= tlen+maxDist; l++ {
		if l <= 0 {
			continue
		}
		for _, dictLower := range c.byLen[l] {
			d := damerauLevenshteinBounded(target, []rune(dictLower), maxDist)
			if d <= maxDist {
				canonical := c.lower[dictLower]
				if upperFirst {
					canonical = capitalizeFirst(canonical)
				}
				best = append(best, cand{word: canonical, dist: d})
			}
		}
	}

	sort.Slice(best, func(i, j int) bool {
		if best[i].dist != best[j].dist {
			return best[i].dist < best[j].dist
		}
		return best[i].word < best[j].word
	})

	if len(best) > maxSuggestions {
		best = best[:maxSuggestions]
	}
	out := make([]string, len(best))
	for i, b := range best {
		out[i] = b.word
	}
	return out
}

func isNumericToken(w string) bool {
	norm := strings.NewReplacer(",", ".", ":", ".").Replace(w)
	_, err := strconv.ParseFloat(norm, 64)
	return err == nil
}

func isFirstUpper(s string) bool {
	for _, r := range s {
		return unicode.IsUpper(r)
	}
	return false
}

func capitalizeFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func damerauLevenshteinBounded(a, b []rune, maxDist int) int {
	la, lb := len(a), len(b)
	diff := la - lb
	if diff < 0 {
		diff = -diff
	}
	if diff > maxDist {
		return maxDist + 1
	}

	// Quick character-presence filter for long words
	prev2 := make([]int, lb+1)
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		rowMin := curr[0]
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			m := prev[j] + 1 // deletion
			if ins := curr[j-1] + 1; ins < m {
				m = ins
			}
			if sub := prev[j-1] + cost; sub < m {
				m = sub
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if tr := prev2[j-2] + 1; tr < m {
					m = tr
				}
			}
			curr[j] = m
			if m < rowMin {
				rowMin = m
			}
		}
		if rowMin > maxDist {
			return maxDist + 1
		}
		prev2, prev, curr = prev, curr, prev2
	}
	return prev[lb]
}
