package ui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/peter/enchantedwaters/internal/render"
)

// ShipyardPopup is the ship repair and purchase screen.
type ShipyardPopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the shipyard belongs to.
	portID string
	// selected is the index of the highlighted ship class.
	selected int
	// top is the index of the first row that the panel shows.
	top int
}

// NewShipyardPopup creates the shipyard screen.
func NewShipyardPopup(u *UI, portID string) *ShipyardPopup {
	return &ShipyardPopup{ui: u, portID: portID}
}

// Title implements Popup.
func (s *ShipyardPopup) Title() string { return "Shipyard" }

// Update implements Popup.
func (s *ShipyardPopup) Update() bool {
	ships := s.ui.cfg.ShipOrder
	if len(ships) == 0 {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		s.selected = (s.selected - 1 + len(ships)) % len(ships)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		s.selected = (s.selected + 1) % len(ships)
	}
	// The page keys move the selection by a whole window, so that the
	// long list can be gone through quickly.
	rows := shipyardRows()
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		s.selected -= rows
		if s.selected < 0 {
			s.selected = 0
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		s.selected += rows
		if s.selected > len(ships)-1 {
			s.selected = len(ships) - 1
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		s.selected = 0
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnd) {
		s.selected = len(ships) - 1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		s.repair()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		s.sell()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		s.rate(ships[s.selected])
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyI) {
		s.invest()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		s.buy(ships[s.selected])
	}
	return true
}

// sell sells the current hull for half of its price.
func (s *ShipyardPopup) sell() {
	price, err := s.ui.world.SellShip(s.ui.world.PlayerEntity(), s.portID)
	if err != nil {
		s.ui.Message("%v", err)
		return
	}
	s.ui.Message("sold the hull for %d gold", int(price))
	s.ui.spendPortTime()
}

// rate pays for a rating of the selected hull.
func (s *ShipyardPopup) rate(shipID string) {
	r, err := s.ui.world.BuyShipRating(shipID, s.portID)
	if err != nil {
		s.ui.Message("%v", err)
		return
	}
	s.ui.Message("%s: hull %d, guns %d, crew %d, hold %d, rating %d/10",
		r.Name, int(r.Hull), r.Guns, r.Crew, int(r.Hold), r.Rating)
	s.ui.spendPortTime()
}

// invest invests in the industry of the port.
func (s *ShipyardPopup) invest() {
	const amount = 500
	gain, err := s.ui.world.InvestInPort(s.portID, amount)
	if err != nil {
		s.ui.Message("%v", err)
		return
	}
	s.ui.Message("invested %d gold: the industry rose by %.0f", amount, gain)
	s.ui.spendPortTime()
}

// repair repairs the player's hull.
func (s *ShipyardPopup) repair() {
	fleetID := s.ui.world.PlayerEntity()
	quote, err := s.ui.world.ExecuteRepair(fleetID, s.portID)
	if err != nil {
		s.ui.Message("%v", err)
		return
	}
	s.ui.Message("repaired for %d gold (%d days)", int(quote.Cost), quote.Days)
}

// buy purchases the selected ship class.
func (s *ShipyardPopup) buy(shipID string) {
	fleetID := s.ui.world.PlayerEntity()
	quote, err := s.ui.world.ExecutePurchase(fleetID, shipID, s.portID)
	if err != nil {
		s.ui.Message("%v", err)
		return
	}
	s.ui.Message("bought %s for %d gold (trade-in %d)", s.ui.cfg.Ship(shipID).Name, int(quote.Cost), int(quote.TradeIn))
}

// The geometry of the list of the ships of the shipyard.
//
// The list of the ships is longer than the panel, so it scrolls: only the
// rows that fit are drawn, and the selection moves the window when it
// goes past the top or the bottom of it.
const (
	// shipyardListTop is the distance from the top of the panel to the
	// first row of the list.
	shipyardListTop = 52
	// shipyardListBottom is the distance from the top of the panel to
	// the bottom of the list.
	shipyardListBottom = 232
	// shipyardColumnStats is the x of the column of the statistics.
	//
	// The name of a ship is at most twenty characters, and a character
	// of the font of the game is eight pixels wide, so the column of the
	// statistics starts after the longest name.
	shipyardColumnStats = 16 + 20*render.CharWidth + 8
	// shipyardColumnPrice is the x of the right edge of the column of
	// the price.
	//
	// The right edge of the panel is at 420, and the bar of the scroll
	// is eight pixels wide, so the column ends before it.
	shipyardColumnPrice = 420 - 20
)

// shipyardRows returns the number of the rows of the list that fit in the
// panel.
func shipyardRows() int {
	return (shipyardListBottom - shipyardListTop) / render.LineHeight
}

// Draw implements Popup.
func (s *ShipyardPopup) Draw(canvas *render.Canvas) {
	ships := s.ui.cfg.ShipOrder
	w, h := 420, 240
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h) / 2
	render.DrawShadow(canvas, x, y, w, h)
	render.DrawPanel(canvas, x, y, w, h, render.ColorPanel)

	render.DrawText(canvas, "Shipyard", x+12, y+10, render.ColorTextBright)
	render.DrawTextRight(canvas, fmt.Sprintf("Industry %d", int(s.ui.world.PortIndustry(s.portID))),
		x+w-12, y+10, render.ColorTextDim)
	render.DrawText(canvas, "R: repair  V: sell  T: rate  I: invest  enter: buy  esc: back",
		x+12, y+22, render.ColorTextDim)

	// The repair quote.
	fleetID := s.ui.world.PlayerEntity()
	quote := s.ui.world.QuoteRepair(fleetID, s.portID)
	repairText := "The hull is sound."
	if quote.MissingPoints > 0 {
		repairText = fmt.Sprintf("Repair: %d points for %d gold (%d days)",
			int(quote.MissingPoints), int(quote.Cost), quote.Days)
	}
	render.DrawText(canvas, repairText, x+12, y+36, render.ColorTextDim)

	// The list scrolls, and the window follows the selection.
	rows := shipyardRows()
	top := s.scrollTop(rows, len(ships))

	for row := 0; row < rows; row++ {
		i := top + row
		if i >= len(ships) {
			break
		}
		shipID := ships[i]
		ship := s.ui.cfg.Ship(shipID)
		if ship == nil {
			continue
		}
		rowY := y + shipyardListTop + row*render.LineHeight
		colour := render.ColorText
		if i == s.selected {
			render.DrawSelectionMarker(canvas, x+6, rowY)
			colour = render.ColorTextBright
		}
		render.DrawText(canvas, ship.Name, x+16, rowY, colour)
		render.DrawText(canvas, fmt.Sprintf("hull %3d crew %3d hold %4d",
			int(ship.HullPoints), ship.MaxSailors, int(ship.CargoCapacity)),
			x+shipyardColumnStats, rowY, render.ColorTextDim)

		pq := s.ui.world.QuotePurchase(shipID, s.portID)
		if pq.IndustryRequired > 0 {
			render.DrawTextRight(canvas, fmt.Sprintf("ind. %d", pq.IndustryRequired),
				x+shipyardColumnPrice, rowY, render.ColorBad)
			continue
		}
		render.DrawTextRight(canvas, fmt.Sprintf("%d", int(pq.Cost)),
			x+shipyardColumnPrice, rowY, render.ColorGold)
	}

	// The bar of the scroll, when the list is longer than the panel.
	if len(ships) > rows {
		barX := x + w - 8
		barTop := y + shipyardListTop
		barHeight := shipyardListBottom - shipyardListTop
		// The thumb is as tall as the window is of the whole list,
		// and it is at the place of the window.
		thumb := barHeight * rows / len(ships)
		if thumb < 4 {
			thumb = 4
		}
		thumbY := barTop + (barHeight-thumb)*top/(len(ships)-rows)
		render.FillRect(canvas, barX, barTop, 2, barHeight, render.ColorBorder)
		render.FillRect(canvas, barX, thumbY, 2, thumb, render.ColorTextBright)
	}
}

