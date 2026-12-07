package hunter

import (
	"testing"

	"github.com/wowsims/classic/sim/core"
)

// Renataki's Charm of Beasts (19953) clears the cooldowns of Aimed Shot,
// Multi-Shot, Volley and Arcane Shot. Before 1.60.1.71309 Forever's Volley
// had no cooldown, so its CD.Timer was nil, and the use dereferenced it:
// every hunter wearing the charm crashed the run with "invalid memory
// address or nil pointer dereference" the first time the charm went off.
// Since 71309 Volley has a 30 s cooldown again, and the charm clears it.
// A shot with no cooldown, or one not learned, has nothing to clear.
func TestRenatakisCharmClearsTheShotCooldowns(t *testing.T) {
	sim, h := buildHunterWithCatWearing(t, RenatakisCharmofBeasts)
	if h.Volley == nil || h.Volley.CD.Timer == nil {
		t.Fatalf("the test assumes a level-60 Volley with a cooldown; got %+v", h.Volley)
	}
	h.ArcaneShot.CD.Use(sim)
	h.Volley.CD.Use(sim)

	castCharm(t, sim, h)

	if !h.ArcaneShot.CD.IsReady(sim) {
		t.Error("the charm left Arcane Shot on cooldown")
	}
	if !h.Volley.CD.IsReady(sim) {
		t.Error("the charm left Volley on cooldown")
	}
}

func TestRenatakisCharmSkipsAShotWithNoCooldown(t *testing.T) {
	sim, h := buildHunterWithCatWearing(t, RenatakisCharmofBeasts)
	h.Volley.CD.Timer = nil // the pre-71309 shape: Volley without a cooldown
	h.MultiShot = nil       // a shot below its first rank's level is not learned
	h.ArcaneShot.CD.Use(sim)

	castCharm(t, sim, h)

	if !h.ArcaneShot.CD.IsReady(sim) {
		t.Error("the charm left Arcane Shot on cooldown")
	}
}

func castCharm(t *testing.T, sim *core.Simulation, h *Hunter) {
	t.Helper()
	charm := h.GetSpell(core.ActionID{ItemID: RenatakisCharmofBeasts})
	if charm == nil {
		t.Fatal("wearing the charm registered no use")
	}
	charm.Cast(sim, h.CurrentTarget)
}
