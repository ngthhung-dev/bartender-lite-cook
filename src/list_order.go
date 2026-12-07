package main

import (
	"sort"
	"strings"
)

// orderByID sorts items by a saved id order (as chosen by dragging in the
// UI). Items missing from the order keep their original order after the
// ordered ones. The input is not modified.
func orderByID[T any](items []T, id func(T) string, order []string) []T {
	rank := map[string]int{}
	for i, key := range order {
		if _, seen := rank[key]; !seen {
			rank[key] = i
		}
	}
	// Always a non-nil slice: an empty list must reach the UI as [], not null.
	out := make([]T, len(items))
	copy(out, items)
	sort.SliceStable(out, func(i, j int) bool {
		ri, iok := rank[id(out[i])]
		rj, jok := rank[id(out[j])]
		switch {
		case iok && jok:
			return ri < rj
		case iok != jok:
			return iok
		}
		return false
	})
	return out
}

// idListSetting reads a comma-separated id list stored in an app setting.
func (a *App) idListSetting(key string) []string {
	if a.store == nil {
		return nil
	}
	value, err := a.store.GetSetting(key)
	if err != nil {
		return nil
	}
	var ids []string
	for _, id := range strings.Split(value, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}
