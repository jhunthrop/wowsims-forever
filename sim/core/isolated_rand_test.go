package core

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

func newIsolatedRandSim(seed int64) *Simulation {
	return &Simulation{
		Options:       &proto.SimOptions{RandomSeed: seed},
		rand:          NewSplitMix(uint64(seed)),
		rseed:         seed,
		testRands:     make(map[string]Rand),
		isolatedRands: make(map[string]Rand),
	}
}

// A draw from an isolated stream leaves the shared stream where it was, so
// a setup that never makes the draw sees exactly the rolls it saw before.
func TestIsolatedDrawsNeverShiftTheSharedStream(t *testing.T) {
	plain, drawing := newIsolatedRandSim(7), newIsolatedRandSim(7)
	for i := 0; i < 100; i++ {
		drawing.IsolatedRandomFloat("Weave Reaction")
		if a, b := plain.RandomFloat("Damage Roll"), drawing.RandomFloat("Damage Roll"); a != b {
			t.Fatalf("roll %d: %v without isolated draws, %v with them", i, a, b)
		}
	}
}

// The isolated stream follows the iteration seed: reseeding replays it.
func TestIsolatedStreamReplaysFromTheIterationSeed(t *testing.T) {
	sim := newIsolatedRandSim(7)
	sim.reseedRands(3)
	first := []float64{sim.IsolatedRandomFloat("x"), sim.IsolatedRandomFloat("x")}
	sim.reseedRands(4)
	other := sim.IsolatedRandomFloat("x")
	sim.reseedRands(3)
	again := []float64{sim.IsolatedRandomFloat("x"), sim.IsolatedRandomFloat("x")}
	if first[0] != again[0] || first[1] != again[1] {
		t.Errorf("iteration 3 drew %v, then %v on replay", first, again)
	}
	if other == first[0] {
		t.Errorf("iterations 3 and 4 drew the same first value %v", other)
	}
}
