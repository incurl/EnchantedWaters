package world

import (
	"fmt"
	"math"

	"github.com/peter/enchantedwaters/internal/ecs"
)

// This file implements the port facilities: the shipyard, the tavern, the
// governor's mansion, the church and the inn.

// The pricing constants of the port facilities.
//
// They are structural constants of the rules, not balance parameters:
// the balance itself (the prices of the goods, the wages, the upkeep) lives
// in the configuration tables.
const (
	// tavernDiscountPerLevel is the share of the hiring cost that every
	// tavern level removes.
	tavernDiscountPerLevel = 0.1
	// innCostFactor is the share of the starting money that a sailor
	// costs per night in an inn.
	innCostFactor = 0.001
)

// RepairQuote describes the cost of repairing a hull.
type RepairQuote struct {
	// MissingPoints is the number of hull points to restore.
	MissingPoints float64
	// Cost is the total repair cost.
	Cost float64
	// Days is how long the repair takes.
	Days int
	// Affordable reports whether the player can pay.
	Affordable bool
}

// QuoteRepair computes the repair cost of a fleet at a shipyard.
//
// cost = missingHullPoints * RepairCostPerHP
//
// The repair speed (hull points restored per day) comes from the global
// parameters table.
func (w *World) QuoteRepair(fleetID ecs.ID, portID string) RepairQuote {
	var q RepairQuote
	fleet := getFleetComponent(w.ecs, fleetID)
	if fleet == nil {
		return q
	}
	ship := w.cfg.Ship(fleet.ShipID)
	port := w.cfg.Port(portID)
	if ship == nil || port == nil {
		return q
	}
	q.MissingPoints = ship.HullPoints - fleet.HullPoints
	if q.MissingPoints <= 0 {
		return q
	}
	q.Cost = q.MissingPoints * ship.RepairCostPerHP
	q.Days = int(math.Ceil(q.MissingPoints / math.Max(1, w.cfg.Params.ShipyardRepairSpeed)))
	q.Affordable = w.treasury >= q.Cost
	return q
}

// ExecuteRepair repairs a fleet's hull at a shipyard.
func (w *World) ExecuteRepair(fleetID ecs.ID, portID string) (RepairQuote, error) {
	q := w.QuoteRepair(fleetID, portID)
	if q.MissingPoints <= 0 {
		return q, fmt.Errorf("the hull is already sound")
	}
	if !q.Affordable {
		return q, fmt.Errorf("not enough gold: %.0f needed", q.Cost)
	}
	fleet := getFleetComponent(w.ecs, fleetID)
	ship := w.cfg.Ship(fleet.ShipID)
	if fleet == nil || ship == nil {
		return q, fmt.Errorf("unknown fleet")
	}
	w.treasury -= q.Cost
	fleet.HullPoints = ship.HullPoints
	w.Log("repaired %s for %.0f gold", fleet.Name, q.Cost)
	return q, nil
}

// PurchaseQuote describes the cost of buying a new ship.
type PurchaseQuote struct {
	// ShipID is the ship class being bought.
	ShipID string
	// Cost is the purchase price.
	Cost float64
	// TradeIn is the credit granted for the old ship.
	TradeIn float64
	// Affordable reports whether the player can pay.
	Affordable bool
	// IndustryRequired is the industry the yard needs to build the hull.
	// It is zero when the port can build it.
	IndustryRequired int
}

// QuotePurchase computes the price of a ship at a shipyard.
//
// The discount of the port comes from the table: a larger port grants a
// larger discount. A port without the column grants no discount.
//
// The shipyard of the original game only lays down the hulls that the
// industry of the port can build: every hull has an industry requirement
// and a port whose industry is below it cannot offer the hull at all.
func (w *World) QuotePurchase(shipID, portID string) PurchaseQuote {
	q := PurchaseQuote{ShipID: shipID}
	ship := w.cfg.Ship(shipID)
	port := w.cfg.Port(portID)
	if ship == nil || port == nil {
		return q
	}
	discount := port.ShipDiscount
	if discount <= 0 {
		discount = 1
	}
	q.Cost = ship.Price * discount
	q.Affordable = w.treasury >= q.Cost
	// The industry of the port decides which hulls the yard can build. The
	// industry includes what the player has invested in the port.
	if industry := w.PortIndustry(portID); industry > 0 && ship.IndustryRequirement > int(industry) {
		q.Affordable = false
		q.IndustryRequired = ship.IndustryRequirement
	}
	return q
}