// scrollTop returns the index of the first row of the list that the panel
// shows.
//
// The window is the one that holds the selection: when the selection is
// above the window, the window moves up to it, and when it is below the
// window, the window moves down.
func (s *ShipyardPopup) scrollTop(rows, total int) int {
	if total <= rows {
		return 0
	}
	top := s.top
	if s.selected < top {
		top = s.selected
	}
	if s.selected >= top+rows {
		top = s.selected - rows + 1
	}
	if top > total-rows {
		top = total - rows
	}
	if top < 0 {
		top = 0
	}
	s.top = top
	return top
}

// TavernPopup is the recruit and rumour screen.
type TavernPopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the tavern belongs to.
	portID string
	// selected is the index of the highlighted recruit.
	selected int
	// rumor is the last rumour that was heard.
	rumor string
	// rumors are the rumour pool of the port.
	rumors []string
}

// NewTavernPopup creates the tavern screen.
func NewTavernPopup(u *UI, portID string) *TavernPopup {
	return &TavernPopup{ui: u, portID: portID}
}

// Title implements Popup.
func (t *TavernPopup) Title() string { return "Tavern" }

// Update implements Popup.
func (t *TavernPopup) Update() bool {
	templates := t.ui.characterIDs()
	if len(templates) == 0 {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		t.selected = (t.selected - 1 + len(templates)) % len(templates)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		t.selected = (t.selected + 1) % len(templates)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyH) {
		t.hearRumor()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		t.signOn(templates[t.selected])
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		t.fire()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		t.recruit(templates[t.selected])
	}
	return true
}

