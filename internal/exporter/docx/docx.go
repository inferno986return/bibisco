package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"strings"

	"bibisgo/internal/exporter"
)

// WriteFile writes a spec-compliant OOXML .docx document in 100% pure Go.
func WriteFile(doc *exporter.Document, destPath string) error {
	data, err := Render(doc)
	if err != nil {
		return err
	}
	return os.WriteFile(destPath, data, 0o644)
}

// Render generates the complete .docx ZIP bytes in memory.
func Render(doc *exporter.Document) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	hasPageNum := doc.Config.PageNumberPosition == "footer" || doc.Config.PageNumberPosition == "header"

	files := map[string]string{
		"[Content_Types].xml":          contentTypesXML(doc.Config.PageNumberPosition),
		"_rels/.rels":                  rootRelsXML(),
		"word/_rels/document.xml.rels": docRelsXML(doc.Config.PageNumberPosition),
		"word/styles.xml":              stylesXML(doc.Config),
		"word/numbering.xml":           numberingXML(),
		"word/document.xml":            documentXML(doc),
	}
	if hasPageNum {
		if doc.Config.PageNumberPosition == "header" {
			files["word/header1.xml"] = headerFooterXML("hdr", doc.Config.PageNumberAlignment)
		} else {
			files["word/footer1.xml"] = headerFooterXML("ftr", doc.Config.PageNumberAlignment)
		}
	}

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		if _, err := w.Write([]byte(content)); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func fontName(key string) string {
	switch strings.ToLower(key) {
	case "andika":
		return "Andika"
	case "arial":
		return "Arial"
	case "baskerville":
		return "Baskerville"
	case "bookerly":
		return "Bookerly"
	case "cascadia-mono":
		return "Cascadia Mono"
	case "courier":
		return "Courier New"
	case "courier-prime":
		return "Courier Prime"
	case "garamontio":
		return "Garamontio"
	case "georgia":
		return "Georgia"
	case "helvetica":
		return "Helvetica Neue"
	case "iowan-old-style":
		return "Iowan Old Style"
	case "literata":
		return "Literata"
	case "palatino":
		return "Palatino Linotype"
	case "roboto":
		return "Roboto"
	case "segoe-ui-variable":
		return "Segoe UI Variable"
	case "sitka":
		return "Sitka Text"
	case "source-serif-4":
		return "Source Serif 4"
	case "times":
		return "Times New Roman"
	case "ubuntu":
		return "Ubuntu"
	default:
		return "Garamond"
	}
}

func lineSpacingVal(ls int) int {
	switch ls {
	case 10:
		return 250
	case 13:
		return 325
	case 15:
		return 375
	case 20:
		return 500
	default:
		return 350
	}
}

func paraAfterVal(ps string) int {
	switch ps {
	case "none":
		return 0
	case "small":
		return 125
	case "large":
		return 375
	case "double":
		return 500
	default:
		return 250
	}
}

