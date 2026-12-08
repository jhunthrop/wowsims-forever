package hunter

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// The logged delay (design/reviews/2026-12-07-hunter-weaving/logs.md
// section 3): next Auto Shot after the last swing over the hunter's clean
// interval, minus one, over 625 gaps from 24 weavers. Median 0.125; the
// shot cannot leave before the restart, so the early tail is zero.
func TestLoggedWeaveDelayFollowsTheLogs(t *testing.T) {
	if got := loggedWeaveDelay(0.5); math.Abs(got-0.125) > 0.001 {
		t.Errorf("median delay %.3f of the interval, want 0.125", got)
	}
	if got := loggedWeaveDelay(0); got != 0 {
		t.Errorf("earliest delay %.3f, want 0 (no shot before the restart)", got)
	}
	if got := loggedWeaveDelay(0.1); got != 0 {
		t.Errorf("p10 delay %.3f, want 0 (logged p10 is 0.98 of the interval)", got)
	}
	if got := loggedWeaveDelay(0.9); math.Abs(got-0.618) > 0.001 {
		t.Errorf("p90 delay %.3f, want 0.618", got)
	}
	if got := loggedWeaveDelay(math.Nextafter(1, 0)); got > 1.866+1e-9 {
		t.Errorf("largest delay %.3f, want at most the logged 1.866", got)
	}
	prev := -1.0
	for u := 0.0; u < 1; u += 0.001 {
		d := loggedWeaveDelay(u)
		if d < prev {
			t.Fatalf("delay falls from %.4f to %.4f at u %.3f", prev, d, u)
		}
		prev = d
	}
}

// With the logged reaction (the default), the next Auto Shot after a
// swing leaves at least one interval later and usually later still.
func TestLoggedReactionDelaysTheShotAfterASwing(t *testing.T) {
	sim, hunter := buildWeaveHunterReacting(t, core.MaxMeleeAttackDistance, "", raptorQueueRotation,
		proto.Hunter_Options_WeaveReactionLogged)
	mh := hunter.AutoAttacks.MHAuto()
	swings := func() int32 { return castCount(mh) + castCount(hunter.RaptorStrike) }

	var ratios []float64
	for len(ratios) < 20 {
		seen := swings()
		stepWeaveUntil(t, sim, 110*time.Second, "the next swing", func() bool { return swings() > seen })
		interval := hunter.AutoAttacks.RangedSwingSpeed() + hunter.AutoAttacks.RangedAuto().CastTime()
		release := hunter.AutoAttacks.NextRangedAttackAt() + hunter.AutoAttacks.RangedAuto().CastTime()
		ratios = append(ratios, (release-sim.CurrentTime).Seconds()/interval.Seconds())
	}
	slices.Sort(ratios)
	if ratios[0] < 1-1e-9 {
		t.Errorf("a shot left %.3f intervals after the swing, want at least 1", ratios[0])
	}
	if ratios[len(ratios)/2] <= 1.001 {
		t.Errorf("median %.3f intervals after the swing, want later than 1 (logged median 1.12)", ratios[len(ratios)/2])
	}
	if top := ratios[len(ratios)-1]; top > 2.867 {
		t.Errorf("a shot left %.3f intervals after the swing, more than the logged 2.866", top)
	}
}
