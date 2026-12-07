package web

import (
	"fmt"
	"html"
	"html/template"
	"strings"

	"bibisgo/internal/service"
)

// RenderChapterLengthSVG produces a crisp, responsive, theme-aware pure-Go inline SVG bar chart.
func RenderChapterLengthSVG(points []service.ChapterLengthPoint, maxWords int) template.HTML {
	if len(points) == 0 {
		return ""
	}
	if maxWords <= 0 {
		maxWords = 1
	}

	barWidth := 42
	gap := 18
	padLeft := 64
	padRight := 24
	padTop := 24
	padBottom := 54
	plotH := 220

	plotW := len(points)*(barWidth+gap) + gap
	if plotW < 420 {
		plotW = 420
	}
	svgW := padLeft + plotW + padRight
	svgH := padTop + plotH + padBottom

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg class="svg-chart" viewBox="0 0 %d %d" role="img" aria-label="Chapters word count chart">`, svgW, svgH))

	// Horizontal grid lines (0%, 25%, 50%, 75%, 100%)
	for i := 0; i <= 4; i++ {
		frac := float64(i) / 4.0
		y := padTop + plotH - int(frac*float64(plotH))
		val := int(frac * float64(maxWords))
		b.WriteString(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" class="chart-grid"/>`, padLeft, y, padLeft+plotW, y))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" class="chart-axis-label">%d</text>`, padLeft-8, y+4, val))
	}

	// Bars
	for i, pt := range points {
		x := padLeft + gap + i*(barWidth+gap)
		barH := int(float64(pt.Words) / float64(maxWords) * float64(plotH))
		if pt.Words > 0 && barH < 3 {
			barH = 3
		}
		y := padTop + plotH - barH
		label := fmt.Sprintf("Ch %d", pt.Position)
		tooltip := html.EscapeString(fmt.Sprintf("%d. %s — %d words (%d chars)", pt.Position, pt.Title, pt.Words, pt.Characters))
		b.WriteString(fmt.Sprintf(`<g class="chart-bar-group"><title>%s</title>`, tooltip))
		b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" rx="4" class="chart-bar"/>`, x, y, barWidth, barH))
		if pt.Words > 0 {
			b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="middle" class="chart-bar-value">%d</text>`, x+barWidth/2, y-6, pt.Words))
		}
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="middle" class="chart-axis-label">%s</text>`, x+barWidth/2, padTop+plotH+20, html.EscapeString(label)))
		b.WriteString(`</g>`)
	}

	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}
