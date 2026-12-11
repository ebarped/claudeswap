// Package plugins discovers which Claude Code plugins exist on this machine.
package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// Known returns the sorted union of plugins installed under claudeHome
// (plugins/installed_plugins.json) and plugins mentioned in the user's
// settings.json enabledPlugins. Missing files are ignored.
func Known(claudeHome string) ([]string, error) {
	set := map[string]bool{}

	var installed struct {
		Plugins map[string]json.RawMessage `json:"plugins"`
	}
	if err := readJSON(filepath.Join(claudeHome, "plugins", "installed_plugins.json"), &installed); err != nil {
		return nil, err
	}
	for k := range installed.Plugins {
		set[k] = true
	}

	var settings struct {
		EnabledPlugins map[string]json.RawMessage `json:"enabledPlugins"`
	}
	if err := readJSON(filepath.Join(claudeHome, "settings.json"), &settings); err != nil {
		return nil, err
	}
	for k := range settings.EnabledPlugins {
		set[k] = true
	}

	return slices.Sorted(maps.Keys(set)), nil
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	return nil
}
