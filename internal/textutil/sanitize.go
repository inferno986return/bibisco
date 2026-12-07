package textutil

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var allowedTags = map[string]bool{
	"p": true, "br": true, "ul": true, "ol": true, "li": true,
	"b": true, "i": true, "u": true, "strike": true,
	"span": true, "sub": true, "sup": true, "small": true,
}

var dropSubtreeTags = map[string]bool{
	"script": true, "style": true, "noscript": true, "iframe": true,
	"object": true, "embed": true, "head": true, "meta": true, "link": true,
}

var highlightColors = map[string]string{
	"rgb(0,255,255)":   "rgb(0, 255, 255)",
	"#00ffff":          "rgb(0, 255, 255)",
	"aqua":             "rgb(0, 255, 255)",
	"cyan":             "rgb(0, 255, 255)",
	"rgb(0,255,0)":     "rgb(0, 255, 0)",
	"#00ff00":          "rgb(0, 255, 0)",
	"lime":             "rgb(0, 255, 0)",
	"rgb(255,165,0)":   "rgb(255, 165, 0)",
	"#ffa500":          "rgb(255, 165, 0)",
	"orange":           "rgb(255, 165, 0)",
	"rgb(255,133,250)": "rgb(255, 133, 250)",
	"#ff85fa":          "rgb(255, 133, 250)",
	"rgb(255,0,0)":     "rgb(255, 0, 0)",
	"#ff0000":          "rgb(255, 0, 0)",
	"red":              "rgb(255, 0, 0)",
	"rgb(255,255,0)":   "rgb(255, 255, 0)",
	"#ffff00":          "rgb(255, 255, 0)",
	"yellow":           "rgb(255, 255, 0)",
}

var blockTags = map[string]bool{
	"p": true, "div": true, "ul": true, "ol": true, "li": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true,
}

// SanitizeHTML cleans rich-text HTML into Bibis-go's canonical allowlist format,
// normalizing both Quill v2 and legacy Bibisco HTML losslessly.
func SanitizeHTML(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	pre := strings.NewReplacer(
		"\r\n", " ",
		"\r", " ",
		"\n", " ",
		"&nbsp;", " ",
		"\u00A0", " ",
		"\u200B", "",
	).Replace(raw)

	bodyCtx := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(pre), bodyCtx)
	if err != nil {
		return ""
	}

	var buf bytes.Buffer
	for _, n := range nodes {
		cleaned := sanitizeNode(n)
		for _, cn := range cleaned {
			_ = html.Render(&buf, cn)
		}
	}
	return strings.TrimSpace(buf.String())
}

func sanitizeNode(n *html.Node) []*html.Node {
	switch n.Type {
	case html.TextNode:
		if n.Data == "" {
			return nil
		}
		return []*html.Node{{Type: html.TextNode, Data: n.Data}}
	case html.ElementNode:
		tag := strings.ToLower(n.Data)
		if dropSubtreeTags[tag] {
			return nil
		}

		// Collect sanitized children first
		var children []*html.Node
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			children = append(children, sanitizeNode(c)...)
		}

		// Map synonyms
		switch tag {
		case "strong":
			tag = "b"
		case "em":
			tag = "i"
		case "s", "del":
			tag = "strike"
		case "div", "blockquote":
			if containsBlock(children) {
				return children
			}
			tag = "p"
		case "h1", "h2", "h3", "h4", "h5", "h6":
			tag = "p"
		}

		if tag == "br" {
			return []*html.Node{{Type: html.ElementNode, DataAtom: atom.Br, Data: "br"}}
		}

		if !allowedTags[tag] {
			// Unwrap unknown tags, preserving text/allowed descendants
			return children
		}

		var attrs []html.Attribute
		switch tag {
		case "p":
			if align := extractAlignment(n.Attr); align != "" {
				attrs = append(attrs, html.Attribute{Key: "style", Val: "text-align: " + align})
			}
		case "span":
			if bg := extractHighlight(n.Attr); bg != "" {
				attrs = append(attrs, html.Attribute{Key: "style", Val: "background-color: " + bg})
			} else {
				// Unwrap plain spans without allowed highlight styling
				return children
			}
		}

		// Exclusive filter: drop empty tags that have no visible text (except preserving <br> only inside non-empty structures)
		if !hasNonWhitespaceText(children) {
			return nil
		}

		el := &html.Node{
			Type:     html.ElementNode,
			DataAtom: atom.Lookup([]byte(tag)),
			Data:     tag,
			Attr:     attrs,
		}
		for _, c := range children {
			el.AppendChild(c)
		}
		return []*html.Node{el}
	default:
		return nil
	}
}

