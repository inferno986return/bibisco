package exporter_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"bibisgo/frontend"
	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/exporter"
	"bibisgo/internal/exporter/archive"
	"bibisgo/internal/exporter/docx"
	"bibisgo/internal/exporter/markdown"
	"bibisgo/internal/exporter/txt"
	"bibisgo/internal/i18n"
	"bibisgo/internal/importer/bibisco2"
	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

func TestAllExportersAndLegacyRoundTrip(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	t.Setenv("BIBISGO_DATA_DIR", filepath.Join(tmp, "appdata"))
	paths, _ := config.ResolvePaths()
	gs, _ := db.OpenGlobalStore(paths.GlobalDBPath)
	defer gs.Close()

	mgr := service.NewManager(paths, gs, nil)
	defer mgr.CloseActiveProject()
	_ = mgr.ConfigureDirectories(ctx, filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups"))

	bundle, _ := i18n.Load(frontend.LocalesFS, "locales")

	// Seed sample novel
	projSvc := service.NewProjectService(mgr)
	if _, err := projSvc.Create(ctx, "Moonlight Sonata", "Clara Vance", "en-us"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	ch, _ := service.NewChapterService(mgr).Create(ctx, "Overture")
	sc1, _ := service.NewSceneService(mgr).Create(ctx, ch.ID, "Opening")
	_, _ = service.NewSceneService(mgr).SaveActiveContent(ctx, sc1.ID,
		`<p>The <b>piano</b> echoed softly in the <i>empty</i> hall.</p><ul><li>First note</li><li>Second note</li></ul>`, model.StatusDone)
	sc2, _ := service.NewSceneService(mgr).Create(ctx, ch.ID, "Coda")
	_, _ = service.NewSceneService(mgr).SaveActiveContent(ctx, sc2.ID,
		`<p style="text-align: center"><strike>Silence</strike> returned.</p>`, model.StatusDone)

	cfg := exporter.LoadConfig(ctx, mgr)
	cfg.SceneSeparator = "three_asterisks"

	doc, err := exporter.BuildNovelDocument(ctx, mgr, cfg, bundle)
	if err != nil {
		t.Fatalf("BuildNovelDocument: %v", err)
	}

	// 1. DOCX validation: unzip & parse every XML part
	docxBytes, err := docx.Render(doc)
	if err != nil {
		t.Fatalf("docx.Render: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		t.Fatalf("open generated docx zip: %v", err)
	}
	foundDocXML := false
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}
		raw, _ := io.ReadAll(rc)
		_ = rc.Close()
		dec := xml.NewDecoder(bytes.NewReader(raw))
		for {
			if _, err := dec.Token(); err != nil {
				if err == io.EOF {
					break
				}
				t.Fatalf("invalid XML in %s: %v", f.Name, err)
			}
		}
		if f.Name == "word/document.xml" {
			foundDocXML = true
			s := string(raw)
			if !strings.Contains(s, "Moonlight Sonata") || !strings.Contains(s, "<w:b/>") || !strings.Contains(s, "* * *") {
				t.Fatalf("unexpected document.xml content: %s", s)
			}
		}
	}
	if !foundDocXML {
		t.Fatalf("word/document.xml missing in generated docx")
	}

	// 2. TXT validation
	txtOut := txt.Render(doc)
	if !strings.Contains(txtOut, "*** MOONLIGHT SONATA ***") || !strings.Contains(txtOut, "* * *") || !strings.Contains(txtOut, "- First note") {
		t.Fatalf("unexpected TXT output:\n%s", txtOut)
	}

	// 3. Markdown validation
	mdOut := markdown.Render(doc)
	if !strings.Contains(mdOut, "# Moonlight Sonata") || !strings.Contains(mdOut, "**piano**") || !strings.Contains(mdOut, "*empty*") || !strings.Contains(mdOut, "~~Silence~~") {
		t.Fatalf("unexpected Markdown output:\n%s", mdOut)
	}

	// 4. Legacy .bibisco2 export -> re-import round-trip
	legacyPath := filepath.Join(tmp, "moonlight.bibisco2")
	if err := archive.ExportLegacyBibisco2(ctx, mgr, legacyPath); err != nil {
		t.Fatalf("ExportLegacyBibisco2: %v", err)
	}
	rep, err := bibisco2.ImportArchive(ctx, mgr, legacyPath)
	if err != nil {
		t.Fatalf("re-import exported .bibisco2: %v", err)
	}
	if rep.ProjectName != "Moonlight Sonata" || rep.ChaptersImported != 1 || rep.ScenesImported != 2 {
		t.Fatalf("round-trip mismatch: %+v", rep)
	}
}

func TestMarkdownFormattingEdgeCases(t *testing.T) {
	doc := &exporter.Document{
		Blocks: []exporter.Block{
			{
				Kind: "paragraph",
				Runs: []exporter.Run{
					{Text: "Hello ", Bold: true},
					{Text: "world"},
				},
			},
			{Kind: "bullet_item", Runs: []exporter.Run{{Text: "One"}}},
			{Kind: "bullet_item", Runs: []exporter.Run{{Text: "Two"}}},
			{Kind: "paragraph", Runs: []exporter.Run{{Text: "After list."}}},
		},
	}
	out := markdown.Render(doc)
	if !strings.Contains(out, "**Hello** world") {
		t.Fatalf("expected trailing space outside bold markers, got:\n%s", out)
	}
	if !strings.Contains(out, "- Two\n\nAfter list.") {
		t.Fatalf("expected blank line separating list from following paragraph, got:\n%s", out)
	}
}
