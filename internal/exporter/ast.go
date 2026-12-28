package exporter

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"bibisgo/internal/i18n"
	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// Config controls document export styling and layout.
type Config struct {
	Font                 string
	FontSizePt           int
	LineSpacing          int // 10, 13, 14, 15, 20
	ParagraphSpacing     string
	IndentParagraph      bool
	SceneSeparator       string // blank_line, three_asterisks, three_dots
	ChapterTitleFormat   string // numbertitle, number, title, labelnumber
	ChapterTitlePosition string // left, center
	ExportSceneTitle     bool
	ExportHighlights     bool
	PageNumberPosition   string // footer, header, none
	PageNumberAlignment  string // center, left, right
	ShowFirstPageNumber  bool
}

func LoadConfig(ctx context.Context, mgr *service.Manager) Config {
	props, _ := mgr.Global().GetAllProperties(ctx)
	fontSize, err := strconv.Atoi(props["exportfontsize"])
	if err != nil || fontSize < 8 {
		fontSize = 12
	}
	lineSpacing, err := strconv.Atoi(props["linespacing"])
	if err != nil || lineSpacing < 10 {
		lineSpacing = 14
	}
	return Config{
		Font:                 nonEmpty(props["font"], "garamond"),
		FontSizePt:           fontSize,
		LineSpacing:          lineSpacing,
		ParagraphSpacing:     nonEmpty(props["paragraphspacing"], "medium"),
		IndentParagraph:      props["indentParagraphEnabled"] != "false",
		SceneSeparator:       nonEmpty(props["sceneseparator"], "blank_line"),
		ChapterTitleFormat:   nonEmpty(props["chaptertitleformat"], "numbertitle"),
		ChapterTitlePosition: nonEmpty(props["chaptertitleposition"], "left"),
		ExportSceneTitle:     props["exportscenetitle"] == "true",
		ExportHighlights:     props["exporthighlightedtext"] == "true",
		PageNumberPosition:   nonEmpty(props["pagenumberposition"], "footer"),
		PageNumberAlignment:  nonEmpty(props["pagenumberalignment"], "center"),
		ShowFirstPageNumber:  props["showfirstpagenumber"] == "true",
	}
}

type Run struct {
	Text      string
	Bold      bool
	Italic    bool
	Underline bool
	Strike    bool
	Highlight string // hex without #, e.g. "FFFF00"
	LineBreak bool
}

type Block struct {
	Kind      string // "paragraph", "heading", "separator", "bullet_item", "number_item"
	Level     int    // for heading: 1, 2, 3
	Align     string // "", "left", "center", "right", "justify"
	PageBreak bool
	Runs      []Run
}

type Document struct {
	Title    string
	Author   string
	Subtitle string
	Config   Config
	Blocks   []Block
}

// BuildNovelDocument creates the export AST for the novel manuscript.
func BuildNovelDocument(ctx context.Context, mgr *service.Manager, cfg Config, bundle *i18n.Bundle) (*Document, error) {
	ps, err := mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		return nil, err
	}
	chapters, err := service.NewChapterService(mgr).List(ctx, true)
	if err != nil {
		return nil, err
	}
	sceneSvc := service.NewSceneService(mgr)

	chapterLabel := "Chapter"
	if bundle != nil {
		if t := bundle.T(meta.Language, "common_chapter"); t != "" && t != "common_chapter" {
			chapterLabel = t
		}
	}

	doc := &Document{
		Title:  meta.Name,
		Author: meta.Author,
		Config: cfg,
	}

	var lastSectionID int64
	for ci, ch := range chapters {
		emittedSection := false
		if ch.SectionID != nil && *ch.SectionID != lastSectionID && ch.SectionTitle != "" {
			lastSectionID = *ch.SectionID
			emittedSection = true
			doc.Blocks = append(doc.Blocks, Block{
				Kind:      "heading",
				Level:     1,
				Align:     "center",
				PageBreak: ci > 0,
				Runs:      []Run{{Text: ch.SectionTitle, Bold: true}},
			})
			if strings.TrimSpace(ch.SectionSubtitle) != "" {
				doc.Blocks = append(doc.Blocks, Block{
					Kind:  "paragraph",
					Align: "center",
					Runs:  []Run{{Text: ch.SectionSubtitle, Italic: true}},
				})
			}
		} else if ch.SectionID == nil {
			lastSectionID = 0
		}

		heading := formatChapterTitle(ch.Position, ch.Title, chapterLabel, cfg.ChapterTitleFormat)
		doc.Blocks = append(doc.Blocks, Block{
			Kind:      "heading",
			Level:     1,
			Align:     cfg.ChapterTitlePosition,
			PageBreak: ci > 0 && !emittedSection,
			Runs:      []Run{{Text: heading, Bold: true}},
		})

		for si, sc := range ch.Scenes {
			if si > 0 {
				doc.Blocks = append(doc.Blocks, Block{
					Kind:  "separator",
					Align: "center",
					Runs:  []Run{{Text: separatorText(cfg.SceneSeparator)}},
				})
			}
			if cfg.ExportSceneTitle {
				doc.Blocks = append(doc.Blocks, Block{
					Kind:  "heading",
					Level: 2,
					Align: "left",
					Runs:  []Run{{Text: sc.Title, Bold: true}},
				})
			}
			full, err := sceneSvc.Get(ctx, sc.ID)
			if err != nil || full.ActiveRevision == nil {
				continue
			}
			doc.Blocks = append(doc.Blocks, ParseHTMLBlocks(full.ActiveRevision.HTML, cfg.ExportHighlights)...)
		}
	}
	return doc, nil
}

