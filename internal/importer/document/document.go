package document

import (
	"context"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"bibisgo/internal/model"
	"bibisgo/internal/platform"
	"bibisgo/internal/service"
	"bibisgo/internal/textutil"
)

// PreviewScene represents one scene parsed from a DOCX, ODT, or Apple Pages manuscript.
type PreviewScene struct {
	Title string
	HTML  string
	Words int
}

// PreviewChapter represents a chapter and its child scenes parsed from a manuscript document.
type PreviewChapter struct {
	Title  string
	Scenes []PreviewScene
}

// Preview holds the parsed structure of a DOCX, ODT, or Apple Pages document prior to SQLite import.
type Preview struct {
	SourcePath  string
	Format      string // "DOCX", "ODT", "Apple Pages"
	ProjectName string
	Author      string
	Chapters    []PreviewChapter
	TotalScenes int
	TotalWords  int
	Warnings    []string
}

// ImportReport summarizes what was created from a DOCX, ODT, or Apple Pages document.
type ImportReport struct {
	ProjectID        string   `json:"projectId"`
	ProjectName      string   `json:"projectName"`
	Format           string   `json:"format"`
	ChaptersImported int      `json:"chaptersImported"`
	ScenesImported   int      `json:"scenesImported"`
	TotalWords       int      `json:"totalWords"`
	Warnings         []string `json:"warnings,omitempty"`
}

// ParsedBlock is an intermediate structural block emitted by format-specific parsers.
type ParsedBlock struct {
	Kind      string // "heading", "paragraph", "bullet_item", "number_item", "separator"
	Level     int    // 1..6 for headings
	Align     string // "", "left", "center", "right", "justify"
	HTML      string // inner HTML (runs only) for paragraph/list item, or plain text for heading
	PlainText string
	PageBreak bool
}

var (
	reSceneSeparator = regexp.MustCompile(`^(\*\s*\*\s*\*|\.\s*\.\s*\.|-{3,}|_{3,}|#{3,}|~{3,})$`)
	reChapterLine    = regexp.MustCompile(`(?i)^(chapter|prologue|epilogue|part|book|act|section)\b`)
)

// Parse inspects a .docx, .odt, or .pages file (or .pages bundle directory) and builds a chapter/scene preview.
func Parse(sourcePath string) (*Preview, error) {
	sourcePath = platform.NormalizeUserPath(sourcePath)
	if sourcePath == "" {
		return nil, fmt.Errorf("document path is required")
	}
	if _, err := os.Stat(sourcePath); err != nil {
		return nil, fmt.Errorf("cannot access document %q: %w", sourcePath, err)
	}

	ext := strings.ToLower(filepath.Ext(sourcePath))
	baseName := strings.TrimSuffix(filepath.Base(sourcePath), filepath.Ext(sourcePath))
	if baseName == "" {
		baseName = "Imported Manuscript"
	}

	var (
		format   string
		title    string
		author   string
		blocks   []ParsedBlock
		warnings []string
		err      error
	)

	switch ext {
	case ".docx":
		format = "DOCX"
		title, author, blocks, err = parseDOCX(sourcePath)
	case ".odt":
		format = "ODT"
		title, author, blocks, err = parseODT(sourcePath)
	case ".pages":
		format = "Apple Pages"
		title, author, blocks, warnings, err = parsePages(sourcePath)
	default:
		return nil, fmt.Errorf("unsupported document format %q (supported: .docx, .odt, .pages)", ext)
	}
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(title) == "" {
		title = baseName
	}

	chapters := blocksToChapters(blocks)
	if len(chapters) == 0 {
		return nil, fmt.Errorf("no readable text content found in %s file", format)
	}

	totalScenes := 0
	totalWords := 0
	for _, ch := range chapters {
		totalScenes += len(ch.Scenes)
		for _, sc := range ch.Scenes {
			totalWords += sc.Words
		}
	}

	return &Preview{
		SourcePath:  sourcePath,
		Format:      format,
		ProjectName: strings.TrimSpace(title),
		Author:      strings.TrimSpace(author),
		Chapters:    chapters,
		TotalScenes: totalScenes,
		TotalWords:  totalWords,
		Warnings:    warnings,
	}, nil
}

// ImportProject parses a .docx, .odt, or .pages document and imports it into a new Bibis-go SQLite project.
func ImportProject(ctx context.Context, mgr *service.Manager, sourcePath, overrideName, overrideAuthor, language string) (*ImportReport, error) {
	preview, err := Parse(sourcePath)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(overrideName)
	if name == "" {
		name = preview.ProjectName
	}
	author := strings.TrimSpace(overrideAuthor)
	if author == "" {
		author = preview.Author
	}
	if strings.TrimSpace(language) == "" {
		language = "en-us"
	}

	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, name, author, language)
	if err != nil {
		return nil, err
	}

	chSvc := service.NewChapterService(mgr)
	sceneSvc := service.NewSceneService(mgr)

	report := &ImportReport{
		ProjectID:   meta.ProjectUUID,
		ProjectName: meta.Name,
		Format:      preview.Format,
		Warnings:    preview.Warnings,
	}

	for ci, pch := range preview.Chapters {
		chTitle := strings.TrimSpace(pch.Title)
		if chTitle == "" {
			chTitle = fmt.Sprintf("Chapter %d", ci+1)
		}
		ch, err := chSvc.Create(ctx, chTitle)
		if err != nil {
			return nil, err
		}
		report.ChaptersImported++

		for si, psc := range pch.Scenes {
			scTitle := strings.TrimSpace(psc.Title)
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
			saved, err := sceneSvc.SaveActiveContent(ctx, sc.ID, psc.HTML, status)
			if err != nil {
				return nil, err
			}
			report.ScenesImported++
			report.TotalWords += saved.Words
		}
	}

	return report, nil
}

