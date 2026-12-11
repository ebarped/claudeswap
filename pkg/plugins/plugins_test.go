package plugins

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestKnownMergesInstalledAndSettings(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "plugins"), 0o755)
	os.WriteFile(filepath.Join(home, "plugins", "installed_plugins.json"),
		[]byte(`{"version":2,"plugins":{"b@m":[{}],"a@m":[{}]}}`), 0o644)
	os.WriteFile(filepath.Join(home, "settings.json"),
		[]byte(`{"enabledPlugins":{"c@m":true,"a@m":false},"model":"x"}`), 0o644)

	got, err := Known(home)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"a@m", "b@m", "c@m"}) {
		t.Fatalf("got %v", got)
	}
}

func TestKnownMissingFiles(t *testing.T) {
	got, err := Known(t.TempDir())
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestKnownBrokenJSON(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{nope`), 0o644)
	if _, err := Known(home); err == nil {
		t.Fatal("broken settings.json should fail")
	}
}
