package hunter

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// loggedWeaveDelayQuantiles are the 0%, 5%, ..., 100% quantiles of the
// human delay after a weave swing, as a fraction of the hunter's clean
// Auto Shot interval: (next Auto Shot after the last swing) / interval - 1.
// Forever 1.60.1.71309 logs, 625 weave gaps from 24 weavers
// (design/reviews/2026-12-07-hunter-weaving/logs.md section 3; recomputed
// from the pooled gaps with the filters of scripts/pool.py).
var loggedWeaveDelayQuantiles = [...]float64{
	-0.966, -0.080, -0.023, -0.008, 0.017, 0.035, 0.055, 0.073, 0.089, 0.104,
	0.125, 0.147, 0.178, 0.235, 0.281, 0.367, 0.427, 0.513, 0.618, 0.800,
	1.866,
}

// loggedWeaveDelay maps a uniform draw u in [0, 1) to a logged delay,
// interpolating between the quantiles. The shot cannot leave before the
// restart, so the early tail (timer noise in the logs) counts as zero.
func loggedWeaveDelay(u float64) float64 {
	steps := float64(len(loggedWeaveDelayQuantiles) - 1)
	pos := min(max(u, 0), 1) * steps
	i := min(int(pos), len(loggedWeaveDelayQuantiles)-2)
	lo, hi := loggedWeaveDelayQuantiles[i], loggedWeaveDelayQuantiles[i+1]
	return max(0, lo+(hi-lo)*(pos-float64(i)))
}

// weaveRestartDelay is the hunter's extra delay after a melee swing
// restarts Auto Shot, per the WeaveReaction option; nil means none.
func (hunter *Hunter) weaveRestartDelay() func(sim *core.Simulation) float64 {
	if hunter.Options.GetWeaveReaction() == proto.Hunter_Options_WeaveReactionPerfect {
		return nil
	}
	return func(sim *core.Simulation) float64 {
		return loggedWeaveDelay(sim.IsolatedRandomFloat("Weave Reaction"))
	}
}
