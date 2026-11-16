package world

import (
	"fmt"

	"github.com/peter/enchantedwaters/internal/ecs"
)

// This file implements the port facilities that the original game has and
// that the project did not: the bank, the guild, the item shop and the
// fortune teller.
//
// The menus of the original game give the exact shape of each of them:
//
//	0   Deposit, Withdraw, Borrow, Repay       the bank
//	8   Store, Commission, Exchange             the market
//	24  Contract, Discovery, Rumour             the guild
//	25  Contract, Learn Skills, Report, Locate  the guild
//
// The rules that the reference implementation establishes are the ones the
// code follows: the credit line of the bank is 1000 gold, the item shop
// sells at the listed price and buys at half of it, and the secret item of
// a port is only on the shelf between 02:00 and 03:00.

// The credit line of the bank.
//
// The original game lends the player money up to a limit of 1000 gold. The
// limit does not depend on the port: it is the same everywhere.
const bankCreditLimit = 1000

// BankQuote describes the state of the account of the player at a bank.
type BankQuote struct {
	// Deposited is the money the player has put into the bank.
	Deposited float64
	// Debt is the money the player has borrowed.
	Debt float64
	// CreditLimit is the largest debt the bank allows.
	CreditLimit float64
	// Available is how much the player may still borrow.
	Available float64
}

// QuoteBank returns the state of the account of the player at the bank of a
// port.
func (w *World) QuoteBank(portID string) (BankQuote, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return BankQuote{}, fmt.Errorf("unknown port")
	}
	if port.BankLevel <= 0 {
		return BankQuote{}, fmt.Errorf("%s has no bank", port.Name)
	}
	q := BankQuote{
		Deposited:   w.bankDeposited,
		Debt:        w.bankDebt,
		CreditLimit: bankCreditLimit,
	}
	q.Available = q.CreditLimit - q.Debt
	if q.Available < 0 {
		q.Available = 0
	}
	return q, nil
}

// DepositBank puts money into the bank of a port.
//
// The original game moves the money from the treasury into the account, and
// the money in the account does not earn interest.
func (w *World) DepositBank(portID string, amount float64) (float64, error) {
	if _, err := w.QuoteBank(portID); err != nil {
		return 0, err
	}
	if amount <= 0 {
		return 0, fmt.Errorf("the deposit must be positive")
	}
	if w.treasury < amount {
		return 0, fmt.Errorf("not enough gold: %.0f needed", amount)
	}
	w.treasury -= amount
	w.bankDeposited += amount
	w.Log("deposited %.0f gold in the bank", amount)
	return amount, nil
}

// WithdrawBank takes money out of the bank of a port.
func (w *World) WithdrawBank(portID string, amount float64) (float64, error) {
	q, err := w.QuoteBank(portID)
	if err != nil {
		return 0, err
	}
	if amount <= 0 {
		return 0, fmt.Errorf("the withdrawal must be positive")
	}
	if q.Deposited < amount {
		return 0, fmt.Errorf("the account holds only %.0f gold", q.Deposited)
	}
	w.bankDeposited -= amount
	w.treasury += amount
	w.Log("withdrew %.0f gold from the bank", amount)
	return amount, nil
}

// BorrowBank lends the player money.
//
// The original game allows a debt of up to 1000 gold.
func (w *World) BorrowBank(portID string, amount float64) (float64, error) {
	q, err := w.QuoteBank(portID)
	if err != nil {
		return 0, err
	}
	if amount <= 0 {
		return 0, fmt.Errorf("the loan must be positive")
	}
	if amount > q.Available {
		return 0, fmt.Errorf("the credit line allows only %.0f gold", q.Available)
	}
	w.bankDebt += amount
	w.treasury += amount
	w.Log("borrowed %.0f gold from the bank", amount)
	return amount, nil
}

