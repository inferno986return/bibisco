package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"bibisgo/internal/model"
)

// ChapterLengthPoint holds word/char counts for one chapter.
type ChapterLengthPoint struct {
	ChapterID  int64
	Position   int
	Title      string
	Words      int
	Characters int
}

// DistributionRow holds a binary chapter-presence matrix row (matching original Bibisco Analysis).
type DistributionRow struct {
	Label      string
	Kind       string // optional metadata (e.g. "main"/"secondary" or POV type)
	Presence   []bool // parallel to Chapters
	Count      int
	Percentage float64
}

// CharacterAppearance represents one scene appearance of a character in chronological order.
type CharacterAppearance struct {
	ChapterID     int64
	ChapterPos    int
	ChapterTitle  string
	SceneID       int64
	ScenePos      int
	SceneTitle    string
	LocationName  string
	SceneTime     string
	TimeGregorian bool
}

// CharacterAppearanceGroup groups chronological appearances for one character.
type CharacterAppearanceGroup struct {
	CharacterKey  string
	CharacterName string
	Kind          string
	Appearances   []CharacterAppearance
}

// AnalysisReport aggregates all Community Edition manuscript analytics.
type AnalysisReport struct {
	Chapters              []ChapterLengthPoint
	TotalWords            int
	TotalCharacters       int
	MaxChapterWords       int
	CharacterDistribution []DistributionRow
	LocationDistribution  []DistributionRow
	StrandDistribution    []DistributionRow
	POVDistribution       []DistributionRow
	CharacterAppearances  []CharacterAppearanceGroup
}

type AnalysisService struct {
	mgr *Manager
}

func NewAnalysisService(mgr *Manager) *AnalysisService {
	return &AnalysisService{mgr: mgr}
}

