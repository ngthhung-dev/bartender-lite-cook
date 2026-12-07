package main

import (
	"testing"

	"github.com/ngthhung-dev/bartender-lite-cook/pkg/print"
)

func TestVisibleProfiles(t *testing.T) {
	all := print.DefaultProfiles()
	if len(all) < 2 {
		t.Skip("needs at least two built-in printers")
	}
	got := visibleProfiles(all, map[string]bool{all[0].ID: true})
	if len(got) != len(all)-1 {
		t.Fatalf("got %d printers, want %d", len(got), len(all)-1)
	}
	for _, p := range got {
		if p.ID == all[0].ID {
			t.Fatalf("hidden printer %q still listed", p.ID)
		}
	}
	if len(all) != len(print.DefaultProfiles()) {
		t.Fatal("visibleProfiles must not modify its input")
	}
}
