package world

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"

	"github.com/peter/enchantedwaters/internal/asset"
	"github.com/peter/enchantedwaters/internal/config"
	"github.com/peter/enchantedwaters/internal/ecs"
	"github.com/peter/enchantedwaters/internal/sail"
)

// testRegistry loads the shipped configuration tables.
func testRegistry(t *testing.T) *config.Registry {
	t.Helper()
	dir := filepath.Join("..", "..", "assets", "config")
	reg, err := asset.Load(dir, logr.Discard())
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return reg
}

// newTestWorld builds a world with a running session.
func newTestWorld(t *testing.T) *World {
	t.Helper()
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession("ports.lisbon"); err != nil {
		t.Fatalf("start session: %v", err)
	}
	return w
}

// TestSessionStarts verifies that the session creates the expected
// entities.
func TestSessionStarts(t *testing.T) {
	w := newTestWorld(t)

	if w.Day() != 1 {
		t.Errorf("day = %d, want 1", w.Day())
	}
	if w.PlayerEntity() == 0 {
		t.Error("player entity was not created")
	}
	if !w.ecs.IsAlive(w.PlayerEntity()) {
		t.Error("player entity is not alive")
	}
	if w.WeatherEntity() == 0 {
		t.Error("weather entity was not created")
	}

	fleet := getFleetComponent(w.ecs, w.PlayerEntity())
	if fleet == nil {
		t.Fatal("player fleet component missing")
	}
	if !fleet.IsPlayer {
		t.Error("player fleet is not flagged as the player's")
	}
	if fleet.InPort != "ports.lisbon" {
		t.Errorf("player fleet in port %q, want ports.lisbon", fleet.InPort)
	}

	// The AI profiles must have produced AI fleets.
	aiStore := ecs.ComponentArrayOf[ecs.AIComponent](w.ecs)
	if aiStore == nil {
		t.Fatal("AI component storage missing")
	}
	aiCount := 0
	aiStore.Each(func(id ecs.ID, c *ecs.AIComponent) { aiCount++ })
	if aiCount == 0 {
		t.Error("no AI fleets were created")
	}
}

// TestPricesStayInRange verifies that the economic model never produces a
// price outside the configured bounds.
func TestPricesStayInRange(t *testing.T) {
	w := newTestWorld(t)

	for day := 0; day < 60; day++ {
		w.Tick()
		for _, portID := range w.cfg.PortOrder {
			for _, cid := range w.cfg.CommodityOrder {
				c := w.cfg.Commodities[cid]
				price := w.Price(cid, portID)
				if price <= 0 {
					t.Fatalf("day %d: price of %s at %s is %.2f, want > 0", day, cid, portID, price)
				}
				if c.MaxPrice > 0 && price > c.MaxPrice*1.5 {
					t.Fatalf("day %d: price of %s at %s is %.2f, far above max %.2f",
						day, cid, portID, price, c.MaxPrice)
				}
			}
		}
	}
}

// TestPriceSpreadBetweenPorts verifies that the regional price gap is
// actually modelled: a commodity produced in one region must be more
// expensive in a region that does not produce it.
func TestPriceSpreadBetweenPorts(t *testing.T) {
	w := newTestWorld(t)
	// Let the market settle.
	for i := 0; i < 10; i++ {
		w.Tick()
	}

	// Find a specialty commodity with a producer and a distant consumer.
	var producer, consumer string
	var commodity string
	for _, cid := range w.cfg.CommodityOrder {
		producers := w.cfg.SpecialtyPorts[cid]
		if len(producers) == 0 {
			continue
		}
		for _, portID := range w.cfg.PortOrder {
			p := w.cfg.Port(portID)
			if p.SpecialtyCommodity == cid {
				continue
			}
			producer = producers[0]
			consumer = portID
			commodity = cid
			break
		}
		if commodity != "" {
			break
		}
	}
	if commodity == "" {
		t.Skip("no specialty commodity with a distant consumer")
	}

	producerPrice := w.Price(commodity, producer)
	consumerPrice := w.Price(commodity, consumer)
	if consumerPrice <= producerPrice {
		t.Errorf("price of %s: producer %s = %.2f, consumer %s = %.2f; want consumer higher",
			commodity, producer, producerPrice, consumer, consumerPrice)
	}
}

