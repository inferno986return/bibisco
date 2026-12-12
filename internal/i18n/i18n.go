package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

// LocaleInfo describes a supported UI or project language.
type LocaleInfo struct {
	Code string
	Name string
	RTL  bool
}

// IsRTL returns true if the given locale or language code uses a right-to-left script.
func IsRTL(code string) bool {
	loc := strings.ToLower(strings.TrimSpace(code))
	if idx := strings.IndexAny(loc, "-_"); idx > 0 {
		loc = loc[:idx]
	}
	switch loc {
	case "ar", "he", "iw", "fa", "ur", "ps", "yi", "dv":
		return true
	default:
		return false
	}
}

// Direction returns "rtl" for right-to-left languages and "ltr" otherwise.
func Direction(code string) string {
	if IsRTL(code) {
		return "rtl"
	}
	return "ltr"
}

// UILocales lists all full UI locales supported by Bibis-go (including Esperanto, Arabic, Hebrew, and Farsi).
var UILocales = []LocaleInfo{
	{Code: "en", Name: "English (UK)"},
	{Code: "en-us", Name: "English (US)"},
	{Code: "ar", Name: "العربية (Arabic)", RTL: true},
	{Code: "cs", Name: "Čeština (Czech)"},
	{Code: "de", Name: "Deutsch (German)"},
	{Code: "eo", Name: "Esperanto (Esperanto)"},
	{Code: "es", Name: "Español (Spanish)"},
	{Code: "fa", Name: "فارسی (Farsi)", RTL: true},
	{Code: "fr", Name: "Français (French)"},
	{Code: "he", Name: "עברית (Hebrew)", RTL: true},
	{Code: "hu", Name: "Magyar (Hungarian)"},
	{Code: "it", Name: "Italiano (Italian)"},
	{Code: "nl", Name: "Nederlands (Dutch)"},
	{Code: "pl", Name: "Polski (Polish)"},
	{Code: "pt-br", Name: "Português — Brasil (Portuguese — Brazil)"},
	{Code: "pt-pt", Name: "Português — Portugal (Portuguese — Portugal)"},
	{Code: "ru", Name: "Русский (Russian)"},
	{Code: "sl", Name: "Slovenščina (Slovenian)"},
	{Code: "sr", Name: "Srpski (Serbian)"},
	{Code: "tr", Name: "Türkçe (Turkish)"},
	{Code: "uk", Name: "Українська (Ukrainian)"},
}

// ProjectLanguages lists supported novel/dictionary languages (including RTL scripts).
var ProjectLanguages = []LocaleInfo{
	{Code: "en-us", Name: "English (US)"},
	{Code: "en-gb", Name: "English (UK)"},
	{Code: "en-ca", Name: "English (Canada)"},
	{Code: "en-au", Name: "English (Australia)"},
	{Code: "en-za", Name: "English (South Africa)"},
	{Code: "ar", Name: "العربية (Arabic)", RTL: true},
	{Code: "ca-es", Name: "Català (Catalan)"},
	{Code: "cs", Name: "Čeština (Czech)"},
	{Code: "da-dk", Name: "Dansk (Danish)"},
	{Code: "de", Name: "Deutsch (German)"},
	{Code: "eo", Name: "Esperanto (Esperanto)"},
	{Code: "es-es", Name: "Español — España (Spanish — Spain)"},
	{Code: "es-ar", Name: "Español — Argentina (Spanish — Argentina)"},
	{Code: "es-mx", Name: "Español — México (Spanish — Mexico)"},
	{Code: "es-ve", Name: "Español — Venezuela (Spanish — Venezuela)"},
	{Code: "fa", Name: "فارسی (Farsi)", RTL: true},
	{Code: "fr", Name: "Français (French)"},
	{Code: "he", Name: "עברית (Hebrew)", RTL: true},
	{Code: "hu", Name: "Magyar (Hungarian)"},
	{Code: "it", Name: "Italiano (Italian)"},
	{Code: "nb-no", Name: "Norsk (Norwegian)"},
	{Code: "nl", Name: "Nederlands (Dutch)"},
	{Code: "pl", Name: "Polski (Polish)"},
	{Code: "pt-br", Name: "Português — Brasil (Portuguese — Brazil)"},
	{Code: "pt-pt", Name: "Português — Portugal (Portuguese — Portugal)"},
	{Code: "ru", Name: "Русский (Russian)"},
	{Code: "sl", Name: "Slovenščina (Slovenian)"},
	{Code: "sr", Name: "Srpski (Serbian)"},
	{Code: "sv", Name: "Svenska (Swedish)"},
	{Code: "tr", Name: "Türkçe (Turkish)"},
	{Code: "uk", Name: "Українська (Ukrainian)"},
}

// Bundle holds all loaded translation tables.
type Bundle struct {
	locales map[string]map[string]string
}

// Load reads locale-*.json files from the given filesystem directory.
func Load(localesFS fs.FS, dir string) (*Bundle, error) {
	b := &Bundle{
		locales: make(map[string]map[string]string),
	}
	entries, err := fs.ReadDir(localesFS, dir)
	if err != nil {
		return nil, fmt.Errorf("read locales dir %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "locale-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		code := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "locale-"), ".json")
		raw, err := fs.ReadFile(localesFS, dir+"/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("read locale %s: %w", e.Name(), err)
		}
		var m map[string]string
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("parse locale %s: %w", e.Name(), err)
		}
		b.locales[strings.ToLower(code)] = m
	}
	return b, nil
}

// T translates key for the requested locale with fallback to base language -> en -> key.
func (b *Bundle) T(locale, key string) string {
	loc := strings.ToLower(strings.TrimSpace(locale))
	if loc == "" {
		loc = "en"
	}
	if m, ok := b.locales[loc]; ok {
		if v, exists := m[key]; exists && v != "" {
			return v
		}
	}
	if idx := strings.Index(loc, "-"); idx > 0 {
		base := loc[:idx]
		if m, ok := b.locales[base]; ok {
			if v, exists := m[key]; exists && v != "" {
				return v
			}
		}
	}
	if m, ok := b.locales["en"]; ok {
		if v, exists := m[key]; exists && v != "" {
			return v
		}
	}
	return key
}
