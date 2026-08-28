package scanner

import (
	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Settings returns each settings layer and a shallow top-level merge
// (local overrides project overrides user).
func Settings(l paths.Layout) model.SettingsBundle {
	var b model.SettingsBundle

	load := func(path string) map[string]any {
		if path == "" {
			return nil
		}
		var m map[string]any
		found, err := readJSON(path, &m)
		if err != nil {
			b.Errors = append(b.Errors, err.Error())
		}
		if !found {
			return nil
		}
		return m
	}

	b.User = load(l.UserSettings())
	b.Project = load(l.ProjectSettings())
	b.Local = load(l.LocalSettings())

	b.Merged = map[string]any{}
	for _, layer := range []map[string]any{b.User, b.Project, b.Local} {
		for k, v := range layer {
			b.Merged[k] = v
		}
	}
	return b
}

// enabledPluginMap reads enabledPlugins from the merged settings.
func enabledPluginMap(l paths.Layout) map[string]bool {
	out := map[string]bool{}
	b := Settings(l)
	raw, ok := b.Merged["enabledPlugins"].(map[string]any)
	if !ok {
		return out
	}
	for k, v := range raw {
		if on, ok := v.(bool); ok {
			out[k] = on
		}
	}
	return out
}
