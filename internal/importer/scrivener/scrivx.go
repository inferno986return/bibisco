package scrivener

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"bibisgo/internal/platform"
)

// Scrivener .scrivx XML structure (supports both Scrivener 2 and Scrivener 3).
type scrivProjectXML struct {
	XMLName xml.Name   `xml:"ScrivenerProject"`
	Version string     `xml:"Version,attr"`
	Binder  binderRoot `xml:"Binder"`
}

type binderRoot struct {
	Items []binderItem `xml:"BinderItem"`
}

type binderItem struct {
	ID       string       `xml:"ID,attr"`
	UUID     string       `xml:"UUID,attr"`
	Type     string       `xml:"Type,attr"`
	Title    string       `xml:"Title"`
	Children []binderItem `xml:"Children>BinderItem"`
}

func (b binderItem) key() string {
	if b.UUID != "" {
		return b.UUID
	}
	return b.ID
}

// PreviewChapter describes a chapter and its child scenes parsed from a Scrivener binder.
type PreviewChapter struct {
	Title    string
	Synopsis string
	Notes    string
	Scenes   []PreviewDoc
}

// PreviewDoc describes a single document (scene, character sheet, or location sheet).
type PreviewDoc struct {
	Title    string
	Key      string
	HTML     string
	Synopsis string
	Notes    string
}

// Preview holds the parsed structure of a Scrivener .scriv project prior to SQLite import.
type Preview struct {
	SourcePath       string
	ProjectName      string
	ScrivenerVersion string
	Chapters         []PreviewChapter
	Characters       []PreviewDoc
	Locations        []PreviewDoc
}

type scrivReader interface {
	readFile(relPath string) ([]byte, error)
	findScrivx() (string, []byte, error)
	close() error
}

type dirScrivReader struct {
	root string
}

func (d *dirScrivReader) findScrivx() (string, []byte, error) {
	entries, err := os.ReadDir(d.root)
	if err != nil {
		return "", nil, err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".scrivx") {
			data, err := os.ReadFile(filepath.Join(d.root, e.Name()))
			return e.Name(), data, err
		}
	}
	// If the user selected a parent directory containing a *.scriv bundle (or nested project dir),
	// look one level down (preferring *.scriv folders first).
	var subDirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			if strings.HasSuffix(strings.ToLower(e.Name()), ".scriv") {
				subDirs = append([]string{e.Name()}, subDirs...)
			} else {
				subDirs = append(subDirs, e.Name())
			}
		}
	}
	for _, sub := range subDirs {
		subPath := filepath.Join(d.root, sub)
		subEntries, err := os.ReadDir(subPath)
		if err != nil {
			continue
		}
		for _, se := range subEntries {
			if !se.IsDir() && strings.HasSuffix(strings.ToLower(se.Name()), ".scrivx") {
				d.root = subPath
				data, err := os.ReadFile(filepath.Join(subPath, se.Name()))
				return se.Name(), data, err
			}
		}
	}
	return "", nil, errors.New("no .scrivx binder file found in directory (or any direct .scriv subfolder)")
}

func (d *dirScrivReader) readFile(relPath string) ([]byte, error) {
	return os.ReadFile(filepath.Join(d.root, filepath.FromSlash(relPath)))
}

func (d *dirScrivReader) close() error { return nil }

type zipScrivReader struct {
	zr     *zip.ReadCloser
	prefix string
	files  map[string]*zip.File
}

func newZipScrivReader(zipPath string) (*zipScrivReader, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	r := &zipScrivReader{
		zr:    zr,
		files: make(map[string]*zip.File, len(zr.File)),
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		norm := filepath.ToSlash(f.Name)
		r.files[norm] = f
	}
	return r, nil
}

func (z *zipScrivReader) findScrivx() (string, []byte, error) {
	for norm, f := range z.files {
		if strings.HasSuffix(strings.ToLower(norm), ".scrivx") {
			if idx := strings.LastIndex(norm, "/"); idx >= 0 {
				z.prefix = norm[:idx+1]
			}
			rc, err := f.Open()
			if err != nil {
				return "", nil, err
			}
			data, err := io.ReadAll(rc)
			_ = rc.Close()
			return filepath.Base(norm), data, err
		}
	}
	return "", nil, errors.New("no .scrivx binder file found in zip archive")
}

