package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"bibisgo/frontend"
	"bibisgo/internal/config"
	"bibisgo/internal/i18n"
	"bibisgo/internal/model"
	"bibisgo/internal/service"
	"bibisgo/internal/spellcheck"
	"bibisgo/internal/textutil"
)

// Server serves the complete Bibis-go HTMX UI, static assets, media streaming, and JSON endpoints
// directly inside Wails v2's AssetServer (zero Node/npm, zero open network ports required).
type Server struct {
	mgr       *service.Manager
	i18n      *i18n.Bundle
	spell     *spellcheck.Checker
	mux       *http.ServeMux
	pages     map[string]*template.Template
	partials  *template.Template
	staticSrv http.Handler
}

// ViewData is the shared page/partial envelope passed to Go html/template.
type ViewData struct {
	PageTitle     string
	ActiveNav     string
	Locale        string
	UIDir         string
	ProjectDir    string
	Theme         string
	Zoom          string
	EditorFont    string
	EditorSize    string
	LineSpacing   string
	ParaSpacing   string
	IndentPara    bool
	AutoSave      bool
	SpellCheck    bool
	AutoCap       bool
	VimMode       bool
	WordCountMode string
	AppVersion    string
	Project       *model.ProjectMeta
	ProjectID     string
	Flash         string
	ErrorMsg      string
	Data          any
}

func NewServer(mgr *service.Manager, bundle *i18n.Bundle, checker *spellcheck.Checker) (*Server, error) {
	s := &Server{
		mgr:   mgr,
		i18n:  bundle,
		spell: checker,
		mux:   http.NewServeMux(),
		pages: make(map[string]*template.Template),
	}

	staticSub, err := fs.Sub(frontend.StaticFS, "static")
	if err != nil {
		return nil, err
	}
	s.staticSrv = http.StripPrefix("/static/", http.FileServer(http.FS(staticSub)))

	if err := s.parseTemplates(); err != nil {
		return nil, err
	}
	s.registerRoutes()
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) parseTemplates() error {
	funcMap := template.FuncMap{
		"dict": func(values ...any) map[string]any {
			m := make(map[string]any, len(values)/2)
			for i := 0; i+1 < len(values); i += 2 {
				if k, ok := values[i].(string); ok {
					m[k] = values[i+1]
				}
			}
			return m
		},
		"t": func(locale, key string) string {
			if s.i18n == nil {
				return key
			}
			return s.i18n.T(locale, key)
		},
		"add":      func(a, b int) int { return a + b },
		"sub":      func(a, b int) int { return a - b },
		"pct":      func(v float64) string { return fmt.Sprintf("%.1f%%", v) },
		"toQuill":  func(h string) string { return textutil.ToQuillHTML(h) },
		"safeHTML": func(h string) template.HTML { return template.HTML(h) },
		"plainExcerpt": func(h string, max int) string {
			p := textutil.StripHTMLToPlainText(h)
			r := []rune(p)
			if len(r) <= max {
				return p
			}
			return string(r[:max]) + "…"
		},
		"statusClass": func(st string) string {
			switch st {
			case model.StatusDone:
				return "badge-done"
			case model.StatusToComplete:
				return "badge-tocomplete"
			default:
				return "badge-todo"
			}
		},
		"statusLabel": func(locale, st string) string {
			switch st {
			case model.StatusDone:
				return s.i18n.T(locale, "tag.bibiscothumbnail.taskstatus.completed.description")
			case model.StatusToComplete:
				return s.i18n.T(locale, "tag.bibiscothumbnail.taskstatus.tocomplete.description")
			default:
				return s.i18n.T(locale, "tag.bibiscothumbnail.taskstatus.todo.description")
			}
		},
		"hasInt64": func(list []int64, target int64) bool {
			for _, v := range list {
				if v == target {
					return true
				}
			}
			return false
		},
		"hasCharRef": func(list []model.CharacterRef, kind string, id int64) bool {
			for _, r := range list {
				if r.Kind == kind && r.ID == id {
					return true
				}
			}
			return false
		},
		"derefInt64": func(p *int64) int64 {
			if p == nil {
				return 0
			}
			return *p
		},
		"jsonVal": func(v any) template.JS {
			b, _ := json.Marshal(v)
			return template.JS(b)
		},
		"seq": func(n int) []int {
			out := make([]int, n)
			for i := range out {
				out[i] = i
			}
			return out
		},
		"qKey": func(section string, idx int) string {
			return fmt.Sprintf("characterInfo_question_%s_%d", section, idx)
		},
		"sectionTitleKey": func(section string) string {
			switch section {
			case "personaldata":
				return "common_personaldata"
			case "physionomy":
				return "common_physionomy"
			case "behaviors":
				return "common_behaviors"
			case "sociology":
				return "common_sociology"
			case "psychology":
				return "common_psychology"
			case "ideas":
				return "common_ideas"
			case "lifebeforestorybeginning":
				return "common_characters_lifebeforestorybeginning"
			case "conflict":
				return "common_characters_conflict"
			case "evolutionduringthestory":
				return "common_characters_evolutionduringthestory"
			default:
				return section
			}
		},
		"povLabel": func(locale, pov string) string {
			switch pov {
			case "1stOnMajor":
				return s.i18n.T(locale, "common_pointOfView_1stOnMajor")
			case "1stOnMinor":
				return s.i18n.T(locale, "common_pointOfView_1stOnMinor")
			case "3rdLimited":
				return s.i18n.T(locale, "common_pointOfView_3rdLimited")
			case "3rdOmniscient":
				return s.i18n.T(locale, "common_pointOfView_3rdOmniscient")
			case "3rdObjective":
				return s.i18n.T(locale, "common_pointOfView_3rdObjective")
			case "2nd":
				return s.i18n.T(locale, "common_pointOfView_2nd")
			default:
				return pov
			}
		},
		"upper": strings.ToUpper,
		"title": capitalizeFirst,
		"dir":   i18n.Direction,
		"isRTL": i18n.IsRTL,
		"archTitle": func(locale, archType string) string {
			switch strings.ToLower(archType) {
			case "premise":
				return s.i18n.T(locale, "common_premise")
			case "fabula":
				return s.i18n.T(locale, "common_fabula")
			case "setting":
				return s.i18n.T(locale, "common_setting")
			default:
				return capitalizeFirst(archType)
			}
		},
	}

	// Parse shared partials
	partialFiles, err := fs.Glob(frontend.TemplatesFS, "templates/partials/*.html")
	if err != nil {
		return err
	}
	baseFiles := append([]string{"templates/layouts/base.html"}, partialFiles...)

	partialsTmpl, err := template.New("partials").Funcs(funcMap).ParseFS(frontend.TemplatesFS, partialFiles...)
	if err != nil {
		return fmt.Errorf("parse partials: %w", err)
	}
	s.partials = partialsTmpl

	pageFiles, err := fs.Glob(frontend.TemplatesFS, "templates/pages/*.html")
	if err != nil {
		return err
	}
	for _, pf := range pageFiles {
		name := strings.TrimSuffix(strings.TrimPrefix(pf, "templates/pages/"), ".html")
		files := append(append([]string(nil), baseFiles...), pf)
		tmpl, err := template.New("base.html").Funcs(funcMap).ParseFS(frontend.TemplatesFS, files...)
		if err != nil {
			return fmt.Errorf("parse page %s: %w", name, err)
		}
		s.pages[name] = tmpl
	}
	return nil
}

