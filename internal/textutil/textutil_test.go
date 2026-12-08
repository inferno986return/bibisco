package textutil

import (
	"strings"
	"testing"
)

func TestSanitizeHTMLAndQuillRoundTrip(t *testing.T) {
	input := `<p class="ql-align-center"><strong>Hello</strong> <em>world</em> <script>alert(1)</script><span style="background-color: #ffff00">hi</span> <span class="junk">plain</span></p><p>   </p>`
	got := SanitizeHTML(input)
	want := `<p style="text-align: center"><b>Hello</b> <i>world</i> <span style="background-color: rgb(255, 255, 0)">hi</span> plain</p>`
	if got != want {
		t.Fatalf("SanitizeHTML mismatch:\ngot:  %s\nwant: %s", got, want)
	}

	quill := ToQuillHTML(got)
	if !strings.Contains(quill, `class="ql-align-center"`) {
		t.Fatalf("expected ToQuillHTML to produce ql-align-center, got: %s", quill)
	}
	// Round-trip back to canonical
	if back := SanitizeHTML(quill); back != want {
		t.Fatalf("round-trip mismatch:\ngot:  %s\nwant: %s", back, want)
	}
}

func TestWordAndCharacterCountParity(t *testing.T) {
	html := `<p>It’s a well-known café story.</p><p>Second paragraph!</p>`
	c1 := Count(html, WordCountMode1Word)
	if c1.Words != 7 {
		t.Fatalf("1-word mode: expected 7 words, got %d (%+v)", c1.Words, c1)
	}

	c2 := Count(html, WordCountMode2Word)
	// It + s + a + well + known + cafe + story + Second + paragraph = 9
	if c2.Words != 9 {
		t.Fatalf("2-word mode: expected 9 words, got %d (%+v)", c2.Words, c2)
	}

	// Empty HTML
	if c0 := Count("<p><br></p>", WordCountMode1Word); c0.Words != 0 || c0.Characters != 0 {
		t.Fatalf("expected zero counts for empty html, got %+v", c0)
	}

	// Arabic (RTL, with punctuation & diacritics)
	cAr := Count(`<p>قال الملك دبشليم لبيدبا الفيلسوف: «اضرب لي مثلاً!»</p>`, WordCountMode1Word)
	if cAr.Words != 8 {
		t.Fatalf("Arabic word count: expected 8 words, got %d (%+v)", cAr.Words, cAr)
	}

	// Hebrew (RTL)
	cHe := Count(`<p>שלום עולם, זהו סיפור חדש!</p>`, WordCountMode1Word)
	if cHe.Words != 5 {
		t.Fatalf("Hebrew word count: expected 5 words, got %d (%+v)", cHe.Words, cHe)
	}

	// Farsi / Persian (RTL, including پ چ ژ گ)
	cFa := Count(`<p>پروانه در باغ گل‌های زیبا پرواز می‌کرد.</p>`, WordCountMode1Word)
	if cFa.Words != 7 {
		t.Fatalf("Farsi word count: expected 7 words, got %d (%+v)", cFa.Words, cFa)
	}
}

func TestRegexFindAndReplaceTagSafe(t *testing.T) {
	html := `<p>The <b>dark</b> knight met Darkhorse and <i>dark</i>est night.</p>`

	// Whole-word case-insensitive literal
	matches, err := FindInHTML(html, SearchOptions{Query: "dark", CaseSensitive: false, WholeWord: true})
	if err != nil {
		t.Fatalf("FindInHTML: %v", err)
	}
	if len(matches) != 1 || matches[0].Match != "dark" {
		t.Fatalf("expected 1 whole-word match, got %+v", matches)
	}

	// Regex with capture group across inline tag boundary!
	replaced, n, err := ReplaceInHTML(`<p><b>Hello</b> <i>World</i> 2026</p>`, SearchOptions{
		Query:         `(Hello) (World) (\d+)`,
		Replacement:   `$2-$1 [$3]`,
		IsRegex:       true,
		CaseSensitive: true,
	})
	if err != nil {
		t.Fatalf("ReplaceInHTML: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected 1 replacement, got %d", n)
	}
	if !strings.Contains(replaced, "<b>World-Hello [2026]</b>") {
		t.Fatalf("unexpected tag-safe replacement output: %s", replaced)
	}

	// Invalid regex returns clean error
	if _, err := FindInHTML(html, SearchOptions{Query: `[unclosed`, IsRegex: true}); err == nil {
		t.Fatalf("expected error for invalid regex")
	}
}
