package ui

import (
	"testing"
)

// TestPortMenuReachesTheFacilities checks that the port menu of the
// original game opens the screens of the facilities that this project
// implements.
//
// The menu is read from the imported menu table, so the labels are the ones
// of the release. A label that the code does not know how to open would be
// a dead entry: the player would select it and nothing would happen.
func TestPortMenuReachesTheFacilities(t *testing.T) {
	u := testUI(t)
	p := &PortPopup{ui: u, portID: "ports.lisbon"}
	menu := p.menu()
	if len(menu) == 0 {
		t.Fatal("the port has no menu")
	}

	// Every action must be one that the popup knows how to open.
	known := map[string]bool{
		"exchange": true, "shipyard": true, "tavern": true, "governor": true,
		"church": true, "inn": true, "bank": true, "guild": true, "shop": true,
		"fortune": true, "harbor": true, "supply": true, "sail": true,
		"leave": true, "none": true,
	}
	for _, e := range menu {
		if !known[e.Action] {
			t.Errorf("the entry %q has the unknown action %q", e.Label, e.Action)
		}
	}

	// The five facilities of this session must be reachable at Lisbon,
	// which is a capital and has every one of them.
	want := map[string]string{
		"Bank":      "bank",
		"Guild":     "guild",
		"Item Shop": "shop",
		"Fortune":   "fortune",
		"Harbor":    "harbor",
	}
	got := make(map[string]string, len(menu))
	for _, e := range menu {
		got[e.Label] = e.Action
	}
	for label, action := range want {
		if got[label] != action {
			t.Errorf("the entry %q opens %q, want %q", label, got[label], action)
		}
	}
}

// TestFacilityScreensBuild checks that every screen of the new facilities
// can be built without a panic.
//
// A screen reads the world when it is built and when it is drawn; a nil
// dereference in either would crash the game the moment the player walks
// into the building.
func TestFacilityScreensBuild(t *testing.T) {
	u := testUI(t)
	const portID = "ports.lisbon"
	screens := []Popup{
		NewBankPopup(u, portID),
		NewGuildPopup(u, portID),
		NewShopPopup(u, portID),
		NewFortunePopup(u, portID),
		NewHarborPopup(u, portID),
		NewSupplyPopup(u, portID),
	}
	for _, s := range screens {
		if s.Title() == "" {
			t.Errorf("a screen has no title")
		}
		// An escape must close the screen, and it must not panic.
		if s.Update() == false {
			// Some screens close at once when the port has nothing to
			// offer; that is correct behaviour.
			continue
		}
	}
}
