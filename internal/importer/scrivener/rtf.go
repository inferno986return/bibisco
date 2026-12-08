package scrivener

import (
	"html"
	"strconv"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"bibisgo/internal/textutil"
)

type rtfState struct {
	bold      bool
	italic    bool
	underline bool
	strike    bool
	align     string // "", "left", "center", "right", "justify"
	uc        int    // fallback chars to skip after \uN
	skip      bool   // inside ignored destination (fonttbl, colortbl, etc.)
}

var skipDestinations = map[string]bool{
	"fonttbl": true, "colortbl": true, "stylesheet": true, "info": true,
	"header": true, "footer": true, "headerl": true, "headerr": true,
	"headerf": true, "footerl": true, "footerr": true, "footerf": true,
	"pict": true, "object": true, "listtable": true, "listoverridetable": true,
	"revtbl": true, "rsidtbl": true, "mmathPr": true, "pgdsctbl": true,
	"xmlnstbl": true, "footnote": true, "xe": true, "tc": true, "bkmkstart": true,
	"bkmkend": true, "field": true, "fldinst": true, "datastore": true, "themedata": true,
}

type rtfRun struct {
	text      string
	bold      bool
	italic    bool
	underline bool
	strike    bool
}

type rtfParagraph struct {
	align string
	runs  []rtfRun
}