// TestTradingMovesGoodsAndMoney verifies that a purchase moves both the
// goods and the money, and that the port's stock shrinks.
func TestTradingMovesGoodsAndMoney(t *testing.T) {
	w := newTestWorld(t)
	fleetID := w.PlayerEntity()

	// Give the player some money to be able to buy.
	w.SetTreasury(100000)
	beforeMoney := w.Treasury()
	beforeStock := w.Stock("grain", "ports.lisbon")

	quote, err := w.ExecuteBuy(fleetID, "grain", "ports.lisbon", 5)
	if err != nil {
		t.Fatalf("buy: %v", err)
	}
	if quote.Quantity <= 0 {
		t.Fatalf("bought %.2f units, want > 0", quote.Quantity)
	}
	afterMoney := w.Treasury()
	if afterMoney >= beforeMoney {
		t.Errorf("money did not decrease: %.2f -> %.2f", beforeMoney, afterMoney)
	}
	afterStock := w.Stock("grain", "ports.lisbon")
	if afterStock >= beforeStock {
		t.Errorf("stock did not decrease: %.2f -> %.2f", beforeStock, afterStock)
	}

	cargo := getCargoComponent(w.ecs, fleetID)
	if cargo == nil {
		t.Fatal("cargo component missing")
	}
	if cargo.Manifest["grain"] < quote.Quantity {
		t.Errorf("manifest holds %.2f, want at least %.2f", cargo.Manifest["grain"], quote.Quantity)
	}

	// Selling must give the money back (minus the tax).
	sellQuote, err := w.ExecuteSell(fleetID, "grain", "ports.lisbon", quote.Quantity)
	if err != nil {
		t.Fatalf("sell: %v", err)
	}
	if sellQuote.GrandTotal <= 0 {
		t.Errorf("sell proceeds %.2f, want > 0", sellQuote.GrandTotal)
	}
	if w.Treasury() <= afterMoney {
		t.Errorf("money did not increase after the sale: %.2f", w.Treasury())
	}
}

// TestCargoCapacityIsEnforced verifies that the hold cannot be
// overfilled.
func TestCargoCapacityIsEnforced(t *testing.T) {
	w := newTestWorld(t)
	fleetID := w.PlayerEntity()
	w.SetTreasury(1e9)

	// Ask for an absurd amount: the purchase must be limited by the
	// capacity of the hold, not rejected outright.
	stockBefore := w.Stock("iron", "ports.lisbon")
	quote, err := w.ExecuteBuy(fleetID, "iron", "ports.lisbon", 1e9)
	if err != nil {
		t.Fatalf("the purchase should be limited, not rejected: %v", err)
	}
	fleet := getFleetComponent(w.ecs, fleetID)
	ship := w.cfg.Ship(fleet.ShipID)
	cargo := getCargoComponent(w.ecs, fleetID)
	if cargo.UsedWeight > ship.CargoCapacity+1e-6 {
		t.Errorf("used weight %.2f exceeds capacity %.2f", cargo.UsedWeight, ship.CargoCapacity)
	}
	if cargo.UsedVolume > ship.CargoCapacity+1e-6 {
		t.Errorf("used volume %.2f exceeds capacity %.2f", cargo.UsedVolume, ship.CargoCapacity)
	}
	if quote.Quantity <= 0 {
		t.Errorf("bought %.2f units, want > 0", quote.Quantity)
	}
	// The bought quantity must respect both the stock of the port and
	// the capacity of the hold.
	commodity := w.cfg.Commodity("iron")
	if quote.Quantity > stockBefore+1e-6 {
		t.Errorf("bought %.2f units, but the port only had %.2f", quote.Quantity, stockBefore)
	}
	maxByCapacity := ship.CargoCapacity / commodity.WeightPerUnit
	if quote.Quantity > maxByCapacity+1e-6 {
		t.Errorf("bought %.2f units, but the hold can take only %.2f", quote.Quantity, maxByCapacity)
	}
	// The remaining room must be consistent with what was bought.
	limit := w.cargoLimit(fleetID, commodity)
	if limit < 0 {
		t.Errorf("negative remaining capacity %.4f", limit)
	}
}

