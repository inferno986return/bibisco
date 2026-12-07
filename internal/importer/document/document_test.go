package document_test

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/exporter"
	"bibisgo/internal/exporter/docx"
	"bibisgo/internal/importer/document"
	"bibisgo/internal/service"
)

func setupDocTestMgr(t *testing.T) (*service.Manager, string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("BIBISGO_DATA_DIR", filepath.Join(tmp, "appdata"))
	paths, err := config.ResolvePaths()
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	gs, err := db.OpenGlobalStore(paths.GlobalDBPath)
	if err != nil {
		t.Fatalf("OpenGlobalStore: %v", err)
	}
	t.Cleanup(func() { _ = gs.Close() })

	mgr := service.NewManager(paths, gs, nil)
	t.Cleanup(func() { _ = mgr.CloseActiveProject() })
	if err := mgr.ConfigureDirectories(context.Background(), filepath.Join(tmp, "projects"), filepath.Join(tmp, "backups")); err != nil {
		t.Fatalf("ConfigureDirectories: %v", err)
	}
	return mgr, tmp
}

func TestImportDOCXRoundTripFromBibisgoExporter(t *testing.T) {
	mgr, tmp := setupDocTestMgr(t)
	ctx := context.Background()

	// Build a DOCX using Bibis-go's own pure-Go OOXML exporter
	doc := &exporter.Document{
		Title:  "Clockwork Harbor",
		Author: "Ada Writer",
		Config: exporter.Config{Font: "garamond", FontSizePt: 12, LineSpacing: 14},
		Blocks: []exporter.Block{
			{Kind: "heading", Level: 1, Runs: []exporter.Run{{Text: "Chapter 1: Fog", Bold: true}}},
			{Kind: "paragraph", Runs: []exporter.Run{{Text: "The "}, {Text: "lantern", Bold: true}, {Text: " flickered in the "}, {Text: "mist", Italic: true}, {Text: "."}}},
			{Kind: "separator", Runs: []exporter.Run{{Text: "* * *"}}},
			{Kind: "paragraph", Runs: []exporter.Run{{Text: "Down by the pier, a bell struck midnight."}}},
			{Kind: "heading", Level: 1, Runs: []exporter.Run{{Text: "Chapter 2: Dawn", Bold: true}}},
			{Kind: "bullet_item", Runs: []exporter.Run{{Text: "First clue"}}},
			{Kind: "bullet_item", Runs: []exporter.Run{{Text: "Second clue"}}},
		},
	}
	docxPath := filepath.Join(tmp, "clockwork.docx")
	if err := docx.WriteFile(doc, docxPath); err != nil {
		t.Fatalf("docx.WriteFile: %v", err)
	}

	preview, err := document.Parse(docxPath)
	if err != nil {
		t.Fatalf("document.Parse(docx): %v", err)
	}
	// Exporter includes a cover page before Heading 1, so we expect Front Matter + 2 chapters
	if preview.Format != "DOCX" || len(preview.Chapters) != 3 ||
		preview.Chapters[0].Title != "Front Matter" ||
		preview.Chapters[1].Title != "Chapter 1: Fog" || len(preview.Chapters[1].Scenes) != 2 ||
		preview.Chapters[2].Title != "Chapter 2: Dawn" {
		t.Fatalf("unexpected docx preview: %+v", preview)
	}
	if !strings.Contains(preview.Chapters[1].Scenes[0].HTML, "<b>lantern</b>") || !strings.Contains(preview.Chapters[1].Scenes[0].HTML, "<i>mist</i>") {
		t.Fatalf("expected bold/italic preserved, got: %s", preview.Chapters[1].Scenes[0].HTML)
	}
	if !strings.Contains(preview.Chapters[2].Scenes[0].HTML, "<ul><li>First clue</li><li>Second clue</li></ul>") {
		t.Fatalf("expected bullet list preserved, got: %s", preview.Chapters[2].Scenes[0].HTML)
	}

	rep, err := document.ImportProject(ctx, mgr, docxPath, "Clockwork Harbor", "Ada Writer", "en-us")
	if err != nil {
		t.Fatalf("ImportProject(docx): %v", err)
	}
	if rep.ChaptersImported != 3 || rep.ScenesImported != 4 {
		t.Fatalf("unexpected import report: %+v", rep)
	}
}

