package hunter

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

const (
	weaveTestTwoHander = 12784 // Arcanite Reaper, 3.8 speed
	weaveTestGun       = 2098  // Double-barreled Shotgun
	// weaveStriderKickTalents is Strider Kick alone: tree order from
	// talents_auto_gen.go (Survival's sixteenth talent).
	weaveStriderKickTalents = "--000000000000000100"
)

// raptorQueueRotation queues Raptor Strike whenever it can, which is
// what every Survival rotation's top melee line does.
const raptorQueueRotation = `{"type":"TypeAPL","priorityList":[
	{"action":{"castSpell":{"spellId":{"spellId":14266,"rank":8,"tag":3}}}}
]}`

// buildWeaveHunter is a level-60 hunter with a two-hander and a gun,
// no pet, standing at distance from a level-60 target, running rotation
// (an empty priority list when empty), with perfect weave reactions so
// the mechanics are exact.
func buildWeaveHunter(t *testing.T, distance float64, talents, rotation string) (*core.Simulation, *Hunter) {
	t.Helper()
	return buildWeaveHunterReacting(t, distance, talents, rotation, proto.Hunter_Options_WeaveReactionPerfect)
}

// buildWeaveHunterReacting is buildWeaveHunter with the given weave reaction.
func buildWeaveHunterReacting(t *testing.T, distance float64, talents, rotation string, reaction proto.Hunter_Options_WeaveReaction) (*core.Simulation, *Hunter) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: weaveTestTwoHander}
	items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{Id: weaveTestGun}

	player := core.WithSpec(
		&proto.Player{
			Class:              proto.Class_ClassHunter,
			Race:               proto.Race_RaceOrc,
			Level:              60,
			Equipment:          &proto.EquipmentSpec{Items: items},
			Buffs:              &proto.IndividualBuffs{},
			TalentsString:      talents,
			DistanceFromTarget: distance,
		},
		&proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
			PetType:       proto.Hunter_Options_PetNone,
			Ammo:          proto.Hunter_Options_ThoriumHeadedArrow,
			QuiverBonus:   proto.Hunter_Options_Speed15,
			WeaveReaction: reaction,
		}}},
	)
	if rotation == "" {
		rotation = `{"type":"TypeAPL","priorityList":[]}`
	}
	player.Rotation = core.APLRotationFromJsonString(rotation)
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 120, Targets: []*proto.Target{core.DefaultTargetProtoLvl60}},
		SimOptions: &proto.SimOptions{RandomSeed: 1, IsTest: true},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
	if hunter.AutoAttacks.MH().SwingSpeed == 0 || hunter.AutoAttacks.Ranged().SwingSpeed == 0 {
		t.Fatalf("test weapons missing from the database: MH speed %v, ranged speed %v",
			hunter.AutoAttacks.MH().SwingSpeed, hunter.AutoAttacks.Ranged().SwingSpeed)
	}
	return sim, hunter
}

// stepWeaveUntil runs the event loop until done says so or the deadline passes.
func stepWeaveUntil(t *testing.T, sim *core.Simulation, deadline time.Duration, what string, done func() bool) {
	t.Helper()
	for !done() {
		if sim.CurrentTime >= deadline || sim.Step() {
			t.Fatalf("%s did not happen by %s", what, sim.CurrentTime)
		}
	}
}

func castCount(spell *core.Spell) int32 {
	var n int32
	for _, m := range spell.SpellMetrics {
		n += m.Casts
	}
	return n
}

func landedCount(spell *core.Spell) int32 {
	var n int32
	for _, m := range spell.SpellMetrics {
		n += m.Hits + m.Crits + m.Misses + m.Dodges + m.Parries + m.Glances + m.Blocks
	}
	return n
}

// walk moves the hunter and runs the sim until the walk ends.
func walk(t *testing.T, sim *core.Simulation, hunter *Hunter, to float64) {
	t.Helper()
	hunter.MoveTo(to, sim)
	stepWeaveUntil(t, sim, sim.CurrentTime+5*time.Second, "the walk", func() bool { return !hunter.IsMoving() })
}