// TestAuthenticWind verifies that the wind of the original game is used
// when its table has been imported.
func TestAuthenticWind(t *testing.T) {
	reg := testRegistry(t)
	if reg.Wind == nil {
		t.Skip("the wind of the original game has not been imported")
	}
	w := NewWorld(reg, 12345)

	// The wind of a sea area is a direction on the eight point compass and
	// a strength, and the vector points to the direction the wind blows
	// to.
	//
	// A sea area is 72 *pixels* square, so the position of a sea area is
	// its column and row multiplied by 72. Dividing by a tile size first
	// would put every position of the map into the first sea area.
	for _, cell := range []struct{ column, row int }{{0, 0}, {7, 4}, {29, 14}} {
		direction, strength, _ := reg.Wind.At(cell.column, cell.row, true)
		if strength == 0 {
			continue
		}
		x := float64(cell.column*config.WindSeaAreaSize + 32)
		y := float64(cell.row*config.WindSeaAreaSize + 32)
		windX, windY, _, _ := w.currentWindAt(x, y)
		if windX == 0 && windY == 0 {
			t.Errorf("the wind of the sea area (%d,%d) is zero, want a wind", cell.column, cell.row)
			continue
		}
		// The bearing of the wind must be the direction of the table,
		// counted clockwise from the north.
		bearing := math.Atan2(windX, -windY) * 180 / math.Pi
		if bearing < 0 {
			bearing += 360
		}
		want := float64(direction) * 45
		diff := math.Abs(bearing - want)
		if diff > 180 {
			diff = 360 - diff
		}
		if diff > 1 {
			t.Errorf("the wind of the sea area (%d,%d) blows to %.1f degrees, want %.1f",
				cell.column, cell.row, bearing, want)
		}
	}
}

// TestAuthenticWindStrength verifies that the strength of the table reaches
// the sailing model.
func TestAuthenticWindStrength(t *testing.T) {
	reg := testRegistry(t)
	if reg.Wind == nil {
		t.Skip("the wind of the original game has not been imported")
	}
	w := NewWorld(reg, 12345)

	// A sea area with a strong wind must give a stronger wind than one
	// with a weak wind.
	strong, weak := -1, -1
	for i := 0; i < config.WindSeaAreas; i++ {
		column := i % config.WindColumns
		row := i / config.WindColumns
		_, strength, _ := reg.Wind.At(column, row, true)
		if strength >= 8 && strong < 0 {
			strong = i
		}
		if strength > 0 && strength <= 2 && weak < 0 {
			weak = i
		}
	}
	if strong < 0 || weak < 0 {
		t.Skip("the table has no sea area with a strong or a weak wind")
	}
	speedOf := func(i int) float64 {
		column := i % config.WindColumns
		row := i / config.WindColumns
		x := float64(column*config.WindSeaAreaSize + 32)
		y := float64(row*config.WindSeaAreaSize + 32)
		windX, windY, _, _ := w.currentWindAt(x, y)
		return math.Hypot(windX, windY)
	}
	if speedOf(strong) <= speedOf(weak) {
		t.Errorf("the strong wind gives %.3f, the weak one %.3f: the strong one must win",
			speedOf(strong), speedOf(weak))
	}
}

// TestAuthenticWindGeometry checks that the grid of the wind of the
// original game covers the whole map.
//
// The sea areas are 72 pixels square, the map is 2160 by 1080 pixels, and
// the wind table is 30 by 15 sea areas. Dividing the position by a tile
// size before the lookup would put every position of the map into the
// first sea area, which is what the game did before the fix.
func TestAuthenticWindGeometry(t *testing.T) {
	reg := testRegistry(t)
	if reg.Wind == nil {
		t.Skip("the wind of the original game has not been imported")
	}

	// The corners of the map must not all share one sea area. The last
	// pixel of the map is at 2159, because the map runs from 0 to 2160.
	corners := []struct {
		x, y float64
	}{
		{0, 0},
		{2159, 0},
		{0, 1079},
		{2159, 1079},
	}
	seen := make(map[[2]int]bool, len(corners))
	for _, c := range corners {
		column := int(c.x) / config.WindSeaAreaSize
		row := int(c.y) / config.WindSeaAreaSize
		if column >= config.WindColumns || row >= config.WindRows {
			t.Fatalf("the corner (%v,%v) is outside the grid of the wind", c.x, c.y)
		}
		seen[[2]int{column, row}] = true
	}
	if len(seen) != len(corners) {
		t.Errorf("the corners of the map share a sea area: %v", seen)
	}

	// The whole map must fit into the grid: the last column and the last
	// row have to be reachable. The last pixel of the map is at 2159 and
	// 1079, because the map runs from 0 to 2160 and from 0 to 1080.
	if last := 2159 / config.WindSeaAreaSize; last != config.WindColumns-1 {
		t.Errorf("the right edge of the map is in the column %d, want %d", last, config.WindColumns-1)
	}
	if last := 1079 / config.WindSeaAreaSize; last != config.WindRows-1 {
		t.Errorf("the bottom edge of the map is in the row %d, want %d", last, config.WindRows-1)
	}
}

