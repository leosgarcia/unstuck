package i18n

import (
	"slices"
	"strings"
	"testing"
)

func TestParity(t *testing.T) {
	en := Load("en")
	entries, _ := files.ReadDir("locales")
	if len(entries) != len(Codes) {
		t.Fatal("locale count")
	}
	for _, entry := range entries {
		c := strings.TrimSuffix(entry.Name(), ".json")
		if !slices.Contains(Codes, c) {
			t.Fatal(c)
		}
		tr := Load(c)
		if len(tr) != len(en) {
			t.Errorf("%s key count", c)
		}
		for k := range en {
			if strings.TrimSpace(tr[k]) == "" {
				t.Errorf("%s missing %s", c, k)
			}
		}
	}
}
