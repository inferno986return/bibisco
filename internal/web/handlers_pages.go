package web

import (
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"

	"bibisgo/frontend"
	"bibisgo/internal/i18n"
	"bibisgo/internal/sample"
	"bibisgo/internal/service"
)

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(frontend.StaticFS, "static/favicon.ico")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/x-icon")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	if s.mgr.ActiveProjectID() != "" {
		http.Redirect(w, r, "/project", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/start", http.StatusSeeOther)
}

func (s *Server) handleWelcome(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	props, _ := s.mgr.Global().GetAllProperties(ctx)
	defaultProj := props["projectsDirectory"]
	if defaultProj == "" && s.mgr.Paths().DocumentsDir != "" {
		defaultProj = filepath.Join(s.mgr.Paths().DocumentsDir, "Bibis-go", "projects")
	}
	defaultBackup := props["backupDirectory"]
	if defaultBackup == "" && s.mgr.Paths().DocumentsDir != "" {
		defaultBackup = filepath.Join(s.mgr.Paths().DocumentsDir, "Bibis-go", "backups")
	}
	data := map[string]any{
		"UILocales":         i18n.UILocales,
		"ProjectsDirectory": defaultProj,
		"BackupDirectory":   defaultBackup,
	}
	vd := s.buildViewData(ctx, "Welcome", "welcome", data)
	s.renderPage(w, r, "welcome", vd)
}

func (s *Server) handleWelcomeSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()
	locale := orDefault(r.FormValue("locale"), "en")
	projectsDir := strings.TrimSpace(r.FormValue("projectsDirectory"))
	backupDir := strings.TrimSpace(r.FormValue("backupDirectory"))

	_ = s.mgr.Global().SetProperty(ctx, "locale", locale)
	if err := s.mgr.ConfigureDirectories(ctx, projectsDir, backupDir); err != nil {
		vd := s.buildViewData(ctx, "Welcome", "welcome", map[string]any{
			"UILocales":         i18n.UILocales,
			"ProjectsDirectory": projectsDir,
			"BackupDirectory":   backupDir,
		})
		vd.ErrorMsg = err.Error()
		s.renderPage(w, r, "welcome", vd)
		return
	}
	_ = service.NewProjectService(s.mgr).SyncDirectory(ctx)
	http.Redirect(w, r, "/start", http.StatusSeeOther)
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	projSvc := service.NewProjectService(s.mgr)
	_ = projSvc.SyncDirectory(ctx)
	projects, _ := projSvc.ListProjects(ctx)

	vd := s.buildViewData(ctx, "Start", "start", map[string]any{
		"Projects":         projects,
		"ProjectLanguages": i18n.ProjectLanguages,
	})
	s.renderPage(w, r, "start", vd)
}

func (s *Server) handleProjectCreatePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	vd := s.buildViewData(ctx, "New Project", "start", map[string]any{
		"ProjectLanguages": i18n.ProjectLanguages,
	})
	s.renderPage(w, r, "project_create", vd)
}

func (s *Server) handleProjectCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()
	name := r.FormValue("name")
	author := r.FormValue("author")
	lang := orDefault(r.FormValue("language"), "en-us")

	if _, err := service.NewProjectService(s.mgr).Create(ctx, name, author, lang); err != nil {
		vd := s.buildViewData(ctx, "New Project", "start", map[string]any{
			"ProjectLanguages": i18n.ProjectLanguages,
			"Name":             name,
			"Author":           author,
			"Language":         lang,
		})
		vd.ErrorMsg = err.Error()
		s.renderPage(w, r, "project_create", vd)
		return
	}
	s.syncActiveSpellchecker(ctx)
	http.Redirect(w, r, "/project", http.StatusSeeOther)
}

func (s *Server) handleSamplesPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	vd := s.buildViewData(ctx, "Samples & Templates", "samples", map[string]any{
		"Samples": sample.Catalog(),
	})
	s.renderPage(w, r, "samples", vd)
}

