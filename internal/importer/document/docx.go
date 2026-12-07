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

func parseDOCX(path string) (title, author string, blocks []ParsedBlock, err error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", "", nil, fmt.Errorf("open docx archive: %w", err)
	}
	defer zr.Close()

	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[strings.ToLower(f.Name)] = f
	}

	docFile, ok := files["word/document.xml"]
	if !ok {
		return "", "", nil, errors.New("invalid .docx file: missing word/document.xml")
	}

	// Optional metadata (title & author)
	if coreFile, ok := files["docprops/core.xml"]; ok {
		if raw, rerr := readZipBytes(coreFile); rerr == nil {
			title, author = parseDOCXCoreProps(raw)
		}
	}

	// Optional style map (styleId -> heading level)
	headingStyles := map[string]int{
		"heading1": 1, "heading 1": 1, "title": 1,
		"heading2": 2, "heading 2": 2, "subtitle": 2,
		"heading3": 3, "heading 3": 3,
		"heading4": 4, "heading 4": 4,
	}
	if stylesFile, ok := files["word/styles.xml"]; ok {
		if raw, rerr := readZipBytes(stylesFile); rerr == nil {
			parseDOCXStyles(raw, headingStyles)
		}
	}

	// Optional numbering map (numId -> ordered/bullet)
	orderedNums := map[string]bool{}
	if numFile, ok := files["word/numbering.xml"]; ok {
		if raw, rerr := readZipBytes(numFile); rerr == nil {
			parseDOCXNumbering(raw, orderedNums)
		}
	}

	docRaw, err := readZipBytes(docFile)
	if err != nil {
		return "", "", nil, fmt.Errorf("read word/document.xml: %w", err)
	}

	blocks, err = parseDOCXBody(docRaw, headingStyles, orderedNums)
	if err != nil {
		return "", "", nil, err
	}
	return title, author, blocks, nil
}

func readZipBytes(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func parseDOCXCoreProps(raw []byte) (title, author string) {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var cur string
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			cur = strings.ToLower(t.Name.Local)
		case xml.EndElement:
			cur = ""
		case xml.CharData:
			val := strings.TrimSpace(string(t))
			if val == "" {
				continue
			}
			if cur == "title" && title == "" {
				title = val
			} else if cur == "creator" && author == "" {
				author = val
			}
		}
	}
	return title, author
}

func parseDOCXStyles(raw []byte, headingStyles map[string]int) {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var curStyleID, curName string
	curOutline := -1
	inStyle := false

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
				inStyle = true
				curStyleID = strings.ToLower(xmlAttr(t.Attr, "styleid"))
				curName = ""
				curOutline = -1
			case "name":
				if inStyle {
					curName = strings.ToLower(xmlAttr(t.Attr, "val"))
				}
			case "outlinelvl":
				if inStyle {
					if v, err := strconv.Atoi(xmlAttr(t.Attr, "val")); err == nil && v >= 0 && v <= 5 {
						curOutline = v + 1
					}
				}
			}
		case xml.EndElement:
			if strings.ToLower(t.Name.Local) == "style" && inStyle {
				if curStyleID != "" {
					if curOutline > 0 {
						headingStyles[curStyleID] = curOutline
					} else if strings.HasPrefix(curName, "heading ") {
						if lvl, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(curName, "heading "))); err == nil && lvl >= 1 && lvl <= 6 {
							headingStyles[curStyleID] = lvl
						}
					}
				}
				inStyle = false
			}
		}
	}
}

func parseDOCXNumbering(raw []byte, orderedNums map[string]bool) {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	abstractOrdered := map[string]bool{}
	var curAbstractID, curNumID string

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "abstractnum":
				curAbstractID = xmlAttr(t.Attr, "abstractnumid")
			case "numfmt":
				if curAbstractID != "" {
					fmtVal := strings.ToLower(xmlAttr(t.Attr, "val"))
					if fmtVal != "" && fmtVal != "bullet" && fmtVal != "none" {
						abstractOrdered[curAbstractID] = true
					}
				}
			case "num":
				curNumID = xmlAttr(t.Attr, "numid")
			case "abstractnumid":
				if curNumID != "" {
					aid := xmlAttr(t.Attr, "val")
					if abstractOrdered[aid] {
						orderedNums[curNumID] = true
					}
				}
			}
		case xml.EndElement:
			local := strings.ToLower(t.Name.Local)
			if local == "abstractnum" {
				curAbstractID = ""
			} else if local == "num" {
				curNumID = ""
			}
		}
	}
}