func (s *AnalysisService) BuildReport(ctx context.Context) (*AnalysisReport, error) {
	chapters, err := NewChapterService(s.mgr).List(ctx, true)
	if err != nil {
		return nil, err
	}
	sceneSvc := NewSceneService(s.mgr)
	charSvc := NewCharacterService(s.mgr)
	locSvc := NewLocationService(s.mgr)
	strandSvc := NewStrandService(s.mgr)

	mainChars, _ := charSvc.ListMain(ctx)
	secChars, _ := charSvc.ListSecondary(ctx)
	locations, _ := locSvc.List(ctx)
	strands, _ := strandSvc.List(ctx)

	report := &AnalysisReport{}

	// Load active revisions for every scene
	type sceneWithRev struct {
		chapter model.Chapter
		scene   model.Scene
		rev     model.SceneRevision
	}
	chapterScenes := make([][]sceneWithRev, len(chapters))

	for ci, ch := range chapters {
		pt := ChapterLengthPoint{
			ChapterID:  ch.ID,
			Position:   ch.Position,
			Title:      ch.Title,
			Words:      ch.Words,
			Characters: ch.Characters,
		}
		report.Chapters = append(report.Chapters, pt)
		report.TotalWords += ch.Words
		report.TotalCharacters += ch.Characters
		if ch.Words > report.MaxChapterWords {
			report.MaxChapterWords = ch.Words
		}

		for _, sc := range ch.Scenes {
			fullScene, err := sceneSvc.Get(ctx, sc.ID)
			if err != nil || fullScene.ActiveRevision == nil {
				continue
			}
			chapterScenes[ci] = append(chapterScenes[ci], sceneWithRev{
				chapter: ch,
				scene:   *fullScene,
				rev:     *fullScene.ActiveRevision,
			})
		}
	}

	numCh := len(chapters)
	pct := func(count int) float64 {
		if numCh == 0 {
			return 0
		}
		return float64(count) * 100.0 / float64(numCh)
	}

	// Build unified character list (sorted alphabetically like original AnalysisService)
	type charEntry struct {
		key  string
		kind string
		id   int64
		name string
	}
	var allChars []charEntry
	for _, mc := range mainChars {
		allChars = append(allChars, charEntry{key: fmt.Sprintf("m_%d", mc.ID), kind: "main", id: mc.ID, name: mc.Name})
	}
	for _, sc := range secChars {
		allChars = append(allChars, charEntry{key: fmt.Sprintf("s_%d", sc.ID), kind: "secondary", id: sc.ID, name: sc.Name})
	}
	sort.Slice(allChars, func(i, j int) bool {
		return strings.ToLower(allChars[i].name) < strings.ToLower(allChars[j].name)
	})

	// 1. Character distribution & appearances
	for _, ce := range allChars {
		row := DistributionRow{Label: ce.name, Kind: ce.kind, Presence: make([]bool, numCh)}
		var apps []CharacterAppearance

		for ci, items := range chapterScenes {
			present := false
			for _, it := range items {
				inScene := false
				for _, ref := range it.rev.CharacterRefs {
					if ref.Kind == ce.kind && ref.ID == ce.id {
						inScene = true
						break
					}
				}
				if inScene {
					present = true
					apps = append(apps, CharacterAppearance{
						ChapterID:     it.chapter.ID,
						ChapterPos:    it.chapter.Position,
						ChapterTitle:  it.chapter.Title,
						SceneID:       it.scene.ID,
						ScenePos:      it.scene.Position,
						SceneTitle:    it.scene.Title,
						LocationName:  it.rev.LocationName,
						SceneTime:     it.rev.SceneTime,
						TimeGregorian: it.rev.TimeGregorian,
					})
				}
			}
			row.Presence[ci] = present
			if present {
				row.Count++
			}
		}
		row.Percentage = pct(row.Count)
		report.CharacterDistribution = append(report.CharacterDistribution, row)

		sortAppearances(apps)
		report.CharacterAppearances = append(report.CharacterAppearances, CharacterAppearanceGroup{
			CharacterKey:  ce.key,
			CharacterName: ce.name,
			Kind:          ce.kind,
			Appearances:   apps,
		})
	}

	// 2. Location distribution
	for _, loc := range locations {
		row := DistributionRow{Label: loc.FullName(), Presence: make([]bool, numCh)}
		for ci, items := range chapterScenes {
			present := false
			for _, it := range items {
				if it.rev.LocationID != nil && *it.rev.LocationID == loc.ID {
					present = true
					break
				}
			}
			row.Presence[ci] = present
			if present {
				row.Count++
			}
		}
		row.Percentage = pct(row.Count)
		report.LocationDistribution = append(report.LocationDistribution, row)
	}

	// 3. Strand distribution
	for _, st := range strands {
		row := DistributionRow{Label: st.Name, Presence: make([]bool, numCh)}
		for ci, items := range chapterScenes {
			present := false
			for _, it := range items {
				for _, sid := range it.rev.StrandIDs {
					if sid == st.ID {
						present = true
						break
					}
				}
				if present {
					break
				}
			}
			row.Presence[ci] = present
			if present {
				row.Count++
			}
		}
		row.Percentage = pct(row.Count)
		report.StrandDistribution = append(report.StrandDistribution, row)
	}

	// 4. POV distribution (only include POVs appearing in >= 1 scene)
	type povSpec struct {
		povType  string
		charKind string
		charID   int64
		label    string
	}
	var povSpecs []povSpec
	for _, pt := range model.POVTypes {
		if model.POVRequiresCharacter(pt) {
			for _, ce := range allChars {
				povSpecs = append(povSpecs, povSpec{
					povType:  pt,
					charKind: ce.kind,
					charID:   ce.id,
					label:    pt + " — " + ce.name,
				})
			}
		} else {
			povSpecs = append(povSpecs, povSpec{povType: pt, label: pt})
		}
	}
	for _, spec := range povSpecs {
		row := DistributionRow{Label: spec.label, Kind: spec.povType, Presence: make([]bool, numCh)}
		for ci, items := range chapterScenes {
			present := false
			for _, it := range items {
				if it.rev.POVType != spec.povType {
					continue
				}
				if model.POVRequiresCharacter(spec.povType) {
					if it.rev.POVCharacterKind == spec.charKind && it.rev.POVCharacterID != nil && *it.rev.POVCharacterID == spec.charID {
						present = true
						break
					}
				} else {
					present = true
					break
				}
			}
			row.Presence[ci] = present
			if present {
				row.Count++
			}
		}
		if row.Count > 0 {
			row.Percentage = pct(row.Count)
			report.POVDistribution = append(report.POVDistribution, row)
		}
	}

	return report, nil
}

func sortAppearances(apps []CharacterAppearance) {
	sort.Slice(apps, func(i, j int) bool {
		a, b := apps[i], apps[j]
		aHasTime := strings.TrimSpace(a.SceneTime) != ""
		bHasTime := strings.TrimSpace(b.SceneTime) != ""
		if aHasTime != bHasTime {
			return !aHasTime // undated first, matching Bibisco
		}
		if aHasTime && bHasTime {
			if a.TimeGregorian != b.TimeGregorian {
				return !a.TimeGregorian // non-gregorian before gregorian
			}
			if a.TimeGregorian {
				ta, erra := parseFlexibleTime(a.SceneTime)
				tb, errb := parseFlexibleTime(b.SceneTime)
				if erra == nil && errb == nil && !ta.Equal(tb) {
					return ta.Before(tb)
				}
			}
			au, bu := strings.ToUpper(a.SceneTime), strings.ToUpper(b.SceneTime)
			if au != bu {
				return au < bu
			}
		}
		if a.ChapterPos != b.ChapterPos {
			return a.ChapterPos < b.ChapterPos
		}
		return a.ScenePos < b.ScenePos
	})
}

func parseFlexibleTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unparsed time %q", s)
}