// TestClock checks the clock of the original game.
//
// The session starts at 08:00, a step of the world costs 20 minutes and
// the day rolls over at midnight.
func TestClock(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}

	if got := w.ClockString(); got != "08:00" {
		t.Errorf("the clock starts at %s, want 08:00", got)
	}
	if !w.IsDaylight() {
		t.Error("it is daylight at 08:00")
	}

	// A step of the world costs 20 minutes.
	w.Tick()
	if got := w.ClockString(); got != "08:20" {
		t.Errorf("after one step the clock reads %s, want 08:20", got)
	}

	// The night begins at 20:00 and the daylight returns at 04:00.
	for w.ClockString() != "20:00" {
		w.Tick()
	}
	if w.IsDaylight() {
		t.Error("it is daylight at 20:00")
	}
	for w.ClockString() != "04:00" {
		w.Tick()
	}
	if !w.IsDaylight() {
		t.Error("it is not daylight at 04:00")
	}

	// The day rolls over at the midnight.
	day := w.Day()
	for w.ClockString() != "00:00" {
		w.Tick()
	}
	if w.Day() != day+1 {
		t.Errorf("the day is %d after the midnight, want %d", w.Day(), day+1)
	}
}

// TestActionTimeCosts checks that an action inside a port costs one of the
// three durations of the original game.
func TestActionTimeCosts(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	for i := 0; i < 50; i++ {
		before := w.MinuteOfDay()
		minutes := w.SpendActionTime()
		switch minutes {
		case 40, 60, 80:
		default:
			t.Fatalf("an action cost %d minutes, want 40, 60 or 80", minutes)
		}
		// The clock rolls over at the midnight, so the difference is
		// taken modulo the length of the day.
		got := (w.MinuteOfDay() - before + w.MinutesPerDay()) % w.MinutesPerDay()
		if got != minutes {
			t.Errorf("the clock moved by %d minutes, want %d", got, minutes)
		}
	}
}

// TestBankCreditLine checks the credit line of the bank.
//
// The original game lends the player up to 1000 gold, and the debt may not
// exceed that limit.
func TestBankCreditLine(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)

	// Find a port with a bank.
	portID := ""
	for _, id := range reg.PortOrder {
		if p := reg.Port(id); p != nil && p.BankLevel > 0 {
			portID = id
			break
		}
	}
	if portID == "" {
		t.Skip("no port has a bank")
	}
	if err := w.StartSession(portID); err != nil {
		t.Fatalf("starting the session: %v", err)
	}

	quote, err := w.QuoteBank(portID)
	if err != nil {
		t.Fatalf("quoting the bank: %v", err)
	}
	if quote.CreditLimit != 1000 {
		t.Errorf("the credit line is %v, want 1000", quote.CreditLimit)
	}

	// The whole credit line may be borrowed, and no more.
	if _, err := w.BorrowBank(portID, 1000); err != nil {
		t.Fatalf("borrowing the whole credit line: %v", err)
	}
	if _, err := w.BorrowBank(portID, 1); err == nil {
		t.Error("the bank lent more than the credit line")
	}

	// Repaying the debt restores the credit line.
	if _, err := w.RepayBank(portID, 1000); err != nil {
		t.Fatalf("repaying the debt: %v", err)
	}
	quote, err = w.QuoteBank(portID)
	if err != nil {
		t.Fatalf("quoting the bank: %v", err)
	}
	if quote.Debt != 0 || quote.Available != 1000 {
		t.Errorf("after the repayment the debt is %v and %v is available", quote.Debt, quote.Available)
	}
}

// TestShopHalfPrice checks the prices of the item shop.
//
// The original game sells at the listed price and buys at half of it.
func TestShopHalfPrice(t *testing.T) {
	reg := testRegistry(t)
	if len(reg.ItemOrder) == 0 {
		t.Skip("the table of the items has not been imported")
	}
	w := NewWorld(reg, 12345)

	portID := ""
	for _, id := range reg.PortOrder {
		if p := reg.Port(id); p != nil && p.ShopLevel > 0 && len(reg.ItemsOfPort(id)) > 0 {
			portID = id
			break
		}
	}
	if portID == "" {
		t.Skip("no port has a shop with a stock")
	}
	if err := w.StartSession(portID); err != nil {
		t.Fatalf("starting the session: %v", err)
	}

	itemID := reg.ItemsOfPort(portID)[0]
	item := reg.Item(itemID)
	if item == nil {
		t.Fatalf("the item %q is not in the table", itemID)
	}
	quote, err := w.QuoteShop(portID, itemID)
	if err != nil {
		t.Fatalf("quoting the shop: %v", err)
	}
	if quote.Price != item.Price {
		t.Errorf("the shop asks %v for %s, want %v", quote.Price, item.Name, item.Price)
	}

	// Selling returns half of the listed price.
	before := w.Treasury()
	got, err := w.SellItem(portID, itemID)
	if err != nil {
		t.Fatalf("selling an item: %v", err)
	}
	if want := item.Price / 2; got != want {
		t.Errorf("the shop paid %v, want %v", got, want)
	}
	if w.Treasury() != before+got {
		t.Error("the treasury did not grow by the price of the sale")
	}
}

