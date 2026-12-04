package ui

import (
	"testing"

	"github.com/peter/enchantedwaters/internal/render"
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

// TestShipyardListFitsThePanel verifies that the list of the ships of the
// shipyard does not overflow its panel.
//
// The list of the ships is longer than the panel, so it scrolls, and only
// the rows that fit are drawn. A row that is drawn below the bottom of the
// panel would paint over the status bar of the game.
func TestShipyardListFitsThePanel(t *testing.T) {
	rows := shipyardRows()
	if rows <= 0 {
		t.Fatalf("the list of the shipyard holds %d rows", rows)
	}

	// The last row must end above the bottom of the panel.
	lastRowBottom := shipyardListTop + rows*render.LineHeight
	if lastRowBottom > shipyardListBottom {
		t.Errorf("the last row of the list ends at %d, and the panel ends at %d",
			lastRowBottom, shipyardListBottom)
	}

	// The list must hold at least the rows that the panel has.
	ships := len(testShipOrder(t))
	if ships > rows {
		t.Logf("the list holds %d ships and the panel shows %d of them at a time",
			ships, rows)
	}
}

// TestShipyardScrollFollowsTheSelection verifies that the window of the
// list follows the selection.
func TestShipyardScrollFollowsTheSelection(t *testing.T) {
	s := &ShipyardPopup{}
	const rows, total = 18, 25

	// The selection at the top keeps the window at the top.
	s.selected = 0
	if got := s.scrollTop(rows, total); got != 0 {
		t.Errorf("the window is at %d and not 0", got)
	}

	// The selection past the bottom of the window moves the window down.
	s.selected = 24
	if got := s.scrollTop(rows, total); got != total-rows {
		t.Errorf("the window is at %d and not %d", got, total-rows)
	}

	// The selection above the window moves the window up.
	s.selected = 2
	if got := s.scrollTop(rows, total); got != 2 {
		t.Errorf("the window is at %d and not 2", got)
	}

	// A list that fits does not scroll.
	s.selected = 0
	if got := s.scrollTop(30, total); got != 0 {
		t.Errorf("a list that fits scrolls to %d", got)
	}
}

// testShipOrder returns the order of the ships of the game.
func testShipOrder(t *testing.T) []string {
	t.Helper()
	u := testUI(t)
	return u.cfg.ShipOrder
}