func blocksToChapters(blocks []ParsedBlock) []PreviewChapter {
	if len(blocks) == 0 {
		return nil
	}

	// Determine the top-most heading level present in the document (e.g. 1 if H1 exists, else 2, etc.)
	minHeadingLevel := 99
	for _, b := range blocks {
		if b.Kind == "heading" && b.Level > 0 && b.Level < minHeadingLevel {
			minHeadingLevel = b.Level
		}
	}

	var chapters []PreviewChapter
	var curCh *PreviewChapter
	var curSceneTitle string
	var curBlocks []ParsedBlock

	ensureChapter := func(title string) {
		if curCh == nil {
			if title == "" {
				if minHeadingLevel < 99 {
					title = "Front Matter"
				} else {
					title = "Chapter 1"
				}
			}
			chapters = append(chapters, PreviewChapter{Title: title})
			curCh = &chapters[len(chapters)-1]
		}
	}

	flushScene := func() {
		if len(curBlocks) == 0 {
			return
		}
		ensureChapter("")
		rendered := renderParsedBlocksToHTML(curBlocks)
		if rendered == "" {
			curBlocks = nil
			curSceneTitle = ""
			return
		}
		cnt := textutil.Count(rendered, textutil.WordCountMode1Word)
		scTitle := strings.TrimSpace(curSceneTitle)
		if scTitle == "" {
			scTitle = fmt.Sprintf("Scene %d", len(curCh.Scenes)+1)
		}
		curCh.Scenes = append(curCh.Scenes, PreviewScene{
			Title: scTitle,
			HTML:  rendered,
			Words: cnt.Words,
		})
		curBlocks = nil
		curSceneTitle = ""
	}

	startChapter := func(title string) {
		flushScene()
		title = strings.TrimSpace(title)
		if title == "" {
			title = fmt.Sprintf("Chapter %d", len(chapters)+1)
		}
		chapters = append(chapters, PreviewChapter{Title: title})
		curCh = &chapters[len(chapters)-1]
	}

	for _, b := range blocks {
		plain := strings.TrimSpace(b.PlainText)

		// Detect explicit scene break markers inside body paragraphs
		if b.Kind == "paragraph" && reSceneSeparator.MatchString(plain) {
			flushScene()
			continue
		}
		if b.Kind == "separator" {
			flushScene()
			continue
		}

		// Heading-based splitting
		if b.Kind == "heading" {
			if plain == "" {
				continue
			}
			if b.Level == minHeadingLevel {
				startChapter(plain)
			} else if b.Level == minHeadingLevel+1 {
				flushScene()
				ensureChapter("")
				curSceneTitle = plain
			} else {
				// Lower-level headings stay inline as bold paragraphs
				ensureChapter("")
				curBlocks = append(curBlocks, ParsedBlock{
					Kind:      "paragraph",
					Align:     b.Align,
					HTML:      "<b>" + html.EscapeString(plain) + "</b>",
					PlainText: plain,
				})
			}
			continue
		}

		// Heuristic chapter detection when a document has no formal heading styles (e.g. .pages IWA or plain styled DOCX)
		if minHeadingLevel == 99 && b.Kind == "paragraph" && plain != "" && len([]rune(plain)) <= 80 && reChapterLine.MatchString(plain) {
			if b.PageBreak || len(curBlocks) > 0 || curCh == nil {
				startChapter(plain)
				continue
			}
		}

		if plain == "" && strings.TrimSpace(b.HTML) == "" {
			continue
		}

		ensureChapter("")
		curBlocks = append(curBlocks, b)
	}
	flushScene()

	// Filter out any empty chapters (e.g. a cover title H1 with no body text before Chapter 1)
	var nonEmpty []PreviewChapter
	for _, ch := range chapters {
		if len(ch.Scenes) > 0 {
			nonEmpty = append(nonEmpty, ch)
		}
	}
	return nonEmpty
}

func renderParsedBlocksToHTML(blocks []ParsedBlock) string {
	var out strings.Builder
	openList := "" // "", "ul", "ol"

	closeList := func() {
		if openList != "" {
			out.WriteString("</" + openList + ">")
			openList = ""
		}
	}

	for _, b := range blocks {
		inner := b.HTML
		if inner == "" {
			inner = html.EscapeString(b.PlainText)
		}
		switch b.Kind {
		case "bullet_item":
			if openList != "ul" {
				closeList()
				out.WriteString("<ul>")
				openList = "ul"
			}
			out.WriteString("<li>" + inner + "</li>")
		case "number_item":
			if openList != "ol" {
				closeList()
				out.WriteString("<ol>")
				openList = "ol"
			}
			out.WriteString("<li>" + inner + "</li>")
		default:
			closeList()
			if b.Align != "" && b.Align != "left" {
				out.WriteString(`<p style="text-align: ` + b.Align + `">` + inner + `</p>`)
			} else {
				out.WriteString("<p>" + inner + "</p>")
			}
		}
	}
	closeList()
	return textutil.SanitizeHTML(out.String())
}

func wrapInlineStyle(text string, bold, italic, underline, strike bool) string {
	if text == "" {
		return ""
	}
	out := html.EscapeString(text)
	if bold {
		out = "<b>" + out + "</b>"
	}
	if italic {
		out = "<i>" + out + "</i>"
	}
	if underline {
		out = "<u>" + out + "</u>"
	}
	if strike {
		out = "<strike>" + out + "</strike>"
	}
	return out
}
