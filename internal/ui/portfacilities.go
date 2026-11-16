package ui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/peter/enchantedwaters/internal/render"
)

// The screens of the facilities that the original game has and that the
// project implements here: the guild, the item shop, the fortune teller
// and the harbour.
//
// The menus of the screens follow the menus of the original game:
//
//	24  Contract, Discovery, Rumour        the guild
//	9   Sail, Supply, Moor                 the harbour

type GuildPopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the guild belongs to.
	portID string
	// selected is the index of the highlighted job.
	selected int
}

// NewGuildPopup creates the guild screen.
func NewGuildPopup(u *UI, portID string) *GuildPopup {
	return &GuildPopup{ui: u, portID: portID}
}

// Title implements Popup.
func (g *GuildPopup) Title() string { return "Guild" }

// Update implements Popup.
func (g *GuildPopup) Update() bool {
	jobs, err := g.ui.world.GuildJobs(g.portID)
	if err != nil || len(jobs) == 0 {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		g.selected = (g.selected - 1 + len(jobs)) % len(jobs)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		g.selected = (g.selected + 1) % len(jobs)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		job, err := g.ui.world.TakeGuildJob(g.portID, jobs[g.selected].ID)
		if err != nil {
			g.ui.Message("%v", err)
		} else {
			g.ui.Message("accepted the %s: %d gold in %d days", job.Title, int(job.Reward), job.Days)
		}
		g.ui.spendPortTime()
	}
	return true
}

// Draw implements Popup.
func (g *GuildPopup) Draw(canvas *render.Canvas) {
	w, h := 420, 200
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h) / 2
	render.DrawShadow(canvas, x, y, w, h)
	render.DrawPanel(canvas, x, y, w, h, render.ColorPanel)

	render.DrawText(canvas, "Guild", x+12, y+10, render.ColorTextBright)
	render.DrawText(canvas, "enter: accept   esc: back", x+12, y+22, render.ColorTextDim)

	jobs, err := g.ui.world.GuildJobs(g.portID)
	if err != nil {
		render.DrawText(canvas, err.Error(), x+12, y+42, render.ColorTextDim)
		return
	}
	for i, job := range jobs {
		rowY := y + 44 + i*render.LineHeight*2
		colour := render.ColorText
		if i == g.selected {
			render.DrawSelectionMarker(canvas, x+6, rowY)
			colour = render.ColorTextBright
		}
		render.DrawText(canvas, job.Title, x+16, rowY, colour)
		render.DrawTextRight(canvas, fmt.Sprintf("%d gold", int(job.Reward)), x+w-12, rowY, render.ColorGold)
		render.DrawText(canvas, fmt.Sprintf("%d days of work", job.Days), x+16, rowY+render.LineHeight, render.ColorTextDim)
	}
}

// ShopPopup is the screen of the item shop of a port.
type ShopPopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the shop belongs to.
	portID string
	// selected is the index of the highlighted item.
	selected int
}

// NewShopPopup creates the item shop screen.
func NewShopPopup(u *UI, portID string) *ShopPopup {
	return &ShopPopup{ui: u, portID: portID}
}

// Title implements Popup.
func (s *ShopPopup) Title() string { return "Item Shop" }

// Update implements Popup.
func (s *ShopPopup) Update() bool {
	items := s.ui.cfg.ItemsOfPort(s.portID)
	if len(items) == 0 {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		s.selected = (s.selected - 1 + len(items)) % len(items)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		s.selected = (s.selected + 1) % len(items)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		price, err := s.ui.world.BuyItem(s.portID, items[s.selected])
		if err != nil {
			s.ui.Message("%v", err)
		} else {
			s.ui.Message("bought for %d gold", int(price))
		}
		s.ui.spendPortTime()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyS) {
		price, err := s.ui.world.SellItem(s.portID, items[s.selected])
		if err != nil {
			s.ui.Message("%v", err)
		} else {
			s.ui.Message("sold for %d gold", int(price))
		}
		s.ui.spendPortTime()
	}
	return true
}

// Draw implements Popup.
func (s *ShopPopup) Draw(canvas *render.Canvas) {
	w, h := 440, 220
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h) / 2
	render.DrawShadow(canvas, x, y, w, h)
	render.DrawPanel(canvas, x, y, w, h, render.ColorPanel)

	render.DrawText(canvas, "Item Shop", x+12, y+10, render.ColorTextBright)
	render.DrawText(canvas, "enter: buy   S: sell   esc: back", x+12, y+22, render.ColorTextDim)

	items := s.ui.cfg.ItemsOfPort(s.portID)
	if len(items) == 0 {
		render.DrawText(canvas, "The shop has nothing on the shelf.", x+12, y+42, render.ColorTextDim)
		return
	}
	for i, id := range items {
		quote, err := s.ui.world.QuoteShop(s.portID, id)
		if err != nil {
			continue
		}
		rowY := y + 44 + i*render.LineHeight
		colour := render.ColorText
		if i == s.selected {
			render.DrawSelectionMarker(canvas, x+6, rowY)
			colour = render.ColorTextBright
		}
		render.DrawText(canvas, quote.Name, x+16, rowY, colour)
		if quote.Secret {
			render.DrawText(canvas, "secret", x+150, rowY, render.ColorGold)
		}
		render.DrawTextRight(canvas, fmt.Sprintf("%d", int(quote.Price)), x+w-12, rowY, render.ColorGold)
	}
	// The description of the selected item.
	if s.selected < len(items) {
		if item := s.ui.cfg.Item(items[s.selected]); item != nil {
			render.DrawText(canvas, item.Description, x+12, y+h-24, render.ColorTextDim)
		}
	}
}

