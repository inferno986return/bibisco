package service

import (
	"context"
	"fmt"

	"bibisgo/internal/textutil"
)

// SearchHit represents matches found within a single document entity/section.
type SearchHit struct {
	Category   string                  // "scene", "chapter", "architecture", "strand", "main_character", "secondary_character", "location"
	EntityID   int64
	SubKey     string
	Title      string
	Subtitle   string
	URL        string
	Count      int
	Snippets   []textutil.MatchSnippet
}

// SearchReport summarizes a project-wide literal or regex search.
type SearchReport struct {
	Query            string
	TotalOccurrences int
	Hits             []SearchHit
}

// SearchService executes project-wide literal and regular expression Find & Replace.
type SearchService struct {
	mgr *Manager
}

func NewSearchService(mgr *Manager) *SearchService {
	return &SearchService{mgr: mgr}
}

func (s *SearchService) Search(ctx context.Context, opts textutil.SearchOptions, onlyScenes bool) (*SearchReport, error) {
	if _, err := textutil.CompileSearch(opts); err != nil {
		return nil, err
	}
	report := &SearchReport{Query: opts.Query}

	addHits := func(category string, entityID int64, subKey, title, subtitle, url, html string) error {
		snippets, err := textutil.FindInHTML(html, opts)
		if err != nil {
			return err
		}
		if len(snippets) == 0 {
			return nil
		}
		report.TotalOccurrences += len(snippets)
		report.Hits = append(report.Hits, SearchHit{
			Category: category,
			EntityID: entityID,
			SubKey:   subKey,
			Title:    title,
			Subtitle: subtitle,
			URL:      url,
			Count:    len(snippets),
			Snippets: snippets,
		})
		return nil
	}

	// 1. Chapters & Active Scenes
	chapters, err := NewChapterService(s.mgr).List(ctx, true)
	if err != nil {
		return nil, err
	}
	sceneSvc := NewSceneService(s.mgr)
	for _, ch := range chapters {
		if !onlyScenes {
			_ = addHits("chapter", ch.ID, "reason", ch.Title, "Chapter Reason", fmt.Sprintf("/chapters/%d/reason", ch.ID), ch.ReasonHTML)
			_ = addHits("chapter", ch.ID, "notes", ch.Title, "Chapter Notes", fmt.Sprintf("/chapters/%d/notes", ch.ID), ch.NotesHTML)
		}
		for _, sc := range ch.Scenes {
			full, err := sceneSvc.Get(ctx, sc.ID)
			if err != nil || full.ActiveRevision == nil {
				continue
			}
			_ = addHits("scene", sc.ID, "text", sc.Title, fmt.Sprintf("Chapter %d: %s", ch.Position, ch.Title),
				fmt.Sprintf("/chapters/%d/scenes/%d", ch.ID, sc.ID), full.ActiveRevision.HTML)
		}
	}

	if onlyScenes {
		return report, nil
	}

	// 2. Architecture
	archItems, _ := NewArchitectureService(s.mgr).List(ctx)
	for _, it := range archItems {
		_ = addHits("architecture", 0, it.Type, it.Type, "Architecture", "/architecture/"+it.Type, it.HTML)
	}

	// 3. Strands
	strands, _ := NewStrandService(s.mgr).List(ctx)
	for _, st := range strands {
		_ = addHits("strand", st.ID, "description", st.Name, "Narrative Strand", fmt.Sprintf("/strands/%d", st.ID), st.Description)
	}

	// 4. Main Characters
	charSvc := NewCharacterService(s.mgr)
	mainChars, _ := charSvc.ListMain(ctx)
	for _, mc := range mainChars {
		full, err := charSvc.GetMain(ctx, mc.ID)
		if err != nil {
			continue
		}
		_ = addHits("main_character", full.ID, "lifebeforestorybeginning", full.Name, "Life before story",
			fmt.Sprintf("/characters/main/%d/section/lifebeforestorybeginning", full.ID), full.LifeBeforeHTML)
		_ = addHits("main_character", full.ID, "conflict", full.Name, "Conflict",
			fmt.Sprintf("/characters/main/%d/section/conflict", full.ID), full.ConflictHTML)
		_ = addHits("main_character", full.ID, "evolutionduringthestory", full.Name, "Evolution",
			fmt.Sprintf("/characters/main/%d/section/evolutionduringthestory", full.ID), full.EvolutionHTML)

		for _, sec := range full.Sections {
			if sec.FreeTextEnabled {
				_ = addHits("main_character", full.ID, sec.SectionKey+":freetext", full.Name, sec.SectionKey+" (Free text)",
					fmt.Sprintf("/characters/main/%d/interview/%s", full.ID, sec.SectionKey), sec.FreeTextHTML)
			} else {
				for _, ans := range sec.Answers {
					_ = addHits("main_character", full.ID, fmt.Sprintf("%s:%d", sec.SectionKey, ans.QuestionIndex),
						full.Name, fmt.Sprintf("%s Q%d", sec.SectionKey, ans.QuestionIndex+1),
						fmt.Sprintf("/characters/main/%d/interview/%s?q=%d", full.ID, sec.SectionKey, ans.QuestionIndex), ans.AnswerHTML)
				}
			}
		}
	}

	// 5. Secondary Characters
	secChars, _ := charSvc.ListSecondary(ctx)
	for _, sc := range secChars {
		_ = addHits("secondary_character", sc.ID, "description", sc.Name, "Secondary Character",
			fmt.Sprintf("/characters/secondary/%d", sc.ID), sc.Description)
	}

	// 6. Locations
	locs, _ := NewLocationService(s.mgr).List(ctx)
	for _, l := range locs {
		_ = addHits("location", l.ID, "description", l.FullName(), "Location",
			fmt.Sprintf("/locations/%d", l.ID), l.Description)
	}

	return report, nil
}

