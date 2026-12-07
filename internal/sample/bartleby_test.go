package sample_test

import (
	"context"
	"path/filepath"
	"testing"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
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
		sum.SecondaryCharsCount != 4 || sum.LocationsCount != 4 || sum.StrandsCount != 3 ||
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
