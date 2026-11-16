package ui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/peter/enchantedwaters/internal/render"
)

// The screens of the facilities that the original game has and that the
// project implements here: the bank, the guild, the item shop, the fortune
// teller and the harbour.
//
// The menus of the screens follow the menus of the original game:
//
//	0   Deposit, Withdraw, Borrow, Repay   the bank
//	24  Contract, Discovery, Rumour        the guild
//	9   Sail, Supply, Moor                 the harbour

// BankPopup is the screen of the bank of a port.
type BankPopup struct {
	// ui is the parent interface.
	ui *UI
	// portID is the port the bank belongs to.
	portID string
	// selected is the index of the highlighted entry.
	selected int
}

// NewBankPopup creates the bank screen.
func NewBankPopup(u *UI, portID string) *BankPopup {
	return &BankPopup{ui: u, portID: portID}
}

// Title implements Popup.
func (b *BankPopup) Title() string { return "Bank" }

// bankEntries are the entries of the bank, in the order of the original
// game: Deposit, Withdraw, Borrow, Repay.
var bankEntries = []string{"Deposit 100", "Withdraw 100", "Borrow 100", "Repay 100"}

// Update implements Popup.
func (b *BankPopup) Update() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		b.selected = (b.selected - 1 + len(bankEntries)) % len(bankEntries)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		b.selected = (b.selected + 1) % len(bankEntries)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		b.act()
	}
	return true
}

// act runs the selected bank operation.
func (b *BankPopup) act() {
	const amount = 100
	var err error
	var done float64
	switch b.selected {
	case 0:
		done, err = b.ui.world.DepositBank(b.portID, amount)
		if err == nil {
			b.ui.Message("deposited %d gold", int(done))
		}
	case 1:
		done, err = b.ui.world.WithdrawBank(b.portID, amount)
		if err == nil {
			b.ui.Message("withdrew %d gold", int(done))
		}
	case 2:
		done, err = b.ui.world.BorrowBank(b.portID, amount)
		if err == nil {
			b.ui.Message("borrowed %d gold", int(done))
		}
	case 3:
		done, err = b.ui.world.RepayBank(b.portID, amount)
		if err == nil {
			b.ui.Message("repaid %d gold", int(done))
		}
	}
	if err != nil {
		b.ui.Message("%v", err)
	}
	// The action costs time inside the port.
	b.ui.spendPortTime()
}

// Draw implements Popup.
func (b *BankPopup) Draw(canvas *render.Canvas) {
	w, h := 380, 190
	x := (LogicalWidth - w) / 2
	y := (LogicalHeight - h) / 2
	render.DrawShadow(canvas, x, y, w, h)
	render.DrawPanel(canvas, x, y, w, h, render.ColorPanel)

	render.DrawText(canvas, "Bank", x+12, y+10, render.ColorTextBright)
	render.DrawText(canvas, "enter: choose   esc: back", x+12, y+22, render.ColorTextDim)

	quote, err := b.ui.world.QuoteBank(b.portID)
	if err != nil {
		render.DrawText(canvas, err.Error(), x+12, y+42, render.ColorTextDim)
		return
	}
	render.DrawText(canvas, fmt.Sprintf("Deposited %d   Debt %d", int(quote.Deposited), int(quote.Debt)), x+12, y+42, render.ColorText)
	render.DrawText(canvas, fmt.Sprintf("Credit line %d, available %d", int(quote.CreditLimit), int(quote.Available)), x+12, y+54, render.ColorTextDim)

	for i, label := range bankEntries {
		rowY := y + 76 + i*render.LineHeight
		colour := render.ColorText
		if i == b.selected {
			render.DrawSelectionMarker(canvas, x+6, rowY)
			colour = render.ColorTextBright
		}
		render.DrawText(canvas, label, x+16, rowY, colour)
	}
}
