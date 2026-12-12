package sample_test

import (
	"context"
	"path/filepath"
	"testing"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/sample"
	"bibisgo/internal/service"
	"bibisgo/internal/textutil"
)

func TestInstallBartlebySample(t *testing.T) {
	ctx := context.Background()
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
	if err := mgr.ConfigureDirectories(ctx, filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups")); err != nil {
		t.Fatalf("ConfigureDirectories: %v", err)
	}

	meta, err := sample.InstallBartlebySample(ctx, mgr)
	if err != nil {
		t.Fatalf("InstallBartlebySample: %v", err)
	}
	if meta.Author != "Herman Melville" {
		t.Fatalf("unexpected author: %+v", meta)
	}

	sum, err := service.NewProjectService(mgr).GetSummary(ctx)
	if err != nil {
		t.Fatalf("GetSummary: %v", err)
	}
	if sum.ChaptersCount != 6 || sum.ScenesCount != 13 || sum.MainCharactersCount != 2 ||
		sum.SecondaryCharsCount != 4 || sum.LocationsCount != 5 || sum.FoodsCount != 2 || sum.StrandsCount != 3 ||
		sum.ArchitectureComplete != 3 {
		t.Fatalf("unexpected sample summary: %+v", sum)
	}
	if sum.TotalWords < 13000 {
		t.Fatalf("expected full Bartleby text (>13,000 words), got %d", sum.TotalWords)
	}

	// Verify Regex search works on Bartleby's iconic refrain
	srep, err := service.NewSearchService(mgr).Search(ctx, textutil.SearchOptions{
		Query:   `prefer not to\b`,
		IsRegex: true,
	}, true)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if srep.TotalOccurrences < 15 {
		t.Fatalf("expected >= 15 occurrences of 'prefer not to', got %d", srep.TotalOccurrences)
	}

	// Verify Analysis report populates all dimensions
	arep, err := service.NewAnalysisService(mgr).BuildReport(ctx)
	if err != nil {
		t.Fatalf("BuildReport: %v", err)
	}
	if len(arep.Chapters) != 6 || len(arep.POVDistribution) != 1 || len(arep.StrandDistribution) != 3 {
		t.Fatalf("unexpected analysis report: chapters=%d pov=%d strands=%d",
			len(arep.Chapters), len(arep.POVDistribution), len(arep.StrandDistribution))
	}
}

func TestInstallAllTenSamplesAndCompleteCharacterSheets(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	t.Setenv("BIBISGO_DATA_DIR", filepath.Join(tmp, "appdata"))
	paths, _ := config.ResolvePaths()
	gs, _ := db.OpenGlobalStore(paths.GlobalDBPath)
	defer gs.Close()

	mgr := service.NewManager(paths, gs, nil)
	defer mgr.CloseActiveProject()
	_ = mgr.ConfigureDirectories(ctx, filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups"))

	cat := sample.Catalog()
	if len(cat) != 10 {
		t.Fatalf("expected 10 samples in catalog, got %d", len(cat))
	}

	expectedMinChapters := map[string]int{
		"bartleby":   6,
		"kalila":     6,
		"esther":     11, // 10 biblical chapters + optional Hamantaschen recipe appendix
		"dracula":    6,
		"carmilla":   17,
		"macbeth":    5,
		"matthew":    28,
		"aeneid":     12,
		"magi":       3,
		"monkeyspaw": 3,
	}
	for _, info := range cat {
		meta, err := sample.Install(ctx, mgr, info.ID)
		if err != nil {
			t.Fatalf("Install(%s): %v", info.ID, err)
		}
		if info.ID == "kalila" && meta.Language != "ar" {
			t.Fatalf("expected kalila sample language 'ar', got %q", meta.Language)
		}
		if info.ID == "esther" && meta.Language != "he" {
			t.Fatalf("expected esther sample language 'he', got %q", meta.Language)
		}
		sum, err := service.NewProjectService(mgr).GetSummary(ctx)
		if err != nil {
			t.Fatalf("GetSummary(%s): %v", info.ID, err)
		}
		if sum.ChaptersCount < expectedMinChapters[info.ID] || sum.TotalWords == 0 || sum.FoodsCount == 0 {
			t.Fatalf("sample %s (%s) unexpected summary (expected foods > 0): %+v", info.ID, meta.Name, sum)
		}
		// Verify every sample includes hierarchical sub-locations
		locs, err := service.NewLocationService(mgr).List(ctx)
		if err != nil {
			t.Fatalf("List locations(%s): %v", info.ID, err)
		}
		hasSub := false
		for _, l := range locs {
			if l.ParentID != nil {
				hasSub = true
				break
			}
		}
		if !hasSub {
			t.Fatalf("sample %s expected at least one nested sub-location", info.ID)
		}
		// Verify every Main Character in every sample has a 100% completed character sheet
		charSvc := service.NewCharacterService(mgr)
		mainChars, err := charSvc.ListMain(ctx)
		if err != nil {
			t.Fatalf("ListMain(%s): %v", info.ID, err)
		}
		if len(mainChars) == 0 {
			t.Fatalf("sample %s expected main characters", info.ID)
		}
		for _, mc := range mainChars {
			if mc.Status != model.StatusDone {
				t.Fatalf("sample %s main character %q expected status 'done', got %q", info.ID, mc.Name, mc.Status)
			}
			if mc.Words < 50 {
				t.Fatalf("sample %s main character %q expected detailed character sheet (>=50 words), got %d", info.ID, mc.Name, mc.Words)
			}
			if info.ID == "esther" {
				full, err := charSvc.GetMain(ctx, mc.ID)
				if err != nil || !full.Ocean.Configured {
					t.Fatalf("esther main character %q expected configured OCEAN profile", mc.Name)
				}
			}
		}
		if info.ID == "esther" {
			// Verify Hamantaschen recipe is included in the Esther sample
			rep, err := service.NewSearchService(mgr).Search(ctx, textutil.SearchOptions{Query: "Hamantaschen"}, true)
			if err != nil || rep.TotalOccurrences == 0 {
				t.Fatalf("expected Hamantaschen recipe in Esther sample, err=%v occ=%v", err, rep)
			}
		}
	}
}