// recruit hires the selected character template as an officer.
//
// The officer takes no berth in the crew: they bring their seamanship and
// their navigation rank aboard, and those two stats are what the sailing
// model of the original game reads.
func (t *TavernPopup) recruit(templateID string) {
	fleetID := t.ui.world.PlayerEntity()
	cost, err := t.ui.world.HireCharacter(fleetID, t.portID, templateID)
	if err != nil {
		t.ui.Message("%v", err)
		return
	}
	t.ui.Message("hired %s for %d gold", t.ui.cfg.Characters[templateID].Name, int(cost))
	t.ui.spendPortTime()
}

// signOn fills one berth of the crew with a seaman.
func (t *TavernPopup) signOn(templateID string) {
	fleetID := t.ui.world.PlayerEntity()
	crew, err := t.ui.world.RecruitSailor(fleetID, t.portID, templateID)
	if err != nil {
		t.ui.Message("%v", err)
		return
	}
	t.ui.Message("the crew is now %d strong", crew)
	t.ui.spendPortTime()
}

// fire dismisses one seaman.
func (t *TavernPopup) fire() {
	fleetID := t.ui.world.PlayerEntity()
	crew, err := t.ui.world.FireSailor(fleetID, t.portID)
	if err != nil {
		t.ui.Message("%v", err)
		return
	}
	t.ui.Message("the crew is now %d strong", crew)
	t.ui.spendPortTime()
}

// hearRumor draws a rumour from the rumour table.
func (t *TavernPopup) hearRumor() {
	rumors := t.ui.rumorPool(t.portID)
	if len(rumors) == 0 {
		t.ui.Message("the tavern is quiet tonight")
		return
	}
	// The rumours are drawn deterministically from the day, so that the
	// player always hears the same rumour on the same day.
	idx := t.ui.world.Day() % len(rumors)
	text := rumors[idx]
	// The placeholders are replaced with the actual port or region.
	text = t.ui.fillRumor(text, t.portID)
	t.rumor = text
	t.rumors = append(t.rumors, text)
	t.ui.Message("rumour: %s", text)
}