func TestImportODT(t *testing.T) {
	mgr, tmp := setupDocTestMgr(t)
	ctx := context.Background()

	odtPath := filepath.Join(tmp, "story.odt")
	f, err := os.Create(odtPath)
	if err != nil {
		t.Fatalf("create odt: %v", err)
	}
	zw := zip.NewWriter(f)
	wMeta, _ := zw.Create("meta.xml")
	_, _ = wMeta.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<office:document-meta xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <office:meta><dc:title>Northern Lights</dc:title><dc:creator>Freya Author</dc:creator></office:meta>
</office:document-meta>`))
	wContent, _ := zw.Create("content.xml")
	_, _ = wContent.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<office:document-content
  xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
  xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0"
  xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0"
  xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0">
  <office:automatic-styles>
    <style:style style:name="T1" style:family="text"><style:text-properties fo:font-weight="bold"/></style:style>
    <style:style style:name="T2" style:family="text"><style:text-properties fo:font-style="italic"/></style:style>
  </office:automatic-styles>
  <office:body><office:text>
    <text:h text:outline-level="1">Chapter One</text:h>
    <text:p>Snow fell over <text:span text:style-name="T1">Oslo</text:span> in <text:span text:style-name="T2">silence</text:span>.</text:p>
    <text:h text:outline-level="2">At the Harbor</text:h>
    <text:p>A ship waited in the dark.</text:p>
  </office:text></office:body>
</office:document-content>`))
	_ = zw.Close()
	_ = f.Close()

	preview, err := document.Parse(odtPath)
	if err != nil {
		t.Fatalf("document.Parse(odt): %v", err)
	}
	if preview.ProjectName != "Northern Lights" || preview.Author != "Freya Author" {
		t.Fatalf("unexpected ODT metadata: %+v", preview)
	}
	if len(preview.Chapters) != 1 || len(preview.Chapters[0].Scenes) != 2 {
		t.Fatalf("unexpected ODT structure: %+v", preview)
	}
	if !strings.Contains(preview.Chapters[0].Scenes[0].HTML, "<b>Oslo</b>") || !strings.Contains(preview.Chapters[0].Scenes[0].HTML, "<i>silence</i>") {
		t.Fatalf("expected ODT inline styles, got: %s", preview.Chapters[0].Scenes[0].HTML)
	}

	rep, err := document.ImportProject(ctx, mgr, odtPath, "", "", "en-us")
	if err != nil {
		t.Fatalf("ImportProject(odt): %v", err)
	}
	if rep.ChaptersImported != 1 || rep.ScenesImported != 2 {
		t.Fatalf("unexpected ODT report: %+v", rep)
	}
}

