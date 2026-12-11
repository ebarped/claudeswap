package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func mkSkill(t *testing.T, dir, name string) string {
	t.Helper()
	d := filepath.Join(dir, name)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte("---\nname: "+name+"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	user, pool := filepath.Join(root, "user"), filepath.Join(root, "pool")
	mkSkill(t, user, "beta")
	mkSkill(t, user, "alpha")
	mkSkill(t, user, ".trash")                                 // hidden: ignored
	os.MkdirAll(filepath.Join(user, "not-a-skill"), 0o755)     // no SKILL.md: ignored
	os.WriteFile(filepath.Join(user, "README.md"), nil, 0o644) // file: ignored
	gamma := mkSkill(t, pool, "gamma")
	os.Symlink(gamma, filepath.Join(pool, "linked")) // symlinked skill dir counts

	got, err := Discover(user, pool)
	if err != nil {
		t.Fatal(err)
	}
	want := []Skill{
		{Name: "alpha", Source: User, Dir: filepath.Join(user, "alpha")},
		{Name: "beta", Source: User, Dir: filepath.Join(user, "beta")},
		{Name: "gamma", Source: Pool, Dir: gamma},
		{Name: "linked", Source: Pool, Dir: filepath.Join(pool, "linked")},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%d] got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDiscoverMissingDirs(t *testing.T) {
	got, err := Discover(filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b"))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