func documentXML(doc *exporter.Document) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>`)

	halfPts := doc.Config.FontSizePt * 2
	lineVal := lineSpacingVal(doc.Config.LineSpacing)
	afterVal := paraAfterVal(doc.Config.ParagraphSpacing)

	// Title page block
	if doc.Title != "" {
		b.WriteString(fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:before="2400" w:after="240"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
			halfPts+16, halfPts+16, xmlEscapeClean(doc.Title)))
	}
	if doc.Author != "" {
		b.WriteString(fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:after="240"/></w:pPr><w:r><w:rPr><w:i/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
			halfPts+4, halfPts+4, xmlEscapeClean(doc.Author)))
	}
	if doc.Subtitle != "" {
		b.WriteString(fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:after="480"/></w:pPr><w:r><w:rPr><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
			halfPts+4, halfPts+4, xmlEscapeClean(doc.Subtitle)))
	}
	// Page break after cover/title block
	b.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)

	for _, blk := range doc.Blocks {
		b.WriteString(`<w:p><w:pPr>`)
		if blk.PageBreak {
			b.WriteString(`<w:pageBreakBefore/>`)
		}
		switch blk.Kind {
		case "heading":
			styleID := fmt.Sprintf("Heading%d", blk.Level)
			if blk.Level < 1 || blk.Level > 3 {
				styleID = "Heading1"
			}
			b.WriteString(fmt.Sprintf(`<w:pStyle w:val="%s"/>`, styleID))
			if blk.Align != "" {
				b.WriteString(fmt.Sprintf(`<w:jc w:val="%s"/>`, ooxmlAlign(blk.Align)))
			}
			b.WriteString(`<w:spacing w:before="360" w:after="240"/>`)
		case "separator":
			b.WriteString(`<w:jc w:val="center"/><w:spacing w:before="240" w:after="240"/>`)
		case "bullet_item":
			b.WriteString(`<w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr>`)
			b.WriteString(fmt.Sprintf(`<w:spacing w:line="%d" w:lineRule="auto" w:after="%d"/>`, lineVal, afterVal))
		case "number_item":
			b.WriteString(`<w:numPr><w:ilvl w:val="0"/><w:numId w:val="2"/></w:numPr>`)
			b.WriteString(fmt.Sprintf(`<w:spacing w:line="%d" w:lineRule="auto" w:after="%d"/>`, lineVal, afterVal))
		default:
			align := blk.Align
			if align != "" {
				b.WriteString(fmt.Sprintf(`<w:jc w:val="%s"/>`, ooxmlAlign(align)))
			}
			if doc.Config.IndentParagraph && align != "center" {
				b.WriteString(`<w:ind w:firstLine="600"/>`)
			}
			b.WriteString(fmt.Sprintf(`<w:spacing w:line="%d" w:lineRule="auto" w:after="%d"/>`, lineVal, afterVal))
		}
		b.WriteString(`</w:pPr>`)

		for _, r := range blk.Runs {
			if r.LineBreak {
				b.WriteString(`<w:r><w:br/></w:r>`)
				continue
			}
			b.WriteString(`<w:r>`)
			if r.Bold || r.Italic || r.Underline || r.Strike || r.Highlight != "" || blk.Kind == "heading" {
				b.WriteString(`<w:rPr>`)
				if r.Bold || blk.Kind == "heading" {
					b.WriteString(`<w:b/>`)
				}
				if r.Italic {
					b.WriteString(`<w:i/>`)
				}
				if r.Underline {
					b.WriteString(`<w:u w:val="single"/>`)
				}
				if r.Strike {
					b.WriteString(`<w:strike/>`)
				}
				if r.Highlight != "" {
					b.WriteString(fmt.Sprintf(`<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, r.Highlight))
				}
				if blk.Kind == "heading" {
					sz := halfPts + 8 - (blk.Level-1)*2
					if sz < halfPts {
						sz = halfPts
					}
					b.WriteString(fmt.Sprintf(`<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, sz, sz))
				}
				b.WriteString(`</w:rPr>`)
			}
			b.WriteString(`<w:t xml:space="preserve">`)
			b.WriteString(xmlEscapeClean(r.Text))
			b.WriteString(`</w:t></w:r>`)
		}
		b.WriteString(`</w:p>`)
	}

	// Section properties: A4 (11906 x 16838 dxa), 1-inch (1440 dxa) margins
	b.WriteString(`<w:sectPr>`)
	if doc.Config.PageNumberPosition == "header" {
		b.WriteString(`<w:headerReference w:type="default" r:id="rId3"/>`)
	} else if doc.Config.PageNumberPosition == "footer" {
		b.WriteString(`<w:footerReference w:type="default" r:id="rId3"/>`)
	}
	if !doc.Config.ShowFirstPageNumber {
		b.WriteString(`<w:titlePg/>`)
	}
	b.WriteString(`<w:pgSz w:w="11906" w:h="16838"/>`)
	b.WriteString(`<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/>`)
	b.WriteString(`</w:sectPr></w:body></w:document>`)
	return b.String()
}

func ooxmlAlign(a string) string {
	switch a {
	case "center":
		return "center"
	case "right":
		return "right"
	case "justify":
		return "both"
	default:
		return "left"
	}
}

func stylesXML(cfg exporter.Config) string {
	f := xmlEscapeClean(fontName(cfg.Font))
	sz := cfg.FontSizePt * 2
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:docDefaults>
    <w:rPrDefault>
      <w:rPr>
        <w:rFonts w:ascii="%s" w:hAnsi="%s" w:cs="%s"/>
        <w:sz w:val="%d"/>
        <w:szCs w:val="%d"/>
      </w:rPr>
    </w:rPrDefault>
  </w:docDefaults>
  <w:style w:type="paragraph" w:default="1" w:styleId="Normal">
    <w:name w:val="Normal"/>
  </w:style>
  <w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="0"/></w:pPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="1"/></w:pPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="2"/></w:pPr></w:style>
</w:styles>`, f, f, f, sz, sz)
}

func numberingXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:abstractNum w:abstractNumId="0">
    <w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl>
  </w:abstractNum>
  <w:abstractNum w:abstractNumId="1">
    <w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl>
  </w:abstractNum>
  <w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>
  <w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>
</w:numbering>`
}

func headerFooterXML(rootTag, align string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:%s xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:p>
    <w:pPr><w:jc w:val="%s"/></w:pPr>
    <w:r><w:fldChar w:fldCharType="begin"/></w:r>
    <w:r><w:instrText xml:space="preserve"> PAGE </w:instrText></w:r>
    <w:r><w:fldChar w:fldCharType="end"/></w:r>
  </w:p>
</w:%s>`, rootTag, ooxmlAlign(align), rootTag)
}

func contentTypesXML(pagePos string) string {
	extra := ""
	if pagePos == "header" {
		extra = `<Override PartName="/word/header1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.header+xml"/>`
	} else if pagePos == "footer" {
		extra = `<Override PartName="/word/footer1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"/>`
	}
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
  <Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>` + extra + `
</Types>`
}

func rootRelsXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`
}

func docRelsXML(pagePos string) string {
	extra := ""
	if pagePos == "header" {
		extra = `<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/header" Target="header1.xml"/>`
	} else if pagePos == "footer" {
		extra = `<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" Target="footer1.xml"/>`
	}
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>` + extra + `
</Relationships>`
}

// xmlEscapeClean strips invalid XML 1.0 control characters and escapes entities.
func xmlEscapeClean(s string) string {
	var clean strings.Builder
	for _, r := range s {
		if r == 0x09 || r == 0x0A || r == 0x0D || (r >= 0x20 && r <= 0xD7FF) || (r >= 0xE000 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0x10FFFF) {
			clean.WriteRune(r)
		}
	}
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(clean.String()))
	return buf.String()
}
