package scanner

import (
	"os"
	"path/filepath"
	"strings"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Agents discovers agent definitions (agents/*.md) from plugins, user and project.
func Agents(l paths.Layout) model.Result[model.Agent] {
	var res model.Result[model.Agent]

	for _, p := range Plugins(l).Items {
		walkAgents(filepath.Join(p.InstallPath, "agents"), model.PluginSource(p.Key), &res)
	}
	walkAgents(l.UserAgentsDir(), model.SourceUser, &res)
	if d := l.ProjectClaudeDir(); d != "" {
		walkAgents(filepath.Join(d, "agents"), model.SourceProject, &res)
	}
	return res
}

func walkAgents(root string, src model.Source, res *model.Result[model.Agent]) {
	if !dirExists(root) {
		return
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			res.Errors = append(res.Errors, path+": "+err.Error())
			return nil
		}
		fm, ferr := parseFrontmatter(b)
		if ferr != nil {
			res.Errors = append(res.Errors, path+": frontmatter: "+ferr.Error())
		}
		name := metaString(fm.Meta, "name")
		if name == "" {
			name = strings.TrimSuffix(d.Name(), ".md")
		}
		desc := metaString(fm.Meta, "description")
		if desc == "" {
			desc = firstHeadingOrLine(fm.Body)
		}
		res.Items = append(res.Items, model.Agent{
			Name:        name,
			Description: desc,
			Model:       metaString(fm.Meta, "model"),
			Tools:       metaString(fm.Meta, "tools"),
			Source:      src,
			Path:        path,
		})
		return nil
	})
}
