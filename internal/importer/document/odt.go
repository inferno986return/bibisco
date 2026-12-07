package document

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type odtStyle struct {
	parent    string
	bold      bool
	italic    bool
	underline bool
	strike    bool
	align     string
}

func parseODT(path string) (title, author string, blocks []ParsedBlock, err error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", "", nil, fmt.Errorf("open odt archive: %w", err)
	}
	defer zr.Close()

	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[strings.ToLower(f.Name)] = f
	}

	contentFile, ok := files["content.xml"]
	if !ok {
		return "", "", nil, errors.New("invalid .odt file: missing content.xml")
	}

	if metaFile, ok := files["meta.xml"]; ok {
		if raw, rerr := readZipBytes(metaFile); rerr == nil {
			title, author = parseDOCXCoreProps(raw)
		}
	}

	styles := make(map[string]odtStyle)
	if stylesFile, ok := files["styles.xml"]; ok {
		if raw, rerr := readZipBytes(stylesFile); rerr == nil {
			collectODTStyles(raw, styles)
		}
	}

	contentRaw, err := readZipBytes(contentFile)
	if err != nil {
		return "", "", nil, fmt.Errorf("read content.xml: %w", err)
	}
	collectODTStyles(contentRaw, styles)

	blocks, err = parseODTBody(contentRaw, styles)
	if err != nil {
		return "", "", nil, err
	}
	return title, author, blocks, nil
}

func collectODTStyles(raw []byte, styles map[string]odtStyle) {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var curName string
	var cur odtStyle

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "style":
				curName = xmlAttr(t.Attr, "name")
				cur = odtStyle{parent: xmlAttr(t.Attr, "parent-style-name")}
			case "text-properties":
				if curName != "" {
					if fw := strings.ToLower(xmlAttr(t.Attr, "font-weight")); fw == "bold" || fw == "700" || fw == "800" || fw == "900" {
						cur.bold = true
					}
					if fs := strings.ToLower(xmlAttr(t.Attr, "font-style")); fs == "italic" || fs == "oblique" {
						cur.italic = true
					}
					if ul := strings.ToLower(xmlAttr(t.Attr, "text-underline-style")); ul != "" && ul != "none" {
						cur.underline = true
					}
					if lt := strings.ToLower(xmlAttr(t.Attr, "text-line-through-style")); lt != "" && lt != "none" {
						cur.strike = true
					}
				}
			case "paragraph-properties":
				if curName != "" {
					switch strings.ToLower(xmlAttr(t.Attr, "text-align")) {
					case "center":
						cur.align = "center"
					case "end", "right":
						cur.align = "right"
					case "justify":
						cur.align = "justify"
					case "start", "left":
						cur.align = "left"
					}
				}
			}
		case xml.EndElement:
			if strings.ToLower(t.Name.Local) == "style" && curName != "" {
				styles[curName] = cur
				curName = ""
			}
		}
	}
}

func resolveODTStyle(name string, styles map[string]odtStyle) odtStyle {
	var out odtStyle
	visited := make(map[string]bool)
	for cur := name; cur != "" && !visited[cur]; {
		visited[cur] = true
		st, ok := styles[cur]
		if !ok {
			break
		}
		if st.bold {
			out.bold = true
		}
		if st.italic {
			out.italic = true
		}
		if st.underline {
			out.underline = true
		}
		if st.strike {
			out.strike = true
		}
		if out.align == "" && st.align != "" {
			out.align = st.align
		}
		cur = st.parent
	}
	return out
}

func parseODTBody(raw []byte, styles map[string]odtStyle) ([]ParsedBlock, error) {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var blocks []ParsedBlock

	inBody := false
	inBlock := false
	isHeading := false
	headingLevel := 1
	listDepth := 0
	var blockAlign string

	type spanState struct {
		bold, italic, underline, strike bool
	}
	var spanStack []spanState
	var bHTML, bPlain strings.Builder

	curSpan := func() spanState {
		if len(spanStack) == 0 {
			return spanState{}
		}
		return spanStack[len(spanStack)-1]
	}

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse content.xml: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "text":
				if strings.Contains(strings.ToLower(t.Name.Space), "office") || !inBody {
					inBody = true
				}
			case "list":
				if inBody {
					listDepth++
				}
			case "h", "p":
				if !inBody {
					continue
				}
				inBlock = true
				isHeading = local == "h"
				headingLevel = 1
				if isHeading {
					if lvl, err := strconv.Atoi(xmlAttr(t.Attr, "outline-level")); err == nil && lvl >= 1 && lvl <= 6 {
						headingLevel = lvl
					}
				}
				st := resolveODTStyle(xmlAttr(t.Attr, "style-name"), styles)
				blockAlign = st.align
				spanStack = []spanState{{bold: st.bold, italic: st.italic, underline: st.underline, strike: st.strike}}
				bHTML.Reset()
				bPlain.Reset()
			case "span":
				if inBlock {
					parent := curSpan()
					st := resolveODTStyle(xmlAttr(t.Attr, "style-name"), styles)
					spanStack = append(spanStack, spanState{
						bold:      parent.bold || st.bold,
						italic:    parent.italic || st.italic,
						underline: parent.underline || st.underline,
						strike:    parent.strike || st.strike,
					})
				}
			case "s":
				if inBlock {
					c, _ := strconv.Atoi(xmlAttr(t.Attr, "c"))
					if c < 1 {
						c = 1
					}
					spaces := strings.Repeat(" ", c)
					bPlain.WriteString(spaces)
					bHTML.WriteString(spaces)
				}
			case "tab":
				if inBlock {
					bPlain.WriteString(" ")
					bHTML.WriteString(" ")
				}
			case "line-break":
				if inBlock {
					bPlain.WriteString("\n")
					bHTML.WriteString("<br>")
				}
			}
		case xml.EndElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "list":
				if inBody && listDepth > 0 {
					listDepth--
				}
			case "span":
				if inBlock && len(spanStack) > 1 {
					spanStack = spanStack[:len(spanStack)-1]
				}
			case "h", "p":
				if inBlock {
					plain := strings.TrimSpace(bPlain.String())
					if plain != "" {
						blk := ParsedBlock{
							Align:     blockAlign,
							HTML:      bHTML.String(),
							PlainText: plain,
						}
						if isHeading {
							blk.Kind = "heading"
							blk.Level = headingLevel
						} else if listDepth > 0 {
							blk.Kind = "bullet_item"
						} else {
							blk.Kind = "paragraph"
						}
						blocks = append(blocks, blk)
					}
					inBlock = false
					spanStack = nil
				}
			}
		case xml.CharData:
			if inBlock {
				txt := string(t)
				st := curSpan()
				bPlain.WriteString(txt)
				bHTML.WriteString(wrapInlineStyle(txt, st.bold, st.italic, st.underline, st.strike))
			}
		}
	}

	return blocks, nil
}