// ExecutePurchase buys a new ship at a shipyard.
//
// The old ship is traded in for half of its price, mirroring the original
// game's "sell and buy" flow.
func (w *World) ExecutePurchase(fleetID ecs.ID, shipID, portID string) (PurchaseQuote, error) {
	q := w.QuotePurchase(shipID, portID)
	if q.IndustryRequired > 0 {
		return q, fmt.Errorf("the yard of this port cannot build the %s: it needs an industry of %d",
			w.cfg.Ship(shipID).Name, q.IndustryRequired)
	}
	if !q.Affordable {
		return q, fmt.Errorf("not enough gold")
	}
	fleet := getFleetComponent(w.ecs, fleetID)
	newShip := w.cfg.Ship(shipID)
	if fleet == nil || newShip == nil {
		return q, fmt.Errorf("unknown ship")
	}
	oldShip := w.cfg.Ship(fleet.ShipID)

	// Trade in the old ship.
	if oldShip != nil {
		q.TradeIn = oldShip.Price * 0.5
	}
	w.treasury -= q.Cost
	w.treasury += q.TradeIn

	fleet.ShipID = shipID
	fleet.HullPoints = newShip.HullPoints
	if newShip.MaxSailors > fleet.Sailors {
		fleet.Sailors = newShip.MaxSailors
	}
	w.Log("bought a %s for %.0f gold (trade-in %.0f)", newShip.Name, q.Cost, q.TradeIn)
	return q, nil
}

// SellShip sells the hull of a fleet at a shipyard.
//
// The original game buys any hull back at half of its price, and the ship
// of the player is replaced by the smallest hull of the table so that the
// fleet is never left without a ship.
func (w *World) SellShip(fleetID ecs.ID, portID string) (float64, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	if fleet == nil || port == nil {
		return 0, fmt.Errorf("unknown fleet or port")
	}
	if port.ShipyardLevel <= 0 {
		return 0, fmt.Errorf("%s has no shipyard", port.Name)
	}
	if len(w.cfg.ShipOrder) <= 1 {
		return 0, fmt.Errorf("there is no other hull to sail")
	}
	oldShip := w.cfg.Ship(fleet.ShipID)
	if oldShip == nil {
		return 0, fmt.Errorf("unknown ship")
	}
	// The player has to end up with a hull, so the smallest one takes over.
	smallest := w.firstShipID()
	replacement := w.cfg.Ship(smallest)
	if replacement == nil || smallest == fleet.ShipID {
		return 0, fmt.Errorf("the ship of the fleet cannot be sold")
	}
	price := oldShip.Price * 0.5
	w.treasury += price
	fleet.ShipID = smallest
	fleet.HullPoints = replacement.HullPoints
	if fleet.Sailors > replacement.MaxSailors {
		fleet.Sailors = replacement.MaxSailors
	}
	w.Log("sold the %s for %.0f gold", oldShip.Name, price)
	return price, nil
}

// shipRatingCost is what a rating of a hull costs at a shipyard.
//
// The original game charges 40 gold for a rating.
const shipRatingCost = 40

// ShipRating is the assessment that the shipyard makes of a hull.
type ShipRating struct {
	// ShipID is the hull class.
	ShipID string
	// Name is the name of the class.
	Name string
	// Hull is the durability.
	Hull float64
	// Guns is the number of gun ports.
	Guns int
	// Crew is the crew capacity.
	Crew int
	// Hold is the cargo capacity.
	Hold float64
	// Power is the propulsion of the hull.
	Power int
	// Rating is the overall rating of the hull, from one to ten.
	Rating int
	// Cost is the price of the rating.
	Cost float64
}

