package reel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatCaption(t *testing.T) {
	got := FormatCaption(Spec{
		Title:   "Reported shots behind a business",
		Place:   "Mc Kees Lane",
		City:    "Example City",
		Date:    "Mon, Nov 30",
		Summary: "Units found no one injured.",
		Brand:   &Brand{CTA: "Follow for live updates"},
	})
	for _, want := range []string{"Reported shots behind a business", "Mc Kees Lane, Example City", "Units found no one injured.", "Follow for live updates"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}

func TestLoadSpec(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reel.json")
	if err := os.WriteFile(path, []byte(`{"title":"House fire","summary":"The fire was out."}`), 0o644); err != nil {
		t.Fatal(err)
	}
	spec, err := LoadSpec(path)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Title != "House fire" || spec.Summary != "The fire was out." {
		t.Fatalf("%+v", spec)
	}
}
