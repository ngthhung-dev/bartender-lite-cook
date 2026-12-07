package main

import (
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