func TestImportModernAndLegacyApplePages(t *testing.T) {
	_, tmp := setupDocTestMgr(t)

	// 1. Modern iWork '13+ .pages with Snappy-compressed Index/Document.iwa containing TSWP.StorageArchive (type 2001, field 3)
	storyText := "Chapter 1: The Glass Tower\nRain tapped softly against the skylight.\n***\nBelow, the city hummed with electricity."
	iwaStream := buildSyntheticIWA(storyText)
	modernPath := filepath.Join(tmp, "GlassTower.pages")
	writeSingleFileZip(t, modernPath, "Index/Document.iwa", iwaStream)

	prev, err := document.Parse(modernPath)
	if err != nil {
		t.Fatalf("Parse modern .pages: %v", err)
	}
	if prev.Format != "Apple Pages" || len(prev.Chapters) != 1 || len(prev.Chapters[0].Scenes) != 2 {
		t.Fatalf("unexpected modern .pages preview: %+v", prev)
	}
	if !strings.Contains(prev.Chapters[0].Scenes[0].HTML, "Rain tapped softly") || !strings.Contains(prev.Chapters[0].Scenes[1].HTML, "electricity") {
		t.Fatalf("unexpected modern .pages text: %+v", prev.Chapters[0].Scenes)
	}

	// 2. Legacy iWork '09 .pages with gzipped index.xml.gz
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write([]byte(`<?xml version="1.0"?><sl:document xmlns:sl="http://developer.apple.com/namespaces/sl" xmlns:sf="http://developer.apple.com/namespaces/sf"><sf:text-body><sf:p>Chapter 1: Legacy</sf:p><sf:p>Old Pages 09 paragraph.</sf:p></sf:text-body></sl:document>`))
	_ = gw.Close()

	legacyPath := filepath.Join(tmp, "LegacyPages.pages")
	writeSingleFileZip(t, legacyPath, "index.xml.gz", gzBuf.Bytes())

	prevLegacy, err := document.Parse(legacyPath)
	if err != nil {
		t.Fatalf("Parse legacy .pages: %v", err)
	}
	if len(prevLegacy.Chapters) != 1 || !strings.Contains(prevLegacy.Chapters[0].Scenes[0].HTML, "Old Pages 09 paragraph.") {
		t.Fatalf("unexpected legacy .pages preview: %+v", prevLegacy)
	}
}

func writeSingleFileZip(t *testing.T, zipPath, entryName string, data []byte) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip %s: %v", zipPath, err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create(entryName)
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	_, _ = w.Write(data)
	_ = zw.Close()
	_ = f.Close()
}

// buildSyntheticIWA encodes a minimal Apple Pages .iwa chunk with one TSWP.StorageArchive (type 2001)
// wrapped in a raw Snappy literal block.
func buildSyntheticIWA(text string) []byte {
	// TSWP.StorageArchive: field 3 (wire type 2) = text
	var storage bytes.Buffer
	storage.Write(appendVarint(nil, (3<<3)|2))
	storage.Write(appendVarint(nil, uint64(len(text))))
	storage.WriteString(text)

	// MessageInfo: field 1 = 2001 (type), field 3 = len(storage)
	var msgInfo bytes.Buffer
	msgInfo.Write(appendVarint(nil, (1<<3)|0))
	msgInfo.Write(appendVarint(nil, 2001))
	msgInfo.Write(appendVarint(nil, (3<<3)|0))
	msgInfo.Write(appendVarint(nil, uint64(storage.Len())))

	// ArchiveInfo: field 2 (wire type 2) = msgInfo
	var archiveInfo bytes.Buffer
	archiveInfo.Write(appendVarint(nil, (2<<3)|2))
	archiveInfo.Write(appendVarint(nil, uint64(msgInfo.Len())))
	archiveInfo.Write(msgInfo.Bytes())

	// Uncompressed IWA stream: varint(len(archiveInfo)) + archiveInfo + storage
	var raw bytes.Buffer
	raw.Write(appendVarint(nil, uint64(archiveInfo.Len())))
	raw.Write(archiveInfo.Bytes())
	raw.Write(storage.Bytes())
	rawBytes := raw.Bytes()

	// Encode rawBytes as a single raw Snappy literal block
	var snappy bytes.Buffer
	snappy.Write(appendVarint(nil, uint64(len(rawBytes))))
	litLen := len(rawBytes) - 1
	if litLen < 60 {
		snappy.WriteByte(byte(litLen << 2))
	} else {
		snappy.WriteByte(60 << 2)
		snappy.WriteByte(byte(litLen))
	}
	snappy.Write(rawBytes)
	snappyBytes := snappy.Bytes()

	// IWA 4-byte chunk header: [0x00][len_lo][len_mid][len_hi]
	var out bytes.Buffer
	out.WriteByte(0x00)
	out.WriteByte(byte(len(snappyBytes)))
	out.WriteByte(byte(len(snappyBytes) >> 8))
	out.WriteByte(byte(len(snappyBytes) >> 16))
	out.Write(snappyBytes)
	return out.Bytes()
}

func appendVarint(dst []byte, v uint64) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(buf[:], v)
	return append(dst, buf[:n]...)
}