// BuildProjectDocument creates the export AST for the project bible (Architecture, Strands, Characters, Locations).
func BuildProjectDocument(ctx context.Context, mgr *service.Manager, cfg Config, bundle *i18n.Bundle) (*Document, error) {
	ps, err := mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		return nil, err
	}
	t := func(key, fallback string) string {
		if bundle != nil {
			if v := bundle.T(meta.Language, key); v != "" && v != key {
				return v
			}
		}
		return fallback
	}

	doc := &Document{
		Title:    meta.Name,
		Author:   meta.Author,
		Subtitle: t("common_project", "Project"),
		Config:   cfg,
	}

	addH := func(level int, text string, pageBreak bool) {
		doc.Blocks = append(doc.Blocks, Block{
			Kind:      "heading",
			Level:     level,
			PageBreak: pageBreak,
			Runs:      []Run{{Text: text, Bold: true}},
		})
	}
	addHTML := func(h string) {
		doc.Blocks = append(doc.Blocks, ParseHTMLBlocks(h, cfg.ExportHighlights)...)
	}

	// Architecture
	addH(1, t("common_architecture", "Architecture"), false)
	archItems, _ := service.NewArchitectureService(mgr).List(ctx)
	for _, it := range archItems {
		if strings.TrimSpace(it.HTML) == "" {
			continue
		}
		addH(2, capitalizeFirst(it.Type), false)
		addHTML(it.HTML)
	}

	// Strands
	strands, _ := service.NewStrandService(mgr).List(ctx)
	if len(strands) > 0 {
		addH(1, t("common_strands", "Narrative Strands"), true)
		for _, st := range strands {
			addH(2, st.Name, false)
			addHTML(st.Description)
		}
	}

	// Main Characters
	charSvc := service.NewCharacterService(mgr)
	mainChars, _ := charSvc.ListMain(ctx)
	if len(mainChars) > 0 {
		addH(1, t("common_main_characters", "Main Characters"), true)
		for _, mc := range mainChars {
			full, err := charSvc.GetMain(ctx, mc.ID)
			if err != nil {
				continue
			}
			addH(2, full.Name, false)
			for _, sec := range full.Sections {
				if sec.FreeTextEnabled && strings.TrimSpace(sec.FreeTextHTML) != "" {
					addH(3, t("common_"+sec.SectionKey, sec.SectionKey), false)
					addHTML(sec.FreeTextHTML)
				} else {
					var nonEmptyAnswers []model.InterviewAnswer
					for _, ans := range sec.Answers {
						if strings.TrimSpace(ans.AnswerHTML) != "" {
							nonEmptyAnswers = append(nonEmptyAnswers, ans)
						}
					}
					if len(nonEmptyAnswers) > 0 {
						addH(3, t("common_"+sec.SectionKey, sec.SectionKey), false)
						for _, ans := range nonEmptyAnswers {
							qKey := fmt.Sprintf("characterInfo_question_%s_%d", sec.SectionKey, ans.QuestionIndex)
							doc.Blocks = append(doc.Blocks, Block{
								Kind: "paragraph",
								Runs: []Run{{Text: t(qKey, fmt.Sprintf("Question %d", ans.QuestionIndex+1)), Italic: true, Bold: true}},
							})
							addHTML(ans.AnswerHTML)
						}
					}
				}
			}
			if strings.TrimSpace(full.LifeBeforeHTML) != "" {
				addH(3, t("common_characters_lifebeforestorybeginning", "Life Before Story"), false)
				addHTML(full.LifeBeforeHTML)
			}
			if strings.TrimSpace(full.ConflictHTML) != "" {
				addH(3, t("common_characters_conflict", "Conflict"), false)
				addHTML(full.ConflictHTML)
			}
			if strings.TrimSpace(full.EvolutionHTML) != "" {
				addH(3, t("common_characters_evolutionduringthestory", "Evolution"), false)
				addHTML(full.EvolutionHTML)
			}
			if full.Ocean.Configured {
				addH(3, t("ui.ocean.title", "OCEAN (Big Five) Personality Profile"), false)
				for _, row := range []struct {
					label string
					score int
					note  string
				}{
					{t("ui.ocean.openness", "Openness to Experience"), full.Ocean.Openness, full.Ocean.OpennessNote},
					{t("ui.ocean.conscientiousness", "Conscientiousness"), full.Ocean.Conscientiousness, full.Ocean.ConscientiousnessNote},
					{t("ui.ocean.extraversion", "Extraversion"), full.Ocean.Extraversion, full.Ocean.ExtraversionNote},
					{t("ui.ocean.agreeableness", "Agreeableness"), full.Ocean.Agreeableness, full.Ocean.AgreeablenessNote},
					{t("ui.ocean.neuroticism", "Neuroticism"), full.Ocean.Neuroticism, full.Ocean.NeuroticismNote},
				} {
					line := fmt.Sprintf("%s: %d/100", row.label, row.score)
					if strings.TrimSpace(row.note) != "" {
						line += " — " + strings.TrimSpace(row.note)
					}
					doc.Blocks = append(doc.Blocks, Block{
						Kind: "bullet_item",
						Runs: []Run{{Text: line}},
					})
				}
			}
		}
	}

	// Secondary Characters
	secChars, _ := charSvc.ListSecondary(ctx)
	if len(secChars) > 0 {
		addH(1, t("common_secondary_characters", "Secondary Characters"), true)
		for _, sc := range secChars {
			addH(2, sc.Name, false)
			addHTML(sc.Description)
		}
	}

	// Locations
	locs, _ := service.NewLocationService(mgr).List(ctx)
	if len(locs) > 0 {
		addH(1, t("common_locations", "Locations"), true)
		for _, l := range locs {
			heading := l.FullName()
			if l.ParentName != "" {
				heading = l.ParentName + " › " + heading
			}
			addH(2, heading, false)
			var metaLines []string
			if l.SettingType != "" {
				metaLines = append(metaLines, t("ui.locations.setting_type_label", "Interior / Exterior")+": "+l.SettingType)
			}
			if l.BuildingPurpose != "" {
				metaLines = append(metaLines, t("ui.locations.purpose_label", "Building Purpose")+": "+l.BuildingPurpose)
			}
			if l.Address != "" || l.PostalCode != "" {
				addr := strings.TrimSpace(strings.TrimSpace(l.Address) + " " + strings.TrimSpace(l.PostalCode))
				metaLines = append(metaLines, t("ui.locations.address_label", "Address")+": "+addr)
			}
			if l.Phone != "" {
				metaLines = append(metaLines, t("ui.locations.phone_label", "Telephone")+": "+l.Phone)
			}
			if l.Coordinates != "" {
				metaLines = append(metaLines, t("ui.locations.coords_label", "Coordinates")+": "+l.Coordinates)
			}
			if l.What3Words != "" {
				metaLines = append(metaLines, "what3words: ///"+l.CleanWhat3Words())
			}
			for _, ml := range metaLines {
				doc.Blocks = append(doc.Blocks, Block{Kind: "bullet_item", Runs: []Run{{Text: ml}}})
			}
			addHTML(l.Description)
		}
	}

	// Food & Drink
	foods, _ := service.NewFoodService(mgr).List(ctx)
	if len(foods) > 0 {
		addH(1, t("ui.nav.foods", "Food & Drink"), true)
		for _, f := range foods {
			addH(2, f.Name, false)
			var metaLines []string
			if f.Category != "" {
				metaLines = append(metaLines, t("ui.foods.category_label", "Category")+": "+f.Category)
			}
			if f.Origin != "" {
				metaLines = append(metaLines, t("ui.foods.origin_label", "Culture / Origin")+": "+f.Origin)
			}
			if f.SensoryNotes != "" {
				metaLines = append(metaLines, t("ui.foods.sensory_label", "Taste, Aroma & Texture")+": "+f.SensoryNotes)
			}
			if f.StorySignificance != "" {
				metaLines = append(metaLines, t("ui.foods.significance_label", "Story & Character Significance")+": "+f.StorySignificance)
			}
			for _, ml := range metaLines {
				doc.Blocks = append(doc.Blocks, Block{Kind: "bullet_item", Runs: []Run{{Text: ml}}})
			}
			addHTML(f.Description)
			if strings.TrimSpace(f.RecipeNotes) != "" {
				addH(3, t("ui.foods.recipe_label", "Ingredients & Recipe Notes"), false)
				for _, line := range strings.Split(f.RecipeNotes, "\n") {
					line = strings.TrimSpace(line)
					if line != "" {
						doc.Blocks = append(doc.Blocks, Block{Kind: "paragraph", Runs: []Run{{Text: line}}})
					}
				}
			}
		}
	}

	return doc, nil
}

