package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bibisgo/internal/exporter"
	"bibisgo/internal/exporter/archive"
	"bibisgo/internal/exporter/docx"
	"bibisgo/internal/exporter/markdown"
	"bibisgo/internal/exporter/txt"
	"bibisgo/internal/i18n"
	"bibisgo/internal/importer/bibisco2"
	"bibisgo/internal/importer/scrivener"
	"bibisgo/internal/service"
	"bibisgo/internal/textutil"
)

// --- Analysis ---

func (s *Server) handleAnalysisPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	report, err := service.NewAnalysisService(s.mgr).BuildReport(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	svgChart := RenderChapterLengthSVG(report.Chapters, report.MaxChapterWords)
	tab := orDefault(r.URL.Query().Get("tab"), "chapters")

	vd := s.buildViewData(ctx, "Analysis", "analysis", map[string]any{
		"Report":   report,
		"SVGChart": svgChart,
		"Tab":      tab,
	})
	s.renderPage(w, r, "analysis", vd)
}

// --- Project-Wide Regex Search & Replace ---

func (s *Server) handleSearchPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	vd := s.buildViewData(r.Context(), "Find & Replace", "search", map[string]any{})
	s.renderPage(w, r, "search", vd)
}

func (s *Server) handleSearchRun(w http.ResponseWriter, r *http.Request) {
	if s.mgr.ActiveProjectID() == "" {
		http.Error(w, "no active project", http.StatusBadRequest)
		return
	}
	_ = r.ParseForm()
	opts := textutil.SearchOptions{
		Query:         r.FormValue("query"),
		IsRegex:       r.FormValue("is_regex") == "on" || r.FormValue("is_regex") == "true",
		CaseSensitive: r.FormValue("case_sensitive") == "on" || r.FormValue("case_sensitive") == "true",
		WholeWord:     r.FormValue("whole_word") == "on" || r.FormValue("whole_word") == "true",
	}
	onlyScenes := r.FormValue("only_scenes") == "on" || r.FormValue("only_scenes") == "true"

	report, err := service.NewSearchService(s.mgr).Search(r.Context(), opts, onlyScenes)
	if err != nil {
		s.renderPartial(w, "search_results", map[string]any{"Error": err.Error()})
		return
	}
	s.renderPartial(w, "search_results", map[string]any{"Report": report})
}

func (s *Server) handleSearchReplace(w http.ResponseWriter, r *http.Request) {
	if s.mgr.ActiveProjectID() == "" {
		http.Error(w, "no active project", http.StatusBadRequest)
		return
	}
	_ = r.ParseForm()
	opts := textutil.SearchOptions{
		Query:         r.FormValue("query"),
		Replacement:   r.FormValue("replacement"),
		IsRegex:       r.FormValue("is_regex") == "on" || r.FormValue("is_regex") == "true",
		CaseSensitive: r.FormValue("case_sensitive") == "on" || r.FormValue("case_sensitive") == "true",
		WholeWord:     r.FormValue("whole_word") == "on" || r.FormValue("whole_word") == "true",
	}
	onlyScenes := r.FormValue("only_scenes") == "on" || r.FormValue("only_scenes") == "true"

	replaced, err := service.NewSearchService(s.mgr).ReplaceAll(r.Context(), opts, onlyScenes, true)
	if err != nil {
		s.renderPartial(w, "search_results", map[string]any{"Error": err.Error()})
		return
	}
	s.triggerToast(w, fmt.Sprintf("Replaced %d occurrence(s)", replaced))
	s.renderPartial(w, "search_results", map[string]any{
		"DidReplace":    true,
		"ReplacedCount": replaced,
		"Query":         opts.Query,
		"Replacement":   opts.Replacement,
	})
}

// --- Pure-Go Spellcheck API ---