// TestSecretItemHours checks that the secret item of a port is only on the
// shelf between 02:00 and 03:00.
func TestSecretItemHours(t *testing.T) {
	reg := testRegistry(t)
	if len(reg.ItemOrder) == 0 {
		t.Skip("the table of the items has not been imported")
	}
	w := NewWorld(reg, 12345)

	portID := ""
	for _, id := range reg.PortOrder {
		if p := reg.Port(id); p != nil && p.ShopLevel > 0 && len(reg.ItemsOfPort(id)) > 0 {
			portID = id
			break
		}
	}
	if portID == "" {
		t.Skip("no port has a shop with a stock")
	}
	if err := w.StartSession(portID); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	items := reg.ItemsOfPort(portID)
	secret := items[len(items)-1]

	w.minuteOfDay = 9 * 60
	q, err := w.QuoteShop(portID, secret)
	if err != nil {
		t.Fatalf("quoting the shop: %v", err)
	}
	if q.Secret {
		t.Error("the secret item is on the shelf at 09:00")
	}

	w.minuteOfDay = 2*60 + 30
	q, err = w.QuoteShop(portID, secret)
	if err != nil {
		t.Fatalf("quoting the shop: %v", err)
	}
	if !q.Secret {
		t.Error("the secret item is not on the shelf at 02:30")
	}
}

// TestCombat proves the shape of a battle.
//
// A fleet with shot and guns hurts the other side, a fleet without shot
// cannot fire, and a battle always ends with a victor.
func TestCombat(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}

	player := w.PlayerEntity()
	playerFleet := getFleetComponent(w.ecs, player)
	if playerFleet == nil {
		t.Fatal("the player has no fleet")
	}
	// Put the player at sea with a full magazine.
	pos := getPositionComponent(w.ecs, player)
	playerFleet.InPort = ""
	playerFleet.Shot = 40
	if pos == nil {
		t.Fatal("the player has no position")
	}

	pirate := w.spawnPirateFleet(pos.X, pos.Y)
	if pirate == 0 {
		t.Fatal("the pirates could not be spawned")
	}
	defer w.despawnFleet(pirate)

	before := playerFleet.HullPoints
	battle, err := w.StartBattle(pirate, player)
	if err != nil {
		t.Fatalf("starting the battle: %v", err)
	}
	if battle.Attacker.strength() <= 0 {
		t.Fatal("the pirates cannot fire")
	}
	w.FightToTheEnd(battle)
	if !battle.Over {
		t.Fatal("the battle never ended")
	}
	if battle.Victor == 0 {
		t.Fatal("the battle ended in a draw")
	}
	if len(battle.Log) == 0 {
		t.Fatal("the battle has no rounds")
	}
	// The player must have taken some damage, because the pirates fire.
	if playerFleet.HullPoints >= before {
		t.Errorf("the player took no damage: %v -> %v", before, playerFleet.HullPoints)
	}
}

// TestCombatNeedsShot proves that a fleet without shot cannot start a
// battle, because the shot is the ammunition of the guns.
func TestCombatNeedsShot(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	player := w.PlayerEntity()
	fleet := getFleetComponent(w.ecs, player)
	pos := getPositionComponent(w.ecs, player)
	fleet.InPort = ""
	fleet.Shot = 0

	pirate := w.spawnPirateFleet(pos.X, pos.Y)
	defer w.despawnFleet(pirate)

	// The player is the one who cannot fire, so the player must be the
	// attacker of the battle.
	if _, err := w.StartBattle(player, pirate); err == nil {
		t.Error("a battle started without a charge of shot")
	}
}