// Forever 1.60.1.71309 logs (design/reviews/2026-12-07-hunter-weaving/logs.md
// section 3, 625 gaps from 24 weavers): after a melee swing, white or Raptor
// Strike, the next Auto Shot comes a full hasted ranged interval later (p10
// 0.98, median 1.12 of the interval), whenever in the timer the swing fell.
// The timer restarts at the swing; it is not a fixed extra delay.
func TestMeleeSwingRestartsTheAutoShotTimer(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rotation string
		raptor   bool
	}{
		{"white swing", "", false},
		{"Raptor Strike", raptorQueueRotation, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, hunter := buildWeaveHunter(t, core.MaxMeleeAttackDistance, "", tc.rotation)
			mh := hunter.AutoAttacks.MHAuto()

			stepWeaveUntil(t, sim, 5*time.Second, "the first swing", func() bool {
				return castCount(mh)+castCount(hunter.RaptorStrike) > 0
			})
			swingAt := sim.CurrentTime
			if tc.raptor && castCount(hunter.RaptorStrike) != 1 {
				t.Fatalf("Raptor Strike casts = %d at the first swing, want 1", castCount(hunter.RaptorStrike))
			}
			if !tc.raptor && castCount(mh) != 1 {
				t.Fatalf("white swings = %d at the first swing, want 1", castCount(mh))
			}

			interval := hunter.AutoAttacks.RangedSwingSpeed() + hunter.AutoAttacks.RangedAuto().CastTime()
			// The shot's wind-up starts so that it leaves one interval after the swing.
			wantRelease := swingAt + interval
			gotRelease := hunter.AutoAttacks.NextRangedAttackAt() + hunter.AutoAttacks.RangedAuto().CastTime()
			if gotRelease != wantRelease {
				t.Errorf("next Auto Shot leaves at %s, want %s (swing %s + interval %s)", gotRelease, wantRelease, swingAt, interval)
			}
		})
	}
}

// The restart scales with the ranged interval, so ranged haste shortens
// it: it is the hasted interval, not a constant.
func TestAutoShotRestartFollowsRangedHaste(t *testing.T) {
	sim, hunter := buildWeaveHunter(t, core.MaxMeleeAttackDistance, "", "")
	stepWeaveUntil(t, sim, 5*time.Second, "the first swing", func() bool { return castCount(hunter.AutoAttacks.MHAuto()) > 0 })
	slow := hunter.AutoAttacks.NextRangedAttackAt() - sim.CurrentTime

	sim2, hasted := buildWeaveHunter(t, core.MaxMeleeAttackDistance, "", "")
	hasted.MultiplyRangedSpeed(sim2, 1.3)
	stepWeaveUntil(t, sim2, 5*time.Second, "the first swing", func() bool { return castCount(hasted.AutoAttacks.MHAuto()) > 0 })
	fast := hasted.AutoAttacks.NextRangedAttackAt() - sim2.CurrentTime

	if slow <= 0 || fast <= 0 {
		t.Fatalf("no restart: next Auto Shot %s and %s after the swing", slow, fast)
	}
	ratio := slow.Seconds() / fast.Seconds()
	if ratio < 1.29 || ratio > 1.31 {
		t.Errorf("restart %s unhasted vs %s at 30%% ranged haste: ratio %.3f, want 1.30", slow, fast, ratio)
	}
}

