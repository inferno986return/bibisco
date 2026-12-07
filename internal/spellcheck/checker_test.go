package spellcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecompressBibidic(t *testing.T) {
	raw := strings.Join([]string{
		"apple",
		"4ications",
		"5ed",
		"|SpecialWord",
		"0banana",
	}, "\n")
	words, err := DecompressBibidic(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("DecompressBibidic: %v", err)
	}
	want := []string{"apple", "applications", "applied", "SpecialWord", "banana"}
	if len(words) != len(want) {
		t.Fatalf("len mismatch: got %v want %v", words, want)
	}
	for i := range want {
		if words[i] != want[i] {
			t.Fatalf("idx %d: got %q want %q", i, words[i], want[i])
		}
	}
}

func TestCheckerWithOriginalEnglishDictionary(t *testing.T) {
	dictDir := filepath.Join("..", "..", "original", "bibisco", "app", "dictionaries")
	if _, err := os.Stat(filepath.Join(dictDir, "en-us.zip")); err != nil {
		t.Skip("original dictionary en-us.zip not available")
	}

	c := NewChecker(dictDir)
	if err := c.LoadLanguage("en-us"); err != nil {
		t.Fatalf("LoadLanguage: %v", err)
	}
	if !c.Loaded() {
		t.Fatalf("expected dictionary to be loaded")
	}

	if c.IsMisspelled("novel") {
		t.Fatalf("expected 'novel' to be valid")
	}
	if c.IsMisspelled("12:30") {
		t.Fatalf("expected numeric time '12:30' not to be misspelled")
	}
	if !c.IsMisspelled("teh") {
		t.Fatalf("expected 'teh' to be misspelled")
	}

	sugg := c.Suggest("Novle", 5)
	foundNovel := false
	for _, s := range sugg {
		if s == "Novel" {
			foundNovel = true
		}
	}
	if !foundNovel {
		t.Fatalf("expected 'Novel' in suggestions for 'Novle', got %v", sugg)
	}

	// Project custom word overrides misspelling
	if !c.IsMisspelled("Pendeltonia") {
		t.Fatalf("expected fictional word to be misspelled initially")
	}
	c.AddProjectWord("Pendeltonia")
	if c.IsMisspelled("Pendeltonia") {
		t.Fatalf("expected custom project word to be accepted")
	}
}
