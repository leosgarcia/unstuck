package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"from", "to"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := move(dir, "from", "to"); err == nil {
		t.Fatal("replaced existing destination")
	}
	for _, name := range []string{"from", "to"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != name {
			t.Fatal(name, err)
		}
	}
}
func TestRejectChangedFolder(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, File), []byte("game"), 0600); e != nil {
		t.Fatal(e)
	}
	s, e := Inspect(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, File+".bak.20261224-120000.000000000Z"), []byte("other"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = Apply(dir, s, false); e == nil {
		t.Fatal("accepted stale state")
	}
}
