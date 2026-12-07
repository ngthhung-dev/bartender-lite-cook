package main

import (
	"path/filepath"
	"testing"

	"github.com/ngthhung-dev/bartender-lite-cook/internal/store"
)

func TestOrderByIDConnectors(t *testing.T) {
	list := []store.Connector{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	got := orderByID(list, connectorID, []string{"c", "gone", "a"})
	want := []string{"c", "a", "b", "d"}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("position %d: got %q, want %q", i, got[i].ID, id)
		}
	}
	if list[0].ID != "a" {
		t.Fatal("orderByID must not modify its input")
	}
}

func TestCleanFolderPath(t *testing.T) {
	for in, want := range map[string]string{
		`"D:/ToPrint"`: filepath.Clean("D:/ToPrint"),
		`  D:/ToPrint/ `: filepath.Clean("D:/ToPrint"),
		`'C:/a b'`:      filepath.Clean("C:/a b"),
		`  `:            "",
	} {
		if got := cleanFolderPath(in); got != want {
			t.Errorf("cleanFolderPath(%q) = %q, want %q", in, got, want)
		}
	}
	if !skipDropFile("~$Book.xlsx") || !skipDropFile(".tmp.csv") || skipDropFile("orders.csv") {
		t.Error("skipDropFile should skip Office lock and hidden files only")
	}
}