func (z *zipScrivReader) readFile(relPath string) ([]byte, error) {
	key := z.prefix + strings.TrimPrefix(filepath.ToSlash(relPath), "/")
	f, ok := z.files[key]
	if !ok {
		return nil, os.ErrNotExist
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func (z *zipScrivReader) close() error { return z.zr.Close() }

// Parse inspects a .scriv directory, parent folder containing a .scriv bundle, .scrivx file,
// or .scriv.zip archive and extracts its binder hierarchy & RTF content.
func Parse(sourcePath string) (*Preview, error) {
	sourcePath = platform.NormalizeUserPath(sourcePath)
	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("cannot access Scrivener path %q: %w", sourcePath, err)
	}

	var r scrivReader
	if info.IsDir() {
		r = &dirScrivReader{root: sourcePath}
	} else if strings.HasSuffix(strings.ToLower(sourcePath), ".scrivx") {
		// User selected the .scrivx binder file directly inside a .scriv folder.
		sourcePath = filepath.Dir(sourcePath)
		r = &dirScrivReader{root: sourcePath}
	} else {
		r, err = newZipScrivReader(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("open scrivener zip: %w", err)
		}
	}
	defer r.close()

	scrivxName, rawXML, err := r.findScrivx()
	if err != nil {
		return nil, err
	}

	var proj scrivProjectXML
	if err := xml.Unmarshal(rawXML, &proj); err != nil {
		return nil, fmt.Errorf("parse %s: %w", scrivxName, err)
	}

	isV3 := strings.HasPrefix(proj.Version, "2")
	projectName := strings.TrimSuffix(scrivxName, filepath.Ext(scrivxName))
	if projectName == "" {
		projectName = strings.TrimSuffix(filepath.Base(sourcePath), ".scriv")
	}

	readContent := func(item binderItem) (htmlStr, synopsis, notes string) {
		k := item.key()
		if k == "" {
			return "", "", ""
		}
		if isV3 {
			if b, err := r.readFile("Files/Data/" + k + "/content.rtf"); err == nil {
				htmlStr = RTFToHTML(b)
			}
			if b, err := r.readFile("Files/Data/" + k + "/synopsis.txt"); err == nil {
				synopsis = strings.TrimSpace(string(b))
			}
			if b, err := r.readFile("Files/Data/" + k + "/notes.rtf"); err == nil {
				notes = RTFToHTML(b)
			}
		} else {
			if b, err := r.readFile("Files/Docs/" + k + ".rtf"); err == nil {
				htmlStr = RTFToHTML(b)
			}
			if b, err := r.readFile("Files/Docs/" + k + "_synopsis.txt"); err == nil {
				synopsis = strings.TrimSpace(string(b))
			}
			if b, err := r.readFile("Files/Docs/" + k + "_notes.rtf"); err == nil {
				notes = RTFToHTML(b)
			}
		}
		return
	}

	preview := &Preview{
		SourcePath:       sourcePath,
		ProjectName:      projectName,
		ScrivenerVersion: "Scrivener 2",
	}
	if isV3 {
		preview.ScrivenerVersion = "Scrivener 3"
	}

	var collectDocs func(items []binderItem) []PreviewDoc
	collectDocs = func(items []binderItem) []PreviewDoc {
		var docs []PreviewDoc
		for _, it := range items {
			if it.Type == "TrashFolder" {
				continue
			}
			h, syn, notes := readContent(it)
			if it.Type == "Text" || h != "" || syn != "" {
				docs = append(docs, PreviewDoc{
					Title:    strings.TrimSpace(it.Title),
					Key:      it.key(),
					HTML:     h,
					Synopsis: syn,
					Notes:    notes,
				})
			}
			if len(it.Children) > 0 {
				docs = append(docs, collectDocs(it.Children)...)
			}
		}
		return docs
	}

	var walkTop func(items []binderItem)
	walkTop = func(items []binderItem) {
		for _, it := range items {
			switch it.Type {
			case "DraftFolder":
				var looseScenes []PreviewDoc
				for _, child := range it.Children {
					if child.Type == "Folder" || len(child.Children) > 0 {
						// Flush any preceding loose scenes into Chapter
						if len(looseScenes) > 0 {
							preview.Chapters = append(preview.Chapters, PreviewChapter{
								Title:  "Chapter",
								Scenes: looseScenes,
							})
							looseScenes = nil
						}
						chHTML, chSyn, chNotes := readContent(child)
						scenes := collectDocs(child.Children)
						// If a folder itself contains body text and no child scenes, turn it into a scene
						if chHTML != "" && len(scenes) == 0 {
							scenes = append(scenes, PreviewDoc{
								Title:    strings.TrimSpace(child.Title),
								Key:      child.key(),
								HTML:     chHTML,
								Synopsis: chSyn,
								Notes:    chNotes,
							})
						}
						preview.Chapters = append(preview.Chapters, PreviewChapter{
							Title:    strings.TrimSpace(child.Title),
							Synopsis: chSyn,
							Notes:    chNotes,
							Scenes:   scenes,
						})
					} else {
						h, syn, notes := readContent(child)
						looseScenes = append(looseScenes, PreviewDoc{
							Title:    strings.TrimSpace(child.Title),
							Key:      child.key(),
							HTML:     h,
							Synopsis: syn,
							Notes:    notes,
						})
					}
				}
				if len(looseScenes) > 0 {
					preview.Chapters = append(preview.Chapters, PreviewChapter{
						Title:  "Chapter 1",
						Scenes: looseScenes,
					})
				}
			case "TrashFolder", "TemplateFolder":
				continue
			default:
				titleLower := strings.ToLower(strings.TrimSpace(it.Title))
				if titleLower == "template sheets" || titleLower == "templates" || titleLower == "trash" {
					continue
				}
				switch {
				case strings.Contains(titleLower, "character"):
					preview.Characters = append(preview.Characters, collectDocs(it.Children)...)
				case strings.Contains(titleLower, "place") || strings.Contains(titleLower, "location") || strings.Contains(titleLower, "setting"):
					preview.Locations = append(preview.Locations, collectDocs(it.Children)...)
				default:
					if len(it.Children) > 0 {
						walkTop(it.Children)
					}
				}
			}
		}
	}

	walkTop(proj.Binder.Items)
	return preview, nil
}
