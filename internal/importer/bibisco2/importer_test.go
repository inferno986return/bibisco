package bibisco2

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/service"
)

func TestImportBibisco2Archive(t *testing.T) {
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
	defer gs.Close()

	mgr := service.NewManager(paths, gs, nil)
	defer mgr.CloseActiveProject()
	if err := mgr.ConfigureDirectories(context.Background(), filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups")); err != nil {
		t.Fatalf("ConfigureDirectories: %v", err)
	}

	// Build a realistic .bibisco2 ZIP fixture (including an SE collection to verify graceful skip)
	projUUID := "11111111-2222-4333-8444-555555555555"
	sampleJSON := `{
		"collections": [
			{"name": "project", "data": [{"id": "` + projUUID + `", "name": "Legacy Novel", "author": "Ada", "language": "en-us", "bibiscoVersion": "4.0.0", "wordCountMode": "hyphenated-contracted-possessive-1-word", "projectdictionary": ["Zephyria"]}]},
			{"name": "architecture", "data": [{"type": "premise", "text": "<p>Legacy premise.</p>", "status": "done"}]},
			{"name": "strands", "data": [{"$loki": 1, "name": "Main Plot", "description": "<p>Core arc</p>", "position": 1, "status": "done"}]},
			{"name": "locations", "data": [{"$loki": 1, "location": "Harbor", "nation": "Italy", "state": "", "city": "Genoa", "description": "<p>Old port</p>", "position": 1, "status": "done"}]},
			{"name": "maincharacters", "data": [{"$loki": 1, "name": "Elena", "position": 1, "status": "tocomplete", "profileimage": "img1.png", "images": [{"name": "Portrait", "filename": "img1.png"}], "personaldata": {"status": "done", "freetextenabled": false, "questions": [{"text": "<p>Elena Rossi</p>"}]}, "lifebeforestorybeginning": {"text": "<p>Raised by the sea.</p>", "status": "done"}}]},
			{"name": "secondarycharacters", "data": [{"$loki": 1, "name": "Captain Marco", "description": "<p>Veteran sailor</p>", "position": 1, "status": "done"}]},
			{"name": "chapters", "data": [{"$loki": 1, "title": "Prologue", "position": -1}, {"$loki": 2, "title": "Departure", "position": 1, "status": "done", "reason": {"text": "<p>Set sail</p>", "status": "done"}}]},
			{"name": "scenes", "data": [{"$loki": 1, "chapterid": 2, "title": "Dawn", "position": 1, "status": "done", "revision": 0, "revisions": [{"text": "<p>Elena boarded at <b>dawn</b>.</p>", "locationid": 1, "povid": "3rdLimited", "povcharacterid": "m_1", "scenecharacters": ["m_1", "s_1"], "scenestrands": [1], "time": "2024-06-01T06:00", "timegregorian": true}]}]},
			{"name": "objects", "data": [{"$loki": 1, "name": "SE Compass"}]}
		]
	}`

	zipPath := filepath.Join(tmp, "legacy.bibisco2")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(zf)
	w1, _ := zw.Create(projUUID + "/" + projUUID + ".json")
	_, _ = w1.Write([]byte(sampleJSON))
	w2, _ := zw.Create(projUUID + "/images/img1.png")
	_, _ = w2.Write([]byte{0x89, 'P', 'N', 'G'})
	_ = zw.Close()
	_ = zf.Close()

	rep, err := ImportArchive(context.Background(), mgr, zipPath)
	if err != nil {
		t.Fatalf("ImportArchive: %v", err)
	}
	if rep.ChaptersImported != 1 || rep.ScenesImported != 1 || rep.MainCharsImported != 1 || rep.ImagesImported != 1 {
		t.Fatalf("unexpected import counts: %+v", rep)
	}
	if len(rep.SkippedSECollections) < 2 {
		t.Fatalf("expected skipped SE objects + prologue, got %v", rep.SkippedSECollections)
	}

	// Verify active SQLite project data & FK mapping
	chSvc := service.NewChapterService(mgr)
	chapters, err := chSvc.List(context.Background(), true)
	if err != nil || len(chapters) != 1 || len(chapters[0].Scenes) != 1 {
		t.Fatalf("unexpected imported chapters: %+v err=%v", chapters, err)
	}
	sc, err := service.NewSceneService(mgr).Get(context.Background(), chapters[0].Scenes[0].ID)
	if err != nil || sc.ActiveRevision == nil {
		t.Fatalf("Get scene: %v", err)
	}
	if !strings.Contains(sc.ActiveRevision.HTML, "<b>dawn</b>") {
		t.Fatalf("unexpected scene html: %s", sc.ActiveRevision.HTML)
	}
	if sc.ActiveRevision.LocationName != "Harbor" || sc.ActiveRevision.POVCharacterName != "Elena" || len(sc.ActiveRevision.CharacterRefs) != 2 || len(sc.ActiveRevision.StrandIDs) != 1 {
		t.Fatalf("FK tags did not map cleanly: %+v", sc.ActiveRevision)
	}
	dict, _ := service.NewProjectService(mgr).GetProjectDictionary(context.Background())
	if len(dict) != 1 || dict[0] != "Zephyria" {
		t.Fatalf("expected imported project dictionary word, got %v", dict)
	}
}