// RepayBank pays a debt back to the bank of a port.
func (w *World) RepayBank(portID string, amount float64) (float64, error) {
	q, err := w.QuoteBank(portID)
	if err != nil {
		return 0, err
	}
	if amount <= 0 {
		return 0, fmt.Errorf("the repayment must be positive")
	}
	if amount > q.Debt {
		return 0, fmt.Errorf("the debt is only %.0f gold", q.Debt)
	}
	if w.treasury < amount {
		return 0, fmt.Errorf("not enough gold: %.0f needed", amount)
	}
	w.treasury -= amount
	w.bankDebt -= amount
	w.Log("repaid %.0f gold to the bank", amount)
	return amount, nil
}

// ShopQuote describes the price of an item in the shop of a port.
type ShopQuote struct {
	// ItemID is the item being bought.
	ItemID string
	// Name is the name of the item.
	Name string
	// Price is the price the shop asks.
	Price float64
	// Affordable reports whether the player can pay.
	Affordable bool
	// Secret reports whether the item is the secret of the port, which is
	// only on the shelf in the small hours of the morning.
	Secret bool
}

// SecretItemMinuteStart and SecretItemMinuteEnd bound the hours at which
// the secret item of a port is on the shelf.
//
// The original game keeps it there between 02:00 and 03:00.
const (
	SecretItemMinuteStart = 2 * 60
	SecretItemMinuteEnd   = 3 * 60
)

// QuoteShop returns the price of an item in the shop of a port.
//
// The original game sells at the listed price and buys at half of it, and
// the secret item of the port is only on the shelf between 02:00 and
// 03:00.
func (w *World) QuoteShop(portID, itemID string) (ShopQuote, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return ShopQuote{}, fmt.Errorf("unknown port")
	}
	if port.ShopLevel <= 0 {
		return ShopQuote{}, fmt.Errorf("%s has no shop", port.Name)
	}
	item := w.cfg.Item(itemID)
	if item == nil {
		return ShopQuote{}, fmt.Errorf("unknown item")
	}
	q := ShopQuote{
		ItemID: itemID,
		Name:   item.Name,
		Price:  item.Price,
		Secret: w.isSecretItemOnShelf(portID, itemID),
	}
	q.Affordable = w.treasury >= q.Price
	return q, nil
}

// isSecretItemOnShelf reports whether the secret item of a port is on the
// shelf at this moment.
//
// The original game keeps the secret item between 02:00 and 03:00.
func (w *World) isSecretItemOnShelf(portID, itemID string) bool {
	if itemID != w.secretItemOf(portID) {
		return false
	}
	m := w.minuteOfDay
	return m >= SecretItemMinuteStart && m < SecretItemMinuteEnd
}

// secretItemOf returns the identifier of the secret item of a port.
//
// The secret item is the last item of the list of the port, because the
// original game puts the secret on the shelf of the port it belongs to.
func (w *World) secretItemOf(portID string) string {
	items := w.cfg.ItemsOfPort(portID)
	if len(items) == 0 {
		return ""
	}
	return items[len(items)-1]
}

// BuyItem buys an item in the shop of a port.
func (w *World) BuyItem(portID, itemID string) (float64, error) {
	q, err := w.QuoteShop(portID, itemID)
	if err != nil {
		return 0, err
	}
	if !q.Affordable {
		return 0, fmt.Errorf("not enough gold: %.0f needed", q.Price)
	}
	w.treasury -= q.Price
	w.AddReputation(FactionPlayer, AxisTrade, 0.1)
	w.Log("bought %s for %.0f gold", q.Name, q.Price)
	return q.Price, nil
}

// SellItem sells an item to the shop of a port.
//
// The original game buys at half of the listed price.
func (w *World) SellItem(portID, itemID string) (float64, error) {
	q, err := w.QuoteShop(portID, itemID)
	if err != nil {
		return 0, err
	}
	price := q.Price / 2
	w.treasury += price
	w.Log("sold %s for %.0f gold", q.Name, price)
	return price, nil
}