func (s *Server) registerRoutes() {
	// Static assets & browser favicon
	s.mux.Handle("GET /static/", s.staticSrv)
	s.mux.HandleFunc("GET /favicon.ico", s.handleFavicon)

	// Entry & Project Lifecycle
	s.mux.HandleFunc("GET /", s.handleRoot)
	s.mux.HandleFunc("GET /welcome", s.handleWelcome)
	s.mux.HandleFunc("POST /welcome", s.handleWelcomeSubmit)
	s.mux.HandleFunc("GET /start", s.handleStart)
	s.mux.HandleFunc("GET /samples", s.handleSamplesPage)
	s.mux.HandleFunc("POST /samples/{id}/install", s.handleSampleInstall)
	s.mux.HandleFunc("GET /projects/new", s.handleProjectCreatePage)
	s.mux.HandleFunc("POST /projects", s.handleProjectCreate)
	s.mux.HandleFunc("POST /projects/sample/bartleby", s.handleInstallBartlebySample)
	s.mux.HandleFunc("POST /projects/{id}/open", s.handleProjectOpen)
	s.mux.HandleFunc("POST /projects/{id}/delete", s.handleProjectDelete)
	s.mux.HandleFunc("POST /projects/close", s.handleProjectClose)
	s.mux.HandleFunc("GET /project", s.handleProjectHome)
	s.mux.HandleFunc("POST /project/meta", s.handleProjectUpdateMeta)
	s.mux.HandleFunc("GET /settings", s.handleSettingsPage)
	s.mux.HandleFunc("POST /settings", s.handleSettingsSave)
	s.mux.HandleFunc("GET /getting-started", s.handleGettingStartedPage)
	s.mux.HandleFunc("GET /writing-tips", s.handleWritingTipsPage)
	s.mux.HandleFunc("GET /encyclopaedia", s.handleWritingTipsPage)
	s.mux.HandleFunc("GET /encyclopedia", s.handleWritingTipsPage)
	s.mux.HandleFunc("GET /info", s.handleInfoPage)

	// Architecture & Strands
	s.mux.HandleFunc("GET /architecture", s.handleArchitectureList)
	s.mux.HandleFunc("GET /architecture/{type}", s.handleArchitectureEdit)
	s.mux.HandleFunc("POST /architecture/{type}", s.handleArchitectureSave)
	s.mux.HandleFunc("POST /strands", s.handleStrandCreate)
	s.mux.HandleFunc("GET /strands/{id}", s.handleStrandEdit)
	s.mux.HandleFunc("POST /strands/{id}", s.handleStrandSave)
	s.mux.HandleFunc("POST /strands/{id}/delete", s.handleStrandDelete)
	s.mux.HandleFunc("POST /strands/reorder", s.handleStrandReorder)

	// Sections (Parts / Acts / Books)
	s.mux.HandleFunc("GET /sections", s.handleSectionsList)
	s.mux.HandleFunc("POST /sections", s.handleSectionCreate)
	s.mux.HandleFunc("POST /sections/reorder", s.handleSectionReorder)
	s.mux.HandleFunc("POST /sections/{id}", s.handleSectionUpdate)
	s.mux.HandleFunc("POST /sections/{id}/delete", s.handleSectionDelete)

	// Chapters & Scenes
	s.mux.HandleFunc("GET /chapters", s.handleChaptersList)
	s.mux.HandleFunc("POST /chapters", s.handleChapterCreate)
	s.mux.HandleFunc("POST /chapters/reorder", s.handleChapterReorder)
	s.mux.HandleFunc("GET /chapters/{id}", s.handleChapterDetail)
	s.mux.HandleFunc("POST /chapters/{id}/rename", s.handleChapterRename)
	s.mux.HandleFunc("POST /chapters/{id}/section", s.handleChapterSetSection)
	s.mux.HandleFunc("POST /chapters/{id}/delete", s.handleChapterDelete)
	s.mux.HandleFunc("GET /chapters/{id}/reason", s.handleChapterReasonEdit)
	s.mux.HandleFunc("POST /chapters/{id}/reason", s.handleChapterReasonSave)
	s.mux.HandleFunc("GET /chapters/{id}/notes", s.handleChapterNotesEdit)
	s.mux.HandleFunc("POST /chapters/{id}/notes", s.handleChapterNotesSave)

	s.mux.HandleFunc("POST /chapters/{id}/scenes", s.handleSceneCreate)
	s.mux.HandleFunc("POST /chapters/{id}/scenes/reorder", s.handleSceneReorder)
	s.mux.HandleFunc("GET /chapters/{chapterId}/scenes/{sceneId}", s.handleSceneEdit)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}", s.handleSceneSave)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}/rename", s.handleSceneRename)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}/delete", s.handleSceneDelete)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}/revisions", s.handleSceneRevisionCreate)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}/revisions/switch", s.handleSceneRevisionSwitch)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}/revisions/delete", s.handleSceneRevisionDelete)
	s.mux.HandleFunc("GET /chapters/{chapterId}/scenes/{sceneId}/tags", s.handleSceneTagsPage)
	s.mux.HandleFunc("POST /chapters/{chapterId}/scenes/{sceneId}/tags", s.handleSceneTagsSave)

	// Characters
	s.mux.HandleFunc("GET /characters", s.handleCharactersList)
	s.mux.HandleFunc("POST /characters/main", s.handleMainCharCreate)
	s.mux.HandleFunc("POST /characters/main/reorder", s.handleMainCharReorder)
	s.mux.HandleFunc("GET /characters/main/{id}", s.handleMainCharDetail)
	s.mux.HandleFunc("POST /characters/main/{id}/rename", s.handleMainCharRename)
	s.mux.HandleFunc("POST /characters/main/{id}/delete", s.handleMainCharDelete)
	s.mux.HandleFunc("GET /characters/main/{id}/interview/{section}", s.handleMainCharInterviewPage)
	s.mux.HandleFunc("POST /characters/main/{id}/interview/{section}/answer", s.handleMainCharInterviewAnswerSave)
	s.mux.HandleFunc("POST /characters/main/{id}/interview/{section}/freetext", s.handleMainCharInterviewFreeTextSave)
	s.mux.HandleFunc("POST /characters/main/{id}/interview/{section}/toggle", s.handleMainCharInterviewToggle)
	s.mux.HandleFunc("GET /characters/main/{id}/section/{section}", s.handleMainCharNarrativePage)
	s.mux.HandleFunc("POST /characters/main/{id}/section/{section}", s.handleMainCharNarrativeSave)
	s.mux.HandleFunc("POST /characters/main/{id}/ocean", s.handleMainCharOceanSave)

	s.mux.HandleFunc("POST /characters/secondary", s.handleSecCharCreate)
	s.mux.HandleFunc("POST /characters/secondary/reorder", s.handleSecCharReorder)
	s.mux.HandleFunc("GET /characters/secondary/{id}", s.handleSecCharEdit)
	s.mux.HandleFunc("POST /characters/secondary/{id}", s.handleSecCharSave)
	s.mux.HandleFunc("POST /characters/secondary/{id}/delete", s.handleSecCharDelete)

	// Locations
	s.mux.HandleFunc("GET /locations", s.handleLocationsList)
	s.mux.HandleFunc("POST /locations", s.handleLocationCreate)
	s.mux.HandleFunc("POST /locations/reorder", s.handleLocationReorder)
	s.mux.HandleFunc("GET /locations/{id}", s.handleLocationEdit)
	s.mux.HandleFunc("POST /locations/{id}", s.handleLocationSave)
	s.mux.HandleFunc("POST /locations/{id}/delete", s.handleLocationDelete)

	// Food & Drink (Worldbuilding)
	s.mux.HandleFunc("GET /foods", s.handleFoodsList)
	s.mux.HandleFunc("POST /foods", s.handleFoodCreate)
	s.mux.HandleFunc("POST /foods/reorder", s.handleFoodReorder)
	s.mux.HandleFunc("GET /foods/{id}", s.handleFoodEdit)
	s.mux.HandleFunc("POST /foods/{id}", s.handleFoodSave)
	s.mux.HandleFunc("POST /foods/{id}/delete", s.handleFoodDelete)

	// Entity Images & Media Streaming
	s.mux.HandleFunc("GET /projects/{projectId}/images/{filename}", s.handleServeProjectImage)
	s.mux.HandleFunc("GET /images/{entityType}/{entityId}", s.handleEntityImagesPage)
	s.mux.HandleFunc("POST /images/{entityType}/{entityId}/add", s.handleEntityImageAdd)
	s.mux.HandleFunc("POST /images/{entityType}/{entityId}/profile", s.handleEntityImageSetProfile)
	s.mux.HandleFunc("POST /images/{entityType}/{entityId}/delete", s.handleEntityImageDelete)

	// Project Explorer (split-pane reference drawer)
	s.mux.HandleFunc("GET /explorer", s.handleExplorerMenu)
	s.mux.HandleFunc("GET /explorer/{type}/{id}", s.handleExplorerItem)

	// Analysis, Regex Search & Replace, Spellcheck
	s.mux.HandleFunc("GET /analysis", s.handleAnalysisPage)
	s.mux.HandleFunc("GET /search", s.handleSearchPage)
	s.mux.HandleFunc("POST /search/run", s.handleSearchRun)
	s.mux.HandleFunc("POST /search/replace", s.handleSearchReplace)
	s.mux.HandleFunc("GET /regex-guide", s.handleRegexGuide)
	s.mux.HandleFunc("POST /api/spellcheck/suggest", s.handleSpellcheckSuggest)
	s.mux.HandleFunc("POST /api/spellcheck/add-word", s.handleSpellcheckAddWord)

	// Importers & Exporters
	s.mux.HandleFunc("GET /import", s.handleImportPage)
	s.mux.HandleFunc("POST /import/bibisco2", s.handleImportBibisco2)
	s.mux.HandleFunc("POST /import/scrivener/preview", s.handleImportScrivenerPreview)
	s.mux.HandleFunc("POST /import/scrivener/commit", s.handleImportScrivenerCommit)
	s.mux.HandleFunc("POST /import/document/preview", s.handleImportDocumentPreview)
	s.mux.HandleFunc("POST /import/document/commit", s.handleImportDocumentCommit)

	s.mux.HandleFunc("GET /export", s.handleExportPage)
	s.mux.HandleFunc("POST /export/run", s.handleExportRun)
	s.mux.HandleFunc("POST /backup/now", s.handleBackupNow)
}

