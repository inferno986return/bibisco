package service

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

func setupTestManager(t *testing.T) *Manager {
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

	mgr := NewManager(paths, gs, nil)
	if err := mgr.ConfigureDirectories(context.Background(), filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups")); err != nil {
		t.Fatalf("ConfigureDirectories: %v", err)
	}
	t.Cleanup(func() { _ = mgr.CloseActiveProject() })
	return mgr
}

func TestFullDomainWorkflowAnalysisSearchAndBackup(t *testing.T) {
	ctx := context.Background()
	mgr := setupTestManager(t)

	projSvc := NewProjectService(mgr)
	archSvc := NewArchitectureService(mgr)
	strandSvc := NewStrandService(mgr)
	chSvc := NewChapterService(mgr)
	sceneSvc := NewSceneService(mgr)
	charSvc := NewCharacterService(mgr)
	locSvc := NewLocationService(mgr)
	imgSvc := NewImageService(mgr)
	analysisSvc := NewAnalysisService(mgr)
	searchSvc := NewSearchService(mgr)
	backupSvc := NewBackupService(mgr)

	// 1. Create Project
	meta, err := projSvc.Create(ctx, "The Silver Clock", "Jane Doe", "en-us")
	if err != nil {
		t.Fatalf("Create project: %v", err)
	}
	if meta.ProjectUUID == "" || meta.Name != "The Silver Clock" {
		t.Fatalf("unexpected meta: %+v", meta)
	}

	// 2. Architecture
	if _, err := archSvc.Save(ctx, "premise", "<p>A watchmaker finds a <b>frozen</b> hour.</p>", model.StatusDone); err != nil {
		t.Fatalf("Save premise: %v", err)
	}

	// 3. Strands, Characters, Locations
	strand, err := strandSvc.Create(ctx, "Mystery of the Clock")
	if err != nil {
		t.Fatalf("Create strand: %v", err)
	}
	mc, err := charSvc.CreateMain(ctx, "Arthur Pendelton")
	if err != nil {
		t.Fatalf("CreateMain: %v", err)
	}
	if len(mc.Sections) != 6 || len(mc.Sections[0].Answers) != 13 {
		t.Fatalf("expected 6 interview sections with 13 personaldata questions, got %d sections", len(mc.Sections))
	}
	if err := charSvc.SaveMainInterviewAnswer(ctx, mc.ID, "personaldata", 0, "<p>Arthur lives in London.</p>", model.StatusToComplete); err != nil {
		t.Fatalf("SaveMainInterviewAnswer: %v", err)
	}

	scChar, err := charSvc.CreateSecondary(ctx, "Inspector Graves")
	if err != nil {
		t.Fatalf("CreateSecondary: %v", err)
	}
	loc, err := locSvc.Create(ctx, "Clocktower", "UK", "England", "London")
	if err != nil {
		t.Fatalf("Create location: %v", err)
	}

	// Image upload & profile image
	img, err := imgSvc.AddImageFromReader(ctx, "main_character", mc.ID, "Portrait", ".png", bytes.NewReader([]byte{0x89, 'P', 'N', 'G'}), true)
	if err != nil {
		t.Fatalf("AddImageFromReader: %v", err)
	}
	mcReloaded, _ := charSvc.GetMain(ctx, mc.ID)
	if mcReloaded.ProfileImage != img.Filename || len(mcReloaded.Images) != 1 {
		t.Fatalf("expected profile image %s, got %q (%d images)", img.Filename, mcReloaded.ProfileImage, len(mcReloaded.Images))
	}

	// 4. Chapters, Scenes, Revisions, Tags
	ch1, err := chSvc.Create(ctx, "Midnight Chimes")
	if err != nil {
		t.Fatalf("Create chapter: %v", err)
	}
	if _, err := chSvc.SaveReason(ctx, ch1.ID, "<p>Establish the anomaly.</p>", model.StatusDone); err != nil {
		t.Fatalf("SaveReason: %v", err)
	}
	scene1, err := sceneSvc.Create(ctx, ch1.ID, "The Stopped Pendulum")
	if err != nil {
		t.Fatalf("Create scene: %v", err)
	}
	scene1, err = sceneSvc.SaveActiveContent(ctx, scene1.ID, "<p>Arthur stared at the <i>silver</i> clock at 12:00.</p>", model.StatusDone)
	if err != nil {
		t.Fatalf("SaveActiveContent: %v", err)
	}
	if scene1.Words != 9 {
		t.Fatalf("expected 9 words, got %d", scene1.Words)
	}

	// Verify chapter rollup became 'done'
	ch1Reloaded, _ := chSvc.Get(ctx, ch1.ID, true)
	if ch1Reloaded.Status != model.StatusDone || ch1Reloaded.Words != 9 {
		t.Fatalf("expected chapter done with 9 words, got status=%s words=%d", ch1Reloaded.Status, ch1Reloaded.Words)
	}

	// Tag scene1
	locID := loc.ID
	povID := mc.ID
	scene1, err = sceneSvc.UpdateActiveTags(ctx, scene1.ID, SceneTagsInput{
		LocationID:       &locID,
		POVType:          "3rdLimited",
		POVCharacterKind: "main",
		POVCharacterID:   &povID,
		SceneTime:        "1899-12-31T23:55",
		TimeGregorian:    true,
		CharacterRefs:    []model.CharacterRef{{Kind: "main", ID: mc.ID}, {Kind: "secondary", ID: scChar.ID}},
		StrandIDs:        []int64{strand.ID},
	})
	if err != nil {
		t.Fatalf("UpdateActiveTags: %v", err)
	}

	// Create revision 2 and edit it
	scene1, err = sceneSvc.CreateRevision(ctx, scene1.ID)
	if err != nil || scene1.ActiveRevisionNo != 2 || len(scene1.Revisions) != 2 {
		t.Fatalf("CreateRevision failed: %+v err=%v", scene1, err)
	}
	if len(scene1.ActiveRevision.CharacterRefs) != 2 || len(scene1.ActiveRevision.StrandIDs) != 1 {
		t.Fatalf("expected revision 2 to clone tags, got %+v", scene1.ActiveRevision)
	}

	// 5. Analysis Report
	report, err := analysisSvc.BuildReport(ctx)
	if err != nil {
		t.Fatalf("BuildReport: %v", err)
	}
	if report.TotalWords != 9 || len(report.POVDistribution) != 1 || len(report.CharacterDistribution) != 2 {
		t.Fatalf("unexpected analysis report: %+v", report)
	}

	// 6. Project-Wide Regex Search & Replace
	srep, err := searchSvc.Search(ctx, textutil.SearchOptions{Query: `\b12:(\d{2})\b`, IsRegex: true}, false)
	if err != nil {
		t.Fatalf("Regex Search: %v", err)
	}
	if srep.TotalOccurrences != 1 {
		t.Fatalf("expected 1 regex occurrence, got %d", srep.TotalOccurrences)
	}

	replaced, err := searchSvc.ReplaceAll(ctx, textutil.SearchOptions{
		Query:       `\b12:(\d{2})\b`,
		Replacement: `00:$1`,
		IsRegex:     true,
	}, true, true)
	if err != nil || replaced != 1 {
		t.Fatalf("ReplaceAll: replaced=%d err=%v", replaced, err)
	}
	sceneAfter, _ := sceneSvc.Get(ctx, scene1.ID)
	if !strings.Contains(sceneAfter.ActiveRevision.HTML, "00:00") {
		t.Fatalf("expected regex capture replacement in scene, got: %s", sceneAfter.ActiveRevision.HTML)
	}

	// Verify automatic BEFORE_GLOBAL_REPLACE backup was created
	backups, err := backupSvc.ListBackups(ctx)
	if err != nil || len(backups) != 1 || !strings.Contains(backups[0].Filename, "BEFORE_GLOBAL_REPLACE") {
		t.Fatalf("expected BEFORE_GLOBAL_REPLACE backup, got %+v (err=%v)", backups, err)
	}

	// 7. Dictionary
	if err := projSvc.AddProjectDictionaryWord(ctx, "Pendelton"); err != nil {
		t.Fatalf("AddProjectDictionaryWord: %v", err)
	}
	dict, _ := projSvc.GetProjectDictionary(ctx)
	if len(dict) != 1 || dict[0] != "Pendelton" {
		t.Fatalf("unexpected project dictionary: %+v", dict)
	}
}

