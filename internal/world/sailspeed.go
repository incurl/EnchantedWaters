package world

import (
	"github.com/peter/enchantedwaters/internal/config"
	"github.com/peter/enchantedwaters/internal/ecs"
	"github.com/peter/enchantedwaters/internal/sail"
)

// This file adapts the sailing model of the original game (package sail) to
// the components of the world. The arithmetic lives there; what lives here
// is the reading of the fleet and the hull.
//
// The model needs a navigation level and a seamanship for the crew, and the
// fleet carries the two stats of the best sailor it has hired: hiring a
// better navigator at a tavern makes the same hull faster. A fleet that has
// hired nobody falls back to the values the original gives a starting crew,
// which makes the two factors neutral.

// neutralNavigationLevel is the navigation level of a starting crew in the
// original game. The skill factor is (10 + level) / 10.
const neutralNavigationLevel = 1.0

// sailingSpeed returns the speed of a fleet over the ground, before the
// current is added, in the units of the original game.
//
// It reads the hull, the crew and the cargo from the world and hands them
// to the model together with the wind.
func (w *World) sailingSpeed(id ecsID, fleet *ecsFleetComponent, ship *config.Ship, pos *ecs.PositionComponent, windBearing, windUnits float64) float64 {
	payload := 0.0
	if cargo := getCargoComponent(w.ecs, id); cargo != nil {
		payload = cargo.UsedWeight
	}
	// The skill of the fleet: the stats of the best sailor aboard, or the
	// neutral values of a starting crew.
	navigationLevel := fleet.NavigationLevel
	if navigationLevel <= 0 {
		navigationLevel = neutralNavigationLevel
	}
	seamanship := fleet.Seamanship
	if seamanship <= 0 {
		seamanship = sail.NeutralSeamanship
	}
	return sail.Conditions{
		Power:           ship.Power,
		Tacking:         ship.Tacking,
		SailType:        ship.SailType,
		MinCrew:         ship.MinCrew,
		HasOars:         ship.HasOars,
		Capacity:        ship.CargoCapacity,
		Crew:            fleet.Sailors,
		Payload:         payload,
		NavigationLevel: navigationLevel,
		Seamanship:      seamanship,
		Heading:         pos.Heading,
		WindDirection:   windBearing,
		WindSpeed:       windUnits,
	}.Speed()
}
