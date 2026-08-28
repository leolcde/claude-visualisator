package scanner

import (
	"path/filepath"
	"sort"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Marketplaces reads known_marketplaces.json and, when available, the
// marketplace.json catalog for the list of offered plugins.
func Marketplaces(l paths.Layout) model.Result[model.Marketplace] {
	var res model.Result[model.Marketplace]

	var known map[string]struct {
		Source struct {
			Source string `json:"source"`
			Repo   string `json:"repo"`
			URL    string `json:"url"`
		} `json:"source"`
		InstallLocation string `json:"installLocation"`
		LastUpdated     string `json:"lastUpdated"`
	}
	found, err := readJSON(l.KnownMarketplacesFile(), &known)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
	}
	if !found {
		return res
	}

	for name, k := range known {
		m := model.Marketplace{
			Name:            name,
			SourceType:      k.Source.Source,
			Repo:            k.Source.Repo,
			URL:             k.Source.URL,
			InstallLocation: k.InstallLocation,
			LastUpdated:     k.LastUpdated,
			SourcePath:      l.KnownMarketplacesFile(),
		}
		if k.InstallLocation != "" {
			var cat struct {
				Plugins []struct {
					Name string `json:"name"`
				} `json:"plugins"`
			}
			cp := filepath.Join(k.InstallLocation, ".claude-plugin", "marketplace.json")
			if ok, cerr := readJSON(cp, &cat); ok && cerr == nil {
				for _, p := range cat.Plugins {
					m.PluginNames = append(m.PluginNames, p.Name)
				}
				sort.Strings(m.PluginNames)
			} else if cerr != nil {
				res.Errors = append(res.Errors, cerr.Error())
			}
		}
		res.Items = append(res.Items, m)
	}
	return res
}