// Walking pauses both weapons; stopping restarts only the one in range.
func TestMovingPausesAutosAndRestartsOnlyTheInRangeWeapon(t *testing.T) {
	sim, hunter := buildWeaveHunter(t, core.MaxMeleeAttackDistance, "", "")
	mh, shot := hunter.AutoAttacks.MHAuto(), hunter.AutoAttacks.RangedAuto()
	stepWeaveUntil(t, sim, 5*time.Second, "the first swing", func() bool { return castCount(mh) == 1 })

	// Out to the ranged minimum: no swing on the way, Auto Shot after arriving, no swing there.
	hunter.MoveTo(core.MinRangedAttackDistance, sim)
	for hunter.IsMoving() {
		sim.Step()
		if castCount(mh) != 1 || castCount(shot) != 0 {
			t.Fatalf("an attack while walking out: swings %d, shots %d", castCount(mh), castCount(shot))
		}
	}
	stepWeaveUntil(t, sim, sim.CurrentTime+6*time.Second, "an Auto Shot at range", func() bool { return landedCount(shot) == 1 })
	if castCount(mh) != 1 {
		t.Errorf("melee swings at range = %d, want the 1 from before the walk", castCount(mh))
	}

	// Back in: no shot on the way or in melee, a swing after arriving.
	walk(t, sim, hunter, core.MaxMeleeAttackDistance)
	shots := castCount(shot)
	stepWeaveUntil(t, sim, sim.CurrentTime+6*time.Second, "a swing back in melee", func() bool { return castCount(mh) == 2 })
	if castCount(shot) != shots {
		t.Errorf("Auto Shots in melee = %d, want none after arriving", castCount(shot)-shots)
	}
}

// The weave's Raptor Strike: queued as the hunter arrives, it replaces the
// first swing in melee, not a later one.
func TestQueuedRaptorStrikeLandsOnTheFirstSwingAfterArriving(t *testing.T) {
	sim, hunter := buildWeaveHunter(t, core.MinRangedAttackDistance, "", raptorQueueRotation)
	mh := hunter.AutoAttacks.MHAuto()
	stepWeaveUntil(t, sim, 5*time.Second, "an Auto Shot", func() bool { return landedCount(hunter.AutoAttacks.RangedAuto()) == 1 })

	walk(t, sim, hunter, core.MaxMeleeAttackDistance)
	stepWeaveUntil(t, sim, sim.CurrentTime+5*time.Second, "the first swing in melee", func() bool {
		return castCount(mh)+castCount(hunter.RaptorStrike) > 0
	})
	if castCount(hunter.RaptorStrike) != 1 || castCount(mh) != 0 {
		t.Errorf("first swing in melee: Raptor Strike %d, white %d; want Raptor Strike 1, white 0",
			castCount(hunter.RaptorStrike), castCount(mh))
	}
}

// Strider Kick: "increases movement speed by 30% for 3 sec" (spell 1317257,
// effect 2). A kick before walking out shortens the walk by that much.
func TestStriderKickSpeedsTheWalkOutForThreeSeconds(t *testing.T) {
	sim, hunter := buildWeaveHunter(t, core.MaxMeleeAttackDistance, weaveStriderKickTalents, "")
	if hunter.StriderKick == nil {
		t.Fatal("no Strider Kick with the talent")
	}
	base := hunter.MovementHandler.MoveSpeed

	hunter.StriderKick.Cast(sim, hunter.CurrentTarget)
	if got := hunter.MovementHandler.MoveSpeed; got < base*1.3-1e-9 || got > base*1.3+1e-9 {
		t.Fatalf("move speed after the kick = %v, want %v", got, base*1.3)
	}
	start := sim.CurrentTime
	walk(t, sim, hunter, core.MinRangedAttackDistance)
	want := core.DurationFromSeconds((core.MinRangedAttackDistance - core.MaxMeleeAttackDistance) / (base * 1.3))
	if got := sim.CurrentTime - start; got-want > time.Millisecond || want-got > time.Millisecond {
		t.Errorf("walk out after a kick took %s, want %s", got, want)
	}

	stepWeaveUntil(t, sim, start+4*time.Second, "the speed buff ending", func() bool { return sim.CurrentTime >= start+3*time.Second+time.Millisecond })
	if got := hunter.MovementHandler.MoveSpeed; got != base {
		t.Errorf("move speed 3 s after the kick = %v, want %v", got, base)
	}
}