func (s *Server) handleSampleInstall(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	id := r.PathValue("id")
	if _, err := sample.Install(ctx, s.mgr, id); err != nil {
		http.Error(w, "install sample project: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.syncActiveSpellchecker(ctx)
	http.Redirect(w, r, "/project", http.StatusSeeOther)
}

func (s *Server) handleInstallBartlebySample(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	if _, err := sample.InstallBartlebySample(ctx, s.mgr); err != nil {
		http.Error(w, "install sample project: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.syncActiveSpellchecker(ctx)
	http.Redirect(w, r, "/project", http.StatusSeeOther)
}

func (s *Server) handleProjectOpen(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if _, err := service.NewProjectService(s.mgr).Open(ctx, id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.syncActiveSpellchecker(ctx)
	http.Redirect(w, r, "/project", http.StatusSeeOther)
}

func (s *Server) handleProjectDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if err := service.NewProjectService(s.mgr).Delete(ctx, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/start", http.StatusSeeOther)
}

func (s *Server) handleProjectClose(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	props, _ := s.mgr.Global().GetAllProperties(ctx)
	if props["autoBackupOnExit"] != "false" {
		_, _ = service.NewBackupService(s.mgr).BackupIfChanged(ctx, 0)
	}
	_ = s.mgr.CloseActiveProject()
	http.Redirect(w, r, "/start", http.StatusSeeOther)
}

func (s *Server) handleProjectHome(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	projSvc := service.NewProjectService(s.mgr)
	summary, err := projSvc.GetSummary(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	backups, _ := service.NewBackupService(s.mgr).ListBackups(ctx)
	dict, _ := projSvc.GetProjectDictionary(ctx)

	vd := s.buildViewData(ctx, summary.Meta.Name, "project", map[string]any{
		"Summary":          summary,
		"Backups":          backups,
		"ProjectLanguages": i18n.ProjectLanguages,
		"DictionaryWords":  dict,
	})
	s.renderPage(w, r, "project_home", vd)
}

func (s *Server) handleProjectUpdateMeta(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	if _, err := service.NewProjectService(s.mgr).UpdateMeta(ctx, r.FormValue("name"), r.FormValue("author"), r.FormValue("language")); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.syncActiveSpellchecker(ctx)
	http.Redirect(w, r, "/project", http.StatusSeeOther)
}

func (s *Server) handleSettingsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	props, _ := s.mgr.Global().GetAllProperties(ctx)
	vd := s.buildViewData(ctx, "Settings", "settings", map[string]any{
		"Props":     props,
		"UILocales": i18n.UILocales,
		"Saved":     r.URL.Query().Get("saved") == "1",
	})
	s.renderPage(w, r, "settings", vd)
}

func (s *Server) handleSettingsSave(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()

	boolStr := func(name string) string {
		if r.FormValue(name) == "on" || r.FormValue(name) == "true" {
			return "true"
		}
		return "false"
	}

	projectsDir := strings.TrimSpace(r.FormValue("projectsDirectory"))
	backupDir := strings.TrimSpace(r.FormValue("backupDirectory"))
	if projectsDir != "" {
		if err := s.mgr.ConfigureDirectories(ctx, projectsDir, backupDir); err != nil {
			props, _ := s.mgr.Global().GetAllProperties(ctx)
			vd := s.buildViewData(ctx, "Settings", "settings", map[string]any{
				"Props":     props,
				"UILocales": i18n.UILocales,
			})
			vd.ErrorMsg = err.Error()
			s.renderPage(w, r, "settings", vd)
			return
		}
	}

	updates := map[string]string{
		"locale":                   orDefault(r.FormValue("locale"), "en"),
		"theme":                    orDefault(r.FormValue("theme"), "classic"),
		"zoomLevel":                orDefault(r.FormValue("zoomLevel"), "100"),
		"font":                     orDefault(r.FormValue("font"), "garamond"),
		"font-size":                orDefault(r.FormValue("font-size"), "medium"),
		"linespacing":              orDefault(r.FormValue("linespacing"), "14"),
		"paragraphspacing":         orDefault(r.FormValue("paragraphspacing"), "medium"),
		"indentParagraphEnabled":   boolStr("indentParagraphEnabled"),
		"spellCheckEnabled":        boolStr("spellCheckEnabled"),
		"autoSaveEnabled":          boolStr("autoSaveEnabled"),
		"autocapitalizeEnabled":    boolStr("autocapitalizeEnabled"),
		"vimModeEnabled":           boolStr("vimModeEnabled"),
		"maxBackupNumber":          orDefault(r.FormValue("maxBackupNumber"), "10"),
		"autoBackupOnExit":         boolStr("autoBackupOnExit"),
		"autoBackupFrequency":      orDefault(r.FormValue("autoBackupFrequency"), "TWO_HOURS"),
		"sceneseparator":           orDefault(r.FormValue("sceneseparator"), "blank_line"),
		"chaptertitleformat":       orDefault(r.FormValue("chaptertitleformat"), "numbertitle"),
		"chaptertitleposition":     orDefault(r.FormValue("chaptertitleposition"), "left"),
		"exportscenetitle":         boolStr("exportscenetitle"),
		"exporthighlightedtext":    boolStr("exporthighlightedtext"),
		"exportfontsize":           orDefault(r.FormValue("exportfontsize"), "12"),
		"pagenumberposition":       orDefault(r.FormValue("pagenumberposition"), "footer"),
		"pagenumberalignment":      orDefault(r.FormValue("pagenumberalignment"), "center"),
		"showfirstpagenumber":      boolStr("showfirstpagenumber"),
	}
	_ = s.mgr.Global().SetProperties(ctx, updates)
	http.Redirect(w, r, "/settings?saved=1", http.StatusSeeOther)
}

func (s *Server) handleInfoPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vd := s.buildViewData(ctx, "Info & License", "info", map[string]any{
		"LogsDir": s.mgr.Paths().LogsDir,
		"DataDir": s.mgr.Paths().UserDataDir,
	})
	s.renderPage(w, r, "info", vd)
}

type tutorialStepDef struct {
	ID           string
	Path         string
	TitleKey     string
	BodyKey      string
	TipKey       string
	NeedsProject bool
}

func (s *Server) handleGettingStartedPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	steps := []tutorialStepDef{
		{ID: "welcome", Path: "/samples", TitleKey: "ui.tour.s1.title", BodyKey: "ui.tour.s1.body", TipKey: "ui.tour.s1.tip"},
		{ID: "dashboard", Path: "/project", TitleKey: "ui.tour.s2.title", BodyKey: "ui.tour.s2.body", TipKey: "ui.tour.s2.tip", NeedsProject: true},
		{ID: "architecture", Path: "/architecture", TitleKey: "ui.tour.s3.title", BodyKey: "ui.tour.s3.body", TipKey: "ui.tour.s3.tip", NeedsProject: true},
		{ID: "characters", Path: "/characters", TitleKey: "ui.tour.s4.title", BodyKey: "ui.tour.s4.body", TipKey: "ui.tour.s4.tip", NeedsProject: true},
		{ID: "locations", Path: "/locations", TitleKey: "ui.tour.s5.title", BodyKey: "ui.tour.s5.body", TipKey: "ui.tour.s5.tip", NeedsProject: true},
		{ID: "chapters", Path: "/chapters", TitleKey: "ui.tour.s6.title", BodyKey: "ui.tour.s6.body", TipKey: "ui.tour.s6.tip", NeedsProject: true},
		{ID: "search", Path: "/search", TitleKey: "ui.tour.s7.title", BodyKey: "ui.tour.s7.body", TipKey: "ui.tour.s7.tip", NeedsProject: true},
		{ID: "export", Path: "/export", TitleKey: "ui.tour.s8.title", BodyKey: "ui.tour.s8.body", TipKey: "ui.tour.s8.tip", NeedsProject: true},
		{ID: "settings", Path: "/settings", TitleKey: "ui.tour.s9.title", BodyKey: "ui.tour.s9.body", TipKey: "ui.tour.s9.tip"},
	}
	vd := s.buildViewData(ctx, "Getting Started", "getting-started", map[string]any{
		"Steps": steps,
	})
	s.renderPage(w, r, "getting_started", vd)
}
