package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestGlobalStorePropertiesAndProjects(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "bibisgo.db")

	store, err := OpenGlobalStore(dbPath)
	if err != nil {
		t.Fatalf("OpenGlobalStore: %v", err)
	}
	defer store.Close()

	ctx := context.Background()

	// Verify WAL mode and foreign keys
	var journalMode string
	if err := store.DB().QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("expected journal_mode=wal, got %q", journalMode)
	}

	var fk int
	if err := store.DB().QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&fk); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Fatalf("expected foreign_keys=1, got %d", fk)
	}

	// Default property seeded
	theme, err := store.GetProperty(ctx, "theme")
	if err != nil || theme != "classic" {
		t.Fatalf("expected default theme=classic, got %q (err=%v)", theme, err)
	}

	// Update property
	if err := store.SetProperty(ctx, "theme", "dark"); err != nil {
		t.Fatalf("SetProperty: %v", err)
	}
	theme, _ = store.GetProperty(ctx, "theme")
	if theme != "dark" {
		t.Fatalf("expected updated theme=dark, got %q", theme)
	}

	// Project registry CRUD
	if err := store.UpsertProject(ctx, ProjectEntry{ID: "uuid-1", Name: "Alpha Novel", Path: "uuid-1"}); err != nil {
		t.Fatalf("UpsertProject: %v", err)
	}
	if err := store.UpsertProject(ctx, ProjectEntry{ID: "uuid-2", Name: "Beta Novel", Path: "uuid-2"}); err != nil {
		t.Fatalf("UpsertProject: %v", err)
	}
	if err := store.TouchProjectOpened(ctx, "uuid-2"); err != nil {
		t.Fatalf("TouchProjectOpened: %v", err)
	}
	list, err := store.ListProjects(ctx)
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if len(list) != 2 || list[0].ID != "uuid-2" {
		t.Fatalf("expected uuid-2 first (most recently opened), got %+v", list)
	}
}
