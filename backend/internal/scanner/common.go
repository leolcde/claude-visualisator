// Package scanner reads Claude Code's local files and turns them into
// model structs. Every scanner is tolerant: a missing or malformed file
// produces an error string in the Result, never a hard failure.
package scanner

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// readJSON unmarshals a JSON file into v. A missing file is not an error
// (returns false, nil); a malformed file returns an error.
func readJSON(path string, v any) (found bool, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return false, nil
	}
	if err := json.Unmarshal(b, v); err != nil {
		return true, fmt.Errorf("%s: %w", path, err)
	}
	return true, nil
}

// frontmatter holds the YAML block at the top of a markdown file plus the
// remaining body.
type frontmatter struct {
	Meta map[string]any
	Body string
}

// parseFrontmatter extracts a leading "---\n...\n---" YAML block.
func parseFrontmatter(b []byte) (frontmatter, error) {
	s := string(b)
	s = strings.TrimPrefix(s, "\ufeff")
	if !strings.HasPrefix(s, "---") {
		return frontmatter{Meta: map[string]any{}, Body: s}, nil
	}
	rest := strings.TrimPrefix(s, "---")
	rest = strings.TrimPrefix(rest, "\r\n")
	rest = strings.TrimPrefix(rest, "\n")

	end := strings.Index(rest, "\n---")
	if end < 0 {
		return frontmatter{Meta: map[string]any{}, Body: s}, nil
	}
	yamlPart := rest[:end]
	body := rest[end+len("\n---"):]
	body = strings.TrimPrefix(body, "\r")
	body = strings.TrimPrefix(body, "\n")

	meta := map[string]any{}
	if err := yaml.Unmarshal([]byte(yamlPart), &meta); err != nil {
		return frontmatter{Meta: map[string]any{}, Body: s}, err
	}
	if meta == nil {
		meta = map[string]any{}
	}
	return frontmatter{Meta: meta, Body: body}, nil
}

func metaString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
			return strings.TrimSpace(fmt.Sprint(v))
		}
	}
	return ""
}

// firstHeadingOrLine returns a short description fallback from a markdown body.
func firstHeadingOrLine(body string) string {
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		line = strings.TrimLeft(line, "# ")
		if len(line) > 200 {
			line = line[:200] + "…"
		}
		return line
	}
	return ""
}

// dirExists reports whether path is an existing directory.
func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}
