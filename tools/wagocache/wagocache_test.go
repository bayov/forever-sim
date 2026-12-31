package wagocache

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// fakeCache is a cache shaped like the real one: Classic folders, Forever builds (one of them
// hotfixed, one a PTR with a higher version but an older build) and the hotfixes folder.
func fakeCache(t *testing.T) string {
	root := t.TempDir()
	for dir, tables := range map[string][]string{
		"1.15.9.69722":    {"SpellName", "OnlyClassic"},
		"1.60.1.71542":    {"SpellName", "ItemBonus", "TraitNodeEntry", "Old"},
		"1.60.1.71619":    {"SpellName", "ItemBonus"},
		"1.60.1.71619+hf": {"SpellName"},
		"1.60.2.71567":    {"SpellName", "Old"},
		"1.60.1.71700":    {"SpellName", "New"},
		"hotfixes":        {"SpellName", "OnlyHotfixes"},
	} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, table := range tables {
			if err := os.WriteFile(filepath.Join(root, dir, table+".csv"), []byte("ID\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

func TestBuilds(t *testing.T) {
	root := fakeCache(t)
	for _, c := range []struct {
		table, pinned string
		want          []string
	}{
		{"SpellName", "1.60.1.71619", []string{"1.60.1.71619+hf", "1.60.1.71619", "1.60.1.71700", "1.60.2.71567", "1.60.1.71542"}},
		{"ItemBonus", "1.60.1.71619", []string{"1.60.1.71619", "1.60.1.71542"}},
		{"TraitNodeEntry", "1.60.1.71619", []string{"1.60.1.71542"}},
		{"Old", "1.60.1.71619", []string{"1.60.2.71567", "1.60.1.71542"}},
		{"New", "1.60.1.71619", []string{"1.60.1.71700"}},
		{"SpellName", "", []string{"1.60.1.71700", "1.60.1.71619+hf", "1.60.1.71619", "1.60.2.71567", "1.60.1.71542"}},
		{"OnlyClassic", "1.60.1.71619", nil},
		{"OnlyHotfixes", "1.60.1.71619", nil},
	} {
		if got := Builds(root, c.table, c.pinned); !slices.Equal(got, c.want) {
			t.Errorf("%s pinned %q: got %v, want %v", c.table, c.pinned, got, c.want)
		}
	}
}

func TestPinned(t *testing.T) {
	if got := Pinned(); !folder.MatchString(got) {
		t.Errorf("the repo's state.json pins %q, not a Forever build", got)
	}
}
