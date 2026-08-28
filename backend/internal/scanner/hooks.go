package scanner

import (
	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Hooks flattens the hooks block from every settings layer.
func Hooks(l paths.Layout) model.Result[model.Hook] {
	var res model.Result[model.Hook]

	layers := []struct {
		src  model.Source
		path string
	}{
		{model.SourceUser, l.UserSettings()},
		{model.SourceProject, l.ProjectSettings()},
		{model.SourceLocal, l.LocalSettings()},
	}

	for _, layer := range layers {
		if layer.path == "" {
			continue
		}
		var s struct {
			Hooks map[string][]struct {
				Matcher string `json:"matcher"`
				Hooks   []struct {
					Type    string `json:"type"`
					Command string `json:"command"`
				} `json:"hooks"`
			} `json:"hooks"`
		}
		found, err := readJSON(layer.path, &s)
		if err != nil {
			res.Errors = append(res.Errors, err.Error())
			continue
		}
		if !found {
			continue
		}
		for event, groups := range s.Hooks {
			for _, g := range groups {
				for _, h := range g.Hooks {
					res.Items = append(res.Items, model.Hook{
						Event:      event,
						Matcher:    g.Matcher,
						Type:       h.Type,
						Command:    h.Command,
						Source:     layer.src,
						SourcePath: layer.path,
					})
				}
			}
		}
	}
	return res
}
