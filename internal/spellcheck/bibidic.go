package spellcheck

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// DecompressBibidic decodes Bibisco's front-coded .bibidic word list stream.
// Format (from original/bibisco/app/index.js):
//   - Lines starting with '|' emit line[1:] verbatim without updating prevWord.
//   - Lines starting with digits N emit prevWord[:N] (in runes) + remainder, updating prevWord.
//   - Lines without leading digits emit prevWord + line, updating prevWord.
func DecompressBibidic(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var words []string
	var prevRunes []rune

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" {
			continue
		}
		if line[0] == '|' {
			w := line[1:]
			if w != "" {
				words = append(words, w)
			}
			continue
		}

		// Parse leading ASCII digits (matches original word.match(/\d+/))
		i := 0
		for i < len(line) && line[i] >= '0' && line[i] <= '9' {
			i++
		}
		var newWord string
		if i == 0 {
			newWord = string(prevRunes) + line
		} else {
			n := 0
			for j := 0; j < i; j++ {
				n = n*10 + int(line[j]-'0')
			}
			if n > len(prevRunes) {
				n = len(prevRunes)
			}
			newWord = string(prevRunes[:n]) + line[i:]
		}
		prevRunes = []rune(newWord)
		if newWord != "" && utf8.ValidString(newWord) {
			words = append(words, newWord)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return words, nil
}

// LoadBibidicZip opens a <lang>.zip containing <lang>.bibidic and decompresses it in memory.
func LoadBibidicZip(zipPath string) ([]string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open dictionary zip %s: %w", zipPath, err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".bibidic") {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return DecompressBibidic(rc)
		}
	}
	return nil, fmt.Errorf("no .bibidic entry found in %s", zipPath)
}