// FortunePopup is the screen of the fortune teller of a port.
type FortunePopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the fortune teller belongs to.
	portID string
	// reading is the reading that is shown, if any.
	reading string
}

// NewFortunePopup creates the fortune teller screen.
func NewFortunePopup(u *UI, portID string) *FortunePopup {
	return &FortunePopup{ui: u, portID: portID}
}

// Title implements Popup.
func (f *FortunePopup) Title() string { return "Fortune" }

// Update implements Popup.
func (f *FortunePopup) Update() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		reading, err := f.ui.world.Fortune(f.portID)
		if err != nil {
			f.ui.Message("%v", err)
			return true
		}
		f.reading = reading.Text
		f.ui.spendPortTime()
	}
	return true
}

// Draw implements Popup.
func (f *FortunePopup) Draw(canvas *render.Canvas) {
	w, h := 400, 160
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h) / 2
	render.DrawShadow(canvas, x, y, w, h)
	render.DrawPanel(canvas, x, y, w, h, render.ColorPanel)

	render.DrawText(canvas, "Fortune Teller", x+12, y+10, render.ColorTextBright)
	render.DrawText(canvas, "enter: draw a card   esc: back", x+12, y+22, render.ColorTextDim)
	if f.reading == "" {
		render.DrawText(canvas, "The cards are waiting.", x+12, y+52, render.ColorTextDim)
		return
	}
	render.DrawText(canvas, f.reading, x+12, y+52, render.ColorText)
}

// HarborPopup is the screen of the harbour of a port.
type HarborPopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the harbour belongs to.
	portID string
	// selected is the index of the highlighted hull.
	selected int
}

// NewHarborPopup creates the harbour screen.
func NewHarborPopup(u *UI, portID string) *HarborPopup {
	return &HarborPopup{ui: u, portID: portID}
}

// Title implements Popup.
func (h *HarborPopup) Title() string { return "Harbor" }

// Update implements Popup.
func (h *HarborPopup) Update() bool {
	ships, err := h.ui.world.HarborShips(h.portID)
	if err != nil || len(ships) == 0 {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		h.selected = (h.selected - 1 + len(ships)) % len(ships)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		h.selected = (h.selected + 1) % len(ships)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		price, err := h.ui.world.BuyHarborShip(h.portID, ships[h.selected].ShipID)
		if err != nil {
			h.ui.Message("%v", err)
		} else {
			h.ui.Message("bought the used %s for %d gold", ships[h.selected].Name, int(price))
		}
		h.ui.spendPortTime()
	}
	return true
}

// Draw implements Popup.
func (h *HarborPopup) Draw(canvas *render.Canvas) {
	w, h2 := 460, 220
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h2) / 2
	render.DrawShadow(canvas, x, y, w, h2)
	render.DrawPanel(canvas, x, y, w, h2, render.ColorPanel)

	render.DrawText(canvas, "Harbor", x+12, y+10, render.ColorTextBright)
	render.DrawText(canvas, "enter: buy a used hull   esc: back", x+12, y+22, render.ColorTextDim)

	ships, err := h.ui.world.HarborShips(h.portID)
	if err != nil {
		render.DrawText(canvas, err.Error(), x+12, y+42, render.ColorTextDim)
		return
	}
	if len(ships) == 0 {
		render.DrawText(canvas, "There is no hull on the quay.", x+12, y+42, render.ColorTextDim)
		return
	}
	for i, ship := range ships {
		rowY := y + 44 + i*render.LineHeight
		colour := render.ColorText
		if i == h.selected {
			render.DrawSelectionMarker(canvas, x+6, rowY)
			colour = render.ColorTextBright
		}
		render.DrawText(canvas, ship.Name, x+16, rowY, colour)
		render.DrawText(canvas, fmt.Sprintf("hull %d/%d", int(ship.Hull), int(ship.MaxHull)), x+180, rowY, render.ColorTextDim)
		render.DrawTextRight(canvas, fmt.Sprintf("%d", int(ship.Price)), x+w-12, rowY, render.ColorGold)
	}
}