// RateShip assesses a hull at a shipyard.
//
// The original game charges 40 gold for a rating and shows the qualities of
// the hull; the rating here is a single number from one to ten so that the
// player can compare two hulls at a glance.
func (w *World) RateShip(shipID, portID string) (ShipRating, error) {
	ship := w.cfg.Ship(shipID)
	port := w.cfg.Port(portID)
	if ship == nil || port == nil {
		return ShipRating{}, fmt.Errorf("unknown ship or port")
	}
	if port.ShipyardLevel <= 0 {
		return ShipRating{}, fmt.Errorf("%s has no shipyard", port.Name)
	}
	r := ShipRating{
		ShipID: shipID,
		Name:   ship.Name,
		Hull:   ship.HullPoints,
		Guns:   ship.MaxGuns,
		Crew:   ship.MaxSailors,
		Hold:   ship.CargoCapacity,
		Power:  ship.Power,
		Cost:   shipRatingCost,
	}
	// The rating weighs the qualities of the hull against the largest
	// hull of the table, so that the number is comparable across classes.
	bestHull, bestGuns, bestCrew, bestHold, bestPower := 1.0, 1, 1, 1.0, 1
	for _, id := range w.cfg.ShipOrder {
		s := w.cfg.Ship(id)
		if s == nil {
			continue
		}
		if s.HullPoints > bestHull {
			bestHull = s.HullPoints
		}
		if s.MaxGuns > bestGuns {
			bestGuns = s.MaxGuns
		}
		if s.MaxSailors > bestCrew {
			bestCrew = s.MaxSailors
		}
		if s.CargoCapacity > bestHold {
			bestHold = s.CargoCapacity
		}
		if s.Power > bestPower {
			bestPower = s.Power
		}
	}
	score := 0.3*ship.HullPoints/bestHull +
		0.2*float64(ship.MaxGuns)/float64(bestGuns) +
		0.2*float64(ship.MaxSailors)/float64(bestCrew) +
		0.2*ship.CargoCapacity/bestHold +
		0.1*float64(ship.Power)/float64(bestPower)
	r.Rating = int(math.Round(1 + score*9))
	if r.Rating < 1 {
		r.Rating = 1
	}
	if r.Rating > 10 {
		r.Rating = 10
	}
	return r, nil
}

// BuyShipRating pays for the rating of a hull.
func (w *World) BuyShipRating(shipID, portID string) (ShipRating, error) {
	r, err := w.RateShip(shipID, portID)
	if err != nil {
		return r, err
	}
	if w.treasury < r.Cost {
		return r, fmt.Errorf("not enough gold: %.0f needed", r.Cost)
	}
	w.treasury -= r.Cost
	w.Log("the shipyard rated the %s at %d of 10", r.Name, r.Rating)
	return r, nil
}

// InvestInPort invests money in the industry of a port.
//
// The original game lets a player invest in a port, and the investment
// raises the economy and the industry of the place. The industry is what
// the shipyard of the port can build with, so an investment is how a player
// unlocks a larger hull without sailing to a capital.
//
// The investment is part of the dynamic state: it is stored per port and
// it is written into the save file.
func (w *World) InvestInPort(portID string, amount float64) (float64, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return 0, fmt.Errorf("unknown port")
	}
	if port.SupplyPort {
		return 0, fmt.Errorf("%s is an anchorage and takes no investment", port.Name)
	}
	if amount <= 0 {
		return 0, fmt.Errorf("the investment must be positive")
	}
	if w.treasury < amount {
		return 0, fmt.Errorf("not enough gold: %.0f needed", amount)
	}
	pd := w.portState(portID)
	if pd == nil {
		return 0, fmt.Errorf("the port has no state")
	}
	// Every hundred gold of investment is one point of industry.
	gain := amount / 100
	w.treasury -= amount
	pd.mu.Lock()
	pd.industryBonus += gain
	total := float64(port.Industry) + pd.industryBonus
	pd.mu.Unlock()
	w.Log("invested %.0f gold in %s: its industry is now %.0f", amount, port.Name, total)
	return gain, nil
}

// PortIndustry returns the current industry of a port.
//
// The value is the industry of the table plus what the player has invested
// in the port.
func (w *World) PortIndustry(portID string) float64 {
	port := w.cfg.Port(portID)
	if port == nil {
		return 0
	}
	pd := w.portState(portID)
	if pd == nil {
		return float64(port.Industry)
	}
	pd.mu.Lock()
	bonus := pd.industryBonus
	pd.mu.Unlock()
	return float64(port.Industry) + bonus
}

