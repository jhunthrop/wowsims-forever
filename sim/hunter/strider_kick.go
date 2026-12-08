package hunter

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

// striderKickLevel is Strider Kick's single learn level; source:
// 1.60.1.70009 client spell data ("Strider Kick", spell 1317257).
const striderKickLevel = 30

// Strider Kick is a 1-point, single-rank Survival talent (max_rank 1):
// "A powerful kick that deals 100% melee weapon damage and increases
// movement speed by 30% for 3 sec." The client's effect 0 is a code-121
// "Normalized Weapon Damage" baseline of 0 (see mongoose_bite.go and
// counterattack.go's comments on that effect code, cross-checked against
// aimed_shot.go's own CalculateNormalizedWeaponDamage use), and effect 1
// is a code-31 weapon-damage-percent coefficient of 100 on that same
// baseline -- 0 + 100% of normalized weapon damage, matching "100%
// melee weapon damage" exactly. Effect 2 is the 30% run speed for 3 s
// (StriderKickSpeedAura): a weaving hunter kicks on the way out of melee
// and the buff shortens the walk back to range (core.Unit.MoveTo times
// each yard at the current speed).
//
// sharedShotTimer is the category Aimed Shot and Multi-Shot share: client
// 1.60.1.71309 gives the kick CategoryRecoveryTime 8000 in it (Blizzard's
// 4 December tuning, "Strider Kick now shares a cooldown with Aimed Shot
// and Multi-Shot"), so a kick holds both shots for 8 s and either shot
// holds the kick for its own 6 s.
func (hunter *Hunter) registerStriderKickSpell(sharedShotTimer *core.Timer) {
	if !hunter.Talents.StriderKick {
		return
	}
	if hunter.Level < striderKickLevel {
		return
	}

	hunter.StriderKickSpeedAura = hunter.registerStriderKickSpeedAura()

	hunter.StriderKick = hunter.RegisterSpell(core.SpellConfig{
		SpellCode:     SpellCode_HunterStriderKick,
		ActionID:      core.ActionID{SpellID: 1317257},
		SpellSchool:   core.SpellSchoolPhysical,
		DefenseType:   core.DefenseTypeMelee,
		ProcMask:      core.ProcMaskMeleeMHSpecial,
		Flags:         core.SpellFlagMeleeMetrics | core.SpellFlagAPL,
		Rank:          1, // the site's rotation addresses the kick as rank 1; client 1.60.1.70425 dropped the "Rank 1" subtext, so spellconst now files it at index StriderKickRanks (0).
		RequiredLevel: striderKickLevel,

		// 5.81% of base mana: the client prices the kick through
		// SpellPower.PowerCostPct (StriderKickManaCostPct), not the flat
		// cost column, which reads 0.
		ManaCost: core.ManaCostOptions{
			BaseCost: StriderKickManaCostPct[StriderKickRanks] / 100,
		},

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    sharedShotTimer,
				Duration: time.Second * 8,
			},
		},

		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return hunter.DistanceFromTarget <= core.MaxMeleeAttackDistance
		},

		BonusCritRating:  hunter.savageStrikesCritRating(),
		CritDamageBonus:  hunter.predatorsEdgeCritDamage(),
		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := hunter.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
			hunter.StriderKickSpeedAura.Activate(sim)
		},
	})
}

// striderKickSpeed and striderKickSpeedDuration are the kick's effect 2:
// "increases movement speed by 30% for 3 sec" (spell 1317257, client
// 1.60.1.71309). The kick grants it whether or not the blow lands.
const (
	striderKickSpeed         = 1.30
	striderKickSpeedDuration = 3 * time.Second
)

func (hunter *Hunter) registerStriderKickSpeedAura() *core.Aura {
	return hunter.RegisterAura(core.Aura{
		Label:    "Strider Kick Speed",
		ActionID: core.ActionID{SpellID: 1317257},
		Duration: striderKickSpeedDuration,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.AddMoveSpeedModifier(&aura.ActionID, striderKickSpeed)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.RemoveMoveSpeedModifier(&aura.ActionID)
		},
	})
}
