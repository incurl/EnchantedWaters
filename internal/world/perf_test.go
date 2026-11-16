package world

import (
	"testing"
	"time"

	"github.com/peter/enchantedwaters/internal/config"
	"github.com/peter/enchantedwaters/internal/ecs"
)

// TestLongRunStaysStable runs the simulation for a long time and checks
// that it stays healthy.
//
// The pirates of the sea zones spawn a fleet and remove it again for every
// encounter, and a long run must not leak entities or crash: the number of
// entities has to stay bounded and every fleet has to stay in a sane state.
func TestLongRunStaysStable(t *testing.T) {
	reg := testRegistry(t)
	w := NewWorld(reg, 424242)
	if err := w.StartSession(reg.PortOrder[0]); err != nil {
		t.Fatalf("starting the session: %v", err)
	}
	// Put the player at sea so that the encounters can happen.
	if fleet := getFleetComponent(w.ecs, w.PlayerEntity()); fleet != nil {
		fleet.InPort = ""
		fleet.Shot = 500
	}

	before := w.ecs.EntityCount()
	const ticks = 1500
	for i := 0; i < ticks; i++ {
		w.Tick()
	}
	after := w.ecs.EntityCount()

	// The pirates come and go, so the world may hold a few more entities
	// than at the start, but not a runaway number.
	if after > before+50 {
		t.Errorf("the entity count grew from %d to %d over %d ticks", before, after, ticks)
	}
	// Every fleet must be in a sane state.
	fleetStore := ecs.ComponentArrayOf[ecs.FleetComponent](w.ecs)
	fleetStore.Each(func(id ecs.ID, f *ecs.FleetComponent) {
		if f.HullPoints < 0 || f.Sailors < 0 || f.Shot < 0 || f.Lumber < 0 {
			t.Errorf("%s is in a bad state: hull %v crew %d shot %d lumber %d",
				f.Name, f.HullPoints, f.Sailors, f.Shot, f.Lumber)
		}
	})
	// The clock must have advanced and the date must be readable.
	if w.MinuteOfDay() < 0 || w.MinuteOfDay() >= w.MinutesPerDay() {
		t.Errorf("the minute of the day is %d", w.MinuteOfDay())
	}
	if w.DateString() == "" {
		t.Error("the date is empty")
	}
}

// TestManyAIFleets verifies that the simulation stays responsive with a
// large number of AI fleets.
//
// The requirement of the project is a stable frame rate with hundreds of
// parallel AI fleets; the test measures the cost of a hundred ticks with
// a fleet count that is far above the normal game.
func TestManyAIFleets(t *testing.T) {
	reg := testRegistry(t)

	// --- a hundred AI fleets ---
	profile := &config.AIProfile{
		ID:                  "ai.test",
		Name:                "Test",
		FleetCount:          100,
		RiskAversion:        0.3,
		CargoAggressiveness: 0.8,
		MaxVoyageDays:       30,
	}
	reg.SetAIProfile(profile)
	reg.Finalize()

	w := NewWorld(reg, 99)
	if err := w.StartSession("ports.lisbon"); err != nil {
		t.Fatalf("start session: %v", err)
	}

	// The fleet count of the test profile is applied by the session.
	count := 0
	aiStore := ecs.ComponentArrayOf[ecs.AIComponent](w.ecs)
	aiStore.Each(func(id ecs.ID, ai *ecs.AIComponent) { count++ })
	if count < 100 {
		t.Fatalf("%d AI fleets were created, want at least 100", count)
	}

	start := time.Now()
	const ticks = 100
	for i := 0; i < ticks; i++ {
		w.Tick()
	}
	elapsed := time.Since(start)
	perTick := elapsed / ticks

	t.Logf("%d AI fleets, %d ticks in %v (%.2f ms per tick)",
		count, ticks, elapsed, float64(perTick.Microseconds())/1000)

	// A tick must stay well below the frame budget: the simulation runs
	// at most a few times per second, and the rendering has to stay at
	// 60 FPS in between.
	if perTick > 250*time.Millisecond {
		t.Errorf("a tick takes %v, want less than 250ms", perTick)
	}
}