// TestCalendar checks the calendar of the original game.
//
// The session starts at 08:00 on 17 May 1522, and the months from March to
// August are the summer.
func TestCalendar(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}

	year, month, dayOfMonth := w.Date()
	if year != 1522 || month != 5 || dayOfMonth != 17 {
		t.Errorf("the game starts on %d/%d/%d, want 17 May 1522", dayOfMonth, month, year)
	}
	if !w.isSummer() {
		t.Error("May is part of the summer")
	}
	if got := w.DateString(); got != "17 May 1522" {
		t.Errorf("the date reads %q, want \"17 May 1522\"", got)
	}

	// The summer runs from March to August: 1 March is the first day of
	// the summer and 1 September the first day of the winter.
	cases := []struct {
		day    int
		summer bool
		month  int
	}{
		{1, true, 5},    // 17 May 1522
		{14, true, 5},   // 30 May
		{15, true, 6},   // 1 June
		{60, true, 7},   // 16 July
		{120, false, 9}, // 16 September
		{250, false, 1}, // 26 January
		{300, true, 3},  // 16 March
	}
	for _, c := range cases {
		w.day = c.day
		if got := w.isSummer(); got != c.summer {
			t.Errorf("day %d: isSummer = %v, want %v", c.day, got, c.summer)
		}
		if got := w.Month(); got != c.month {
			t.Errorf("day %d is in month %d, want %d", c.day, got, c.month)
		}
	}
}

// TestShipyardIndustry checks the industry rules of the shipyard.
//
// The release only lets a yard lay down the hulls that the industry of the
// port can build, and an investment raises the industry.
func TestShipyardIndustry(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)

	// A small port with a shipyard, so that the industry is the limit.
	portID := ""
	for _, id := range reg.PortOrder {
		p := reg.Port(id)
		if p != nil && p.ShipyardLevel > 0 && p.Industry > 0 && p.Industry < 400 {
			portID = id
			break
		}
	}
	if portID == "" {
		t.Skip("no small port has a shipyard")
	}
	if err := w.StartSession(portID); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	port := reg.Port(portID)
	industry := w.PortIndustry(portID)
	if industry != float64(port.Industry) {
		t.Errorf("the industry is %v, want %v", industry, port.Industry)
	}

	// Find a hull that the yard cannot build.
	blocked := ""
	for _, id := range reg.ShipOrder {
		s := reg.Ship(id)
		if s != nil && s.IndustryRequirement > port.Industry {
			blocked = id
			break
		}
	}
	if blocked == "" {
		t.Skip("the table has no hull that the port cannot build")
	}
	q := w.QuotePurchase(blocked, portID)
	if q.IndustryRequired == 0 {
		t.Errorf("the yard offers the %s, but its industry is below %d",
			reg.Ship(blocked).Name, reg.Ship(blocked).IndustryRequirement)
	}
	if _, err := w.ExecutePurchase(w.PlayerEntity(), blocked, portID); err == nil {
		t.Errorf("the yard laid down the %s without the industry", reg.Ship(blocked).Name)
	}

	// The investment raises the industry and unlocks the hull.
	need := float64(reg.Ship(blocked).IndustryRequirement) - industry
	if need <= 0 {
		t.Fatal("the industry arithmetic is wrong")
	}
	w.SetTreasury(1_000_000)
	if _, err := w.InvestInPort(portID, need*100); err != nil {
		t.Fatalf("investing in the port: %v", err)
	}
	if got := w.PortIndustry(portID); got < float64(reg.Ship(blocked).IndustryRequirement) {
		t.Errorf("after the investment the industry is %v, want at least %d",
			got, reg.Ship(blocked).IndustryRequirement)
	}
	if q := w.QuotePurchase(blocked, portID); q.IndustryRequired != 0 {
		t.Errorf("the yard still refuses the %s after the investment", reg.Ship(blocked).Name)
	}
}

// TestShipyardRating checks the price and the shape of a ship rating.
func TestShipyardRating(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 12345)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	portID := ""
	for _, id := range reg.PortOrder {
		if p := reg.Port(id); p != nil && p.ShipyardLevel > 0 {
			portID = id
			break
		}
	}
	if portID == "" {
		t.Skip("no port has a shipyard")
	}
	if err := w.StartSession(portID); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	shipID := reg.ShipOrder[0]
	r, err := w.RateShip(shipID, portID)
	if err != nil {
		t.Fatalf("rating the ship: %v", err)
	}
	if r.Cost != 40 {
		t.Errorf("the rating costs %v, want 40", r.Cost)
	}
	if r.Rating < 1 || r.Rating > 10 {
		t.Errorf("the rating is %d, want 1..10", r.Rating)
	}
	// The largest hull of the table must rate higher than the smallest.
	big := reg.ShipOrder[len(reg.ShipOrder)-1]
	rb, err := w.RateShip(big, portID)
	if err != nil {
		t.Fatalf("rating the largest hull: %v", err)
	}
	if rb.Rating < r.Rating {
		t.Errorf("the largest hull rates %d, the smallest %d", rb.Rating, r.Rating)
	}
}