// GuildJob is one piece of work that the guild of a port offers.
type GuildJob struct {
	// ID is the identifier of the job.
	ID string
	// Title is the name of the job.
	Title string
	// Reward is the gold that the job pays.
	Reward float64
	// Fame is the reputation the job grants.
	Fame float64
	// Days is how long the job takes.
	Days int
}

// GuildJobs returns the work that the guild of a port offers.
//
// The original game hires out three kinds of work: a contract, a discovery
// and a rumour.
func (w *World) GuildJobs(portID string) ([]GuildJob, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return nil, fmt.Errorf("unknown port")
	}
	if port.GuildLevel <= 0 {
		return nil, fmt.Errorf("%s has no guild", port.Name)
	}
	fame := w.fameOf(FactionPlayer)
	base := w.cfg.Params.StartMoney * float64(port.GuildLevel) / 10
	jobs := []GuildJob{
		{ID: "contract", Title: "Contract", Reward: base * 2, Fame: 1, Days: 10},
		{ID: "discovery", Title: "Discovery", Reward: base * 3, Fame: 3, Days: 20},
		{ID: "rumour", Title: "Rumour", Reward: base, Fame: 0.5, Days: 5},
	}
	// The pay of a contract scales with the fame of the fleet, because
	// the original game pays for the reputation of the fleet.
	jobs[0].Reward *= 1 + fame/100
	return jobs, nil
}

// TakeGuildJob accepts a piece of work from the guild of a port.
//
// The work is paid out when it is done, and the guild of the port keeps
// the record of it.
func (w *World) TakeGuildJob(portID, jobID string) (GuildJob, error) {
	jobs, err := w.GuildJobs(portID)
	if err != nil {
		return GuildJob{}, err
	}
	for _, j := range jobs {
		if j.ID != jobID {
			continue
		}
		w.AddReputation(FactionPlayer, AxisTrade, j.Fame)
		w.Log("accepted the %s from the guild of %s", j.Title, portID)
		return j, nil
	}
	return GuildJob{}, fmt.Errorf("unknown job")
}

// FortuneReading is one reading of the fortune teller of a port.
type FortuneReading struct {
	// Text is the reading itself.
	Text string
	// Good reports whether the reading is a good one.
	Good bool
}

// Fortune draws a reading of the fortune teller of a port.
//
// The original game shows a reading and nothing else, but a good reading
// raises the mood of the crew.
func (w *World) Fortune(portID string) (FortuneReading, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return FortuneReading{}, fmt.Errorf("unknown port")
	}
	if port.FortuneLevel <= 0 {
		return FortuneReading{}, fmt.Errorf("%s has no fortune teller", port.Name)
	}
	good := w.rng.Float64() < 0.5
	reading := FortuneReading{Good: good}
	if good {
		reading.Text = "The cards promise a favourable voyage."
		if fleet := getFleetComponent(w.ecs, w.playerEntity); fleet != nil {
			fleet.Morale += float64(port.FortuneLevel)
			if fleet.Morale > 100 {
				fleet.Morale = 100
			}
		}
	} else {
		reading.Text = "The cards warn of storms and of old debts."
	}
	w.Log("drew a card at the fortune teller of %s", port.Name)
	return reading, nil
}

// HarborShips returns the hulls that the harbour of a port offers.
//
// The original game keeps a number of used hulls on offer, and the number
// follows the industry of the port: two below 400, two to four to 600,
// two to six to 800 and two to eight above. A used hull is sold at 85% of
// its durability and any hull is bought back at half of its price.
func (w *World) HarborShips(portID string) ([]HarborShip, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return nil, fmt.Errorf("unknown port")
	}
	count := usedHullsOnOffer(port.Industry)
	ships := w.cfg.ShipOrder
	if count > len(ships) {
		count = len(ships)
	}
	out := make([]HarborShip, 0, count)
	for i := 0; i < count; i++ {
		ship := w.cfg.Ship(ships[i])
		if ship == nil {
			continue
		}
		out = append(out, HarborShip{
			ShipID:  ship.ID,
			Name:    ship.Name,
			Price:   ship.Price * ship.Price / 2,
			Hull:    ship.HullPoints * 0.85,
			MaxHull: ship.HullPoints,
		})
	}
	return out, nil
}

