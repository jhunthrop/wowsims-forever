package hunter

import (
	"testing"
)

// The server's hotfix push for 1.60.1.70753 (live on wago.tools
// 2026-11-03 14:14 UTC, SpellEffect rows layered by the site's
// pipeline.hotfix_push) raised the hunter's shots. These pin the pushed
// EffectBasePointsF of every rank, so a table that still carries the
// shipped client's number fails here by name. Wowhead's Forever tooltips
// still showed the shipped text when the push landed. Client 1.60.1.71309
// cut Arcane Shot again (18 to 196 by rank); the other shots keep the push.
func TestHotfixPush70753HunterAmounts(t *testing.T) {
	cases := []struct {
		name string
		got  func(rank int) float64
		want []float64 // indexed by rank label, rank 0 unused
	}{
		{"Aimed Shot", func(r int) float64 { return AimedShotDamage[r].Amount },
			[]float64{0, 40, 70, 115, 185, 260, 350}},
		{"Arcane Shot", func(r int) float64 { return ArcaneShotDamage[r].Amount },
			[]float64{0, 18, 25, 35, 60, 84, 122, 154, 196}},
		{"Serpent Sting per tick", func(r int) float64 { return SerpentStingDamage[r].Amount },
			[]float64{0, 3, 7, 14, 26, 40, 58, 75, 100, 135}},
		{"Sniper Shot", func(r int) float64 { return SniperShotDamage[r].Amount },
			[]float64{0, 320, 450, 590}},
		{"Aspect of the Hawk", func(r int) float64 { return AspectOfTheHawkBaseDamage[r][0] },
			[]float64{0, 20, 35, 50, 70, 90, 110, 120}},
	}
	for _, c := range cases {
		for rank := 1; rank < len(c.want); rank++ {
			if got := c.got(rank); got != c.want[rank] {
				t.Errorf("%s rank %d = %v, want the pushed %v", c.name, rank, got, c.want[rank])
			}
		}
	}
}
