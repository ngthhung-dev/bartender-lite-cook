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

func TestOrderedProfiles(t *testing.T) {
	all := print.DefaultProfiles()
	if len(all) < 3 {
		t.Skip("needs at least three built-in printers")
	}
	got := orderedProfiles(all, []string{all[2].ID, all[0].ID})
	want := []string{all[2].ID, all[0].ID, all[1].ID}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("position %d: got %q, want %q", i, got[i].ID, id)
		}
	}
	if all[0].ID != print.DefaultProfiles()[0].ID {
		t.Fatal("orderedProfiles must not modify its input")
	}
}