// ParseHTMLBlocks converts sanitized Bibis-go HTML into structured Blocks & Runs.
func ParseHTMLBlocks(rawHTML string, keepHighlights bool) []Block {
	if strings.TrimSpace(rawHTML) == "" {
		return nil
	}
	bodyCtx := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(rawHTML), bodyCtx)
	if err != nil {
		return nil
	}

	type styleState struct {
		bold, italic, underline, strike bool
		highlight                       string
	}

	var blocks []Block
	var collectRuns func(n *html.Node, st styleState, runs *[]Run)
	collectRuns = func(n *html.Node, st styleState, runs *[]Run) {
		switch n.Type {
		case html.TextNode:
			if n.Data != "" {
				*runs = append(*runs, Run{
					Text:      n.Data,
					Bold:      st.bold,
					Italic:    st.italic,
					Underline: st.underline,
					Strike:    st.strike,
					Highlight: st.highlight,
				})
			}
		case html.ElementNode:
			tag := strings.ToLower(n.Data)
			next := st
			switch tag {
			case "b", "strong":
				next.bold = true
			case "i", "em":
				next.italic = true
			case "u":
				next.underline = true
			case "strike", "s", "del":
				next.strike = true
			case "br":
				*runs = append(*runs, Run{LineBreak: true})
				return
			case "span":
				if keepHighlights {
					if hex := extractHighlightHex(n.Attr); hex != "" {
						next.highlight = hex
					}
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				collectRuns(c, next, runs)
			}
		}
	}

	var walk func(n *html.Node, listKind string)
	walk = func(n *html.Node, listKind string) {
		if n.Type == html.TextNode {
			if strings.TrimSpace(n.Data) != "" {
				blocks = append(blocks, Block{Kind: "paragraph", Runs: []Run{{Text: n.Data}}})
			}
			return
		}
		if n.Type != html.ElementNode {
			return
		}
		tag := strings.ToLower(n.Data)
		switch tag {
		case "p":
			var runs []Run
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				collectRuns(c, styleState{}, &runs)
			}
			if len(runs) > 0 {
				blocks = append(blocks, Block{
					Kind:  "paragraph",
					Align: extractAlignAttr(n.Attr),
					Runs:  runs,
				})
			}
		case "ul":
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, "bullet_item")
			}
		case "ol":
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, "number_item")
			}
		case "li":
			kind := listKind
			if kind == "" {
				kind = "bullet_item"
			}
			var runs []Run
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				collectRuns(c, styleState{}, &runs)
			}
			if len(runs) > 0 {
				blocks = append(blocks, Block{Kind: kind, Runs: runs})
			}
		default:
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, listKind)
			}
		}
	}

	for _, n := range nodes {
		walk(n, "")
	}
	return blocks
}

