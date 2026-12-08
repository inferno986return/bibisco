package scrivener

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/service"
)

func TestRTFToHTML(t *testing.T) {
	rtf := `{\rtf1\ansi\ansicpg1252\cocoartf2709
{\fonttbl\f0\fswiss\fcharset0 Helvetica;}
{\colortbl;\red255\green255\blue255;}
{\*\expandedcolortbl;;}
\pard\ql She said, \ldblquote It\rquote s \b very\b0  \i important\i0 \emdash caf\'e9 \u8212? now.\rdblquote\par
\pard\qc \ul Centered\ulnone  and \strike old\strike0.\par}`

	got := RTFToHTML([]byte(rtf))
	if !strings.Contains(got, "<b>very</b>") || !strings.Contains(got, "<i>important</i>") {
		t.Fatalf("missing bold/italic in RTF output: %s", got)
	}
	if !strings.Contains(got, "café") {
		t.Fatalf("expected Windows-1252 \\'e9 -> é, got: %s", got)
	}
	if !strings.Contains(got, `style="text-align: center"`) || !strings.Contains(got, "<u>Centered</u>") || !strings.Contains(got, "<strike>old</strike>") {
		t.Fatalf("missing alignment/underline/strike in RTF output: %s", got)
	}
	if strings.Contains(got, "Helvetica") || strings.Contains(got, "expandedcolortbl") {
		t.Fatalf("header destinations leaked into body HTML: %s", got)
	}
}

func TestScrivener3Import(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("BIBISGO_DATA_DIR", filepath.Join(tmp, "appdata"))
	paths, _ := config.ResolvePaths()
	gs, _ := db.OpenGlobalStore(paths.GlobalDBPath)
	defer gs.Close()

	mgr := service.NewManager(paths, gs, nil)
	defer mgr.CloseActiveProject()
	_ = mgr.ConfigureDirectories(context.Background(), filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups"))

	// Create a Scrivener 3 .scriv directory fixture
	scrivDir := filepath.Join(tmp, "Starship.scriv")
	_ = os.MkdirAll(filepath.Join(scrivDir, "Files", "Data", "CH-1"), 0o755)
	_ = os.MkdirAll(filepath.Join(scrivDir, "Files", "Data", "SC-1"), 0o755)
	_ = os.MkdirAll(filepath.Join(scrivDir, "Files", "Data", "CHAR-1"), 0o755)
	_ = os.MkdirAll(filepath.Join(scrivDir, "Files", "Data", "LOC-1"), 0o755)

	scrivx := `<?xml version="1.0" encoding="UTF-8"?>
<ScrivenerProject Version="2.0">
  <Binder>
    <BinderItem UUID="DRAFT-0" Type="DraftFolder">
      <Title>Draft</Title>
      <Children>
        <BinderItem UUID="CH-1" Type="Folder">
          <Title>Chapter One</Title>
          <Children>
            <BinderItem UUID="SC-1" Type="Text">
              <Title>Launch Bay</Title>
            </BinderItem>
          </Children>
        </BinderItem>
      </Children>
    </BinderItem>
    <BinderItem UUID="RES-0" Type="ResearchFolder">
      <Title>Research</Title>
      <Children>
        <BinderItem UUID="CHARS-0" Type="Folder">
          <Title>Characters</Title>
          <Children>
            <BinderItem UUID="CHAR-1" Type="Text">
              <Title>Commander Nova</Title>
            </BinderItem>
          </Children>
        </BinderItem>
        <BinderItem UUID="PLACES-0" Type="Folder">
          <Title>Places</Title>
          <Children>
            <BinderItem UUID="LOC-1" Type="Text">
              <Title>Orbital Dock 7</Title>
            </BinderItem>
          </Children>
        </BinderItem>
      </Children>
    </BinderItem>
    <BinderItem UUID="TMPL-0" Type="Folder">
      <Title>Template Sheets</Title>
      <Children>
        <BinderItem UUID="TMPL-CHAR" Type="Text">
          <Title>Character Sketch</Title>
        </BinderItem>
      </Children>
    </BinderItem>
  </Binder>
</ScrivenerProject>`

	_ = os.WriteFile(filepath.Join(scrivDir, "Starship.scrivx"), []byte(scrivx), 0o644)
	_ = os.WriteFile(filepath.Join(scrivDir, "Files", "Data", "CH-1", "synopsis.txt"), []byte("The crew prepares for ignition."), 0o644)
	_ = os.WriteFile(filepath.Join(scrivDir, "Files", "Data", "SC-1", "content.rtf"), []byte(`{\rtf1\ansi Thrusters \b engaged\b0!\par}`), 0o644)
	_ = os.WriteFile(filepath.Join(scrivDir, "Files", "Data", "CHAR-1", "content.rtf"), []byte(`{\rtf1\ansi Fearless pilot.\par}`), 0o644)
	_ = os.WriteFile(filepath.Join(scrivDir, "Files", "Data", "LOC-1", "content.rtf"), []byte(`{\rtf1\ansi High orbit drydock.\par}`), 0o644)

	rep, err := ImportProject(context.Background(), mgr, scrivDir, "", "Alex Writer", "en-us")
	if err != nil {
		t.Fatalf("ImportProject: %v", err)
	}
	if rep.ChaptersImported != 1 || rep.ScenesImported != 1 || rep.CharactersImported != 1 || rep.LocationsImported != 1 {
		t.Fatalf("unexpected Scrivener import counts: %+v", rep)
	}

	chapters, _ := service.NewChapterService(mgr).List(context.Background(), true)
	if len(chapters) != 1 || !strings.Contains(chapters[0].ReasonHTML, "ignition") {
		t.Fatalf("expected chapter synopsis in ReasonHTML, got %+v", chapters)
	}
	sc, _ := service.NewSceneService(mgr).Get(context.Background(), chapters[0].Scenes[0].ID)
	if !strings.Contains(sc.ActiveRevision.HTML, "<b>engaged</b>") {
		t.Fatalf("expected converted RTF scene HTML, got %q", sc.ActiveRevision.HTML)
	}

	// Verify Parse also succeeds when given the parent folder containing Starship.scriv
	parentPrev, err := Parse(tmp)
	if err != nil {
		t.Fatalf("Parse parent dir containing .scriv failed: %v", err)
	}
	if parentPrev.ProjectName != "Starship" || len(parentPrev.Chapters) != 1 || len(parentPrev.Chapters[0].Scenes) != 1 {
		t.Fatalf("unexpected preview from parent dir: %+v", parentPrev)
	}
}
