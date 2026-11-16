package world

import (
	"fmt"
	"math"

	"github.com/peter/enchantedwaters/internal/ecs"
)

// This file implements naval combat.
//
// The original game fights a battle with the guns of the hulls and with the
// crew. A round of a battle has the shape of a turn: the two fleets come
// alongside, the guns of each side fire, the crews take the losses, and the
// side whose crew is broken or whose hull is sunk gives way.
//
// The rules of a round are:
//
//	attack  = guns * (weapon level + 1) * morale factor
//	defence = (armor level + 1) * crew factor
//	damage  = max(0, attack - defence), two thirds of it to the hull and
//	          one third to the crew
//
// A fleet without shot cannot fire, because the shot is the ammunition of
// the guns. The numbers of the hulls and of the crews come from the ship
// table; the code only implements the shape of the rule.

// CombatSide is one side of a battle.
type CombatSide struct {
	// FleetID is the entity of the fleet.
	FleetID ecs.ID
	// Name is the name of the fleet.
	Name string
	// ShipID is the hull class.
	ShipID string
	// Hull is the current durability.
	Hull float64
	// MaxHull is the durability of a sound hull.
	MaxHull float64
	// Sailors is the crew that fights.
	Sailors int
	// MaxCrew is the crew capacity.
	MaxCrew int
	// Guns is the number of gun ports.
	Guns int
	// WeaponLevel is the combat strength class.
	WeaponLevel int
	// ArmorLevel is the damage reduction class.
	ArmorLevel int
	// Shot is the ammunition aboard.
	Shot int
	// Morale is the crew morale (0..100).
	Morale float64
}

// strength returns the attack strength of the side.
func (s CombatSide) strength() float64 {
	if s.Shot <= 0 || s.Sailors <= 0 || s.Guns <= 0 {
		return 0
	}
	morale := s.Morale / 100
	if morale < 0.1 {
		morale = 0.1
	}
	return float64(s.Guns) * float64(s.WeaponLevel+1) * morale
}

// defence returns the defence of the side.
//
// The crew factor grows with the crew aboard, so a well manned hull takes
// less damage than a skeleton crew.
func (s CombatSide) defence() float64 {
	crew := 0.0
	if s.MaxCrew > 0 {
		crew = float64(s.Sailors) / float64(s.MaxCrew)
	}
	return float64(s.ArmorLevel+1) * (0.5 + crew)
}

// CombatResult is the outcome of one round of a battle.
type CombatResult struct {
	// Round is the number of the round.
	Round int
	// DamageToDefender is the damage done to the defender.
	DamageToDefender float64
	// CrewLostByDefender is the crew lost by the defender.
	CrewLostByDefender int
	// DamageToAttacker is the damage done to the attacker.
	DamageToAttacker float64
	// CrewLostByAttacker is the crew lost by the attacker.
	CrewLostByAttacker int
	// Message describes the round.
	Message string
}

// Battle is a battle between two fleets.
type Battle struct {
	// Attacker is the side that started the battle.
	Attacker CombatSide
	// Defender is the side that was attacked.
	Defender CombatSide
	// Round is the number of the round that is about to be fought.
	Round int
	// Log is the record of the rounds.
	Log []CombatResult
	// Over marks the end of the battle.
	Over bool
	// Victor is the fleet that won, or 0 for a draw.
	Victor ecs.ID
}

// sideOf builds the combat side of a fleet.
func (w *World) sideOf(fleetID ecs.ID) (CombatSide, bool) {
	fleet := getFleetComponent(w.ecs, fleetID)
	if fleet == nil {
		return CombatSide{}, false
	}
	ship := w.cfg.Ship(fleet.ShipID)
	if ship == nil {
		return CombatSide{}, false
	}
	return CombatSide{
		FleetID:     fleetID,
		Name:        fleet.Name,
		ShipID:      fleet.ShipID,
		Hull:        fleet.HullPoints,
		MaxHull:     ship.HullPoints,
		Sailors:     fleet.Sailors,
		MaxCrew:     ship.MaxSailors,
		Guns:        ship.MaxGuns,
		WeaponLevel: ship.WeaponLevel,
		ArmorLevel:  ship.ArmorLevel,
		Shot:        fleet.Shot,
		Morale:      fleet.Morale,
	}, true
}

