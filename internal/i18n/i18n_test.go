package i18n

import (
	"testing"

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
	// Fallback from en-au -> en
	if got := b.T("en-au", "common_chapter"); got != b.T("en", "common_chapter") {
		t.Fatalf("expected en-au fallback to en, got %q", got)
	}
	// Missing key returns key
	if got := b.T("en", "nonexistent_key_xyz"); got != "nonexistent_key_xyz" {
		t.Fatalf("expected missing key fallback, got %q", got)
	}
}