// Draw implements Popup.
func (t *TavernPopup) Draw(canvas *render.Canvas) {
	templates := t.ui.characterIDs()
	w, h := 470, 230
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h) / 2
	render.DrawShadow(canvas, x, y, w, h)
	render.DrawPanel(canvas, x, y, w, h, render.ColorPanel)

	// --- the header of the screen ---
	//
	// Every line has its own row, so that the wording of the original
	// game and the labels of this project never collide.
	render.DrawText(canvas, "Tavern", x+12, y+10, render.ColorTextBright)
	render.DrawText(canvas, "enter: hire an officer   C: sign on   F: fire   H: rumour   esc: back",
		x+12, y+22, render.ColorTextDim)

	// The invitation of the original game.
	render.DrawText(canvas, t.ui.text.Get(textRecruitQuestion), x+12, y+34, render.ColorTextDim)

	crew := t.ui.world.SailorCapacity(t.ui.world.PlayerEntity())
	fleet := t.ui.world.SnapshotFleet(t.ui.world.PlayerEntity())
	render.DrawTextRight(canvas,
		fmt.Sprintf("crew %d/%d   %d gold", fleet.Sailors, crew, int(t.ui.world.Treasury())),
		x+w-12, y+10, render.ColorGold)

	// --- the column titles ---
	//
	// The columns are laid out on a fixed grid, so that a long class name
	// never runs into the cost.
	const (
		listTop  = 56
		colClass = 150
		colStats = 290
	)
	render.DrawText(canvas, "recruit", x+16, y+listTop-10, render.ColorTextDim)
	render.DrawText(canvas, "class", x+colClass, y+listTop-10, render.ColorTextDim)
	render.DrawText(canvas, "adm/trd/nav", x+colStats, y+listTop-10, render.ColorTextDim)
	render.DrawTextRight(canvas, "cost", x+w-12, y+listTop-10, render.ColorTextDim)

	// --- the recruits ---
	for i, templateID := range templates {
		tmpl := t.ui.cfg.Characters[templateID]
		if tmpl == nil {
			continue
		}
		rowY := y + listTop + 4 + i*render.LineHeight
		if rowY+render.CharHeight > y+h-4 {
			break
		}
		colour := render.ColorText
		if i == t.selected {
			render.DrawSelectionMarker(canvas, x+6, rowY)
			colour = render.ColorTextBright
		}
		render.DrawText(canvas, truncate(tmpl.Name, 16), x+16, rowY, colour)
		render.DrawText(canvas, truncate(string(tmpl.Class), 15), x+colClass, rowY, render.ColorTextDim)
		render.DrawText(canvas, fmt.Sprintf("%2.0f/%2.0f/%2.0f", tmpl.Adventure, tmpl.Trade, tmpl.Naval), x+colStats, rowY, render.ColorTextDim)
		// The two stats that the sailing model reads, so that the player
		// can tell a good navigator from a poor one at a glance.
		if tmpl.Seamanship > 0 || tmpl.NavigationLevel > 0 {
			render.DrawText(canvas, fmt.Sprintf("sea %2.0f nav %2.0f", tmpl.Seamanship, tmpl.NavigationLevel),
				x+colStats+90, rowY, render.ColorTextDim)
		}
		render.DrawTextRight(canvas, fmt.Sprintf("%d", int(tmpl.HiringCost)), x+w-12, rowY, render.ColorGold)
	}

	// --- the portrait of the highlighted recruit ---
	//
	// The face is the one of the original game: the recruits are numbered
	// in a fixed order, so the same recruit always shows the same face.
	if len(templates) > 0 {
		index := t.selected
		if index >= len(templates) {
			index = len(templates) - 1
		}
		t.ui.DrawPortrait(canvas, index*7+3, x+w-78, y+52)
	}

	// --- the rumour ---
	if t.rumor != "" {
		render.DrawText(canvas, "rumour:", x+12, y+h-34, render.ColorTextBright)
		render.DrawText(canvas, wrap(t.rumor, 50), x+12, y+h-22, render.ColorTextDim)
	}
}