func (s *Server) buildViewData(ctx context.Context, title, activeNav string, data any) ViewData {
	props, _ := s.mgr.Global().GetAllProperties(ctx)
	loc := orDefault(props["locale"], "en")
	uiDir := i18n.Direction(loc)
	vd := ViewData{
		PageTitle:     title,
		ActiveNav:     activeNav,
		Locale:        loc,
		UIDir:         uiDir,
		ProjectDir:    uiDir,
		Theme:         orDefault(props["theme"], "classic"),
		Zoom:          orDefault(props["zoomLevel"], "100"),
		EditorFont:    orDefault(props["font"], "garamond"),
		EditorSize:    orDefault(props["font-size"], "medium"),
		LineSpacing:   orDefault(props["linespacing"], "14"),
		ParaSpacing:   orDefault(props["paragraphspacing"], "medium"),
		IndentPara:    props["indentParagraphEnabled"] != "false",
		AutoSave:      props["autoSaveEnabled"] != "false",
		SpellCheck:    props["spellCheckEnabled"] != "false",
		AutoCap:       props["autocapitalizeEnabled"] != "false",
		VimMode:       props["vimModeEnabled"] == "true",
		WordCountMode: s.mgr.ActiveWordCountMode(),
		AppVersion:    config.AppVersion,
		ProjectID:     s.mgr.ActiveProjectID(),
		Data:          data,
	}
	if ps, err := s.mgr.ActiveProject(); err == nil {
		if meta, merr := ps.GetMeta(ctx); merr == nil {
			vd.Project = meta
			vd.ProjectDir = i18n.Direction(meta.Language)
		}
	}
	return vd
}

