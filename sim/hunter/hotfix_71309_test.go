package hunter

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Blizzard's class tuning of 4 December 2026 ("Class Tuning Incoming -
// December 4 & 7", us.forums.blizzard.com t/2438971; confirmed in the
// Forever hotfix post of the same date): "We're reducing the damage done by
// all Hunter specs." Client 1.60.1.71309 and both hotfix caches carry every
// value pinned here; Trueshot Aura (15/30/45/65/90) is pinned in
// sim/core/buff_ranks_test.go, and Hunter's Mark, Arcane Shot and Volley's
// cooldown with the follow (raid_debuff_ranks.go,
// hotfix_push_70753_test.go, volley.go).

// "Summon Hawk damage reduced by approximately 25%": the flat 24/35/64/81
// (from 32/47/85/108, the generated SummonHawkBaseDamage) and the ranged
// attack power share, effect 3 of every rank, 4 (from 5).
func TestHotfix71309SummonHawkAttackPowerShare(t *testing.T) {
	if summonHawkRangedAPCoeff != 0.04 {
		t.Errorf("Summon Hawk takes %v of ranged attack power, want 71309's 0.04", summonHawkRangedAPCoeff)
	}
	want := []float64{0, 24, 35, 64, 81}
	for rank := 1; rank < len(want); rank++ {
		if got := SummonHawkBaseDamage[rank][0]; got != want[rank] {
			t.Errorf("Summon Hawk rank %d deals %v, want 71309's %v", rank, got, want[rank])
		}
	}
}

// "Strider Kick now shares a cooldown with Aimed Shot and Multi-Shot": the
// kick's SpellCooldowns row gains CategoryRecoveryTime 8000, the category
// Aimed Shot and Multi-Shot already share at 6000. A kick holds both shots
// for 8 s; either shot holds the kick for its own 6 s.
func TestHotfix71309StriderKickSharesTheShotCooldown(t *testing.T) {
	hunter := buildHunterForTalentTest(t, 60, "strider_kick", 1, proto.Hunter_Options_PetNone)
	if hunter.StriderKick == nil || hunter.AimedShot == nil || hunter.MultiShot == nil {
		t.Fatal("a level-60 Strider Kick hunter is missing the kick, Aimed Shot or Multi-Shot")
	}
	if hunter.StriderKick.CD.Timer != hunter.AimedShot.CD.Timer || hunter.StriderKick.CD.Timer != hunter.MultiShot.CD.Timer {
		t.Error("Strider Kick keeps its own cooldown timer, want the one Aimed Shot and Multi-Shot share")
	}
	if got := hunter.StriderKick.CD.Duration; got != 8*time.Second {
		t.Errorf("Strider Kick's category cooldown = %v, want 8s", got)
	}
}

// Lone Wolf: "You deal 15% increased damage with all attacks while you do
// not have an active pet" (spell 415370, aura 79 at 15, from 20).
func TestHotfix71309LoneWolf(t *testing.T) {
	noPet := buildHunterForTalentTest(t, 60, "lone_wolf", 1, proto.Hunter_Options_PetNone)
	if got, want := noPet.PseudoStats.DamageDealtMultiplier, 1.15; !floatsClose(got, want) {
		t.Errorf("Lone Wolf DamageDealtMultiplier = %f, want 71309's %f", got, want)
	}
}

// Wildstalker 3P (1301012), renamed "Traps" in 71309: its class mask moved
// from Frost and Freezing Trap's families (mask 2) to every trap's cast
// family (mask 0 bit 128), "Reduces the cooldown of your Trap abilities by
// 3 sec."
func TestHotfix71309WildstalkerThreePieceShortensEveryTrap(t *testing.T) {
	two := wildstalkerHunter(t, 2)
	three := wildstalkerHunter(t, 3)
	want := time.Duration(core.MustClientSpellRow(wildstalkerTrapsBonus).Effects[0].Points) * time.Millisecond

	cases := []struct {
		name       string
		two, three *core.Spell
	}{
		{"Immolation Trap", two.ImmolationTrap, three.ImmolationTrap},
		{"Explosive Trap", two.ExplosiveTrap, three.ExplosiveTrap},
		{"Freezing Trap", two.FreezingTrap, three.FreezingTrap},
	}
	for _, tc := range cases {
		if tc.two == nil || tc.three == nil {
			t.Fatalf("a level-60 hunter has no %s", tc.name)
		}
		if got := tc.three.CD.Duration - tc.two.CD.Duration; got != want {
			t.Errorf("three pieces change %s's cooldown by %v, the row says %v", tc.name, got, want)
		}
	}
	if two.AimedShot.CD.Duration != three.AimedShot.CD.Duration {
		t.Error("the trap bonus leaked onto Aimed Shot")
	}
}