func (s *Server) handleSpellcheckSuggest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Word string `json:"word"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	resp := struct {
		Loaded      bool     `json:"loaded"`
		Misspelled  bool     `json:"misspelled"`
		Suggestions []string `json:"suggestions"`
	}{}
	if s.spell != nil && s.spell.Loaded() {
		resp.Loaded = true
		resp.Misspelled = s.spell.IsMisspelled(req.Word)
		if resp.Misspelled {
			resp.Suggestions = s.spell.Suggest(req.Word, 6)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleSpellcheckAddWord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Word string `json:"word"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	word := strings.TrimSpace(req.Word)
	if word != "" {
		_ = service.NewProjectService(s.mgr).AddProjectDictionaryWord(r.Context(), word)
		if s.spell != nil {
			s.spell.AddProjectWord(word)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "word": word})
}

// --- Importers (.bibisco2 and Scrivener .scriv) ---

func (s *Server) handleImportPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.mgr.IsConfigured(ctx) {
		http.Redirect(w, r, "/welcome", http.StatusSeeOther)
		return
	}
	vd := s.buildViewData(ctx, "Import Project", "start", map[string]any{
		"ProjectLanguages": i18n.ProjectLanguages,
	})
	s.renderPage(w, r, "import", vd)
}

func (s *Server) handleImportBibisco2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()
	archivePath := strings.TrimSpace(r.FormValue("archive_path"))
	if archivePath == "" {
		vd := s.buildViewData(ctx, "Import Project", "start", map[string]any{
			"ProjectLanguages": i18n.ProjectLanguages,
		})
		vd.ErrorMsg = "Please choose a .bibisco2 or .bibisgo archive file."
		s.renderPage(w, r, "import", vd)
		return
	}
	rep, err := bibisco2.ImportArchive(ctx, s.mgr, archivePath)
	if err != nil {
		vd := s.buildViewData(ctx, "Import Project", "start", map[string]any{
			"ProjectLanguages": i18n.ProjectLanguages,
		})
		vd.ErrorMsg = err.Error()
		s.renderPage(w, r, "import", vd)
		return
	}
	s.syncActiveSpellchecker(ctx)
	vd := s.buildViewData(ctx, "Import Complete", "project", map[string]any{
		"BibiscoReport": rep,
	})
	s.renderPage(w, r, "import_result", vd)
}

func (s *Server) handleImportScrivenerPreview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()
	sourcePath := strings.TrimSpace(r.FormValue("scriv_path"))
	if sourcePath == "" {
		vd := s.buildViewData(ctx, "Import Project", "start", map[string]any{
			"ProjectLanguages": i18n.ProjectLanguages,
		})
		vd.ErrorMsg = "Please select a Scrivener .scriv folder or .scriv.zip archive."
		s.renderPage(w, r, "import", vd)
		return
	}
	preview, err := scrivener.Parse(sourcePath)
	if err != nil {
		vd := s.buildViewData(ctx, "Import Project", "start", map[string]any{
			"ProjectLanguages": i18n.ProjectLanguages,
		})
		vd.ErrorMsg = err.Error()
		s.renderPage(w, r, "import", vd)
		return
	}
	vd := s.buildViewData(ctx, "Preview Scrivener Import", "start", map[string]any{
		"ProjectLanguages": i18n.ProjectLanguages,
		"ScrivPreview":     preview,
	})
	s.renderPage(w, r, "import", vd)
}

func (s *Server) handleImportScrivenerCommit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()
	sourcePath := strings.TrimSpace(r.FormValue("scriv_path"))
	name := r.FormValue("name")
	author := r.FormValue("author")
	lang := orDefault(r.FormValue("language"), "en-us")

	rep, err := scrivener.ImportProject(ctx, s.mgr, sourcePath, name, author, lang)
	if err != nil {
		vd := s.buildViewData(ctx, "Import Project", "start", map[string]any{
			"ProjectLanguages": i18n.ProjectLanguages,
		})
		vd.ErrorMsg = err.Error()
		s.renderPage(w, r, "import", vd)
		return
	}
	s.syncActiveSpellchecker(ctx)
	vd := s.buildViewData(ctx, "Import Complete", "project", map[string]any{
		"ScrivReport": rep,
	})
	s.renderPage(w, r, "import_result", vd)
}