// HireCharacter hires a named character at a tavern.
//
// A character is not a berth in the crew but an officer: the fleet keeps
// the best navigation level and the best seamanship of anybody it hired,
// and the sailing model reads those two stats. The character is paid the
// hiring fee of the table, reduced by the tavern of the port.
func (w *World) HireCharacter(fleetID ecs.ID, portID, characterID string) (float64, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	tmpl := w.cfg.Characters[characterID]
	if fleet == nil || port == nil || tmpl == nil {
		return 0, fmt.Errorf("unknown character")
	}
	if port.TavernLevel <= 0 {
		return 0, fmt.Errorf("%s has no tavern to hire in", port.Name)
	}
	cost := tmpl.HiringCost * (1 - tavernDiscountPerLevel*float64(port.TavernLevel))
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost
	if tmpl.NavigationLevel > fleet.NavigationLevel {
		fleet.NavigationLevel = tmpl.NavigationLevel
	}
	if tmpl.Seamanship > fleet.Seamanship {
		fleet.Seamanship = tmpl.Seamanship
	}
	w.Log("hired %s as an officer for %.0f gold", tmpl.Name, cost)
	return cost, nil
}

// Navigator returns the navigation level and the seamanship of the fleet.
func (w *World) Navigator(fleetID ecs.ID) (float64, float64) {
	fleet := getFleetComponent(w.ecs, fleetID)
	if fleet == nil {
		return 0, 0
	}
	return fleet.NavigationLevel, fleet.Seamanship
}

// RecruitSailor hires a sailor at a tavern.
// The hiring cost is reduced by the tavern level of the port.
func (w *World) RecruitSailor(fleetID ecs.ID, portID string, templateID string) (int, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	tmpl := w.cfg.Characters[templateID]
	if fleet == nil || port == nil || tmpl == nil {
		return 0, fmt.Errorf("unknown recruit")
	}
	if port.TavernLevel <= 0 {
		return 0, fmt.Errorf("%s has no tavern to hire in", port.Name)
	}
	ship := w.cfg.Ship(fleet.ShipID)
	if ship == nil {
		return 0, fmt.Errorf("unknown ship")
	}
	if fleet.Sailors >= ship.MaxSailors {
		return 0, fmt.Errorf("the crew is already at full strength")
	}

	discount := 1 - tavernDiscountPerLevel*float64(port.TavernLevel)
	cost := tmpl.HiringCost * discount
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost
	fleet.Sailors++
	// A named character brings their own skill aboard: the fleet keeps the
	// best navigation level and the best seamanship of anybody it hired,
	// and the sailing model reads them.
	if tmpl.NavigationLevel > fleet.NavigationLevel {
		fleet.NavigationLevel = tmpl.NavigationLevel
	}
	if tmpl.Seamanship > fleet.Seamanship {
		fleet.Seamanship = tmpl.Seamanship
	}
	return fleet.Sailors, nil
}

// FireSailor dismisses a sailor.
func (w *World) FireSailor(fleetID ecs.ID, portID string) (int, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	if fleet == nil {
		return 0, fmt.Errorf("unknown fleet")
	}
	if fleet.Sailors <= 1 {
		return 0, fmt.Errorf("cannot dismiss the last sailor")
	}
	fleet.Sailors--
	return fleet.Sailors, nil
}

// BuyFood provisions the hold with food and water.
//
// The price per ton follows the local market price of the food and water
// commodities, plus the port's tax. The consumables share the hold
// capacity with the cargo.
func (w *World) BuyFood(fleetID ecs.ID, portID string, food, water float64) (float64, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	if fleet == nil || port == nil {
		return 0, fmt.Errorf("unknown port")
	}
	ship := w.cfg.Ship(fleet.ShipID)
	if ship == nil {
		return 0, fmt.Errorf("unknown ship")
	}

	used := fleet.Food + fleet.FreshWater
	room := ship.ConsumableCapacity - used
	if room < 0 {
		room = 0
	}
	total := food + water
	if total > room {
		scale := 0.0
		if total > 0 {
			scale = room / total
		}
		food *= scale
		water *= scale
	}

	foodPrice := w.localFoodPrice(portID)
	waterPrice := w.localWaterPrice(portID)
	cost := (food*foodPrice + water*waterPrice) * (1 + port.BaseTaxRate)
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost
	fleet.Food += food
	fleet.FreshWater += water
	return cost, nil
}