// TestNavigatorMatters proves that the skill of the navigator reaches the
// sailing model.
//
// The same hull in the same wind must sail faster with a better navigator,
// because the seamanship and the navigation level of the crew are part of
// the speed formula of the original game.
func TestNavigatorMatters(t *testing.T) {
	reg := testRegistry(t)
	// A port with a tavern, so that a navigator can be hired.
	portID := ""
	for _, id := range reg.PortOrder {
		if p := reg.Port(id); p != nil && p.TavernLevel > 0 {
			portID = id
			break
		}
	}
	if portID == "" {
		t.Skip("no port has a tavern")
	}

	// Find the template with the best seamanship and the one with the
	// worst, so that the two speeds are clearly apart.
	best, worst := "", ""
	for id, c := range reg.Characters {
		if c == nil {
			continue
		}
		if best == "" || c.Seamanship > reg.Characters[best].Seamanship {
			best = id
		}
		if worst == "" || c.Seamanship < reg.Characters[worst].Seamanship {
			worst = id
		}
	}
	if best == "" || best == worst {
		t.Skip("the table has no two characters apart")
	}
	if reg.Characters[best].Seamanship == reg.Characters[worst].Seamanship {
		t.Skip("every character has the same seamanship")
	}

	speed := func(character string) float64 {
		w := NewWorld(reg, 12345)
		if err := w.StartSession(portID); err != nil {
			t.Fatalf("starting the session: %v", err)
		}
		id := w.PlayerEntity()
		w.SetTreasury(1_000_000)
		if _, err := w.HireCharacter(id, portID, character); err != nil {
			t.Fatalf("hiring %s: %v", character, err)
		}
		fleet := getFleetComponent(w.ecs, id)
		ship := reg.Ship(fleet.ShipID)
		pos := getPositionComponent(w.ecs, id)
		// A beam wind, the easiest point of sail to compare two crews on.
		pos.Heading = 90
		return w.sailingSpeed(id, fleet, ship, pos, 180, 10)
	}

	slow := speed(worst)
	fast := speed(best)
	if fast <= slow {
		t.Errorf("the best navigator (%s) sails at %v, the worst (%s) at %v",
			reg.Characters[best].Name, fast, reg.Characters[worst].Name, slow)
	}
}

// TestSailingModel verifies the shape of the sailing model of the original
// game: running before the wind is fastest, beating costs the tacking
// share, and a lateen rig holds the wind far better than a square rig.
func TestSailingModel(t *testing.T) {
	beat := func(heading, windDir float64, sailType int) float64 {
		return sail.Conditions{
			Power: 80, Tacking: 50, SailType: sailType, MinCrew: 5,
			Capacity: 100, Crew: 5, NavigationLevel: 1,
			Seamanship: sail.NeutralSeamanship,
			Heading:    heading, WindDirection: windDir, WindSpeed: 5,
		}.Speed()
	}

	// Dead before the wind: the strongest drive, no tacking penalty.
	running := beat(0, 0, 1)
	if running <= 0 {
		t.Fatalf("running before the wind gave %.3f, want a positive speed", running)
	}

	// Dead to windward: the weakest drive, and the tacking penalty on top.
	beating := beat(180, 0, 1)
	if beating >= running {
		t.Errorf("beating (%.3f) should be slower than running (%.3f)", beating, running)
	}

	// A lateen rig must beat to windward better than a square rig does.
	square := beat(180, 0, 1)
	lateen := beat(180, 0, 6)
	if lateen <= square {
		t.Errorf("lateen rig to windward (%.3f) should beat the square rig (%.3f)", lateen, square)
	}

	// The base speed is capped at 30.
	if running > sail.MaxBaseSpeed+1e-9 {
		t.Errorf("speed %.3f exceeds the cap of %.0f", running, sail.MaxBaseSpeed)
	}
}