// --- Exporters (DOCX, TXT, Markdown, .bibisgo, .bibisco2) ---

func (s *Server) handleExportPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	props, _ := s.mgr.Global().GetAllProperties(ctx)
	exportDir := props["exportpath"]
	if exportDir == "" {
		exportDir = s.mgr.Paths().DocumentsDir
	}
	vd := s.buildViewData(ctx, "Export", "export", map[string]any{
		"ExportDir": exportDir,
	})
	s.renderPage(w, r, "export", vd)
}

func (s *Server) handleExportRun(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	format := r.FormValue("format") // docx, txt, md, bibisgo, bibisco2
	scope := orDefault(r.FormValue("scope"), "novel_project")
	exportDir := strings.TrimSpace(r.FormValue("export_dir"))
	if exportDir == "" {
		exportDir = s.mgr.Paths().DocumentsDir
	}
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = s.mgr.Global().SetProperty(ctx, "exportpath", exportDir)

	ps, err := s.mgr.ActiveProject()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	slug := service.Slugify(meta.Name)
	ts := time.Now().Format("2006_01_02_15_04_05")
	cfg := exporter.LoadConfig(ctx, s.mgr)

	var written []string
	writeDoc := func(doc *exporter.Document, suffix string) error {
		base := filepath.Join(exportDir, fmt.Sprintf("%s_%s_%s", slug, suffix, ts))
		switch format {
		case "docx":
			p := base + ".docx"
			if err := docx.WriteFile(doc, p); err != nil {
				return err
			}
			written = append(written, p)
		case "txt":
			p := base + ".txt"
			if err := txt.WriteFile(doc, p); err != nil {
				return err
			}
			written = append(written, p)
		case "md":
			p := base + ".md"
			if err := markdown.WriteFile(doc, p); err != nil {
				return err
			}
			written = append(written, p)
		}
		return nil
	}

	var exportErr error
	switch format {
	case "bibisgo":
		p := filepath.Join(exportDir, fmt.Sprintf("%s_archive_%s.bibisgo", slug, ts))
		exportErr = archive.ExportBibisgoArchive(ctx, s.mgr, p)
		if exportErr == nil {
			written = append(written, p)
		}
	case "bibisco2":
		p := filepath.Join(exportDir, fmt.Sprintf("%s_archive_%s.bibisco2", slug, ts))
		exportErr = archive.ExportLegacyBibisco2(ctx, s.mgr, p)
		if exportErr == nil {
			written = append(written, p)
		}
	case "docx", "txt", "md":
		if scope == "novel" || scope == "novel_project" {
			doc, err := exporter.BuildNovelDocument(ctx, s.mgr, cfg, s.i18n)
			if err != nil {
				exportErr = err
			} else {
				exportErr = writeDoc(doc, "novel")
			}
		}
		if exportErr == nil && (scope == "project" || scope == "novel_project") {
			doc, err := exporter.BuildProjectDocument(ctx, s.mgr, cfg, s.i18n)
			if err != nil {
				exportErr = err
			} else {
				exportErr = writeDoc(doc, "project")
			}
		}
	default:
		exportErr = fmt.Errorf("unsupported export format %q", format)
	}

	vd := s.buildViewData(ctx, "Export", "export", map[string]any{
		"ExportDir":     exportDir,
		"ExportedFiles": written,
	})
	if exportErr != nil {
		vd.ErrorMsg = exportErr.Error()
	} else {
		vd.Flash = fmt.Sprintf("Exported %d file(s) successfully.", len(written))
	}
	s.renderPage(w, r, "export", vd)
}

func (s *Server) handleBackupNow(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	path, err := service.NewBackupService(s.mgr).CreateBackup(r.Context(), "MANUAL")
	if err != nil {
		if r.Header.Get("HX-Request") == "true" {
			s.triggerToast(w, "Backup error: "+err.Error())
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		s.triggerToast(w, "Backup saved: "+filepath.Base(path))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/project", http.StatusSeeOther)
}
