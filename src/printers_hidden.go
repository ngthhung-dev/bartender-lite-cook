package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ngthhung-dev/bartender-lite-cook/pkg/print"
)

// Printers deleted in Printer settings. The printer list is built in, so a
// deleted printer is hidden (and its saved settings removed) rather than
// erased; RestorePrinterProfiles brings them all back.
const hiddenPrintersKey = "hidden_printers"

func (a *App) hiddenPrinters() map[string]bool {
	hidden := map[string]bool{}
	if a.store == nil {
		return hidden
	}
	value, err := a.store.GetSetting(hiddenPrintersKey)
	if err != nil {
		return hidden
	}
	for _, id := range strings.Split(value, ",") {
		if id = strings.TrimSpace(id); id != "" {
			hidden[id] = true
		}
	}
	return hidden
}

func (a *App) saveHiddenPrinters(hidden map[string]bool) error {
	ids := make([]string, 0, len(hidden))
	for id := range hidden {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return a.store.SetSetting(hiddenPrintersKey, strings.Join(ids, ","))
}

// visibleProfiles drops deleted printers from a profile list.
func visibleProfiles(profiles []print.Profile, hidden map[string]bool) []print.Profile {
	out := profiles[:0:0]
	for _, p := range profiles {
		if !hidden[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

// DeletePrinterProfile removes a printer from the list: its saved settings
// are deleted and it no longer appears anywhere. The last printer cannot be
// deleted; if it was the default, the first remaining printer becomes the
// default. Returns the remaining printers.
func (a *App) DeletePrinterProfile(id string) ([]print.Profile, error) {
	if _, ok := print.FindProfile(id); !ok {
		return nil, fmt.Errorf("unknown printer %q", id)
	}
	if a.store == nil {
		return nil, fmt.Errorf("printer settings storage is unavailable")
	}
	hidden := a.hiddenPrinters()
	hidden[id] = true
	remaining := visibleProfiles(print.DefaultProfiles(), hidden)
	if len(remaining) == 0 {
		return nil, fmt.Errorf("keep at least one printer")
	}
	if err := a.store.DeletePrinterSettings(id); err != nil {
		return nil, err
	}
	if err := a.saveHiddenPrinters(hidden); err != nil {
		return nil, err
	}
	if def, _ := a.store.GetSetting("default_printer"); def == id || def == "" {
		if err := a.store.SetSetting("default_printer", remaining[0].ID); err != nil {
			return nil, err
		}
	}
	return a.GetPrinterProfiles(), nil
}

// RestorePrinterProfiles brings back every deleted printer (with default
// settings) and returns the full list.
func (a *App) RestorePrinterProfiles() ([]print.Profile, error) {
	if a.store != nil {
		if err := a.store.SetSetting(hiddenPrintersKey, ""); err != nil {
			return nil, err
		}
	}
	return a.GetPrinterProfiles(), nil
}

// DeletedPrinterCount is how many printers were deleted (and can be restored).
func (a *App) DeletedPrinterCount() int {
	n := 0
	for id := range a.hiddenPrinters() {
		if _, ok := print.FindProfile(id); ok {
			n++
		}
	}
	return n
}

// Printer order chosen by dragging in Printer settings (comma-separated ids).
const printerOrderKey = "printer_order"

// orderedProfiles sorts profiles by the saved order; printers missing from it
// keep their built-in order after the ordered ones.
func orderedProfiles(profiles []print.Profile, order []string) []print.Profile {
	rank := map[string]int{}
	for i, id := range order {
		if _, seen := rank[id]; !seen {
			rank[id] = i
		}
	}
	out := append([]print.Profile(nil), profiles...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, iok := rank[out[i].ID]
		rj, jok := rank[out[j].ID]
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

func (a *App) printerOrder() []string {
	if a.store == nil {
		return nil
	}
	value, err := a.store.GetSetting(printerOrderKey)
	if err != nil || strings.TrimSpace(value) == "" {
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

// SetPrinterOrder saves the order of the printer list (ids, first to last)
// and returns the list in that order.
func (a *App) SetPrinterOrder(ids []string) ([]print.Profile, error) {
	clean := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := print.FindProfile(id); ok {
			clean = append(clean, id)
		}
	}
	if a.store != nil {
		if err := a.store.SetSetting(printerOrderKey, strings.Join(clean, ",")); err != nil {
			return nil, err
		}
	}
	return a.GetPrinterProfiles(), nil
}
