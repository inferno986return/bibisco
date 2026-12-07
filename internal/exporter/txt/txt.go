package txt

import (
	"fmt"
	"os"
	"strings"

	"bibisgo/internal/exporter"
)

const wrapWidth = 80

func WriteFile(doc *exporter.Document, destPath string) error {
	return os.WriteFile(destPath, []byte(Render(doc)), 0o644)
}

// Render formats a Document into 80-column wrapped plain text matching Bibisco's TXT exporter.
func Render(doc *exporter.Document) string {
	var b strings.Builder
	if doc.Title != "" {
		b.WriteString("*** " + strings.ToUpper(doc.Title) + " ***\n")
	}
	if doc.Author != "" {
		b.WriteString("*** " + strings.ToUpper(doc.Author) + " ***\n")
	}
	if doc.Subtitle != "" {
		b.WriteString(strings.ToUpper(doc.Subtitle) + "\n")
	}
	b.WriteString("\n")

	numIdx := 0
	for _, blk := range doc.Blocks {
		text := flattenRuns(blk.Runs)
		switch blk.Kind {
		case "heading":
			numIdx = 0
			b.WriteString("\n" + strings.ToUpper(text) + "\n\n")
		case "separator":
			numIdx = 0
			if text != "" {
				b.WriteString("\n" + text + "\n\n")
			} else {
				b.WriteString("\n")
			}
		case "bullet_item":
			numIdx = 0
			b.WriteString(wordWrap("-  "+text, wrapWidth, "   ") + "\n")
		case "number_item":
			numIdx++
			prefix := fmt.Sprintf("%d. ", numIdx)
			b.WriteString(wordWrap(prefix+text, wrapWidth, strings.Repeat(" ", len(prefix))) + "\n")
		default:
			numIdx = 0
			indent := ""
			if doc.Config.IndentParagraph && blk.Align != "center" {
				indent = "    "
			}
			b.WriteString(wordWrap(indent+text, wrapWidth, "") + "\n\n")
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func flattenRuns(runs []exporter.Run) string {
	var b strings.Builder
	for _, r := range runs {
		if r.LineBreak {
			b.WriteByte('\n')
		} else {
			b.WriteString(r.Text)
		}
	}
	return strings.TrimSpace(b.String())
}

func wordWrap(s string, width int, contIndent string) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	leading := ""
	if strings.HasPrefix(s, "    ") {
		leading = "    "
	}
	var lines []string
	cur := leading + words[0]
	for _, w := range words[1:] {
		if len([]rune(cur))+1+len([]rune(w)) > width {
			lines = append(lines, cur)
			cur = contIndent + w
		} else {
			cur += " " + w
		}
	}
	lines = append(lines, cur)
	return strings.Join(lines, "\n")
}