// StartBattle begins a battle between two fleets.
//
// The battle is refused when either fleet is in a port, when the two
// fleets belong to the same owner, or when the attacker has no shot.
func (w *World) StartBattle(attackerID, defenderID ecs.ID) (*Battle, error) {
	attackerFleet := getFleetComponent(w.ecs, attackerID)
	defenderFleet := getFleetComponent(w.ecs, defenderID)
	if attackerFleet == nil || defenderFleet == nil {
		return nil, fmt.Errorf("unknown fleet")
	}
	if attackerID == defenderID {
		return nil, fmt.Errorf("a fleet cannot fight itself")
	}
	if attackerFleet.Owner == defenderFleet.Owner {
		return nil, fmt.Errorf("the two fleets belong to the same side")
	}
	if attackerFleet.InPort != "" || defenderFleet.InPort != "" {
		return nil, fmt.Errorf("a battle is fought at sea")
	}
	attacker, ok := w.sideOf(attackerID)
	if !ok {
		return nil, fmt.Errorf("the attacker has no hull")
	}
	defender, ok := w.sideOf(defenderID)
	if !ok {
		return nil, fmt.Errorf("the defender has no hull")
	}
	if attacker.strength() <= 0 {
		return nil, fmt.Errorf("the attacker cannot fire: %d charges of shot aboard", attacker.Shot)
	}
	b := &Battle{Attacker: attacker, Defender: defender, Round: 1}
	w.Log("%s engages %s", attacker.Name, defender.Name)
	return b, nil
}

// maxCombatRounds bounds a battle so that it always ends.
const maxCombatRounds = 40

// FightRound fights one round of the battle.
func (w *World) FightRound(b *Battle) CombatResult {
	res := CombatResult{Round: b.Round}
	attack := b.Attacker.strength() - b.Defender.defence()
	defence := b.Defender.strength() - b.Attacker.defence()

	// The damage is split between the hull and the crew: two thirds of the
	// hull and one third of the crew.
	if attack > 0 {
		hull := math.Min(attack*2, b.Defender.Hull)
		crew := minInt(int(math.Ceil(attack/2)), b.Defender.Sailors)
		res.DamageToDefender = hull
		res.CrewLostByDefender = crew
		b.Defender.Hull -= hull
		b.Defender.Sailors -= crew
	}
	if defence > 0 {
		hull := math.Min(defence*2, b.Attacker.Hull)
		crew := minInt(int(math.Ceil(defence/2)), b.Attacker.Sailors)
		res.DamageToAttacker = hull
		res.CrewLostByAttacker = crew
		b.Attacker.Hull -= hull
		b.Attacker.Sailors -= crew
	}
	// Every firing side spends a charge of shot.
	if b.Attacker.Shot > 0 && b.Attacker.Guns > 0 {
		b.Attacker.Shot--
	}
	if b.Defender.Shot > 0 && b.Defender.Guns > 0 {
		b.Defender.Shot--
	}

	res.Message = fmt.Sprintf("round %d: %s hits for %.0f, %s hits for %.0f",
		b.Round, b.Attacker.Name, res.DamageToDefender,
		b.Defender.Name, res.DamageToAttacker)
	b.Log = append(b.Log, res)
	w.Log("%s", res.Message)

	// The battle ends when a crew is broken or a hull is sunk.
	attackerBroken := b.Attacker.Sailors <= 0 || b.Attacker.Hull <= 0
	defenderBroken := b.Defender.Sailors <= 0 || b.Defender.Hull <= 0
	switch {
	case attackerBroken && defenderBroken:
		b.Over, b.Victor = true, 0
	case defenderBroken:
		b.Over, b.Victor = true, b.Attacker.FleetID
	case attackerBroken:
		b.Over, b.Victor = true, b.Defender.FleetID
	case b.Round >= maxCombatRounds:
		// The side with the sounder hull wins a long fight.
		b.Over = true
		if b.Attacker.Hull >= b.Defender.Hull {
			b.Victor = b.Attacker.FleetID
		} else {
			b.Victor = b.Defender.FleetID
		}
	}
	b.Round++
	if b.Over {
		w.writeBackSide(b.Attacker)
		w.writeBackSide(b.Defender)
	}
	return res
}

// writeBackSide writes the state of a side back into the fleet.
func (w *World) writeBackSide(s CombatSide) {
	fleet := getFleetComponent(w.ecs, s.FleetID)
	if fleet == nil {
		return
	}
	fleet.HullPoints = math.Max(0, s.Hull)
	fleet.Sailors = maxInt(0, s.Sailors)
	fleet.Shot = maxInt(0, s.Shot)
	// A beaten crew loses its morale and its loyalty.
	if s.Sailors <= 0 || s.Hull <= 0 {
		fleet.Morale = math.Max(0, fleet.Morale-30)
		fleet.Loyalty = math.Max(0, fleet.Loyalty-20)
	}
}

// FightToTheEnd fights the battle until one side gives way.
func (w *World) FightToTheEnd(b *Battle) *Battle {
	for !b.Over {
		w.FightRound(b)
	}
	return b
}

// minInt returns the smaller of two integers.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// maxInt returns the larger of two integers.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