func TestProjectIDPathTraversalRejected(t *testing.T) {
	ctx := context.Background()
	mgr := setupTestManager(t)
	projSvc := NewProjectService(mgr)

	for _, bad := range []string{"", ".", "..", "../escape", "a/b", `a\b`} {
		if _, err := projSvc.Open(ctx, bad); err == nil {
			t.Fatalf("expected Open(%q) to fail", bad)
		}
		if err := projSvc.Delete(ctx, bad); err == nil {
			t.Fatalf("expected Delete(%q) to fail", bad)
		}
	}
}

func TestBackupIfChangedRespectsScheduleAndEdits(t *testing.T) {
	ctx := context.Background()
	mgr := setupTestManager(t)
	projSvc := NewProjectService(mgr)
	backupSvc := NewBackupService(mgr)

	if _, err := projSvc.Create(ctx, "Backup Timing", "Author", "en-us"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	ps, err := mgr.ActiveProject()
	if err != nil {
		t.Fatalf("ActiveProject: %v", err)
	}

	// Simulate last backup 3 hours ago and an edit 2 hours ago (1h after backup).
	// On a 2-hour schedule, time.Since(lastBackup) >= 2h AND updatedAt > lastBackup => MUST back up.
	now := time.Now().UTC()
	lastBackup := now.Add(-3 * time.Hour).Format(time.RFC3339)
	editedAt := now.Add(-2 * time.Hour).Format(time.RFC3339)

	if _, err := ps.DB().ExecContext(ctx, `INSERT INTO backups (filename, created_at) VALUES ('old.bibisgo', ?)`, lastBackup); err != nil {
		t.Fatalf("insert backup: %v", err)
	}
	if _, err := ps.DB().ExecContext(ctx, `UPDATE project_meta SET updated_at = ? WHERE id = 1`, editedAt); err != nil {
		t.Fatalf("update meta: %v", err)
	}

	path, err := backupSvc.BackupIfChanged(ctx, 2*time.Hour)
	if err != nil || path == "" {
		t.Fatalf("expected periodic backup to fire, got path=%q err=%v", path, err)
	}

	// Immediately calling again with no newer edit must skip even with minDelta=0.
	path2, err := backupSvc.BackupIfChanged(ctx, 0)
	if err != nil || path2 != "" {
		t.Fatalf("expected no-op backup when unchanged, got path=%q err=%v", path2, err)
	}
}

func TestLocationFineGrainedAttributesAndHierarchy(t *testing.T) {
	ctx := context.Background()
	mgr := setupTestManager(t)
	if _, err := NewProjectService(mgr).Create(ctx, "Hierarchy Novel", "Author", "en-gb"); err != nil {
		t.Fatalf("Create project: %v", err)
	}
	locSvc := NewLocationService(mgr)

	castle, err := locSvc.CreateWithParent(ctx, nil, "Blackwood Manor", "UK", "Yorkshire", "York", "Stately Home", "both")
	if err != nil {
		t.Fatalf("CreateWithParent root: %v", err)
	}
	wing, err := locSvc.CreateWithParent(ctx, &castle.ID, "East Wing", "", "", "", "Residential Wing", "interior")
	if err != nil {
		t.Fatalf("CreateWithParent child: %v", err)
	}
	if wing.Nation != "UK" || wing.State != "Yorkshire" || wing.City != "York" {
		t.Fatalf("expected child sub-location to inherit parent geo values, got %+v", wing)
	}
	study, err := locSvc.CreateWithParent(ctx, &wing.ID, "Secret Study", "", "", "", "Hidden Office", "interior")
	if err != nil {
		t.Fatalf("CreateWithParent grandchild: %v", err)
	}

	// Cycle guard: castle cannot be moved underneath its own descendant (study)
	if _, err := locSvc.UpdateDetails(ctx, castle.ID, LocationUpdateInput{
		ParentID: &study.ID,
		Location: castle.Location,
	}); err == nil {
		t.Fatalf("expected cyclic parent move to fail")
	}

	// Update fine-grained fields & verify Maps/what3words URLs
	updated, err := locSvc.UpdateDetails(ctx, castle.ID, LocationUpdateInput{
		Location:        "Blackwood Manor",
		Nation:          "UK",
		State:           "Yorkshire",
		City:            "York",
		Address:         "14 Moorland Lane",
		PostalCode:      "YO1 7EP",
		Phone:           "0113 496 0421",
		Coordinates:     "53.9591, -1.0815",
		What3Words:      "///index.home.raft",
		BuildingPurpose: "Stately Home",
		SettingType:     "both",
		HTML:            "<p>Stone manor on the moors.</p>",
		Status:          "done",
	})
	if err != nil {
		t.Fatalf("UpdateDetails: %v", err)
	}
	if updated.GoogleMapsURL() == "" || updated.What3WordsURL() != "https://what3words.com/index.home.raft" {
		t.Fatalf("unexpected external map URLs: maps=%q w3w=%q", updated.GoogleMapsURL(), updated.What3WordsURL())
	}

	// Verify ancestors chain and nested tree
	anc, err := locSvc.Ancestors(ctx, study.ID)
	if err != nil || len(anc) != 2 || anc[0].ID != castle.ID || anc[1].ID != wing.ID {
		t.Fatalf("unexpected ancestors for study: %+v err=%v", anc, err)
	}
	all, _ := locSvc.List(ctx)
	tree := BuildLocationTree(all)
	if len(tree) != 1 || len(tree[0].SubLocations) != 1 || len(tree[0].SubLocations[0].SubLocations) != 1 {
		t.Fatalf("unexpected 3-level location tree: %+v", tree)
	}
}
