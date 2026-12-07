package markdown

import (
	"fmt"
	"os"
	"strings"

	"bibisgo/internal/exporter"
)

func WriteFile(doc *exporter.Document, destPath string) error {
	return os.WriteFile(destPath, []byte(Render(doc)), 0o644)
}

// Render formats a Document into clean semantic Markdown suited for Affinity Publisher, InDesign, or ebookbuild.
func Render(doc *exporter.Document) string {
	var b strings.Builder
	if doc.Title != "" {
		b.WriteString("# " + doc.Title + "\n\n")
	}
	if doc.Author != "" {
		b.WriteString("*" + doc.Author + "*\n\n")
	}
	if doc.Subtitle != "" {
		b.WriteString("_" + doc.Subtitle + "_\n\n")
	}

	numIdx := 0
	inList := false
	endList := func() {
		if inList {
			b.WriteString("\n")
			inList = false
		}
	}
	for _, blk := range doc.Blocks {
		switch blk.Kind {
		case "heading":
			endList()
			numIdx = 0
			lvl := blk.Level + 1
			if lvl < 2 {
				lvl = 2
			}
			if lvl > 6 {
				lvl = 6
			}
			b.WriteString(strings.Repeat("#", lvl) + " " + renderRuns(blk.Runs, false) + "\n\n")
		case "separator":
			endList()
			numIdx = 0
			b.WriteString("---\n\n")
		case "bullet_item":
			numIdx = 0
			inList = true
			b.WriteString("- " + renderRuns(blk.Runs, true) + "\n")
		case "number_item":
			numIdx++
			inList = true
			b.WriteString(fmt.Sprintf("%d. %s\n", numIdx, renderRuns(blk.Runs, true)))
		default:
			endList()
			numIdx = 0
			txt := strings.TrimSpace(renderRuns(blk.Runs, true))
			if txt != "" {
				b.WriteString(txt + "\n\n")
			}
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func renderRuns(runs []exporter.Run, styled bool) string {
	var b strings.Builder
	for _, r := range runs {
		if r.LineBreak {
			b.WriteString("  \n")
			continue
		}
		t := r.Text
		if styled && strings.TrimSpace(t) != "" {
			trimmed := strings.TrimSpace(t)
			leadIdx := strings.Index(t, trimmed)
			lead := t[:leadIdx]
			trail := t[leadIdx+len(trimmed):]
			core := trimmed
			if r.Strike {
				core = "~~" + core + "~~"
			}
			if r.Bold && r.Italic {
				core = "***" + core + "***"
			} else if r.Bold {
				core = "**" + core + "**"
			} else if r.Italic {
				core = "*" + core + "*"
			}
			t = lead + core + trail
		}
		b.WriteString(t)
	}
	return b.String()
}
