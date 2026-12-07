package scrivener

import (
	"context"
	"fmt"
	"html"
	"strings"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// ImportReport summarizes what was created from a Scrivener project.
type ImportReport struct {
	ProjectID          string `json:"projectId"`
	ProjectName        string `json:"projectName"`
	ChaptersImported   int    `json:"chaptersImported"`
	ScenesImported     int    `json:"scenesImported"`
	CharactersImported int    `json:"charactersImported"`
	LocationsImported  int    `json:"locationsImported"`
}

// ImportProject parses a Scrivener .scriv directory or .scriv.zip archive and imports it into a new Bibis-go SQLite project.
func ImportProject(ctx context.Context, mgr *service.Manager, sourcePath, overrideName, author, language string) (*ImportReport, error) {
	preview, err := Parse(sourcePath)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(overrideName)
	if name == "" {
		name = preview.ProjectName
	}
	if name == "" {
		name = "Imported Scrivener Project"
	}

	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, name, author, language)
	if err != nil {
		return nil, err
	}

	chSvc := service.NewChapterService(mgr)
	sceneSvc := service.NewSceneService(mgr)
	charSvc := service.NewCharacterService(mgr)
	locSvc := service.NewLocationService(mgr)

	report := &ImportReport{
		ProjectID:   meta.ProjectUUID,
		ProjectName: meta.Name,
	}

	for ci, pch := range preview.Chapters {
		chTitle := pch.Title
		if chTitle == "" {
			chTitle = fmt.Sprintf("Chapter %d", ci+1)
		}
		ch, err := chSvc.Create(ctx, chTitle)
		if err != nil {
			return nil, err
		}
		if pch.Synopsis != "" {
			_, _ = chSvc.SaveReason(ctx, ch.ID, "<p>"+html.EscapeString(pch.Synopsis)+"</p>", model.StatusToComplete)
		}
		if pch.Notes != "" {
			_, _ = chSvc.SaveNotes(ctx, ch.ID, pch.Notes)
		}
		report.ChaptersImported++

		for si, psc := range pch.Scenes {
			scTitle := psc.Title
			if scTitle == "" {
				scTitle = fmt.Sprintf("Scene %d", si+1)
			}
			sc, err := sceneSvc.Create(ctx, ch.ID, scTitle)
			if err != nil {
				return nil, err
			}
			status := model.StatusTodo
			if strings.TrimSpace(psc.HTML) != "" {
				status = model.StatusToComplete
			}
			if _, err := sceneSvc.SaveActiveContent(ctx, sc.ID, psc.HTML, status); err != nil {
				return nil, err
			}
			report.ScenesImported++
		}
	}

	for _, pchar := range preview.Characters {
		if pchar.Title == "" {
			continue
		}
		sc, err := charSvc.CreateSecondary(ctx, pchar.Title)
		if err != nil {
			continue
		}
		desc := pchar.HTML
		if desc == "" && pchar.Synopsis != "" {
			desc = "<p>" + html.EscapeString(pchar.Synopsis) + "</p>"
		}
		status := model.StatusTodo
		if desc != "" {
			status = model.StatusToComplete
		}
		_, _ = charSvc.UpdateSecondary(ctx, sc.ID, sc.Name, desc, status)
		report.CharactersImported++
	}

	for _, ploc := range preview.Locations {
		if ploc.Title == "" {
			continue
		}
		loc, err := locSvc.Create(ctx, ploc.Title, "", "", "")
		if err != nil {
			continue
		}
		desc := ploc.HTML
		if desc == "" && ploc.Synopsis != "" {
			desc = "<p>" + html.EscapeString(ploc.Synopsis) + "</p>"
		}
		status := model.StatusTodo
		if desc != "" {
			status = model.StatusToComplete
		}
		_, _ = locSvc.Update(ctx, loc.ID, loc.Location, "", "", "", desc, status)
		report.LocationsImported++
	}

	return report, nil
}