func formatChapterTitle(pos int, title, label, format string) string {
	switch format {
	case "number":
		return strconv.Itoa(pos)
	case "title":
		return title
	case "labelnumber":
		return fmt.Sprintf("%s %d", label, pos)
	default: // numbertitle
		return fmt.Sprintf("%d. %s", pos, title)
	}
}

func separatorText(kind string) string {
	switch kind {
	case "three_asterisks":
		return "* * *"
	case "three_dots":
		return ". . ."
	default:
		return ""
	}
}

func extractAlignAttr(attrs []html.Attribute) string {
	for _, a := range attrs {
		if strings.ToLower(a.Key) == "style" {
			compact := strings.ToLower(strings.ReplaceAll(a.Val, " ", ""))
			switch {
			case strings.Contains(compact, "text-align:center"):
				return "center"
			case strings.Contains(compact, "text-align:right"):
				return "right"
			case strings.Contains(compact, "text-align:justify"):
				return "justify"
			case strings.Contains(compact, "text-align:left"):
				return "left"
			}
		}
	}
	return ""
}

func extractHighlightHex(attrs []html.Attribute) string {
	for _, a := range attrs {
		if strings.ToLower(a.Key) != "style" {
			continue
		}
		compact := strings.ToLower(strings.ReplaceAll(a.Val, " ", ""))
		switch {
		case strings.Contains(compact, "rgb(0,255,255)"):
			return "00FFFF"
		case strings.Contains(compact, "rgb(0,255,0)"):
			return "00FF00"
		case strings.Contains(compact, "rgb(255,165,0)"):
			return "FFA500"
		case strings.Contains(compact, "rgb(255,133,250)"):
			return "FF85FA"
		case strings.Contains(compact, "rgb(255,0,0)"):
			return "FF0000"
		case strings.Contains(compact, "rgb(255,255,0)"):
			return "FFFF00"
		}
	}
	return ""
}

func nonEmpty(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}

func capitalizeFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