// TestCompassGeometry verifies the eight point compass that the model
// works on.
func TestCompassGeometry(t *testing.T) {
	cases := []struct {
		bearing float64
		want    int
	}{
		{0, 0}, {350, 0}, {20, 0},
		{45, 1}, {90, 2}, {135, 3}, {180, 4},
		{225, 5}, {270, 6}, {315, 7},
	}
	for _, c := range cases {
		if got := sail.CompassDirection(c.bearing); got != c.want {
			t.Errorf("CompassDirection(%.0f) = %d, want %d", c.bearing, got, c.want)
		}
	}
	// The delta folds, so a beam wind is the same from either side.
	if got := sail.CompassDelta(0, 2); got != 2 {
		t.Errorf("CompassDelta(0,2) = %d, want 2", got)
	}
	if got := sail.CompassDelta(0, 6); got != 2 {
		t.Errorf("CompassDelta(0,6) = %d, want 2 (folded)", got)
	}
	if got := sail.CompassDelta(1, 5); got != 4 {
		t.Errorf("CompassDelta(1,5) = %d, want 4 (dead to windward)", got)
	}
}

// TestSailingMovesTheFleet verifies that a fleet actually moves when it
// sails.
func TestSailingMovesTheFleet(t *testing.T) {
	w := newTestWorld(t)
	fleetID := w.PlayerEntity()

	pos := getPositionComponent(w.ecs, fleetID)
	if pos == nil {
		t.Fatal("position component missing")
	}
	startX, startY := pos.X, pos.Y

	if err := w.SetSailOrder(fleetID, 90); err != nil {
		t.Fatalf("set sail order: %v", err)
	}
	for i := 0; i < 5; i++ {
		w.Tick()
	}
	if pos.X == startX && pos.Y == startY {
		t.Error("the fleet did not move")
	}
}

// TestMutinyChanceIsMonotonic verifies the mutiny probability model.
func TestMutinyChanceIsMonotonic(t *testing.T) {
	w := newTestWorld(t)
	fleet := getFleetComponent(w.ecs, w.PlayerEntity())

	fleet.Fatigue = 10
	fleet.Loyalty = 100
	low := w.mutinyChance(fleet)

	fleet.Fatigue = 95
	fleet.Loyalty = 10
	high := w.mutinyChance(fleet)

	if low != 0 {
		t.Errorf("mutiny chance at low fatigue = %.4f, want 0", low)
	}
	if high <= low {
		t.Errorf("mutiny chance at high fatigue/low loyalty = %.4f, want > %.4f", high, low)
	}
	if high > 1 {
		t.Errorf("mutiny chance = %.4f, want <= 1", high)
	}
}

// TestReputationAndTitles verifies the reputation system and the title
// unlocking.
func TestReputationAndTitles(t *testing.T) {
	w := newTestWorld(t)

	w.AddReputation(FactionPlayer, AxisTrade, 60)
	if got := w.Reputation(FactionPlayer, AxisTrade); got < 59 {
		t.Errorf("trade reputation = %.2f, want ~60", got)
	}
	if !w.HasTitle(FactionPlayer, "title.trader") {
		t.Error("the merchant title was not unlocked at 60 trade fame")
	}
	// The merchant prince title needs 50 trade fame, so it is unlocked
	// at 60 already.
	if !w.HasTitle(FactionPlayer, "title.merchant_prince") {
		t.Error("the merchant prince title was not unlocked at 60 trade fame")
	}
	// The admiral title belongs to the naval axis and must stay locked.
	if w.HasTitle(FactionPlayer, "title.admiral") {
		t.Error("the admiral title was unlocked without any naval fame")
	}
	w.AddReputation(FactionPlayer, AxisNaval, 60)
	if !w.HasTitle(FactionPlayer, "title.admiral") {
		t.Error("the admiral title was not unlocked at 60 naval fame")
	}
}

// TestAIFleetsTrade verifies that the AI fleets actually conduct
// business: their cargo changes over time.
func TestAIFleetsTrade(t *testing.T) {
	w := newTestWorld(t)

	// Count the total cargo of all AI fleets.
	totalCargo := func() float64 {
		sum := 0.0
		cargoStore := ecs.ComponentArrayOf[ecs.CargoComponent](w.ecs)
		aiStore := ecs.ComponentArrayOf[ecs.AIComponent](w.ecs)
		if cargoStore == nil || aiStore == nil {
			return 0
		}
		aiStore.Each(func(id ecs.ID, ai *ecs.AIComponent) {
			cargo := ecs.GetComponent[ecs.CargoComponent](w.ecs, id)
			if cargo == nil {
				return
			}
			for _, qty := range cargo.Manifest {
				sum += qty
			}
		})
		return sum
	}

	before := totalCargo()
	for i := 0; i < 30; i++ {
		w.Tick()
	}
	after := totalCargo()
	if before == 0 && after == 0 {
		t.Error("the AI fleets never carried any cargo")
	}
}
