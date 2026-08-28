package scanner

import (
	"os"
	"path/filepath"
	"strings"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Commands discovers slash-command definitions (commands/**/*.md).
func Commands(l paths.Layout) model.Result[model.Command] {
	var res model.Result[model.Command]

	for _, p := range Plugins(l).Items {
		walkCommands(filepath.Join(p.InstallPath, "commands"), model.PluginSource(p.Key), &res)
	}
	walkCommands(l.UserCommandsDir(), model.SourceUser, &res)
	if d := l.ProjectClaudeDir(); d != "" {
		walkCommands(filepath.Join(d, "commands"), model.SourceProject, &res)
	}
	return res
}

func walkCommands(root string, src model.Source, res *model.Result[model.Command]) {
	if !dirExists(root) {
		return
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		name := strings.TrimSuffix(filepath.ToSlash(rel), ".md")

		b, err := os.ReadFile(path)
		if err != nil {
			res.Errors = append(res.Errors, path+": "+err.Error())
			return nil
		}
		fm, ferr := parseFrontmatter(b)
		if ferr != nil {
			res.Errors = append(res.Errors, path+": frontmatter: "+ferr.Error())
		}
		desc := metaString(fm.Meta, "description")
		if desc == "" {
			desc = firstHeadingOrLine(fm.Body)
		}
		res.Items = append(res.Items, model.Command{
			Name:        name,
			Description: desc,
			Source:      src,
			Path:        path,
		})
		return nil
	})
}
