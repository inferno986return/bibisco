package i18n

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"bibisgo/frontend"
)

func TestBundleLoadsEmbeddedLocales(t *testing.T) {
	b, err := Load(frontend.LocalesFS, "locales")
	if err != nil {
		t.Fatalf("Load locales: %v", err)
	}

	if got := b.T("en", "common_chapter"); got == "common_chapter" || got == "" {
		t.Fatalf("expected English translation for common_chapter, got %q", got)
	}
	if got := b.T("it", "common_chapter"); got == "common_chapter" || got == "" {
		t.Fatalf("expected Italian translation for common_chapter, got %q", got)
	}
	if got := b.T("eo", "common_chapters"); got != "Ĉapitroj" {
		t.Fatalf("expected Esperanto translation for common_chapters, got %q", got)
	}
	if got := b.T("en", "characterInfo_question_personaldata_0"); got != "What is their first name?" {
		t.Fatalf("expected proper sentence-cased English question, got %q", got)
	}
	if got := b.T("eo", "characterInfo_question_personaldata_0"); got != "Kio estas ilia antaŭnomo?" {
		t.Fatalf("expected proper Esperanto interview question, got %q", got)
	}
	// Fallback from en-au -> en
	if got := b.T("en-au", "common_chapter"); got != b.T("en", "common_chapter") {
		t.Fatalf("expected en-au fallback to en, got %q", got)
	}
	// Missing key returns key
	if got := b.T("en", "nonexistent_key_xyz"); got != "nonexistent_key_xyz" {
		t.Fatalf("expected missing key fallback, got %q", got)
	}
}

func TestRTLLanguageDetection(t *testing.T) {
	for _, code := range []string{"ar", "ar-EG", "he", "he-IL", "fa", "fa-IR"} {
		if !IsRTL(code) || Direction(code) != "rtl" {
			t.Fatalf("expected %q to be RTL", code)
		}
	}
	for _, code := range []string{"en", "en-us", "eo", "fr", "de", ""} {
		if IsRTL(code) || Direction(code) != "ltr" {
			t.Fatalf("expected %q to be LTR", code)
		}
	}
}

func TestEnglishInterviewQuestionsAreProperSentenceCasedQuestions(t *testing.T) {
	b, err := Load(frontend.LocalesFS, "locales")
	if err != nil {
		t.Fatalf("Load locales: %v", err)
	}
	sections := map[string]int{
		"personaldata": 13,
		"physionomy":   24,
		"behaviors":    12,
		"sociology":    11,
		"psychology":   67,
		"ideas":        18,
	}
	for _, loc := range []string{"en", "en-us"} {
		for sec, cnt := range sections {
			for i := 0; i < cnt; i++ {
				key := fmt.Sprintf("characterInfo_question_%s_%d", sec, i)
				q := b.T(loc, key)
				runes := []rune(q)
				if len(runes) < 10 || !unicode.IsUpper(runes[0]) || !strings.HasSuffix(q, "?") {
					t.Fatalf("[%s] %s is not a proper sentence-cased question: %q", loc, key, q)
				}
			}
		}
	}
}

func TestFullUILocalizationCoverage(t *testing.T) {
	b, err := Load(frontend.LocalesFS, "locales")
	if err != nil {
		t.Fatalf("Load locales: %v", err)
	}

	reT := regexp.MustCompile(`\bt\s+(?:\$?(?:v|\.(?:View\.)?)?\.?Locale)\s+"([^"]+)"`)
	keys := make(map[string]bool)

	err = fs.WalkDir(frontend.TemplatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		raw, rerr := fs.ReadFile(frontend.TemplatesFS, path)
		if rerr != nil {
			return rerr
		}
		for _, m := range reT.FindAllStringSubmatch(string(raw), -1) {
			keys[m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk templates: %v", err)
	}

	// Include all 151 character interview keys (145 questions including OCEAN + 6 free-text prompts)
	for sec, cnt := range map[string]int{
		"personaldata": 13, "physionomy": 24, "behaviors": 12,
		"sociology": 11, "psychology": 67, "ideas": 18,
	} {
		for i := 0; i < cnt; i++ {
			keys[fmt.Sprintf("characterInfo_question_%s_%d", sec, i)] = true
		}
		keys[fmt.Sprintf("characterInfo_question_%s_freeText", sec)] = true
	}

	// Verify EVERY UI locale (except en-us which inherits en) has 100% key coverage
	enMap := b.locales["en"]
	for _, info := range UILocales {
		loc := strings.ToLower(info.Code)
		if loc == "en-us" {
			continue
		}
		locMap, ok := b.locales[loc]
		if !ok {
			t.Fatalf("missing locale table %q", loc)
		}
		var missing []string
		for k := range keys {
			if strings.TrimSpace(locMap[k]) == "" {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			t.Fatalf("locale %q missing %d UI/question keys (sample: %v)", loc, len(missing), missing[:min(10, len(missing))])
		}
		// Ensure non-English locales actually translated core UI keys instead of falling back to English
		if loc != "en" {
			for _, checkKey := range []string{"ui.settings.save", "ui.nav.writing_tips", "ui.ocean.title"} {
				if locMap[checkKey] == enMap[checkKey] {
					t.Fatalf("locale %q key %q is identical to English (%q)", loc, checkKey, locMap[checkKey])
				}
			}
		}
	}
}

func TestLanguageDropdownsIncludeEnglishNames(t *testing.T) {
	all := make([]LocaleInfo, 0, len(UILocales)+len(ProjectLanguages))
	all = append(all, UILocales...)
	all = append(all, ProjectLanguages...)
	for _, info := range all {
		if !strings.Contains(info.Name, "(") || !strings.Contains(info.Name, ")") {
			t.Fatalf("locale %q (%q) missing parenthesised English name", info.Code, info.Name)
		}
	}
}