func parseDOCXBody(raw []byte, headingStyles map[string]int, orderedNums map[string]bool) ([]ParsedBlock, error) {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var blocks []ParsedBlock

	inP := false
	inPPr := false
	inR := false
	inRPr := false
	inT := false
	inNumPr := false

	var (
		pStyle     string
		pAlign     string
		pPageBreak bool
		pNumID     string
		pOutline   int
		pHTML      strings.Builder
		pPlain     strings.Builder

		rBold, rItalic, rUnderline, rStrike bool
		rText                               strings.Builder
	)

	flushRun := func() {
		if rText.Len() == 0 {
			return
		}
		txt := rText.String()
		pPlain.WriteString(txt)
		pHTML.WriteString(wrapInlineStyle(txt, rBold, rItalic, rUnderline, rStrike))
		rText.Reset()
	}

	flushPara := func() {
		flushRun()
		plain := strings.TrimSpace(pPlain.String())
		htmlStr := pHTML.String()
		if plain != "" {
			lvl := pOutline
			if lvl == 0 && pStyle != "" {
				lvl = headingStyles[strings.ToLower(pStyle)]
			}
			blk := ParsedBlock{
				Align:     pAlign,
				HTML:      htmlStr,
				PlainText: plain,
				PageBreak: pPageBreak,
			}
			switch {
			case lvl > 0:
				blk.Kind = "heading"
				blk.Level = lvl
			case pNumID != "":
				if orderedNums[pNumID] {
					blk.Kind = "number_item"
				} else {
					blk.Kind = "bullet_item"
				}
			default:
				blk.Kind = "paragraph"
			}
			blocks = append(blocks, blk)
		}
		pStyle = ""
		pAlign = ""
		pPageBreak = false
		pNumID = ""
		pOutline = 0
		pHTML.Reset()
		pPlain.Reset()
	}

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse word/document.xml: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "p":
				inP = true
				pStyle, pAlign, pNumID = "", "", ""
				pPageBreak = false
				pOutline = 0
				pHTML.Reset()
				pPlain.Reset()
			case "ppr":
				if inP {
					inPPr = true
				}
			case "pstyle":
				if inPPr {
					pStyle = xmlAttr(t.Attr, "val")
				}
			case "outlinelvl":
				if inPPr {
					if v, err := strconv.Atoi(xmlAttr(t.Attr, "val")); err == nil && v >= 0 && v <= 5 {
						pOutline = v + 1
					}
				}
			case "jc":
				if inPPr {
					switch strings.ToLower(xmlAttr(t.Attr, "val")) {
					case "center":
						pAlign = "center"
					case "right":
						pAlign = "right"
					case "both", "distribute":
						pAlign = "justify"
					case "left":
						pAlign = "left"
					}
				}
			case "pagebreakbefore":
				if inPPr && !isOOXMLFalse(xmlAttr(t.Attr, "val")) {
					pPageBreak = true
				}
			case "numpr":
				if inPPr {
					inNumPr = true
				}
			case "numid":
				if inNumPr {
					pNumID = xmlAttr(t.Attr, "val")
				}
			case "r":
				if inP {
					inR = true
					rBold, rItalic, rUnderline, rStrike = false, false, false, false
					rText.Reset()
				}
			case "rpr":
				if inR {
					inRPr = true
				}
			case "b":
				if inRPr {
					rBold = !isOOXMLFalse(xmlAttr(t.Attr, "val"))
				}
			case "i":
				if inRPr {
					rItalic = !isOOXMLFalse(xmlAttr(t.Attr, "val"))
				}
			case "u":
				if inRPr {
					v := strings.ToLower(xmlAttr(t.Attr, "val"))
					rUnderline = v != "none" && !isOOXMLFalse(v)
				}
			case "strike", "dstrike":
				if inRPr {
					rStrike = !isOOXMLFalse(xmlAttr(t.Attr, "val"))
				}
			case "t":
				if inR {
					inT = true
				}
			case "tab":
				if inR {
					rText.WriteString(" ")
				}
			case "br":
				if inR {
					if strings.ToLower(xmlAttr(t.Attr, "type")) == "page" {
						pPageBreak = true
					} else {
						flushRun()
						pHTML.WriteString("<br>")
						pPlain.WriteString("\n")
					}
				}
			}
		case xml.EndElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "p":
				if inP {
					flushPara()
					inP = false
				}
			case "ppr":
				inPPr = false
			case "numpr":
				inNumPr = false
			case "r":
				if inR {
					flushRun()
					inR = false
				}
			case "rpr":
				inRPr = false
			case "t":
				inT = false
			}
		case xml.CharData:
			if inT {
				rText.Write(t)
			}
		}
	}

	return blocks, nil
}

func xmlAttr(attrs []xml.Attr, localLower string) string {
	for _, a := range attrs {
		if strings.ToLower(a.Name.Local) == localLower {
			return a.Value
		}
	}
	return ""
}

func isOOXMLFalse(val string) bool {
	v := strings.ToLower(strings.TrimSpace(val))
	return v == "0" || v == "false" || v == "off"
}
