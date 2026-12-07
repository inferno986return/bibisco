package document

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// parsePages reads Apple Pages (.pages) manuscripts in 100% pure Go.
// Supports both:
//   - Modern iWork '13+ (.pages ZIP or macOS package directory containing Index/Document.iwa)
//   - Legacy iWork '09 (.pages ZIP or directory containing index.xml or index.xml.gz)
func parsePages(path string) (title, author string, blocks []ParsedBlock, warnings []string, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", "", nil, nil, err
	}

	readEntry := func(rel string) ([]byte, bool) { return nil, false }
	var cleanup func()

	if info.IsDir() {
		readEntry = func(rel string) ([]byte, bool) {
			b, rerr := os.ReadFile(filepath.Join(path, filepath.FromSlash(rel)))
			if rerr != nil {
				return nil, false
			}
			return b, true
		}
	} else {
		zr, zerr := zip.OpenReader(path)
		if zerr != nil {
			return "", "", nil, nil, fmt.Errorf("open .pages archive: %w", zerr)
		}
		cleanup = func() { _ = zr.Close() }
		byLower := make(map[string]*zip.File, len(zr.File))
		for _, f := range zr.File {
			if f.FileInfo().IsDir() {
				continue
			}
			norm := strings.ToLower(strings.TrimPrefix(filepath.ToSlash(f.Name), "./"))
			byLower[norm] = f
		}
		readEntry = func(rel string) ([]byte, bool) {
			target := strings.ToLower(rel)
			if f, ok := byLower[target]; ok {
				b, rerr := readZipBytes(f)
				return b, rerr == nil
			}
			// Also handle archives wrapped inside a top-level <Name>.pages/ folder
			suffix := "/" + target
			for k, f := range byLower {
				if strings.HasSuffix(k, suffix) {
					b, rerr := readZipBytes(f)
					return b, rerr == nil
				}
			}
			return nil, false
		}
	}
	if cleanup != nil {
		defer cleanup()
	}

	// 1. Try modern Apple Pages IWA format (Index/Document.iwa)
	if iwaBytes, ok := readEntry("Index/Document.iwa"); ok {
		decoded, derr := decodeIWAChunks(iwaBytes)
		if derr != nil {
			return "", "", nil, nil, fmt.Errorf("decode Apple Pages Index/Document.iwa: %w", derr)
		}
		storages := extractIWATSWPTexts(decoded)
		if len(storages) > 0 {
			blocks = pagesTextStoragesToBlocks(storages)
			warnings = append(warnings, "Modern Apple Pages (.iwa) text imported in pure Go. Inline bold/italic styles are not preserved from .iwa; export as .docx from Pages if you need exact inline formatting.")
			return "", "", blocks, warnings, nil
		}
	}

	// 2. Try legacy Apple Pages '09 XML format (index.xml or index.xml.gz)
	if xmlBytes, ok := readEntry("index.xml"); ok {
		blocks = parseLegacyPagesXML(xmlBytes)
		return "", "", blocks, warnings, nil
	}
	if gzBytes, ok := readEntry("index.xml.gz"); ok {
		gr, gerr := gzip.NewReader(bytes.NewReader(gzBytes))
		if gerr != nil {
			return "", "", nil, nil, fmt.Errorf("decompress pages index.xml.gz: %w", gerr)
		}
		raw, rerr := io.ReadAll(gr)
		_ = gr.Close()
		if rerr != nil {
			return "", "", nil, nil, rerr
		}
		blocks = parseLegacyPagesXML(raw)
		return "", "", blocks, warnings, nil
	}

	return "", "", nil, nil, errors.New("unsupported .pages archive: neither Index/Document.iwa nor index.xml found")
}

// decodeIWAChunks decodes Apple iWork's Snappy-framed .iwa chunk stream.
// Each chunk starts with a 4-byte header: [type=0x00][len_lo][len_mid][len_hi] followed by raw Snappy block data.
func decodeIWAChunks(data []byte) ([]byte, error) {
	var out bytes.Buffer
	pos := 0
	for pos < len(data) {
		if pos+4 > len(data) {
			return nil, errors.New("truncated IWA chunk header")
		}
		chunkType := data[pos]
		chunkLen := int(data[pos+1]) | int(data[pos+2])<<8 | int(data[pos+3])<<16
		pos += 4
		if chunkLen < 0 || pos+chunkLen > len(data) {
			return nil, fmt.Errorf("invalid IWA chunk length %d", chunkLen)
		}
		payload := data[pos : pos+chunkLen]
		pos += chunkLen

		if chunkType != 0x00 {
			// Skip unknown metadata chunks
			continue
		}
		raw, err := snappyDecodeBlock(payload)
		if err != nil {
			return nil, fmt.Errorf("snappy decode IWA chunk: %w", err)
		}
		out.Write(raw)
	}
	return out.Bytes(), nil
}

