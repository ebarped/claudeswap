// Package skills discovers the skills a profile can select.
//
// Skills come from two places:
//   - User: ~/.claude/skills/<name>/SKILL.md. Claude Code always loads them;
//     a profile turns the unlisted ones off with skillOverrides.
//   - Pool: <claudeswap home>/skills/<name>/SKILL.md. Never loaded by plain
//     claude; a profile that lists one exposes it through --add-dir.
package skills

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Source says where a skill lives.
type Source string

const (
	User Source = "user" // ~/.claude/skills
	Pool Source = "pool" // claudeswap's own skills dir
)

// Skill is a directory with a SKILL.md.
type Skill struct {
	Name   string
	Source Source
	Dir    string
}

// Discover returns the skills of userDir and poolDir, sorted by name (user
// before pool on ties). Missing dirs, hidden entries and dirs without
// SKILL.md are ignored. Symlinked skill dirs count.
func Discover(userDir, poolDir string) ([]Skill, error) {
	var out []Skill
	for _, src := range []struct {
		dir    string
		source Source
	}{{userDir, User}, {poolDir, Pool}} {
		found, err := scan(src.dir, src.source)
		if err != nil {
			return nil, err
		}
		out = append(out, found...)
	}
	slices.SortStableFunc(out, func(a, b Skill) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}

func scan(dir string, source Source) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Skill
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if st, err := os.Stat(filepath.Join(path, "SKILL.md")); err != nil || st.IsDir() {
			continue
		}
		out = append(out, Skill{Name: e.Name(), Source: source, Dir: path})
	}
	return out, nil
}