// RTFToHTML converts a Scrivener RTF document into clean, sanitized Bibis-go HTML in 100% pure Go.
func RTFToHTML(rtfBytes []byte) string {
	src := string(rtfBytes)
	if !strings.HasPrefix(strings.TrimSpace(src), "{\\rtf") {
		// Plain text fallback if not RTF
		lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
		var b strings.Builder
		for _, line := range lines {
			t := strings.TrimSpace(line)
			if t != "" {
				b.WriteString("<p>")
				b.WriteString(html.EscapeString(t))
				b.WriteString("</p>")
			}
		}
		return textutil.SanitizeHTML(b.String())
	}

	decoder := charmap.Windows1252.NewDecoder()
	stack := []rtfState{{uc: 1}}
	cur := func() *rtfState { return &stack[len(stack)-1] }

	var paragraphs []rtfParagraph
	curPara := rtfParagraph{}

	flushPara := func() {
		if len(curPara.runs) > 0 {
			paragraphs = append(paragraphs, curPara)
		}
		curPara = rtfParagraph{align: cur().align}
	}

	emitText := func(s string) {
		if cur().skip || s == "" {
			return
		}
		st := cur()
		if len(curPara.runs) == 0 && curPara.align == "" {
			curPara.align = st.align
		}
		if n := len(curPara.runs); n > 0 {
			last := &curPara.runs[n-1]
			if last.bold == st.bold && last.italic == st.italic && last.underline == st.underline && last.strike == st.strike {
				last.text += s
				return
			}
		}
		curPara.runs = append(curPara.runs, rtfRun{
			text:      s,
			bold:      st.bold,
			italic:    st.italic,
			underline: st.underline,
			strike:    st.strike,
		})
	}

	n := len(src)
	i := 0
	skipChars := 0

	for i < n {
		ch := src[i]
		switch ch {
		case '{':
			top := *cur()
			stack = append(stack, top)
			i++
		case '}':
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			i++
		case '\r', '\n':
			i++
		case '\\':
			i++
			if i >= n {
				break
			}
			next := src[i]
			switch next {
			case '\\', '{', '}':
				if skipChars > 0 {
					skipChars--
				} else {
					emitText(string(next))
				}
				i++
			case '*':
				// Ignorable destination group {\*\...}
				cur().skip = true
				i++
			case '~':
				emitText(" ")
				i++
			case '_':
				emitText("-")
				i++
			case '-':
				i++
			case '\r', '\n':
				flushPara()
				i++
			case '\'':
				// Hex byte escape \'hh (possibly multi-byte or Windows-1252)
				if i+2 < n {
					hexStr := src[i+1 : i+3]
					i += 3
					if skipChars > 0 {
						skipChars--
						continue
					}
					if val, err := strconv.ParseUint(hexStr, 16, 8); err == nil {
						if dec, derr := decoder.Bytes([]byte{byte(val)}); derr == nil {
							emitText(string(dec))
						} else {
							emitText(string(rune(val)))
						}
					}
				} else {
					i++
				}
			default:
				if (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') {
					wordStart := i
					for i < n && ((src[i] >= 'a' && src[i] <= 'z') || (src[i] >= 'A' && src[i] <= 'Z')) {
						i++
					}
					word := src[wordStart:i]

					// Optional signed numeric parameter
					hasParam := false
					param := 0
					if i < n && (src[i] == '-' || (src[i] >= '0' && src[i] <= '9')) {
						hasParam = true
						pStart := i
						if src[i] == '-' {
							i++
						}
						for i < n && src[i] >= '0' && src[i] <= '9' {
							i++
						}
						param, _ = strconv.Atoi(src[pStart:i])
					}
					// Consume single trailing delimiter space
					if i < n && src[i] == ' ' {
						i++
					}

					if skipDestinations[word] {
						cur().skip = true
						continue
					}
					if cur().skip {
						continue
					}

					switch word {
					case "ansicpg":
						decoder = codepageDecoder(param)
					case "mac":
						decoder = charmap.Macintosh.NewDecoder()
					case "uc":
						if hasParam && param >= 0 {
							cur().uc = param
						}
					case "u":
						if hasParam {
							cp := param
							if cp < 0 {
								cp += 65536
							}
							emitText(string(rune(cp)))
							skipChars = cur().uc
						}
					case "b":
						cur().bold = !hasParam || param != 0
					case "i":
						cur().italic = !hasParam || param != 0
					case "ul":
						cur().underline = !hasParam || param != 0
					case "ulnone":
						cur().underline = false
					case "strike":
						cur().strike = !hasParam || param != 0
					case "plain":
						cur().bold = false
						cur().italic = false
						cur().underline = false
						cur().strike = false
					case "pard":
						cur().align = ""
					case "ql":
						cur().align = "left"
						curPara.align = "left"
					case "qc":
						cur().align = "center"
						curPara.align = "center"
					case "qr":
						cur().align = "right"
						curPara.align = "right"
					case "qj":
						cur().align = "justify"
						curPara.align = "justify"
					case "par":
						flushPara()
					case "line":
						emitText("\n")
					case "tab":
						emitText(" ")
					case "emdash":
						emitText("—")
					case "endash":
						emitText("–")
					case "lquote":
						emitText("‘")
					case "rquote":
						emitText("’")
					case "ldblquote":
						emitText("“")
					case "rdblquote":
						emitText("”")
					case "bullet":
						emitText("•")
					}
				} else {
					i++
				}
			}
		default:
			if skipChars > 0 {
				skipChars--
				i++
				continue
			}
			// Read contiguous plain characters
			start := i
			for i < n && src[i] != '\\' && src[i] != '{' && src[i] != '}' && src[i] != '\r' && src[i] != '\n' {
				i++
			}
			emitText(src[start:i])
		}
	}
	flushPara()

	var out strings.Builder
	for _, p := range paragraphs {
		if p.align != "" && p.align != "left" {
			out.WriteString(`<p style="text-align: ` + p.align + `">`)
		} else {
			out.WriteString("<p>")
		}
		for _, r := range p.runs {
			txt := html.EscapeString(r.text)
			txt = strings.ReplaceAll(txt, "\n", "<br>")
			if r.bold {
				txt = "<b>" + txt + "</b>"
			}
			if r.italic {
				txt = "<i>" + txt + "</i>"
			}
			if r.underline {
				txt = "<u>" + txt + "</u>"
			}
			if r.strike {
				txt = "<strike>" + txt + "</strike>"
			}
			out.WriteString(txt)
		}
		out.WriteString("</p>")
	}
	return textutil.SanitizeHTML(out.String())
}

func codepageDecoder(cp int) *encoding.Decoder {
	switch cp {
	case 1250:
		return charmap.Windows1250.NewDecoder()
	case 1251:
		return charmap.Windows1251.NewDecoder()
	case 1253:
		return charmap.Windows1253.NewDecoder()
	case 1254:
		return charmap.Windows1254.NewDecoder()
	case 1255:
		return charmap.Windows1255.NewDecoder()
	case 1256:
		return charmap.Windows1256.NewDecoder()
	case 10000:
		return charmap.Macintosh.NewDecoder()
	default:
		return charmap.Windows1252.NewDecoder()
	}
}
