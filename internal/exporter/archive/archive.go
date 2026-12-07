package archive

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"bibisgo/internal/service"
)

// ExportBibisgoArchive exports a native SQLite snapshot + images/ into a .bibisgo ZIP archive.
func ExportBibisgoArchive(ctx context.Context, mgr *service.Manager, destZipPath string) error {
	return service.NewBackupService(mgr).WriteProjectArchive(ctx, destZipPath)
}

// ExportLegacyBibisco2 serializes the active SQLite project into a legacy LokiJS .bibisco2 ZIP archive
// compatible with upstream bibisco Community Edition.
func ExportLegacyBibisco2(ctx context.Context, mgr *service.Manager, destZipPath string) error {
	ps, err := mgr.ActiveProject()
	if err != nil {
		return err
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		return err
	}
	projSvc := service.NewProjectService(mgr)
	archItems, _ := service.NewArchitectureService(mgr).List(ctx)
	strands, _ := service.NewStrandService(mgr).List(ctx)
	locs, _ := service.NewLocationService(mgr).List(ctx)
	charSvc := service.NewCharacterService(mgr)
	mainList, _ := charSvc.ListMain(ctx)
	secChars, _ := charSvc.ListSecondary(ctx)
	chapters, _ := service.NewChapterService(mgr).List(ctx, true)
	sceneSvc := service.NewSceneService(mgr)
	dictWords, _ := projSvc.GetProjectDictionary(ctx)

	// Build LokiJS collections matching original bibisco schema
	projectCol := []any{map[string]any{
		"$loki":             1,
		"id":                meta.ProjectUUID,
		"name":              meta.Name,
		"author":            meta.Author,
		"language":          meta.Language,
		"bibiscoVersion":    "4.0.0",
		"lastScenetimeTag":  meta.LastSceneTime,
		"wordCountMode":     meta.WordCountMode,
		"lastsave":          meta.UpdatedAt,
		"projectdictionary": dictWords,
	}}

	archCol := make([]any, 0, len(archItems))
	for i, it := range archItems {
		archCol = append(archCol, map[string]any{
			"$loki":      i + 1,
			"type":       it.Type,
			"text":       it.HTML,
			"status":     it.Status,
			"words":      it.Words,
			"characters": it.Characters,
			"position":   i + 1,
			"lastsave":   it.UpdatedAt,
		})
	}

	strandCol := make([]any, 0, len(strands))
	for _, st := range strands {
		strandCol = append(strandCol, map[string]any{
			"$loki":       st.ID,
			"name":        st.Name,
			"description": st.Description,
			"position":    st.Position,
			"status":      st.Status,
			"words":       st.Words,
			"characters":  st.Characters,
			"lastsave":    st.UpdatedAt,
		})
	}

	locCol := make([]any, 0, len(locs))
	for _, l := range locs {
		full, _ := service.NewLocationService(mgr).Get(ctx, l.ID)
		imgs := make([]map[string]string, 0)
		if full != nil {
			for _, im := range full.Images {
				imgs = append(imgs, map[string]string{"name": im.Name, "filename": im.Filename})
			}
		}
		locCol = append(locCol, map[string]any{
			"$loki":        l.ID,
			"location":     l.Location,
			"nation":       l.Nation,
			"state":        l.State,
			"city":         l.City,
			"description":  l.Description,
			"profileimage": l.ProfileImage,
			"images":       imgs,
			"position":     l.Position,
			"status":       l.Status,
			"words":        l.Words,
			"characters":   l.Characters,
			"lastsave":     l.UpdatedAt,
		})
	}

	mainCol := make([]any, 0, len(mainList))
	for _, mc := range mainList {
		full, err := charSvc.GetMain(ctx, mc.ID)
		if err != nil {
			continue
		}
		imgs := make([]map[string]string, 0, len(full.Images))
		for _, im := range full.Images {
			imgs = append(imgs, map[string]string{"name": im.Name, "filename": im.Filename})
		}
		doc := map[string]any{
			"$loki":        full.ID,
			"name":         full.Name,
			"profileimage": full.ProfileImage,
			"images":       imgs,
			"position":     full.Position,
			"status":       full.Status,
			"words":        full.Words,
			"characters":   full.Characters,
			"lastsave":     full.UpdatedAt,
			"lifebeforestorybeginning": map[string]any{
				"text": full.LifeBeforeHTML, "status": full.LifeBeforeStatus, "words": full.LifeBeforeWords, "characters": full.LifeBeforeChars,
			},
			"conflict": map[string]any{
				"text": full.ConflictHTML, "status": full.ConflictStatus, "words": full.ConflictWords, "characters": full.ConflictChars,
			},
			"evolutionduringthestory": map[string]any{
				"text": full.EvolutionHTML, "status": full.EvolutionStatus, "words": full.EvolutionWords, "characters": full.EvolutionChars,
			},
		}
		for _, sec := range full.Sections {
			qs := make([]map[string]any, 0, len(sec.Answers))
			for _, a := range sec.Answers {
				qs = append(qs, map[string]any{"text": a.AnswerHTML, "words": a.Words, "characters": a.Characters})
			}
			doc[sec.SectionKey] = map[string]any{
				"freetext":           sec.FreeTextHTML,
				"freetextenabled":    sec.FreeTextEnabled,
				"freetextwords":      sec.FreeTextWords,
				"freetextcharacters": sec.FreeTextChars,
				"status":             sec.Status,
				"questions":          qs,
			}
		}
		mainCol = append(mainCol, doc)
	}

	secCol := make([]any, 0, len(secChars))
	for _, sc := range secChars {
		full, _ := charSvc.GetSecondary(ctx, sc.ID)
		imgs := make([]map[string]string, 0)
		if full != nil {
			for _, im := range full.Images {
				imgs = append(imgs, map[string]string{"name": im.Name, "filename": im.Filename})
			}
		}
		secCol = append(secCol, map[string]any{
			"$loki":        sc.ID,
			"name":         sc.Name,
			"description":  sc.Description,
			"profileimage": sc.ProfileImage,
			"images":       imgs,
			"position":     sc.Position,
			"status":       sc.Status,
			"words":        sc.Words,
			"characters":   sc.Characters,
			"lastsave":     sc.UpdatedAt,
		})
	}

	chCol := make([]any, 0, len(chapters))
	sceneCol := make([]any, 0)
	for _, ch := range chapters {
		chCol = append(chCol, map[string]any{
			"$loki":      ch.ID,
			"title":      ch.Title,
			"position":   ch.Position,
			"status":     ch.Status,
			"words":      ch.Words,
			"characters": ch.Characters,
			"lastsave":   ch.UpdatedAt,
			"reason": map[string]any{
				"text": ch.ReasonHTML, "status": ch.ReasonStatus, "words": ch.ReasonWords, "characters": ch.ReasonCharacters, "lastsave": ch.ReasonUpdatedAt,
			},
			"notes": map[string]any{
				"text": ch.NotesHTML, "status": nil, "words": ch.NotesWords, "characters": ch.NotesCharacters, "lastsave": ch.NotesUpdatedAt,
			},
		})
		for _, sc := range ch.Scenes {
			full, err := sceneSvc.Get(ctx, sc.ID)
			if err != nil {
				continue
			}
			revs := make([]map[string]any, 0, len(full.Revisions))
			activeIdx := 0
			for idx, r := range full.Revisions {
				if r.RevisionNo == full.ActiveRevisionNo {
					activeIdx = idx
				}
				chars := make([]string, 0, len(r.CharacterRefs))
				for _, cr := range r.CharacterRefs {
					prefix := "m_"
					if cr.Kind == "secondary" {
						prefix = "s_"
					}
					chars = append(chars, fmt.Sprintf("%s%d", prefix, cr.ID))
				}
				povChar := ""
				if r.POVCharacterID != nil && r.POVCharacterKind != "" {
					prefix := "m_"
					if r.POVCharacterKind == "secondary" {
						prefix = "s_"
					}
					povChar = fmt.Sprintf("%s%d", prefix, *r.POVCharacterID)
				}
				revs = append(revs, map[string]any{
					"text":            r.HTML,
					"words":           r.Words,
					"characters":      r.Characters,
					"locationid":      r.LocationID,
					"povid":           r.POVType,
					"povcharacterid":  povChar,
					"scenecharacters": chars,
					"scenestrands":    r.StrandIDs,
					"time":            r.SceneTime,
					"timegregorian":   r.TimeGregorian,
				})
			}
			sceneCol = append(sceneCol, map[string]any{
				"$loki":      full.ID,
				"chapterid":  full.ChapterID,
				"title":      full.Title,
				"position":   full.Position,
				"revision":   activeIdx,
				"revisions":  revs,
				"status":     full.Status,
				"words":      full.Words,
				"characters": full.Characters,
				"lastsave":   full.UpdatedAt,
			})
		}
	}

	payload := map[string]any{
		"filename":        meta.ProjectUUID + ".json",
		"databaseVersion": 1.1,
		"engineVersion":   1.1,
		"collections": []map[string]any{
			{"name": "project", "data": projectCol},
			{"name": "architecture", "data": archCol},
			{"name": "strands", "data": strandCol},
			{"name": "chapters", "data": chCol},
			{"name": "scenes", "data": sceneCol},
			{"name": "maincharacters", "data": mainCol},
			{"name": "secondarycharacters", "data": secCol},
			{"name": "locations", "data": locCol},
			{"name": "backups", "data": []any{}},
		},
	}

	rawJSON, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	f, err := os.Create(destZipPath)
	if err != nil {
		return err
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	jw, err := zw.Create(meta.ProjectUUID + "/" + meta.ProjectUUID + ".json")
	if err != nil {
		_ = zw.Close()
		return err
	}
	if _, err := jw.Write(rawJSON); err != nil {
		_ = zw.Close()
		return err
	}

	entries, err := os.ReadDir(ps.ImagesDir())
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			imgFile, err := os.Open(filepath.Join(ps.ImagesDir(), e.Name()))
			if err != nil {
				continue
			}
			iw, err := zw.Create(meta.ProjectUUID + "/images/" + e.Name())
			if err == nil {
				_, _ = io.Copy(iw, imgFile)
			}
			_ = imgFile.Close()
		}
	}
	return zw.Close()
}
