package steam

import (
	"github.com/leosgarcia/unstuck/internal/platform"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibraries(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "Other Disk")
	clients := []platform.Client{{Root: root, Program: "stub"}}
	if _, k := Find(clients, ""); k != "noSteam" {
		t.Fatal(k)
	}
	for _, x := range []string{root, outside} {
		if e := os.MkdirAll(filepath.Join(x, Game), 0700); e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("../../testdata/libraryfolders.vdf")
	if e != nil {
		t.Fatal(e)
	}
	vdf := strings.ReplaceAll(string(b), "LIBRARY", strings.ReplaceAll(outside, `\`, `\\`))
	if e = os.WriteFile(filepath.Join(root, "steamapps/libraryfolders.vdf"), []byte(vdf), 0600); e != nil {
		t.Fatal(e)
	}
	if items, k := Find(clients, ""); k != "multiple" || len(items) != 2 {
		t.Fatal(items, k)
	}
	if items, k := Find(clients, outside); k != "" || items[0].Dir != filepath.Join(outside, Game) {
		t.Fatal(items, k)
	}
	if e = os.WriteFile(filepath.Join(root, "steamapps/appmanifest_570.acf"), []byte(`"AppState" { "appid" "42" }`), 0600); e != nil {
		t.Fatal(e)
	}
	if items, k := Find(clients, ""); k != "" || items[0].Library() != outside || items[0].Dir != filepath.Join(outside, Game) {
		t.Fatal(items, k)
	}
	if _, k := Find(clients, root); k != "noGame" {
		t.Fatal("manual path bypassed manifest", k)
	}
}