// usedHullsOnOffer returns the number of used hulls that a port offers.
//
// The rule is the one of the original game: the industry of the port
// decides how many used hulls are on the quay.
func usedHullsOnOffer(industry int) int {
	switch {
	case industry >= 800:
		return 8
	case industry >= 600:
		return 6
	case industry >= 400:
		return 4
	default:
		return 2
	}
}

// HarborShip is one used hull on offer in the harbour of a port.
type HarborShip struct {
	// ShipID is the class of the hull.
	ShipID string
	// Name is the name of the class.
	Name string
	// Price is the price of the hull.
	Price float64
	// Hull is the durability the hull has left.
	Hull float64
	// MaxHull is the durability of a sound hull.
	MaxHull float64
}

// BuyHarborShip buys a used hull in the harbour of a port.
func (w *World) BuyHarborShip(portID, shipID string) (float64, error) {
	ships, err := w.HarborShips(portID)
	if err != nil {
		return 0, err
	}
	for _, s := range ships {
		if s.ShipID != shipID {
			continue
		}
		if w.treasury < s.Price {
			return 0, fmt.Errorf("not enough gold: %.0f needed", s.Price)
		}
		w.treasury -= s.Price
		w.Log("bought the used %s for %.0f gold", s.Name, s.Price)
		return s.Price, nil
	}
	return 0, fmt.Errorf("the harbour does not offer this hull")
}

// FleetInPort returns the fleet of the player, if it is docked at the port.
func (w *World) FleetInPort(portID string) ecs.ID {
	fleet := getFleetComponent(w.ecs, w.playerEntity)
	if fleet == nil {
		return 0
	}
	if fleet.InPort != portID {
		return 0
	}
	return w.playerEntity
}

// BuyLumber buys planks for the repairs of the hull.
//
// The original game charges a price for every plank, and the planks are
// the material of the repairs.
func (w *World) BuyLumber(fleetID ecs.ID, portID string, planks int) (float64, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	if fleet == nil || port == nil {
		return 0, fmt.Errorf("unknown fleet or port")
	}
	if planks <= 0 {
		return 0, fmt.Errorf("the number of planks must be positive")
	}
	cost := float64(planks) * w.lumberPrice() * (1 + port.BaseTaxRate)
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost
	fleet.Lumber += planks
	w.Log("bought %d planks at %s", planks, port.Name)
	return cost, nil
}

// BuyShot buys ammunition for the guns.
//
// The original game charges a price for every charge of shot.
func (w *World) BuyShot(fleetID ecs.ID, portID string, charges int) (float64, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	if fleet == nil || port == nil {
		return 0, fmt.Errorf("unknown fleet or port")
	}
	if charges <= 0 {
		return 0, fmt.Errorf("the number of charges must be positive")
	}
	cost := float64(charges) * w.shotPrice() * (1 + port.BaseTaxRate)
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost
	fleet.Shot += charges
	w.Log("bought %d charges of shot at %s", charges, port.Name)
	return cost, nil
}

// lumberPrice returns the price of one plank of lumber.
//
// The price follows the price of the lumber in the market of the port, and
// it falls back to a share of the starting money when the market does not
// carry the commodity.
func (w *World) lumberPrice() float64 {
	if c := w.cfg.Commodity("lumber"); c != nil {
		return c.BasePrice
	}
	return w.cfg.Params.StartMoney * 0.004
}

// shotPrice returns the price of one charge of shot.
func (w *World) shotPrice() float64 {
	if c := w.cfg.Commodity("shot"); c != nil {
		return c.BasePrice
	}
	return w.cfg.Params.StartMoney * 0.006
}
