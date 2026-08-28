package scanner

import (
	"os"
	"path/filepath"
	"strings"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Skills discovers SKILL.md files from plugins, the user dir and the project dir.
func Skills(l paths.Layout) model.Result[model.Skill] {
	var res model.Result[model.Skill]

	// Plugin-provided skills.
	for _, p := range Plugins(l).Items {
		src := model.PluginSource(p.Key)
		for _, sub := range []string{"skills", "workflow-skills", filepath.Join(".claude", "skills")} {
			walkSkills(filepath.Join(p.InstallPath, sub), src, &res)
		}
	}

	// User + project skills.
	walkSkills(l.UserSkillsDir(), model.SourceUser, &res)
	if d := l.ProjectClaudeDir(); d != "" {
		walkSkills(filepath.Join(d, "skills"), model.SourceProject, &res)
	}

	return res
}

func walkSkills(root string, src model.Source, res *model.Result[model.Skill]) {
	if !dirExists(root) {
		return
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() || !strings.EqualFold(d.Name(), "SKILL.md") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			res.Errors = append(res.Errors, path+": "+err.Error())
			return nil
		}
		fm, err := parseFrontmatter(b)
		if err != nil {
			res.Errors = append(res.Errors, path+": frontmatter: "+err.Error())
		}

		name := metaString(fm.Meta, "name")
		if name == "" {
			name = filepath.Base(filepath.Dir(path))
		}
		desc := metaString(fm.Meta, "description")
		if desc == "" {
			desc = firstHeadingOrLine(fm.Body)
		}

		sk := model.Skill{
			Name:         name,
			Description:  desc,
			Source:       src,
			Path:         path,
			AllowedTools: metaString(fm.Meta, "allowed-tools", "allowedTools"),
		}
		if m, ok := fm.Meta["metadata"].(map[string]any); ok {
			sk.Metadata = m
		}
		res.Items = append(res.Items, sk)
		return nil
	})
}