// localFoodPrice returns the price of one ton of food at a port.
//
// The food commodity is looked up by the well-known ID "food"; when it is
// not present in the table, a fallback price derived from the global
// parameters is used. This keeps the port interaction working with any
// data set.
func (w *World) localFoodPrice(portID string) float64 {
	if c := w.cfg.Commodity("food"); c != nil {
		return w.Price("food", portID)
	}
	return w.cfg.Params.StartMoney * 0.01
}

// localWaterPrice returns the price of one ton of fresh water at a port.
func (w *World) localWaterPrice(portID string) float64 {
	if c := w.cfg.Commodity("water"); c != nil {
		return w.Price("water", portID)
	}
	return w.cfg.Params.StartMoney * 0.005
}

// BuyMap buys a chart of a region from the tavern.
//
// The chart reveals the positions of the ports of the region. Its price
// scales with the number of ports it contains.
func (w *World) BuyMap(regionID string) (float64, error) {
	if regionID == "" {
		return 0, fmt.Errorf("unknown region")
	}
	cost := float64(len(w.cfg.PortByRegion[regionID])) * w.cfg.Params.StartMoney * 0.02
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost
	w.Log("bought a chart of %s for %.0f gold", regionID, cost)
	return cost, nil
}

// RestInInn rests the crew at an inn.
//
// Resting restores morale and removes fatigue; the cost depends on the
// inn level and the crew size.
func (w *World) RestInInn(fleetID ecs.ID, portID string) (float64, error) {
	fleet := getFleetComponent(w.ecs, fleetID)
	port := w.cfg.Port(portID)
	if fleet == nil || port == nil {
		return 0, fmt.Errorf("unknown port")
	}
	if port.InnLevel <= 0 {
		return 0, fmt.Errorf("%s has no inn", port.Name)
	}
	cost := float64(fleet.Sailors) * w.cfg.Params.StartMoney * innCostFactor * float64(port.InnLevel)
	if w.treasury < cost {
		return 0, fmt.Errorf("not enough gold: %.0f needed", cost)
	}
	w.treasury -= cost

	fleet.Morale += 10 * float64(port.InnLevel)
	if fleet.Morale > 100 {
		fleet.Morale = 100
	}
	fleet.Fatigue -= 10 * float64(port.InnLevel)
	if fleet.Fatigue < 0 {
		fleet.Fatigue = 0
	}
	w.Log("rested the crew at %s for %.0f gold", port.Name, cost)
	return cost, nil
}

// DonateToChurch donates money to the church.
//
// The donation raises the fame of the adventure axis, which unlocks story
// events and titles.
func (w *World) DonateToChurch(fleetID ecs.ID, portID string, amount float64) (float64, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return 0, fmt.Errorf("unknown port")
	}
	if port.ChurchLevel <= 0 {
		return 0, fmt.Errorf("%s has no church", port.Name)
	}
	if amount <= 0 {
		return 0, fmt.Errorf("the donation must be positive")
	}
	if w.treasury < amount {
		return 0, fmt.Errorf("not enough gold")
	}
	w.treasury -= amount

	gain := amount / math.Max(1, w.cfg.Params.StartMoney) * 10 * float64(port.ChurchLevel)
	w.AddReputation(FactionPlayer, AxisAdventure, gain)
	w.Log("donated %.0f gold to the church of %s", amount, port.Name)
	return gain, nil
}

// VisitGovernor meets the governor of a port.
//
// The governor grants reputation on the trading axis and may hand out a
// quest or a title.
func (w *World) VisitGovernor(fleetID ecs.ID, portID string) (float64, error) {
	port := w.cfg.Port(portID)
	if port == nil {
		return 0, fmt.Errorf("unknown port")
	}
	if port.GovernorLevel <= 0 {
		return 0, fmt.Errorf("%s has no governor to visit", port.Name)
	}
	gain := float64(port.GovernorLevel) * w.cfg.Params.FamePropagationFactor
	w.AddReputation(FactionPlayer, AxisTrade, gain)
	w.Log("paid respect to the governor of %s", port.Name)
	return gain, nil
}