// ReplaceAll runs a safe project-wide literal or regex replace across active scenes (and optionally all CE entities).
// Automatically creates a BEFORE_GLOBAL_REPLACE backup if a backup directory is configured.
func (s *SearchService) ReplaceAll(ctx context.Context, opts textutil.SearchOptions, onlyScenes bool, createBackup bool) (int, error) {
	if _, err := textutil.CompileSearch(opts); err != nil {
		return 0, err
	}
	if createBackup {
		_, _ = NewBackupService(s.mgr).CreateBackup(ctx, "BEFORE_GLOBAL_REPLACE")
	}

	totalReplaced := 0
	chSvc := NewChapterService(s.mgr)
	sceneSvc := NewSceneService(s.mgr)
	chapters, err := chSvc.List(ctx, true)
	if err != nil {
		return 0, err
	}

	for _, ch := range chapters {
		if !onlyScenes {
			if updated, n, err := textutil.ReplaceInHTML(ch.ReasonHTML, opts); err == nil && n > 0 {
				if _, err := chSvc.SaveReason(ctx, ch.ID, updated, ch.ReasonStatus); err != nil {
					return totalReplaced, err
				}
				totalReplaced += n
			}
			if updated, n, err := textutil.ReplaceInHTML(ch.NotesHTML, opts); err == nil && n > 0 {
				if _, err := chSvc.SaveNotes(ctx, ch.ID, updated); err != nil {
					return totalReplaced, err
				}
				totalReplaced += n
			}
		}
		for _, sc := range ch.Scenes {
			full, err := sceneSvc.Get(ctx, sc.ID)
			if err != nil || full.ActiveRevision == nil {
				continue
			}
			if updated, n, err := textutil.ReplaceInHTML(full.ActiveRevision.HTML, opts); err == nil && n > 0 {
				if _, err := sceneSvc.SaveActiveContent(ctx, sc.ID, updated, full.Status); err != nil {
					return totalReplaced, err
				}
				totalReplaced += n
			}
		}
	}

	if onlyScenes {
		return totalReplaced, nil
	}

	archSvc := NewArchitectureService(s.mgr)
	archItems, _ := archSvc.List(ctx)
	for _, it := range archItems {
		if updated, n, err := textutil.ReplaceInHTML(it.HTML, opts); err == nil && n > 0 {
			if _, err := archSvc.Save(ctx, it.Type, updated, it.Status); err != nil {
				return totalReplaced, err
			}
			totalReplaced += n
		}
	}

	strandSvc := NewStrandService(s.mgr)
	strands, _ := strandSvc.List(ctx)
	for _, st := range strands {
		if updated, n, err := textutil.ReplaceInHTML(st.Description, opts); err == nil && n > 0 {
			if _, err := strandSvc.Update(ctx, st.ID, st.Name, updated, st.Status); err != nil {
				return totalReplaced, err
			}
			totalReplaced += n
		}
	}

	charSvc := NewCharacterService(s.mgr)
	mainChars, _ := charSvc.ListMain(ctx)
	for _, mc := range mainChars {
		full, err := charSvc.GetMain(ctx, mc.ID)
		if err != nil {
			continue
		}
		for _, pair := range []struct {
			key, html, status string
		}{
			{"lifebeforestorybeginning", full.LifeBeforeHTML, full.LifeBeforeStatus},
			{"conflict", full.ConflictHTML, full.ConflictStatus},
			{"evolutionduringthestory", full.EvolutionHTML, full.EvolutionStatus},
		} {
			if updated, n, err := textutil.ReplaceInHTML(pair.html, opts); err == nil && n > 0 {
				if _, err := charSvc.SaveMainNarrativeSection(ctx, full.ID, pair.key, updated, pair.status); err != nil {
					return totalReplaced, err
				}
				totalReplaced += n
			}
		}
		for _, sec := range full.Sections {
			if sec.FreeTextEnabled {
				if updated, n, err := textutil.ReplaceInHTML(sec.FreeTextHTML, opts); err == nil && n > 0 {
					if err := charSvc.SaveMainInterviewFreeText(ctx, full.ID, sec.SectionKey, true, updated, sec.Status); err != nil {
						return totalReplaced, err
					}
					totalReplaced += n
				}
			} else {
				for _, ans := range sec.Answers {
					if updated, n, err := textutil.ReplaceInHTML(ans.AnswerHTML, opts); err == nil && n > 0 {
						if err := charSvc.SaveMainInterviewAnswer(ctx, full.ID, sec.SectionKey, ans.QuestionIndex, updated, sec.Status); err != nil {
							return totalReplaced, err
						}
						totalReplaced += n
					}
				}
			}
		}
	}

	secChars, _ := charSvc.ListSecondary(ctx)
	for _, sc := range secChars {
		if updated, n, err := textutil.ReplaceInHTML(sc.Description, opts); err == nil && n > 0 {
			if _, err := charSvc.UpdateSecondary(ctx, sc.ID, sc.Name, updated, sc.Status); err != nil {
				return totalReplaced, err
			}
			totalReplaced += n
		}
	}

	locSvc := NewLocationService(s.mgr)
	locs, _ := locSvc.List(ctx)
	for _, l := range locs {
		if updated, n, err := textutil.ReplaceInHTML(l.Description, opts); err == nil && n > 0 {
			if _, err := locSvc.Update(ctx, l.ID, l.Location, l.Nation, l.State, l.City, updated, l.Status); err != nil {
				return totalReplaced, err
			}
			totalReplaced += n
		}
	}

	return totalReplaced, nil
}
