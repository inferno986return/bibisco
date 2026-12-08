package web

import (
	"encoding/json"
	"fmt"
	"io"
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
	"bibisgo/internal/importer/document"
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
	vd := s.buildViewData(r.Context(), "Find & Replace", "search", map[string]any{
		"PrefillQuery":   r.URL.Query().Get("q"),
		"PrefillReplace": r.URL.Query().Get("r"),
	})
	s.renderPage(w, r, "search", vd)
}

func (s *Server) handleRegexGuide(w http.ResponseWriter, r *http.Request) {
	vd := s.buildViewData(r.Context(), "Regex 101 & Syntax Guide", "regex-guide", map[string]any{})
	s.renderPage(w, r, "regex_guide", vd)
}

func (s *Server) currentLocale(r *http.Request) string {
	props, _ := s.mgr.Global().GetAllProperties(r.Context())
	return orDefault(props["locale"], "en")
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
	loc := s.currentLocale(r)

	report, err := service.NewSearchService(s.mgr).Search(r.Context(), opts, onlyScenes)
	if err != nil {
		s.renderPartial(w, "search_results", map[string]any{"Locale": loc, "Error": err.Error()})
		return
	}
	s.renderPartial(w, "search_results", map[string]any{"Locale": loc, "Report": report})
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
	loc := s.currentLocale(r)

	replaced, err := service.NewSearchService(s.mgr).ReplaceAll(r.Context(), opts, onlyScenes, true)
	if err != nil {
		s.renderPartial(w, "search_results", map[string]any{"Locale": loc, "Error": err.Error()})
		return
	}
	s.triggerToast(w, fmt.Sprintf("Replaced %d occurrence(s)", replaced))
	s.renderPartial(w, "search_results", map[string]any{
		"Locale":        loc,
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

// --- Importers (.bibisco2, Scrivener .scriv, DOCX / ODT / Apple Pages) ---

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

func (s *Server) renderImportError(w http.ResponseWriter, r *http.Request, msg string) {
	vd := s.buildViewData(r.Context(), "Import Project", "start", map[string]any{
		"ProjectLanguages": i18n.ProjectLanguages,
	})
	vd.ErrorMsg = msg
	s.renderPage(w, r, "import", vd)
}

func (s *Server) saveUploadedFileToTemp(r *http.Request, fieldName, fallbackExt string) (string, bool, error) {
	file, hdr, err := r.FormFile(fieldName)
	if err != nil {
		return "", false, nil
	}
	defer file.Close()
	if hdr.Filename == "" {
		return "", false, nil
	}
	ext := filepath.Ext(hdr.Filename)
	if ext == "" {
		ext = fallbackExt
	}
	tmpDir, err := os.MkdirTemp(s.mgr.Paths().TempDir, "upload-*")
	if err != nil {
		return "", false, err
	}
	base := filepath.Base(hdr.Filename)
	if base == "" || base == "." || base == ".." {
		base = "upload" + ext
	}
	dest := filepath.Join(tmpDir, base)
	dst, err := os.Create(dest)
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return "", false, err
	}
	if _, err := io.Copy(dst, file); err != nil {
		_ = dst.Close()
		_ = os.RemoveAll(tmpDir)
		return "", false, err
	}
	if err := dst.Close(); err != nil {
		_ = os.RemoveAll(tmpDir)
		return "", false, err
	}
	return dest, true, nil
}

func (s *Server) cleanupTempUploadPath(p string) {
	if p == "" {
		return
	}
	tempRoot := filepath.Clean(s.mgr.Paths().TempDir)
	cleanP := filepath.Clean(p)
	if strings.HasPrefix(cleanP, tempRoot+string(filepath.Separator)) {
		// Remove the immediate upload-* / scriv-upload-* directory under TempDir
		rel, err := filepath.Rel(tempRoot, cleanP)
		if err == nil {
			top := strings.Split(filepath.ToSlash(rel), "/")[0]
			if strings.HasPrefix(top, "upload-") || strings.HasPrefix(top, "scriv-upload-") {
				_ = os.RemoveAll(filepath.Join(tempRoot, top))
			}
		}
	}
}

func (s *Server) handleImportBibisco2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		_ = r.ParseMultipartForm(128 << 20)
	} else {
		_ = r.ParseForm()
	}

	archivePath := strings.TrimSpace(r.FormValue("archive_path"))
	uploadedPath, hasUpload, uerr := s.saveUploadedFileToTemp(r, "archive_file", ".bibisco2")
	if uerr != nil {
		s.renderImportError(w, r, "Upload error: "+uerr.Error())
		return
	}
	if hasUpload {
		archivePath = uploadedPath
		defer s.cleanupTempUploadPath(uploadedPath)
	}
	if archivePath == "" {
		s.renderImportError(w, r, "Please pick a .bibisco2 or .bibisgo archive file (or enter its path).")
		return
	}
	rep, err := bibisco2.ImportArchive(ctx, s.mgr, archivePath)
	if err != nil {
		s.renderImportError(w, r, err.Error())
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
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		_ = r.ParseMultipartForm(128 << 20)
	} else {
		_ = r.ParseForm()
	}

	sourcePath := strings.TrimSpace(r.FormValue("scriv_path"))

	// Priority 1: Uploaded Scrivener folder via browser webkitdirectory picker
	if r.MultipartForm != nil && len(r.MultipartForm.File["scriv_folder"]) > 0 {
		files := r.MultipartForm.File["scriv_folder"]
		relPaths := r.MultipartForm.Value["scriv_relpaths"]
		tmpDir, err := os.MkdirTemp(s.mgr.Paths().TempDir, "scriv-upload-*")
		if err != nil {
			s.renderImportError(w, r, "Could not prepare temp folder: "+err.Error())
			return
		}
		for i, fh := range files {
			rel := fh.Filename
			if i < len(relPaths) && strings.TrimSpace(relPaths[i]) != "" {
				rel = relPaths[i]
			}
			rel = filepath.Clean(filepath.FromSlash(strings.ReplaceAll(rel, `\`, `/`)))
			if rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			dest := filepath.Join(tmpDir, rel)
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				continue
			}
			src, err := fh.Open()
			if err != nil {
				continue
			}
			dst, err := os.Create(dest)
			if err == nil {
				_, _ = io.Copy(dst, src)
				_ = dst.Close()
			}
			_ = src.Close()
		}
		sourcePath = tmpDir
	} else if uploadedZip, hasZip, uerr := s.saveUploadedFileToTemp(r, "scriv_zip", ".zip"); uerr != nil {
		s.renderImportError(w, r, "Upload error: "+uerr.Error())
		return
	} else if hasZip {
		sourcePath = uploadedZip
	}

	if sourcePath == "" {
		s.renderImportError(w, r, "Please select a Scrivener .scriv folder, upload a .scriv.zip file, or enter a local path.")
		return
	}
	preview, err := scrivener.Parse(sourcePath)
	if err != nil {
		s.cleanupTempUploadPath(sourcePath)
		s.renderImportError(w, r, err.Error())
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
	defer s.cleanupTempUploadPath(sourcePath)

	rep, err := scrivener.ImportProject(ctx, s.mgr, sourcePath, name, author, lang)
	if err != nil {
		s.renderImportError(w, r, err.Error())
		return
	}
	s.syncActiveSpellchecker(ctx)
	vd := s.buildViewData(ctx, "Import Complete", "project", map[string]any{
		"ScrivReport": rep,
	})
	s.renderPage(w, r, "import_result", vd)
}

func (s *Server) handleImportDocumentPreview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		_ = r.ParseMultipartForm(128 << 20)
	} else {
		_ = r.ParseForm()
	}

	sourcePath := strings.TrimSpace(r.FormValue("doc_path"))
	uploadedPath, hasUpload, uerr := s.saveUploadedFileToTemp(r, "doc_file", ".docx")
	if uerr != nil {
		s.renderImportError(w, r, "Upload error: "+uerr.Error())
		return
	}
	if hasUpload {
		sourcePath = uploadedPath
	}
	if sourcePath == "" {
		s.renderImportError(w, r, "Please choose a .docx, .odt, or .pages file (or enter its path).")
		return
	}

	preview, err := document.Parse(sourcePath)
	if err != nil {
		s.cleanupTempUploadPath(sourcePath)
		s.renderImportError(w, r, err.Error())
		return
	}
	vd := s.buildViewData(ctx, "Preview Document Import", "start", map[string]any{
		"ProjectLanguages": i18n.ProjectLanguages,
		"DocPreview":       preview,
	})
	s.renderPage(w, r, "import", vd)
}

func (s *Server) handleImportDocumentCommit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = r.ParseForm()
	sourcePath := strings.TrimSpace(r.FormValue("doc_path"))
	name := r.FormValue("name")
	author := r.FormValue("author")
	lang := orDefault(r.FormValue("language"), "en-us")
	defer s.cleanupTempUploadPath(sourcePath)

	rep, err := document.ImportProject(ctx, s.mgr, sourcePath, name, author, lang)
	if err != nil {
		s.renderImportError(w, r, err.Error())
		return
	}
	s.syncActiveSpellchecker(ctx)
	vd := s.buildViewData(ctx, "Import Complete", "project", map[string]any{
		"DocReport": rep,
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