// snappyDecodeBlock implements raw Snappy block decompression (RFC / Google Snappy spec) in pure Go.
func snappyDecodeBlock(src []byte) ([]byte, error) {
	uLen, n := binary.Uvarint(src)
	if n <= 0 {
		return nil, errors.New("invalid snappy uncompressed length")
	}
	if uLen > 64<<20 {
		return nil, fmt.Errorf("snappy block too large (%d bytes)", uLen)
	}
	dst := make([]byte, 0, int(uLen))
	i := n

	for i < len(src) {
		tag := src[i]
		i++
		switch tag & 0x03 {
		case 0: // Literal
			length := int(tag>>2) + 1
			if length > 60 {
				extra := length - 60
				if i+extra > len(src) {
					return nil, errors.New("truncated snappy literal length")
				}
				length = 0
				for k := 0; k < extra; k++ {
					length |= int(src[i+k]) << (8 * k)
				}
				length++
				i += extra
			}
			if i+length > len(src) {
				return nil, errors.New("truncated snappy literal payload")
			}
			dst = append(dst, src[i:i+length]...)
			i += length

		case 1: // Copy with 1-byte offset
			if i >= len(src) {
				return nil, errors.New("truncated snappy copy-1")
			}
			length := int((tag>>2)&0x07) + 4
			offset := int(tag&0xe0)<<3 | int(src[i])
			i++
			var err error
			dst, err = snappyCopy(dst, offset, length)
			if err != nil {
				return nil, err
			}

		case 2: // Copy with 2-byte offset
			if i+2 > len(src) {
				return nil, errors.New("truncated snappy copy-2")
			}
			length := int(tag>>2) + 1
			offset := int(src[i]) | int(src[i+1])<<8
			i += 2
			var err error
			dst, err = snappyCopy(dst, offset, length)
			if err != nil {
				return nil, err
			}

		case 3: // Copy with 4-byte offset
			if i+4 > len(src) {
				return nil, errors.New("truncated snappy copy-4")
			}
			length := int(tag>>2) + 1
			offset := int(binary.LittleEndian.Uint32(src[i : i+4]))
			i += 4
			var err error
			dst, err = snappyCopy(dst, offset, length)
			if err != nil {
				return nil, err
			}
		}
	}

	if uint64(len(dst)) != uLen {
		return nil, fmt.Errorf("snappy decoded size mismatch: got %d, want %d", len(dst), uLen)
	}
	return dst, nil
}

func snappyCopy(dst []byte, offset, length int) ([]byte, error) {
	if offset <= 0 || offset > len(dst) {
		return nil, fmt.Errorf("invalid snappy back-reference offset %d (len %d)", offset, len(dst))
	}
	start := len(dst) - offset
	for k := 0; k < length; k++ {
		dst = append(dst, dst[start+k])
	}
	return dst, nil
}

// extractIWATSWPTexts parses the varint-framed ArchiveInfo + protobuf message stream inside a decoded IWA buffer
// and extracts text from TSWP.StorageArchive (message type 2001, field 3).
func extractIWATSWPTexts(stream []byte) []string {
	var texts []string
	pos := 0
	for pos < len(stream) {
		aiLen, n := binary.Uvarint(stream[pos:])
		if n <= 0 || pos+n+int(aiLen) > len(stream) {
			break
		}
		pos += n
		aiBytes := stream[pos : pos+int(aiLen)]
		pos += int(aiLen)

		msgInfos := parseArchiveInfo(aiBytes)
		for _, mi := range msgInfos {
			if pos+mi.length > len(stream) {
				return texts
			}
			payload := stream[pos : pos+mi.length]
			pos += mi.length
			// 2001 = TSWP.StorageArchive in Apple iWork protobuf registry
			if mi.msgType == 2001 {
				for _, s := range parseTSWPStorageText(payload) {
					if strings.TrimSpace(s) != "" {
						texts = append(texts, s)
					}
				}
			}
		}
	}
	return texts
}

type iwaMsgInfo struct {
	msgType uint64
	length  int
}

// ArchiveInfo: field 2 = repeated MessageInfo (length-delimited).
// MessageInfo: field 1 = type (varint), field 3 = length (varint).
func parseArchiveInfo(b []byte) []iwaMsgInfo {
	var infos []iwaMsgInfo
	pos := 0
	for pos < len(b) {
		tag, n := binary.Uvarint(b[pos:])
		if n <= 0 {
			break
		}
		pos += n
		fieldNum := tag >> 3
		wireType := tag & 0x07
		val, next, ok := skipOrReadProtoField(b, pos, wireType)
		if !ok {
			break
		}
		pos = next
		if fieldNum == 2 && wireType == 2 {
			infos = append(infos, parseMessageInfo(val))
		}
	}
	return infos
}