func containsBlock(nodes []*html.Node) bool {
	for _, n := range nodes {
		if n.Type == html.ElementNode && blockTags[strings.ToLower(n.Data)] {
			return true
		}
	}
	return false
}

func hasNonWhitespaceText(nodes []*html.Node) bool {
	for _, n := range nodes {
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) != "" {
			return true
		}
		if n.Type == html.ElementNode {
			var kids []*html.Node
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				kids = append(kids, c)
			}
			if hasNonWhitespaceText(kids) {
				return true
			}
		}
	}
	return false
}

func extractAlignment(attrs []html.Attribute) string {
	for _, a := range attrs {
		key := strings.ToLower(a.Key)
		if key == "class" {
			for _, cls := range strings.Fields(a.Val) {
				switch cls {
				case "ql-align-center":
					return "center"
				case "ql-align-right":
					return "right"
				case "ql-align-justify":
					return "justify"
				case "ql-align-left":
					return "left"
				}
			}
		}
		if key == "style" {
			compact := strings.ToLower(strings.ReplaceAll(a.Val, " ", ""))
			switch {
			case strings.Contains(compact, "text-align:justify"):
				return "justify"
			case strings.Contains(compact, "text-align:center"):
				return "center"
			case strings.Contains(compact, "text-align:right"):
				return "right"
			case strings.Contains(compact, "text-align:left"):
				return "left"
			}
		}
	}
	return ""
}

func extractHighlight(attrs []html.Attribute) string {
	for _, a := range attrs {
		if strings.ToLower(a.Key) != "style" {
			continue
		}
		compact := strings.ToLower(strings.ReplaceAll(a.Val, " ", ""))
		for _, decl := range strings.Split(compact, ";") {
			if strings.HasPrefix(decl, "background-color:") {
				val := strings.TrimPrefix(decl, "background-color:")
				if canonical, ok := highlightColors[val]; ok {
					return canonical
				}
			}
		}
	}
	return ""
}

// ToQuillHTML converts canonical sanitized HTML (e.g. <p style="text-align: center">)
// into Quill v2 class conventions (e.g. <p class="ql-align-center">) for editor loading.
func ToQuillHTML(canonicalHTML string) string {
	if strings.TrimSpace(canonicalHTML) == "" {
		return ""
	}
	bodyCtx := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(canonicalHTML), bodyCtx)
	if err != nil {
		return canonicalHTML
	}

	var rewrite func(*html.Node)
	rewrite = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.ToLower(n.Data) == "p" {
			if align := extractAlignment(n.Attr); align != "" && align != "left" {
				var filtered []html.Attribute
				for _, a := range n.Attr {
					if strings.ToLower(a.Key) != "style" && strings.ToLower(a.Key) != "class" {
						filtered = append(filtered, a)
					}
				}
				filtered = append(filtered, html.Attribute{Key: "class", Val: "ql-align-" + align})
				n.Attr = filtered
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			rewrite(c)
		}
	}

	var buf bytes.Buffer
	for _, n := range nodes {
		rewrite(n)
		_ = html.Render(&buf, n)
	}
	return buf.String()
}

// StripHTMLToPlainText extracts readable plain text with newline breaks between block elements.
func StripHTMLToPlainText(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	bodyCtx := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(raw), bodyCtx)
	if err != nil {
		return raw
	}

	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			b.WriteString(n.Data)
		case html.ElementNode:
			tag := strings.ToLower(n.Data)
			if dropSubtreeTags[tag] || tag == "img" {
				return
			}
			if tag == "br" {
				b.WriteByte('\n')
				return
			}
			isBlock := blockTags[tag]
			if isBlock && b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
				b.WriteByte('\n')
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
			if isBlock && b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
				b.WriteByte('\n')
			}
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return strings.TrimSpace(b.String())
}
