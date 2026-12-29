package web

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"bibisgo/frontend"
	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/i18n"
	"bibisgo/internal/service"
	"bibisgo/internal/spellcheck"
)

func setupTestServer(t *testing.T) (*Server, *service.Manager, string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("BIBISGO_DATA_DIR", filepath.Join(tmp, "appdata"))
	paths, err := config.ResolvePaths()
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	gs, err := db.OpenGlobalStore(paths.GlobalDBPath)
	if err != nil {
		t.Fatalf("OpenGlobalStore: %v", err)
	}
	t.Cleanup(func() { _ = gs.Close() })

	bundle, err := i18n.Load(frontend.LocalesFS, "locales")
	if err != nil {
		t.Fatalf("i18n.Load: %v", err)
	}
	checker := spellcheck.NewChecker(filepath.Join("..", "..", "original", "bibisco", "app", "dictionaries"))
	mgr := service.NewManager(paths, gs, nil)
	t.Cleanup(func() { _ = mgr.CloseActiveProject() })

	srv, err := NewServer(mgr, bundle, checker)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv, mgr, tmp
}

func TestEndToEndHTTPAndHTMXWorkflow(t *testing.T) {
	srv, mgr, tmp := setupTestServer(t)

	doReq := func(method, target string, form url.Values, htmx bool) *httptest.ResponseRecorder {
		var body io.Reader
		if form != nil {
			body = strings.NewReader(form.Encode())
		}
		req := httptest.NewRequest(method, target, body)
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if htmx {
			req.Header.Set("HX-Request", "true")
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// 1. Static vendored assets (HTMX + Quill v2 + CSS)
	for _, asset := range []string{"/static/vendor/htmx.min.js", "/static/vendor/quill/quill.js", "/static/css/bibisgo.css"} {
		rec := doReq("GET", asset, nil, false)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d", asset, rec.Code)
		}
	}

	// 2. Unconfigured root redirects to /welcome
	if rec := doReq("GET", "/", nil, false); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/welcome" {
		t.Fatalf("expected redirect to /welcome, got %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := doReq("GET", "/welcome", nil, false); rec.Code != http.StatusOK {
		t.Fatalf("GET /welcome failed: %d", rec.Code)
	}

	// 3. Submit welcome directories
	rec := doReq("POST", "/welcome", url.Values{
		"locale":            {"en"},
		"projectsDirectory": {filepath.Join(tmp, "projects")},
		"backupDirectory":   {filepath.Join(tmp, "backups")},
	}, false)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/start" {
		t.Fatalf("POST /welcome failed: %d %s", rec.Code, rec.Body.String())
	}

	// 4. Create Project -> redirects to /project
	rec = doReq("POST", "/projects", url.Values{
		"name":     {"Glass Harbor"},
		"author":   {"Sam Writer"},
		"language": {"en-us"},
	}, false)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/project" {
		t.Fatalf("POST /projects failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/project", nil, false); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Glass Harbor") {
		t.Fatalf("GET /project failed: %d", rec.Code)
	}

	// 5. Architecture & Strand
	if rec := doReq("GET", "/architecture", nil, false); rec.Code != http.StatusOK {
		t.Fatalf("GET /architecture failed: %d", rec.Code)
	}
	rec = doReq("POST", "/architecture/premise", url.Values{
		"html":   {"<p>A harbor made of <strong>glass</strong>.</p>"},
		"status": {"done"},
	}, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "5 words") {
		t.Fatalf("HTMX save premise failed: %d %s", rec.Code, rec.Body.String())
	}
	doReq("POST", "/strands", url.Values{"name": {"Storm Arc"}}, false)

	// 6. Chapter + Scene + Quill HTMX save + Revisions + Tags
	doReq("POST", "/chapters", url.Values{"title": {"First Tide"}}, false)
	doReq("POST", "/chapters/1/scenes", url.Values{"title": {"Pier Seven"}}, false)
	if rec := doReq("GET", "/chapters/1/scenes/1", nil, false); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "data-quill-editor") {
		t.Fatalf("GET scene editor failed: %d", rec.Code)
	}
	rec = doReq("POST", "/chapters/1/scenes/1", url.Values{
		"html":   {`<p class="ql-align-center">Fog rolled in at 09:00 over Pier 7.</p>`},
		"status": {"done"},
	}, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "9 words") {
		t.Fatalf("HTMX scene save failed: %d %s", rec.Code, rec.Body.String())
	}
	doReq("POST", "/chapters/1/scenes/1/revisions", nil, false)

	// 7. Characters + Locations + Image Upload + AssetServer Media Streaming
	doReq("POST", "/characters/main", url.Values{"name": {"Captain Lin"}}, false)
	doReq("POST", "/characters/secondary", url.Values{"name": {"Harbor Master"}}, false)
	doReq("POST", "/locations", url.Values{"location": {"Pier 7"}, "city": {"Bristol"}}, false)

	if rec := doReq("GET", "/characters/main/1", nil, false); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Captain Lin") {
		t.Fatalf("GET main character detail failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/characters/main/1/interview/personaldata", nil, false); rec.Code != http.StatusOK {
		t.Fatalf("GET main character interview failed: %d", rec.Code)
	}

	// Upload image via multipart form and fetch via /projects/{id}/images/{filename}
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	_ = mw.WriteField("name", "Captain Portrait")
	_ = mw.WriteField("set_profile", "on")
	fw, _ := mw.CreateFormFile("file", "captain.png")
	_, _ = fw.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	_ = mw.Close()

	imgReq := httptest.NewRequest("POST", "/images/main_character/1/add", &mpBuf)
	imgReq.Header.Set("Content-Type", mw.FormDataContentType())
	imgRec := httptest.NewRecorder()
	srv.ServeHTTP(imgRec, imgReq)
	if imgRec.Code != http.StatusSeeOther {
		t.Fatalf("POST entity image failed: %d", imgRec.Code)
	}
	mc, _ := service.NewCharacterService(mgr).GetMain(imgReq.Context(), 1)
	if mc == nil || mc.ProfileImage == "" {
		t.Fatalf("expected profile image to be saved")
	}
	mediaRec := doReq("GET", "/projects/"+mgr.ActiveProjectID()+"/images/"+mc.ProfileImage, nil, false)
	if mediaRec.Code != http.StatusOK || mediaRec.Body.Len() == 0 {
		t.Fatalf("media streaming failed: %d", mediaRec.Code)
	}

	// 8. Explorer Drawer
	if rec := doReq("GET", "/explorer", nil, true); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Captain Lin") {
		t.Fatalf("GET /explorer failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/explorer/chapter/1", nil, true); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Fog rolled in") {
		t.Fatalf("GET /explorer/chapter/1 failed: %d", rec.Code)
	}

	// 9. Analysis (pure-Go SVG chart + all tabs)
	for _, tab := range []string{"chapters", "characters", "appearances", "locations", "pov", "strands"} {
		rec := doReq("GET", "/analysis?tab="+tab, nil, false)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /analysis?tab=%s failed: %d", tab, rec.Code)
		}
		if tab == "chapters" && !strings.Contains(rec.Body.String(), `<svg class="svg-chart"`) {
			t.Fatalf("expected pure-Go SVG chart in analysis page")
		}
	}

	// 10. Project-Wide Regex Search & Replace
	rec = doReq("POST", "/search/run", url.Values{
		"query":       {`Pier\s+(\d+)`},
		"is_regex":    {"on"},
		"only_scenes": {"on"},
	}, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Pier 7") {
		t.Fatalf("POST /search/run failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq("POST", "/search/replace", url.Values{
		"query":       {`Pier\s+(\d+)`},
		"replacement": {`Dock #$1`},
		"is_regex":    {"on"},
		"only_scenes": {"on"},
	}, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Replaced") {
		t.Fatalf("POST /search/replace failed: %d %s", rec.Code, rec.Body.String())
	}

	// 10b. Zero-match replace renders feedback instead of blank panel
	rec = doReq("POST", "/search/replace", url.Values{
		"query":       {"NonexistentPatternXYZ"},
		"replacement": {"Anything"},
		"only_scenes": {"on"},
	}, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Replaced <strong>0</strong>") {
		t.Fatalf("POST /search/replace (0 matches) failed: %d %s", rec.Code, rec.Body.String())
	}

	// 11. Spellcheck API (Add custom project word)
	addReq := httptest.NewRequest("POST", "/api/spellcheck/add-word", strings.NewReader(`{"word":"Harborstone"}`))
	addRec := httptest.NewRecorder()
	srv.ServeHTTP(addRec, addReq)
	if addRec.Code != http.StatusOK {
		t.Fatalf("POST /api/spellcheck/add-word failed: %d", addRec.Code)
	}
	var addResp map[string]any
	_ = json.Unmarshal(addRec.Body.Bytes(), &addResp)
	if addResp["ok"] != true {
		t.Fatalf("unexpected spellcheck response: %v", addResp)
	}

	// 12. Exporters (DOCX, MD, TXT)
	exportDir := filepath.Join(tmp, "exports")
	for _, fmtName := range []string{"docx", "md", "txt", "bibisgo", "bibisco2"} {
		rec := doReq("POST", "/export/run", url.Values{
			"format":     {fmtName},
			"scope":      {"novel_project"},
			"export_dir": {exportDir},
		}, false)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Exported") {
			t.Fatalf("POST /export/run (%s) failed: %d %s", fmtName, rec.Code, rec.Body.String())
		}
	}

	// 13. Settings & Info pages (verify localized labels and full settings preservation)
	if rec := doReq("GET", "/settings", nil, false); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "common_settings") {
		t.Fatalf("GET /settings failed or has raw i18n key: %d", rec.Code)
	}
	rec = doReq("POST", "/settings", url.Values{
		"locale":                 {"en"},
		"theme":                  {"dark"},
		"zoomLevel":              {"115"},
		"font":                   {"baskerville"},
		"font-size":              {"big"},
		"linespacing":            {"15"},
		"paragraphspacing":       {"large"},
		"indentParagraphEnabled": {"on"},
		"spellCheckEnabled":      {"on"},
		"autoSaveEnabled":        {"on"},
		"autocapitalizeEnabled":  {"on"},
		"maxBackupNumber":        {"5"},
		"autoBackupOnExit":       {"on"},
		"autoBackupFrequency":    {"ONE_HOUR"},
		"sceneseparator":         {"three_asterisks"},
		"chaptertitleformat":     {"labelnumber"},
		"chaptertitleposition":   {"center"},
		"exportfontsize":         {"14"},
		"pagenumberposition":     {"header"},
		"pagenumberalignment":    {"right"},
		"showfirstpagenumber":    {"on"},
	}, false)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /settings failed: %d", rec.Code)
	}
	props, _ := mgr.Global().GetAllProperties(httptest.NewRequest("GET", "/", nil).Context())
	if props["autoBackupFrequency"] != "ONE_HOUR" || props["chaptertitleposition"] != "center" ||
		props["pagenumberposition"] != "header" || props["showfirstpagenumber"] != "true" ||
		props["autocapitalizeEnabled"] != "true" {
		t.Fatalf("settings not persisted properly: %+v", props)
	}
	if rec := doReq("GET", "/chapters/1/scenes/1/tags", nil, false); rec.Code != http.StatusOK ||
		strings.Contains(rec.Body.String(), "jsp.scene.tags.pointOfView") ||
		!strings.Contains(rec.Body.String(), "First person") {
		t.Fatalf("GET scene tags missing localized POV labels: %d", rec.Code)
	}
	if rec := doReq("GET", "/info", nil, false); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "common_info") {
		t.Fatalf("GET /info failed or has raw i18n key: %d", rec.Code)
	}

	// 14. Regex 101 Guide & Prefilled Search
	if rec := doReq("GET", "/regex-guide", nil, false); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Go RE2") {
		t.Fatalf("GET /regex-guide failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/search?q=prefer+not+to", nil, false); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `value="prefer not to"`) {
		t.Fatalf("GET /search prefill failed: %d", rec.Code)
	}

	// 15. Bartleby Sample Project installation via HTTP
	if rec := doReq("POST", "/projects/sample/bartleby", nil, false); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/project" {
		t.Fatalf("POST /projects/sample/bartleby failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/project", nil, false); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Bartleby, the Scrivener") {
		t.Fatalf("GET /project after Bartleby install failed: %d", rec.Code)
	}

	// 16. Import page renders all 3 importers (Document, Scrivener, Bibisco)
	if rec := doReq("GET", "/import", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "webkitdirectory") ||
		!strings.Contains(rec.Body.String(), ".docx,.odt,.pages") {
		t.Fatalf("GET /import missing expected file/folder pickers: %d", rec.Code)
	}

	// 17. Browser favicon endpoints
	if rec := doReq("GET", "/favicon.ico", nil, false); rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("GET /favicon.ico failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/static/favicon.png", nil, false); rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("GET /static/favicon.png failed: %d", rec.Code)
	}

	// 18. Samples Gallery + Dracula install
	if rec := doReq("GET", "/samples", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Carmilla") ||
		!strings.Contains(rec.Body.String(), "Macbeth") ||
		!strings.Contains(rec.Body.String(), "The Aeneid") ||
		!strings.Contains(rec.Body.String(), "The Gospel of Matthew") ||
		!strings.Contains(rec.Body.String(), "The Gift of the Magi") ||
		!strings.Contains(rec.Body.String(), "The Monkey’s Paw") {
		t.Fatalf("GET /samples missing expected catalog entries: %d", rec.Code)
	}
	if rec := doReq("POST", "/samples/dracula/install", nil, false); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/project" {
		t.Fatalf("POST /samples/dracula/install failed: %d", rec.Code)
	}

	// Verify Vim mode is disabled by default on scene editor
	if rec := doReq("GET", "/chapters/1/scenes/1", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `data-vim-mode="false"`) ||
		strings.Contains(rec.Body.String(), "data-vim-mode-badge") {
		t.Fatalf("expected Vim mode disabled by default: %d", rec.Code)
	}

	// 19. Dracula theme + Esperanto localization + optional Vim mode enabled + Support banner + Top-right Save Settings
	rec = doReq("POST", "/settings", url.Values{
		"locale":         {"eo"},
		"theme":          {"dracula"},
		"vimModeEnabled": {"on"},
	}, false)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /settings (eo/dracula/vim) failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/project", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `lang="eo" dir="ltr" data-theme="dracula"`) ||
		!strings.Contains(rec.Body.String(), "Ĉapitroj") ||
		!strings.Contains(rec.Body.String(), "Tekstaj signoj") ||
		!strings.Contains(rec.Body.String(), "https://paypal.me/HalMotley") ||
		!strings.Contains(rec.Body.String(), "https://bibisco.com") {
		t.Fatalf("Esperanto + Dracula + Support banner + Text Characters stats check failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/settings", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `form="settings-form"`) ||
		!strings.Contains(rec.Body.String(), "Konservi agordojn") ||
		!strings.Contains(rec.Body.String(), "Aspekto kaj lingvo") ||
		strings.Contains(rec.Body.String(), "ui.settings.") {
		t.Fatalf("Esperanto settings page failed or left untranslated keys: %d", rec.Code)
	}
	if rec := doReq("GET", "/chapters/1/scenes/1", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `data-vim-mode="true"`) ||
		!strings.Contains(rec.Body.String(), "-- NORMAL --") {
		t.Fatalf("expected Vim mode enabled after setting toggle: %d", rec.Code)
	}

	// 20. Kalīla wa-Dimna Arabic RTL sample + RTL UI languages (Arabic, Hebrew, Farsi) + Getting Started tutorial
	if rec := doReq("POST", "/samples/kalila/install", nil, false); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/project" {
		t.Fatalf("POST /samples/kalila/install failed: %d", rec.Code)
	}
	// Even with LTR UI (Esperanto), Arabic project editor must open with dir="rtl"
	if rec := doReq("GET", "/chapters/1/scenes/1", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `data-project-dir="rtl"`) ||
		!strings.Contains(rec.Body.String(), `dir="rtl"`) {
		t.Fatalf("Arabic project scene editor missing RTL direction: %d", rec.Code)
	}

	for _, rtlLoc := range []string{"ar", "he", "fa"} {
		_ = doReq("POST", "/settings", url.Values{"locale": {rtlLoc}, "theme": {"classic"}}, false)
		rec := doReq("GET", "/getting-started", nil, false)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `lang="`+rtlLoc+`" dir="rtl"`) {
			t.Fatalf("RTL UI (%s) failed on /getting-started: %d", rtlLoc, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "ui.guide.") || strings.Contains(rec.Body.String(), "ui.tour.") {
			t.Fatalf("RTL UI (%s) leaked raw i18n keys on /getting-started", rtlLoc)
		}
	}

	// 21. Verify ALL non-English UI locales apply universally on /settings (not falling back to English)
	for _, info := range i18n.UILocales {
		if info.Code == "en" || info.Code == "en-us" {
			continue
		}
		_ = doReq("POST", "/settings", url.Values{"locale": {info.Code}, "theme": {"classic"}}, false)
		rec := doReq("GET", "/settings", nil, false)
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, `lang="`+info.Code+`"`) {
			t.Fatalf("locale %s /settings failed: %d", info.Code, rec.Code)
		}
		if strings.Contains(body, "Save Settings") {
			t.Fatalf("locale %s leaked English 'Save Settings' on /settings", info.Code)
		}
		wantSave := srv.i18n.T(info.Code, "ui.settings.save")
		if !strings.Contains(body, wantSave) {
			t.Fatalf("locale %s /settings missing localized save button %q", info.Code, wantSave)
		}
	}
	_ = doReq("POST", "/settings", url.Values{"locale": {"en"}, "theme": {"classic"}}, false)

	// 22. Book of Esther Hebrew RTL sample + OCEAN Big Five + Location Live OOB Save + Writing Tips
	if rec := doReq("POST", "/samples/esther/install", nil, false); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/project" {
		t.Fatalf("POST /samples/esther/install failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/chapters/1/scenes/1", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `data-project-dir="rtl"`) {
		t.Fatalf("Esther Hebrew scene editor missing RTL direction: %d", rec.Code)
	}

	// OCEAN Big Five on Psychology interview page & HTMX save
	if rec := doReq("GET", "/characters/main/1/interview/psychology?q=62", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "OCEAN") ||
		!strings.Contains(rec.Body.String(), `name="openness"`) {
		t.Fatalf("Psychology interview page missing OCEAN controls/question: %d", rec.Code)
	}
	rec = doReq("POST", "/characters/main/1/ocean", url.Values{
		"openness":          {"82"},
		"conscientiousness": {"91"},
		"extraversion":      {"55"},
		"agreeableness":     {"79"},
		"neuroticism":       {"30"},
		"openness_note":     {"Strategic diplomat"},
	}, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "OCEAN") {
		t.Fatalf("POST /characters/main/1/ocean failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq("GET", "/characters/main/1", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Strategic diplomat") ||
		!strings.Contains(rec.Body.String(), "91%") {
		t.Fatalf("Main character detail missing saved OCEAN snapshot: %d", rec.Code)
	}

	// Location HTMX save with fine-grained attributes must live-update heading/title & persist all fields
	rec = doReq("POST", "/locations/1", url.Values{
		"location":         {"Throne Room"},
		"city":             {"Susa"},
		"state":            {"Elam"},
		"nation":           {"Persia"},
		"address":          {"1 Royal Courtyard"},
		"postal_code":      {"NW1 6XE"},
		"phone":            {"020 7946 0123"},
		"coordinates":      {"32.1890, 48.2436"},
		"what3words":       {"///filled.count.soap"},
		"building_purpose": {"Royal Palace"},
		"setting_type":     {"interior"},
		"html":             {"<p>Marble pillars and gold.</p>"},
		"status":           {"done"},
	}, true)
	if rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `id="location-heading" hx-swap-oob="true"`) ||
		!strings.Contains(rec.Body.String(), "Persia, Elam, Susa, Throne Room") ||
		!strings.Contains(rec.Header().Get("HX-Trigger"), "updateTitle") {
		t.Fatalf("Location HTMX save did not live-update heading/title: %d %s hdr=%s", rec.Code, rec.Body.String(), rec.Header().Get("HX-Trigger"))
	}

	// Create a nested Sub-location under Location 1 and verify hierarchy + fine-grained fields + red asterisk
	rec = doReq("POST", "/locations", url.Values{
		"parent_id":        {"1"},
		"location":         {"Inner Courtyard"},
		"building_purpose": {"Private Audience Hall"},
		"setting_type":     {"exterior"},
	}, false)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST sub-location failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/locations", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "sublocation-children") ||
		!strings.Contains(rec.Body.String(), "Inner Courtyard") ||
		!strings.Contains(rec.Body.String(), "020 7946 0123") ||
		!strings.Contains(rec.Body.String(), "google.com/maps/search") ||
		!strings.Contains(rec.Body.String(), "what3words.com/filled.count.soap") ||
		!strings.Contains(rec.Body.String(), `class="required-star"`) {
		t.Fatalf("GET /locations missing hierarchy/fine-grained fields/Maps/what3words/required-star: %d", rec.Code)
	}
	if rec := doReq("GET", "/locations/1", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Inner Courtyard") ||
		!strings.Contains(rec.Body.String(), "phone-helper-row") ||
		!strings.Contains(rec.Body.String(), "btn-gen-us-555") ||
		!strings.Contains(rec.Body.String(), "sel-gen-uk-drama") ||
		!strings.Contains(rec.Body.String(), "btn-open-gmaps") ||
		!strings.Contains(rec.Body.String(), "btn-open-w3w") {
		t.Fatalf("GET /locations/1 missing sub-locations or fine-grained helpers: %d", rec.Code)
	}

	// Food & Drink CRUD + HTMX live heading update + Explorer drawer
	if rec := doReq("GET", "/foods", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Hamantaschen") {
		t.Fatalf("GET /foods missing Esther Hamantaschen entry: %d", rec.Code)
	}
	rec = doReq("POST", "/foods", url.Values{
		"name":     {"Clemenza's Sunday Sauce"},
		"category": {"Main Dish"},
		"origin":   {"New York / Sicily"},
	}, false)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /foods failed: %d", rec.Code)
	}
	rec = doReq("POST", "/foods/1", url.Values{
		"name":               {"Purim Hamantaschen Deluxe"},
		"category":           {"Holiday & Ritual Food"},
		"origin":             {"Shushan"},
		"sensory_notes":      {"Crisp citrus butter dough"},
		"story_significance": {"Celebrates Purim reversal"},
		"recipe_notes":       {"Chill dough 20 min before baking"},
		"html":               {"<p>Classic triangular Purim pastry.</p>"},
		"status":             {"done"},
	}, true)
	if rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `id="food-heading" hx-swap-oob="true"`) ||
		!strings.Contains(rec.Body.String(), "Purim Hamantaschen Deluxe") {
		t.Fatalf("POST /foods/1 HTMX live update failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq("GET", "/explorer/food/1", nil, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Purim Hamantaschen Deluxe") {
		t.Fatalf("GET /explorer/food/1 failed: %d", rec.Code)
	}

	// Writing Tips page + Snowflake Method, Randy's blog, Food in Storytelling, Godfather cookbook, Spotify & Google Play
	if rec := doReq("GET", "/writing-tips", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Extra Credits") ||
		!strings.Contains(rec.Body.String(), "Hero’s Journey") ||
		!strings.Contains(rec.Body.String(), "Fool’s Journey") ||
		!strings.Contains(rec.Body.String(), "Aristotle") ||
		!strings.Contains(rec.Body.String(), "Save the Cat!") ||
		!strings.Contains(rec.Body.String(), "Snowflake Method") ||
		!strings.Contains(rec.Body.String(), "Randy Ingermanson") ||
		!strings.Contains(rec.Body.String(), "advancedfictionwriting.com/blog/") ||
		!strings.Contains(rec.Body.String(), "advancedfictionwriting.com/articles/snowflake-method/") ||
		!strings.Contains(rec.Body.String(), "seat-of-the-pants") ||
		!strings.Contains(rec.Body.String(), "Stephen King") ||
		!strings.Contains(rec.Body.String(), "Corleone Family Cookbook") ||
		!strings.Contains(rec.Body.String(), "Thomas C. Foster") ||
		!strings.Contains(rec.Body.String(), "Roland Barthes") ||
		!strings.Contains(rec.Body.String(), "Claude Lévi-Strauss") ||
		!strings.Contains(rec.Body.String(), "Mikhail Bakhtin") ||
		!strings.Contains(rec.Body.String(), "Hello Future Me") ||
		!strings.Contains(rec.Body.String(), "Aesop’s Fables") ||
		!strings.Contains(rec.Body.String(), "Faustian Bargain") ||
		!strings.Contains(rec.Body.String(), "Pride and Prejudice") ||
		!strings.Contains(rec.Body.String(), "Romancing the Beat") ||
		!strings.Contains(rec.Body.String(), "Philía") ||
		!strings.Contains(rec.Body.String(), "A Clockwork Orange Resucked") ||
		!strings.Contains(rec.Body.String(), "Brave New World") ||
		!strings.Contains(rec.Body.String(), "The Maze Runner") ||
		!strings.Contains(rec.Body.String(), "Divergent") ||
		!strings.Contains(rec.Body.String(), "The Hunger Games") ||
		!strings.Contains(rec.Body.String(), "Fight Club") ||
		!strings.Contains(rec.Body.String(), "Chuck Palahniuk") ||
		!strings.Contains(rec.Body.String(), "stc-hero-genre") ||
		!strings.Contains(rec.Body.String(), "stc-villain-genre") ||
		!strings.Contains(rec.Body.String(), "amazon.com") ||
		!strings.Contains(rec.Body.String(), "audible.com") ||
		!strings.Contains(rec.Body.String(), "open.spotify.com") ||
		!strings.Contains(rec.Body.String(), "play.google.com") ||
		!strings.Contains(rec.Body.String(), "i=digital-text") ||
		!strings.Contains(rec.Body.String(), "Verisimilitude") ||
		!strings.Contains(rec.Body.String(), "Infatuation") ||
		!strings.Contains(rec.Body.String(), "Hallmark Formula") ||
		!strings.Contains(rec.Body.String(), "Sneaky Pete") ||
		!strings.Contains(rec.Body.String(), "Elicitation") ||
		!strings.Contains(rec.Body.String(), "Cyber Kill Chain") ||
		!strings.Contains(rec.Body.String(), "MITRE ATT&amp;CK") ||
		!strings.Contains(rec.Body.String(), "Maslow’s Hierarchy of Needs") ||
		!strings.Contains(rec.Body.String(), "Self-Transcendence") ||
		!strings.Contains(rec.Body.String(), "Pyramid of Pain") ||
		!strings.Contains(rec.Body.String(), "Diamond Model of Intrusion Analysis") ||
		!strings.Contains(rec.Body.String(), "OWASP Top 10") ||
		!strings.Contains(rec.Body.String(), "Endpoint Hardening") ||
		!strings.Contains(rec.Body.String(), "OT &amp; IoT") ||
		!strings.Contains(rec.Body.String(), "APTs (Advanced Persistent Threats)") ||
		!strings.Contains(rec.Body.String(), "The Matrix Reloaded") ||
		!strings.Contains(rec.Body.String(), "Ocean’s 8") ||
		!strings.Contains(rec.Body.String(), "Kali Linux") ||
		!strings.Contains(rec.Body.String(), "Parrot OS") ||
		!strings.Contains(rec.Body.String(), "Hack The Box") ||
		!strings.Contains(rec.Body.String(), "TryHackMe") ||
		!strings.Contains(rec.Body.String(), "Ransomware") ||
		!strings.Contains(rec.Body.String(), "Trojan") ||
		!strings.Contains(rec.Body.String(), "Worm") ||
		!strings.Contains(rec.Body.String(), "nmap") ||
		!strings.Contains(rec.Body.String(), "Low-Tech Hacking") ||
		!strings.Contains(rec.Body.String(), "FM 21-76") ||
		!strings.Contains(rec.Body.String(), "New Testament") ||
		!strings.Contains(rec.Body.String(), "Simple Arithmetic") ||
		!strings.Contains(rec.Body.String(), "Screenplays") ||
		!strings.Contains(rec.Body.String(), "Teleplays") ||
		!strings.Contains(rec.Body.String(), "Visual Novels") ||
		!strings.Contains(rec.Body.String(), "Video Games") ||
		!strings.Contains(rec.Body.String(), "Esperanto") ||
		!strings.Contains(rec.Body.String(), "Interslavic") ||
		!strings.Contains(rec.Body.String(), "Nadsat") ||
		!strings.Contains(rec.Body.String(), "Klingon") ||
		!strings.Contains(rec.Body.String(), "Shavian") ||
		!strings.Contains(rec.Body.String(), "Deseret") ||
		!strings.Contains(rec.Body.String(), "Schadenfreude") ||
		!strings.Contains(rec.Body.String(), "Saudade") ||
		!strings.Contains(rec.Body.String(), "Writer’s Block") ||
		!strings.Contains(rec.Body.String(), "Writer’s Encyclopaedia") ||
		!strings.Contains(rec.Body.String(), `id="enc-search"`) ||
		!strings.Contains(rec.Body.String(), "Aladdin") ||
		!strings.Contains(rec.Body.String(), "Persona") ||
		!strings.Contains(rec.Body.String(), "Harry Potter") ||
		!strings.Contains(rec.Body.String(), "6 Stages of Grief") ||
		!strings.Contains(rec.Body.String(), "Rollo Tomassi") ||
		!strings.Contains(rec.Body.String(), "Salopgrad Oblast") ||
		!strings.Contains(rec.Body.String(), "Khrushchevkas") ||
		!strings.Contains(rec.Body.String(), "Russian Patronyms") ||
		!strings.Contains(rec.Body.String(), "Hanzi") ||
		!strings.Contains(rec.Body.String(), "Katakana") ||
		!strings.Contains(rec.Body.String(), "Typography &amp; Anachronisms") ||
		!strings.Contains(rec.Body.String(), "Rules for Radicals") ||
		!strings.Contains(rec.Body.String(), "Socratic Method") ||
		!strings.Contains(rec.Body.String(), "Talmud") ||
		!strings.Contains(rec.Body.String(), "Burden of Proof") ||
		!strings.Contains(rec.Body.String(), "George Bernard Shaw") ||
		!strings.Contains(rec.Body.String(), "Shinobi") ||
		!strings.Contains(rec.Body.String(), "Swiss Cheese Model") ||
		!strings.Contains(rec.Body.String(), "Qliphoth") ||
		!strings.Contains(rec.Body.String(), "1-Page Marketing Plan") ||
		!strings.Contains(rec.Body.String(), "Debunked VAK Myth") ||
		!strings.Contains(rec.Body.String(), "Texas Hold’em") ||
		!strings.Contains(rec.Body.String(), "Translation Equivalence") ||
		!strings.Contains(rec.Body.String(), "Spotify Codes") ||
		!strings.Contains(rec.Body.String(), "Pareto Principle") ||
		!strings.Contains(rec.Body.String(), "Price’s Law") ||
		!strings.Contains(rec.Body.String(), "Laffer Curve") ||
		!strings.Contains(rec.Body.String(), "Agile for Novelists") ||
		!strings.Contains(rec.Body.String(), "Uncanny Valley") ||
		!strings.Contains(rec.Body.String(), "Toponyms") ||
		!strings.Contains(rec.Body.String(), "Four Forces") ||
		!strings.Contains(rec.Body.String(), "Blue Team") ||
		!strings.Contains(rec.Body.String(), "DAD Triad") ||
		!strings.Contains(rec.Body.String(), "SIEM") ||
		!strings.Contains(rec.Body.String(), "XDR") ||
		!strings.Contains(rec.Body.String(), "Therac-25") ||
		!strings.Contains(rec.Body.String(), "Crown Jewels") ||
		!strings.Contains(rec.Body.String(), "Adobe InDesign") ||
		!strings.Contains(rec.Body.String(), "ArtCraft") ||
		!strings.Contains(rec.Body.String(), "EPUB 2.0.1") ||
		!strings.Contains(rec.Body.String(), "ACX") ||
		!strings.Contains(rec.Body.String(), "Sterile Cockpit") ||
		!strings.Contains(rec.Body.String(), "Crew Resource Management") ||
		!strings.Contains(rec.Body.String(), "V1") ||
		!strings.Contains(rec.Body.String(), "NTSB") ||
		!strings.Contains(rec.Body.String(), "AAIB") ||
		!strings.Contains(rec.Body.String(), "MH17") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="best_audible"`) ||
		!strings.Contains(rec.Body.String(), "Unreasonable Hospitality") ||
		!strings.Contains(rec.Body.String(), "Free Agent Lifestyle") ||
		!strings.Contains(rec.Body.String(), "Aaron Clarey") ||
		!strings.Contains(rec.Body.String(), "The One Hour Bible") ||
		!strings.Contains(rec.Body.String(), "David Kadavy") ||
		!strings.Contains(rec.Body.String(), "Groove Salad") ||
		!strings.Contains(rec.Body.String(), "GTA IV") ||
		!strings.Contains(rec.Body.String(), "Odysseus") ||
		!strings.Contains(rec.Body.String(), "Daniel H. Pink") ||
		!strings.Contains(rec.Body.String(), "The Puzzle of Motivation") ||
		!strings.Contains(rec.Body.String(), "Салопградская область") ||
		!strings.Contains(rec.Body.String(), "Shrewsbury") ||
		!strings.Contains(rec.Body.String(), "нет") ||
		!strings.Contains(rec.Body.String(), "AIN SOF AUR") ||
		!strings.Contains(rec.Body.String(), "Thaumiel") ||
		!strings.Contains(rec.Body.String(), "qabbalah-svg") ||
		!strings.Contains(rec.Body.String(), "Qliphoth World") ||
		!strings.Contains(rec.Body.String(), "BioShock Infinite") ||
		!strings.Contains(rec.Body.String(), "BioShock: Rapture") ||
		!strings.Contains(rec.Body.String(), "John Shirley") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="firearms"`) ||
		!strings.Contains(rec.Body.String(), "Nagant M1895") ||
		!strings.Contains(rec.Body.String(), "Muzzle Flash") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="chemistry"`) ||
		!strings.Contains(rec.Body.String(), "Periodic Table 101") ||
		!strings.Contains(rec.Body.String(), "Dmitri Mendeleev") ||
		!strings.Contains(rec.Body.String(), "Valence Shell") ||
		!strings.Contains(rec.Body.String(), "Electronegativity") ||
		!strings.Contains(rec.Body.String(), "Atomic Radius") ||
		!strings.Contains(rec.Body.String(), "Alkali Metals") ||
		!strings.Contains(rec.Body.String(), "Transition Metals") ||
		!strings.Contains(rec.Body.String(), "Noble Gases") ||
		!strings.Contains(rec.Body.String(), "Island of Stability") ||
		!strings.Contains(rec.Body.String(), "Cherenkov radiation") ||
		!strings.Contains(rec.Body.String(), "NFPA 704") ||
		!strings.Contains(rec.Body.String(), "Breaking Bad") ||
		!strings.Contains(rec.Body.String(), "Misuse of Drugs Act 1971") ||
		!strings.Contains(rec.Body.String(), "Controlled Substances Act") ||
		!strings.Contains(rec.Body.String(), "Sigmund Freud") ||
		!strings.Contains(rec.Body.String(), "Carl Gustav Jung") ||
		!strings.Contains(rec.Body.String(), "yourlogicalfallacyis.com") ||
		!strings.Contains(rec.Body.String(), "yourbias.is") ||
		!strings.Contains(rec.Body.String(), "Nudge Theory") ||
		!strings.Contains(rec.Body.String(), "The Paradox of Choice") ||
		!strings.Contains(rec.Body.String(), "Ship of Theseus") ||
		!strings.Contains(rec.Body.String(), "Locke’s Socks") ||
		!strings.Contains(rec.Body.String(), "Abilene Paradox") ||
		!strings.Contains(rec.Body.String(), "крови") ||
		!strings.Contains(rec.Body.String(), "ушанка") ||
		!strings.Contains(rec.Body.String(), "Tchotchke") ||
		!strings.Contains(rec.Body.String(), "Chekhov’s Gun") ||
		!strings.Contains(rec.Body.String(), "La noche oscura del alma") ||
		!strings.Contains(rec.Body.String(), "Bottle Fleece") ||
		!strings.Contains(rec.Body.String(), "The Cat in the Hat") ||
		!strings.Contains(rec.Body.String(), "Non Sequitur") ||
		!strings.Contains(rec.Body.String(), "Motte-and-Bailey") ||
		!strings.Contains(rec.Body.String(), "Normalcy Bias") ||
		!strings.Contains(rec.Body.String(), "Familiarity Bias") ||
		!strings.Contains(rec.Body.String(), "Mere-Exposure Effect") ||
		!strings.Contains(rec.Body.String(), "Devil’s Advocate") ||
		!strings.Contains(rec.Body.String(), "The Art of the Argument") ||
		!strings.Contains(rec.Body.String(), "Stefan Molyneux") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="crime"`) ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="nightlife"`) ||
		!strings.Contains(rec.Body.String(), "Dive Bars") ||
		!strings.Contains(rec.Body.String(), "Speakeasies") ||
		!strings.Contains(rec.Body.String(), "24-Hour Diners") ||
		!strings.Contains(rec.Body.String(), "Old Fashioned") ||
		!strings.Contains(rec.Body.String(), "Nighthawks") ||
		!strings.Contains(rec.Body.String(), "Snooker") ||
		!strings.Contains(rec.Body.String(), "Table Shuffleboard") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="alcohol"`) ||
		!strings.Contains(rec.Body.String(), "Mead") ||
		!strings.Contains(rec.Body.String(), "Off-Licence") ||
		!strings.Contains(rec.Body.String(), "Prohibition") ||
		!strings.Contains(rec.Body.String(), "Silver Service") ||
		!strings.Contains(rec.Body.String(), "Cereal Killer") ||
		!strings.Contains(rec.Body.String(), "Marco Pierre White") ||
		!strings.Contains(rec.Body.String(), "US Regional Cuisine") ||
		!strings.Contains(rec.Body.String(), "коммуналка") ||
		!strings.Contains(rec.Body.String(), "Twin Otter") ||
		!strings.Contains(rec.Body.String(), "Royal Flying Doctor Service") ||
		!strings.Contains(rec.Body.String(), "Beigel Bake") ||
		!strings.Contains(rec.Body.String(), "Lynchburg, Tennessee") ||
		!strings.Contains(rec.Body.String(), "Jack Daniel’s") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="politics"`) ||
		!strings.Contains(rec.Body.String(), "Oikophobia") ||
		!strings.Contains(rec.Body.String(), "Anarcho-Tyranny") ||
		!strings.Contains(rec.Body.String(), "The Decline of the West") ||
		!strings.Contains(rec.Body.String(), "The End of History") ||
		!strings.Contains(rec.Body.String(), "The Fourth Turning") ||
		!strings.Contains(rec.Body.String(), "The Conquest of Bread") ||
		!strings.Contains(rec.Body.String(), "Foundations of Geopolitics") ||
		!strings.Contains(rec.Body.String(), "Overton Window") ||
		!strings.Contains(rec.Body.String(), "First Past the Post") ||
		!strings.Contains(rec.Body.String(), "Sharia") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="cults_religion"`) ||
		!strings.Contains(rec.Body.String(), "BITE Model") ||
		!strings.Contains(rec.Body.String(), "Spear Phishing") ||
		!strings.Contains(rec.Body.String(), "Vishing") ||
		!strings.Contains(rec.Body.String(), "Smishing") ||
		!strings.Contains(rec.Body.String(), "The STALL Inspection Technique") ||
		!strings.Contains(rec.Body.String(), "News of the World") ||
		!strings.Contains(rec.Body.String(), "Notes on Nationalism") ||
		!strings.Contains(rec.Body.String(), "Lotus Eaters") ||
		!strings.Contains(rec.Body.String(), "The Thinkery") ||
		!strings.Contains(rec.Body.String(), "Critical Theory") ||
		!strings.Contains(rec.Body.String(), "Kyriarchy") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="osint"`) ||
		!strings.Contains(rec.Body.String(), "OSINT Framework") ||
		!strings.Contains(rec.Body.String(), "Bellingcat") ||
		!strings.Contains(rec.Body.String(), "Maltego") ||
		!strings.Contains(rec.Body.String(), "Shodan") ||
		!strings.Contains(rec.Body.String(), "Strava Heatmap") ||
		!strings.Contains(rec.Body.String(), "bell hooks") ||
		!strings.Contains(rec.Body.String(), "Anita Sarkeesian") ||
		!strings.Contains(rec.Body.String(), "James Burnham") ||
		!strings.Contains(rec.Body.String(), "The Managerial Revolution") ||
		!strings.Contains(rec.Body.String(), "Leviathan and Its Enemies") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="ip_copyright"`) ||
		!strings.Contains(rec.Body.String(), "Berne Convention") ||
		!strings.Contains(rec.Body.String(), "Freedom of Panorama") ||
		!strings.Contains(rec.Body.String(), "Creative Commons") ||
		!strings.Contains(rec.Body.String(), "Book of Common Prayer") ||
		!strings.Contains(rec.Body.String(), "Peter Pan") ||
		!strings.Contains(rec.Body.String(), "Agatha Christie") ||
		!strings.Contains(rec.Body.String(), "The Curious Incident of the Dog in the Night-Time") ||
		!strings.Contains(rec.Body.String(), "We Need to Talk About Kevin") ||
		!strings.Contains(rec.Body.String(), "Dan Brown") ||
		!strings.Contains(rec.Body.String(), "Four Corner Post") ||
		!strings.Contains(rec.Body.String(), "Finding the Four Corners First") ||
		!strings.Contains(rec.Body.String(), "Underwater Locator Beacon") ||
		!strings.Contains(rec.Body.String(), "90-Second") ||
		!strings.Contains(rec.Body.String(), "Hydroplaning") ||
		!strings.Contains(rec.Body.String(), "British Airtours 28M") ||
		!strings.Contains(rec.Body.String(), "USAir Flight 427") ||
		!strings.Contains(rec.Body.String(), "Greg Feith") ||
		!strings.Contains(rec.Body.String(), "John Cox") ||
		!strings.Contains(rec.Body.String(), "Air Crash Investigation") ||
		!strings.Contains(rec.Body.String(), "Seconds from Disaster") ||
		!strings.Contains(rec.Body.String(), "Air Crash Confidential") ||
		!strings.Contains(rec.Body.String(), "CFIT") ||
		!strings.Contains(rec.Body.String(), "Spatial Disorientation") ||
		!strings.Contains(rec.Body.String(), "Eastern Air Lines 401") ||
		!strings.Contains(rec.Body.String(), "ITIL 4 / ITIL v5 Seven Guiding Principles") ||
		!strings.Contains(rec.Body.String(), "Margaret Atwood") ||
		!strings.Contains(rec.Body.String(), "Writing Fiction For Dummies") ||
		!strings.Contains(rec.Body.String(), "Philip Pullman") ||
		!strings.Contains(rec.Body.String(), "Erich Auerbach") ||
		!strings.Contains(rec.Body.String(), "Peter Turchin") ||
		!strings.Contains(rec.Body.String(), "Cliodynamics") ||
		!strings.Contains(rec.Body.String(), "Elite Overproduction") ||
		!strings.Contains(rec.Body.String(), "Atlas Shrugged") ||
		!strings.Contains(rec.Body.String(), "Galt’s Gulch") ||
		!strings.Contains(rec.Body.String(), "Rearden Metal") ||
		!strings.Contains(rec.Body.String(), "Circumstellar Habitable Zone") ||
		!strings.Contains(rec.Body.String(), "Goldilocks Zone") ||
		!strings.Contains(rec.Body.String(), "Iceberg Principle") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="noir"`) ||
		!strings.Contains(rec.Body.String(), "Nino Frank") ||
		!strings.Contains(rec.Body.String(), "Raymond Chandler") ||
		!strings.Contains(rec.Body.String(), "Dashiell Hammett") ||
		!strings.Contains(rec.Body.String(), "Nordic Noir") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="postapoc"`) ||
		!strings.Contains(rec.Body.String(), "Becquerel (Bq)") ||
		!strings.Contains(rec.Body.String(), "Sievert (Sv)") ||
		!strings.Contains(rec.Body.String(), "Geiger-Müller") ||
		!strings.Contains(rec.Body.String(), "Metro 2033") ||
		!strings.Contains(rec.Body.String(), "Dmitry Glukhovsky") ||
		!strings.Contains(rec.Body.String(), "Ophiocordyceps unilateralis") ||
		!strings.Contains(rec.Body.String(), "Ampulex compressa") ||
		!strings.Contains(rec.Body.String(), "Leucochloridium paradoxum") ||
		!strings.Contains(rec.Body.String(), "Toxoplasma gondii") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="hiring_work"`) ||
		!strings.Contains(rec.Body.String(), "Applicant Tracking Systems") ||
		!strings.Contains(rec.Body.String(), "IR35") ||
		!strings.Contains(rec.Body.String(), "At-Will Employment") ||
		!strings.Contains(rec.Body.String(), "Garden Leave") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="prose_craft"`) ||
		!strings.Contains(rec.Body.String(), "Elmore Leonard") ||
		!strings.Contains(rec.Body.String(), "The Story Grid") ||
		!strings.Contains(rec.Body.String(), "Foolscap Global Story Grid") ||
		!strings.Contains(rec.Body.String(), "Rick Wood") ||
		!strings.Contains(rec.Body.String(), "Shelley Weiner") ||
		!strings.Contains(rec.Body.String(), "The Pope in the Pool") ||
		!strings.Contains(rec.Body.String(), "Parody vs. Pastiche") ||
		!strings.Contains(rec.Body.String(), "Asimov’s Laws of Robotics") ||
		!strings.Contains(rec.Body.String(), "Turing Test") ||
		!strings.Contains(rec.Body.String(), "Paperclip Maximiser") ||
		!strings.Contains(rec.Body.String(), "Sir John Bagot Glubb") ||
		!strings.Contains(rec.Body.String(), "The Fate of Empires") ||
		!strings.Contains(rec.Body.String(), "Великобритания") ||
		!strings.Contains(rec.Body.String(), "гопник") ||
		!strings.Contains(rec.Body.String(), "блины") ||
		!strings.Contains(rec.Body.String(), "Спартак") ||
		!strings.Contains(rec.Body.String(), "пидор") ||
		!strings.Contains(rec.Body.String(), "дедушка") ||
		!strings.Contains(rec.Body.String(), "Novhaveno") ||
		!strings.Contains(rec.Body.String(), "Eastern Orthodoxy") ||
		!strings.Contains(rec.Body.String(), "The writing is on the wall") ||
		!strings.Contains(rec.Body.String(), "God be with ye") ||
		!strings.Contains(rec.Body.String(), "break bread") ||
		!strings.Contains(rec.Body.String(), "Paul Couchman") ||
		!strings.Contains(rec.Body.String(), "The Regency Chef") ||
		!strings.Contains(rec.Body.String(), "TCAS") ||
		!strings.Contains(rec.Body.String(), "Überlingen") ||
		!strings.Contains(rec.Body.String(), "Ebookbuild Studio") ||
		!strings.Contains(rec.Body.String(), "The Elements of Style") ||
		!strings.Contains(rec.Body.String(), "Stanley Fish") ||
		!strings.Contains(rec.Body.String(), "Constance Hale") ||
		!strings.Contains(rec.Body.String(), "Dreyer’s English") ||
		!strings.Contains(rec.Body.String(), "Verlyn Klinkenborg") ||
		!strings.Contains(rec.Body.String(), "Lynne Truss") ||
		!strings.Contains(rec.Body.String(), "Elizabeth Benedict") ||
		!strings.Contains(rec.Body.String(), "Joseph M. Williams") ||
		!strings.Contains(rec.Body.String(), "John Gardner") ||
		!strings.Contains(rec.Body.String(), "Samuel R. Delany") ||
		!strings.Contains(rec.Body.String(), "Penguin Guide to Punctuation") ||
		!strings.Contains(rec.Body.String(), "actually disliked the 2003 Mike Myers film") ||
		!strings.Contains(rec.Body.String(), "Philistine") ||
		!strings.Contains(rec.Body.String(), "Shibboleth") ||
		!strings.Contains(rec.Body.String(), "Go the extra mile") ||
		!strings.Contains(rec.Body.String(), "Writing Craft &amp; Storytelling") ||
		!strings.Contains(rec.Body.String(), "Fifty Shades of Grey") ||
		!strings.Contains(rec.Body.String(), "Bulwer-Lytton") ||
		!strings.Contains(rec.Body.String(), "I did it thirty-five minutes ago") ||
		!strings.Contains(rec.Body.String(), "Allegory of the Cave") ||
		!strings.Contains(rec.Body.String(), "Telos") ||
		!strings.Contains(rec.Body.String(), "Eudaimonia") ||
		!strings.Contains(rec.Body.String(), "Phronesis") ||
		!strings.Contains(rec.Body.String(), "Ubuntu") ||
		!strings.Contains(rec.Body.String(), "Ibn Sina") ||
		!strings.Contains(rec.Body.String(), "Occam’s Razor") ||
		!strings.Contains(rec.Body.String(), "George Boole") ||
		!strings.Contains(rec.Body.String(), "Bertrand Russell") ||
		!strings.Contains(rec.Body.String(), "тельняшка") ||
		!strings.Contains(rec.Body.String(), "Cognitive Dissonance") ||
		!strings.Contains(rec.Body.String(), "Antony Flew") ||
		!strings.Contains(rec.Body.String(), "yourlogicalfallacyis.com/no-true-scotsman") ||
		!strings.Contains(rec.Body.String(), "yourlogicalfallacyis.com/burden-of-proof") ||
		!strings.Contains(rec.Body.String(), "yourbias.is/confirmation-bias") ||
		!strings.Contains(rec.Body.String(), "yourbias.is/the-framing-effect") ||
		!strings.Contains(rec.Body.String(), "Dunbar’s Number") ||
		!strings.Contains(rec.Body.String(), "Zipf’s Law") ||
		!strings.Contains(rec.Body.String(), "Benford’s Law") ||
		!strings.Contains(rec.Body.String(), "Golden Ratio") ||
		!strings.Contains(rec.Body.String(), "Silver Ratio") ||
		!strings.Contains(rec.Body.String(), "ISO 216 Paper Sizes") ||
		!strings.Contains(rec.Body.String(), "Lichtenberg Ratio") ||
		!strings.Contains(rec.Body.String(), "Euler’s Identity") ||
		!strings.Contains(rec.Body.String(), "Fine-Structure Constant") ||
		!strings.Contains(rec.Body.String(), "Nuclear Magic Numbers") ||
		!strings.Contains(rec.Body.String(), `data-tips-panel="bureaucracy"`) ||
		!strings.Contains(rec.Body.String(), "Parkinson’s Law") ||
		!strings.Contains(rec.Body.String(), "The Peter Principle") ||
		!strings.Contains(rec.Body.String(), "Pournelle’s Iron Law of Bureaucracy") ||
		!strings.Contains(rec.Body.String(), "Goodhart’s Law") ||
		!strings.Contains(rec.Body.String(), "Enshittification") ||
		!strings.Contains(rec.Body.String(), "Seeing Like a State") ||
		!strings.Contains(rec.Body.String(), "Bullshit Jobs") ||
		!strings.Contains(rec.Body.String(), "The Mythical Man-Month") ||
		!strings.Contains(rec.Body.String(), "Max Weber") ||
		!strings.Contains(rec.Body.String(), "Tarot Story-Situation Oracle") {
		t.Fatalf("GET /writing-tips missing expected craft sections/attributions/store links: %d", rec.Code)
	}
	if rec := doReq("GET", "/encyclopaedia", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Writer’s Encyclopaedia") {
		t.Fatalf("GET /encyclopaedia alias failed: %d", rec.Code)
	}
	if rec := doReq("GET", "/start", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Create a New Project") {
		t.Fatalf("GET /start missing capitalised Create a New Project: %d", rec.Code)
	}
	if rec := doReq("GET", "/foods/1", nil, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `form="food-edit-form"`) ||
		!strings.Contains(rec.Body.String(), `class="field-help"`) ||
		!strings.Contains(rec.Body.String(), "🗑️") {
		t.Fatalf("GET /foods/1 missing top Save button, help tooltips, or Delete icon: %d", rec.Code)
	}
	if rec := doReq("GET", "/locations/1", nil, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `class="field-help"`) ||
		!strings.Contains(rec.Body.String(), "ZIP Code") ||
		!strings.Contains(rec.Body.String(), "3 m × 3 m squares") {
		t.Fatalf("GET /locations/1 missing inline (?) field help tooltips: %d", rec.Code)
	}
	// Sections Manager workflow + Ebookbuild Studio promo on Export
	if rec := doReq("POST", "/sections", url.Values{
		"title":       {"Part I: The Awakening"},
		"subtitle":    {"Winter 1831"},
		"description": {"Opening arc"},
	}, false); rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /sections expected 303, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq("POST", "/chapters/1/section", url.Values{
		"section_id": {"1"},
		"redirect":   {"sections"},
	}, false); rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /chapters/1/section expected 303, got %d", rec.Code)
	}
	if rec := doReq("GET", "/sections", nil, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Part I: The Awakening") ||
		!strings.Contains(rec.Body.String(), "Winter 1831") {
		t.Fatalf("GET /sections missing created section: %d", rec.Code)
	}
	if rec := doReq("GET", "/chapters", nil, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Part I: The Awakening") {
		t.Fatalf("GET /chapters missing section badge: %d", rec.Code)
	}
	if rec := doReq("GET", "/export", nil, true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Ebookbuild Studio") {
		t.Fatalf("GET /export missing Ebookbuild Studio promotion: %d", rec.Code)
	}
	if rec := doReq("GET", "/settings", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `value="solarized-light"`) ||
		!strings.Contains(rec.Body.String(), `value="solarized-dark"`) ||
		!strings.Contains(rec.Body.String(), `value="courier-prime"`) ||
		!strings.Contains(rec.Body.String(), `value="literata"`) ||
		!strings.Contains(rec.Body.String(), `value="ubuntu"`) ||
		!strings.Contains(rec.Body.String(), `value="source-serif-4"`) ||
		!strings.Contains(rec.Body.String(), `value="cascadia-mono"`) ||
		!strings.Contains(rec.Body.String(), `(macOS system font)`) ||
		!strings.Contains(rec.Body.String(), `id="settings-font-preview"`) {
		t.Fatalf("GET /settings missing Solarized themes or expanded font options: %d", rec.Code)
	}
	for _, fontPath := range []string{
		"/static/fonts/Literata-Regular-latin.woff2",
		"/static/fonts/CourierPrime-Regular-latin.woff2",
		"/static/fonts/Ubuntu-Regular-latin.woff2",
		"/static/fonts/SourceSerif4-Regular-latin.woff2",
		"/static/fonts/Garamontio-Regular-latin.woff2",
		"/static/fonts/Andika-Regular-latin.woff2",
		"/static/fonts/CascadiaMono-Regular-latin.woff2",
		"/static/fonts/Roboto-Regular-latin.woff2",
	} {
		if rec := doReq("GET", fontPath, nil, false); rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "wOF2") {
			t.Fatalf("GET %s failed or invalid WOFF2: %d", fontPath, rec.Code)
		}
	}
	if rec := doReq("GET", "/static/css/bibisgo.css", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), ".tips-panel.hidden") ||
		!strings.Contains(rec.Body.String(), `html[data-theme="solarized-light"]`) ||
		!strings.Contains(rec.Body.String(), `html[data-theme="solarized-dark"]`) ||
		!strings.Contains(rec.Body.String(), ".editor-font-courier-prime") ||
		!strings.Contains(rec.Body.String(), ".editor-font-literata") ||
		!strings.Contains(rec.Body.String(), ".editor-font-ubuntu") {
		t.Fatalf("GET /static/css/bibisgo.css missing Solarized theme or font rules: %d", rec.Code)
	}
	if rec := doReq("GET", "/static/js/writing_tips.js", nil, false); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "The Fool") ||
		!strings.Contains(rec.Body.String(), "initStcPerspectiveBuilder") {
		t.Fatalf("GET /static/js/writing_tips.js failed: %d", rec.Code)
	}
}
