package scanner

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Projects lists directories under ~/.claude/projects with session metadata
// only (transcript contents are never read).
func Projects(l paths.Layout) model.Result[model.Project] {
	var res model.Result[model.Project]

	entries, err := os.ReadDir(l.ProjectsDir())
	if err != nil {
		if !os.IsNotExist(err) {
			res.Errors = append(res.Errors, err.Error())
		}
		return res
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(l.ProjectsDir(), e.Name())
		p := model.Project{
			ID:        e.Name(),
			Path:      paths.DecodeProjectID(e.Name()),
			HasMemory: dirExists(filepath.Join(dir, "memory")),
		}
		var newest time.Time
		var newestFile string
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
				continue
			}
			info, err := f.Info()
			if err != nil {
				continue
			}
			p.Sessions++
			p.TotalBytes += info.Size()
			if info.ModTime().After(newest) {
				newest = info.ModTime()
				newestFile = filepath.Join(dir, f.Name())
			}
		}
		// The dash-decoded path is lossy (dashes in real dir names collapse);
		// the transcript records the exact cwd, so prefer that when present.
		if cwd := transcriptCWD(newestFile); cwd != "" {
			p.Path = cwd
		}
		if !newest.IsZero() {
			p.LastModified = newest.UTC().Format(time.RFC3339)
		}
		res.Items = append(res.Items, p)
	}

	sort.Slice(res.Items, func(i, j int) bool {
		return res.Items[i].LastModified > res.Items[j].LastModified
	})
	return res
}

// transcriptCWD reads the first JSON line of a transcript and returns its
// "cwd" field, or "" if unavailable.
func transcriptCWD(path string) string {
	if path == "" {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var row struct {
			CWD string `json:"cwd"`
		}
		if json.Unmarshal(line, &row) == nil && row.CWD != "" {
			return row.CWD
		}
	}
	return ""
}

// Sessions returns per-transcript metadata for one project id.
func Sessions(l paths.Layout, projectID string) model.Result[model.Session] {
	var res model.Result[model.Session]

	// guard against path traversal
	if strings.ContainsAny(projectID, "/\\") || projectID == "" || projectID == "." || projectID == ".." {
		res.Errors = append(res.Errors, "invalid project id")
		return res
	}

	dir := filepath.Join(l.ProjectsDir(), projectID)
	files, err := os.ReadDir(dir)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
		return res
	}
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
			continue
		}
		info, err := f.Info()
		if err != nil {
			continue
		}
		res.Items = append(res.Items, model.Session{
			ID:         strings.TrimSuffix(f.Name(), ".jsonl"),
			Bytes:      info.Size(),
			ModifiedAt: info.ModTime().UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(res.Items, func(i, j int) bool {
		return res.Items[i].ModifiedAt > res.Items[j].ModifiedAt
	})
	return res
}