func parseMessageInfo(b []byte) iwaMsgInfo {
	var mi iwaMsgInfo
	pos := 0
	for pos < len(b) {
		tag, n := binary.Uvarint(b[pos:])
		if n <= 0 {
			break
		}
		pos += n
		fieldNum := tag >> 3
		wireType := tag & 0x07
		if wireType == 0 {
			v, vn := binary.Uvarint(b[pos:])
			if vn <= 0 {
				break
			}
			pos += vn
			if fieldNum == 1 {
				mi.msgType = v
			} else if fieldNum == 3 {
				mi.length = int(v)
			}
		} else {
			_, next, ok := skipOrReadProtoField(b, pos, wireType)
			if !ok {
				break
			}
			pos = next
		}
	}
	return mi
}

// TSWP.StorageArchive: field 3 = repeated string text (wireType 2).
func parseTSWPStorageText(b []byte) []string {
	var out []string
	pos := 0
	for pos < len(b) {
		tag, n := binary.Uvarint(b[pos:])
		if n <= 0 {
			break
		}
		pos += n
		fieldNum := tag >> 3
		wireType := tag & 0x07
		val, next, ok := skipOrReadProtoField(b, pos, wireType)
		if !ok {
			break
		}
		pos = next
		if fieldNum == 3 && wireType == 2 && utf8.Valid(val) {
			out = append(out, string(val))
		}
	}
	return out
}

func skipOrReadProtoField(b []byte, pos int, wireType uint64) ([]byte, int, bool) {
	switch wireType {
	case 0: // varint
		_, n := binary.Uvarint(b[pos:])
		if n <= 0 {
			return nil, pos, false
		}
		return nil, pos + n, true
	case 1: // 64-bit
		if pos+8 > len(b) {
			return nil, pos, false
		}
		return b[pos : pos+8], pos + 8, true
	case 2: // length-delimited
		l, n := binary.Uvarint(b[pos:])
		if n <= 0 || pos+n+int(l) > len(b) {
			return nil, pos, false
		}
		return b[pos+n : pos+n+int(l)], pos + n + int(l), true
	case 5: // 32-bit
		if pos+4 > len(b) {
			return nil, pos, false
		}
		return b[pos : pos+4], pos + 4, true
	default:
		return nil, pos, false
	}
}

func pagesTextStoragesToBlocks(storages []string) []ParsedBlock {
	// Usually the main document body is the longest StorageArchive; skip tiny boilerplate header/footer storages
	// if a substantial body exists.
	longest := 0
	for _, s := range storages {
		if len(s) > longest {
			longest = len(s)
		}
	}
	var blocks []ParsedBlock
	for _, s := range storages {
		if longest > 200 && len(s) < 20 && len(storages) > 1 {
			continue
		}
		// Normalize iWork line/paragraph separators and object replacement chars
		norm := strings.NewReplacer(
			"\r\n", "\n",
			"\r", "\n",
			"\u2028", "\n",
			"\u2029", "\n",
			"\uFFFC", "",
		).Replace(s)

		pageBreakNext := false
		for _, part := range strings.Split(norm, "\n") {
			if strings.Contains(part, "\x0c") {
				pageBreakNext = true
				part = strings.ReplaceAll(part, "\x0c", "")
			}
			// Strip remaining iWork control markers (0x00-0x08, 0x0B, 0x0E-0x1F)
			clean := strings.Map(func(r rune) rune {
				if r < 0x20 && r != '\t' {
					return -1
				}
				return r
			}, part)
			clean = strings.TrimSpace(clean)
			if clean == "" {
				continue
			}
			blocks = append(blocks, ParsedBlock{
				Kind:      "paragraph",
				HTML:      html.EscapeString(clean),
				PlainText: clean,
				PageBreak: pageBreakNext,
			})
			pageBreakNext = false
		}
	}
	return blocks
}

func parseLegacyPagesXML(raw []byte) []ParsedBlock {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var blocks []ParsedBlock
	inP := false
	var buf strings.Builder

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if local == "p" {
				inP = true
				buf.Reset()
			} else if inP && local == "br" {
				buf.WriteString("\n")
			} else if inP && local == "tab" {
				buf.WriteString(" ")
			}
		case xml.EndElement:
			if strings.ToLower(t.Name.Local) == "p" && inP {
				txt := strings.TrimSpace(buf.String())
				if txt != "" {
					blocks = append(blocks, ParsedBlock{
						Kind:      "paragraph",
						HTML:      strings.ReplaceAll(html.EscapeString(txt), "\n", "<br>"),
						PlainText: txt,
					})
				}
				inP = false
			}
		case xml.CharData:
			if inP {
				buf.Write(t)
			}
		}
	}
	return blocks
}