func (s *Server) renderPage(w http.ResponseWriter, r *http.Request, page string, vd ViewData) {
	tmpl, ok := s.pages[page]
	if !ok {
		http.Error(w, "template not found: "+page, http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", vd); err != nil {
		s.mgr.Logger().Error("render page failed", "page", page, "err", err)
		http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) renderPartial(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := s.partials.ExecuteTemplate(&buf, name, data); err != nil {
		s.mgr.Logger().Error("render partial failed", "partial", name, "err", err)
		http.Error(w, "render partial error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) triggerToast(w http.ResponseWriter, msg string) {
	payload, _ := json.Marshal(map[string]string{"showToast": msg})
	w.Header().Set("HX-Trigger", string(payload))
}

func (s *Server) triggerToastAndTitle(w http.ResponseWriter, msg, title string) {
	m := map[string]string{"showToast": msg}
	if title != "" {
		m["updateTitle"] = title
	}
	payload, _ := json.Marshal(m)
	w.Header().Set("HX-Trigger", string(payload))
}

func (s *Server) currentProjectDir(ctx context.Context) string {
	if ps, err := s.mgr.ActiveProject(); err == nil {
		if meta, merr := ps.GetMeta(ctx); merr == nil {
			return i18n.Direction(meta.Language)
		}
	}
	return "ltr"
}

func (s *Server) savedToast(locale string) string {
	if s.i18n != nil {
		return s.i18n.T(locale, "ui.editor.saved")
	}
	return "Saved"
}

func (s *Server) requireProject(w http.ResponseWriter, r *http.Request) bool {
	if s.mgr.ActiveProjectID() == "" {
		http.Redirect(w, r, "/start", http.StatusSeeOther)
		return false
	}
	return true
}

func (s *Server) syncActiveSpellchecker(ctx context.Context) {
	if s.spell == nil {
		return
	}
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return
	}
	if meta, err := ps.GetMeta(ctx); err == nil {
		go func(lang string) {
			_ = s.spell.LoadLanguage(lang)
		}(meta.Language)
	}
	if words, err := service.NewProjectService(s.mgr).GetProjectDictionary(ctx); err == nil {
		s.spell.SetProjectDictionary(words)
	}
}

func parseInt64Param(r *http.Request, key string) (int64, error) {
	return strconv.ParseInt(r.PathValue(key), 10, 64)
}

func parseIDList(r *http.Request) ([]int64, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	raw := r.FormValue("ids")
	if raw == "" {
		var body struct {
			IDs []int64 `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil && len(body.IDs) > 0 {
			return body.IDs, nil
		}
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func orDefault(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return v
}

func capitalizeFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
