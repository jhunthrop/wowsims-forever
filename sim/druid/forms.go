package druid

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type DruidForm uint8

const (
	Humanoid DruidForm = 1 << iota
	Bear
	Cat
	Moonkin
	Any = Humanoid | Bear | Cat | Moonkin
)

func (form DruidForm) Matches(other DruidForm) bool {
	return (form & other) != 0
}

func (druid *Druid) GetForm() DruidForm {
	return druid.form
}

func (druid *Druid) InForm(form DruidForm) bool {
	return druid.form.Matches(form)
}

// Forever's druid deep dive (Blizzard, 2026-09-30): "the Druid's melee
// auto attack DPS in Bear, Cat or Dire Bear Form is now the same as the
// DPS of the Druid's equipped weapon ... the speed of attack is changed to
// 1.0 or 2.5 seconds, depending on the form. Abilities that deal weapon
// damage likewise use these damage values."
// https://us.forums.blizzard.com/en/wow/t/2367361
const (
	catPawSwingSpeed  = 1.0
	bearPawSwingSpeed = 2.5

	// formPawDamagePerSecond and pawDamageSpread are Era's paw (54.8 dps,
	// rolled 20% either side): an unarmed druid's, which the deep dive does
	// not cover.
	formPawDamagePerSecond = 54.8
	pawDamageSpread        = 0.2
)

// formPawWeapon is a feral form's auto attack: the equipped weapon's
// damage per second and spread, swung at the form's speed.
func formPawWeapon(weapon core.Weapon, speed float64) core.Weapon {
	minPerSecond := formPawDamagePerSecond * (1 - pawDamageSpread)
	maxPerSecond := formPawDamagePerSecond * (1 + pawDamageSpread)
	if weapon.SwingSpeed > 0 && weapon.DPS() > 0 {
		minPerSecond = weapon.BaseDamageMin / weapon.SwingSpeed
		maxPerSecond = weapon.BaseDamageMax / weapon.SwingSpeed
	}
	return core.Weapon{
		BaseDamageMin:        minPerSecond * speed,
		BaseDamageMax:        maxPerSecond * speed,
		SwingSpeed:           speed,
		NormalizedSwingSpeed: speed,
		AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
	}
}

// GetCatWeapon is Cat Form's claw at the equipped weapon's DPS.
func (druid *Druid) GetCatWeapon() core.Weapon {
	return formPawWeapon(druid.WeaponFromMainHand(), catPawSwingSpeed)
}

// sharpenedClawsCritPerRank is Sharpened Claws' "Increases your critical
// strike chance while in Bear Form, Dire Bear Form, or Cat Form by 3%" a
// rank (build 1.60.1.70009, node 104946; 6% at rank 2).
const sharpenedClawsCritPerRank = 3

// predatoryStrikesAttackPowerPerRankPerLevel is Predatory Strikes' "melee
// Attack Power in Cat Form, Bear Form, and Dire Bear Form by 50% of your
// level" a rank (node 104952).
const predatoryStrikesAttackPowerPerRankPerLevel = 0.5

// GetFormShiftStats is what the talents that pay in a feral form add on
// shifting into Cat Form or Bear Form.
func (druid *Druid) GetFormShiftStats() stats.Stats {
	s := stats.Stats{
		stats.AttackPower: float64(druid.Talents.PredatoryStrikes) * predatoryStrikesAttackPowerPerRankPerLevel * float64(druid.Level),
		stats.Crit:        float64(druid.Talents.SharpenedClaws) * sharpenedClawsCritPerRank * core.CritRatingPerCritChance,
	}
	/*
		if weapon := druid.GetMHWeapon(); weapon != nil {
			dps := (weapon.WeaponDamageMax+weapon.WeaponDamageMin)/2.0/weapon.SwingSpeed + druid.PseudoStats.BonusMHDps
			weapAp := weapon.Stats[stats.AttackPower] + weapon.Enchant.Stats[stats.AttackPower]
			fap := math.Floor((dps - 54.8) * 14)

			s[stats.AttackPower] += fap
			s[stats.AttackPower] += (fap + weapAp) * ((0.2 / 3) * float64(druid.Talents.PredatoryStrikes))
		}
	*/

	return s
}

func (druid *Druid) GetDynamicPredStrikeStats() stats.Stats {
	// Accounts for ap bonus for 'dynamic' enchants
	// just scourgebane currently, this is a bit hacky but is needed as the bonus varies based on current target
	// so has to be 'cached' differently
	s := stats.Stats{}
	if weapon := druid.GetMHWeapon(); weapon != nil {
		bonusAp := 0.0
		if weapon.Enchant.EffectID == 3247 && druid.CurrentTarget.MobType == proto.MobType_MobTypeUndead {
			bonusAp += 140
		}
		s[stats.AttackPower] += bonusAp * ((0.2 / 3) * float64(druid.Talents.PredatoryStrikes))
	}
	return s
}

// TODO: Classic feral and bear
func (druid *Druid) registerCatFormSpell() {
	actionID := core.ActionID{SpellID: 768}

	statBonus := druid.GetFormShiftStats().Add(stats.Stats{
		stats.AttackPower: float64(druid.Level) * 2,
	})

	agiApDep := druid.NewDynamicStatDependency(stats.Agility, stats.AttackPower, 1)
	feralApDep := druid.NewDynamicStatDependency(stats.FeralAttackPower, stats.AttackPower, 1)

	var hotwDep *stats.StatDependency
	if druid.Talents.HeartOfTheWild > 0 {
		hotwDep = druid.NewDynamicMultiplyStat(stats.Strength,
			1+heartOfTheWildPerRank*float64(clampRank(druid.Talents.HeartOfTheWild, heartOfTheWildMaxRank)))
	}

	predBonus := stats.Stats{}
	thickHideArmor := stats.Stats{}

	druid.CatFormAura = druid.RegisterAura(core.Aura{
		Label:      "Cat Form",
		ActionID:   actionID,
		Duration:   core.NeverExpires,
		BuildPhase: core.Ternary(druid.StartingForm.Matches(Cat), core.CharacterBuildPhaseBase, core.CharacterBuildPhaseNone),
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if !druid.Env.MeasuringStats && druid.form != Humanoid {
				druid.CancelShapeshift(sim)
			}
			druid.form = Cat
			druid.SetCurrentPowerBar(core.EnergyBar)

			druid.AutoAttacks.SetMH(druid.GetCatWeapon())

			druid.PseudoStats.ThreatMultiplier *= 0.71
			// FOREVER: Feline Swiftness is not in the client's trees.
			// druid.AddStatDynamic(sim, stats.Dodge, 2*float64(druid.Talents.FelineSwiftness))
			druid.SetShapeshift(aura)

			predBonus = druid.GetDynamicPredStrikeStats()
			druid.AddStatsDynamic(sim, predBonus)
			druid.AddStatsDynamic(sim, statBonus)
			thickHideArmor = druid.thickHideArmor(catFormArmorMultiplier)
			druid.AddStatsDynamic(sim, thickHideArmor)
			druid.EnableDynamicStatDep(sim, agiApDep)
			druid.EnableDynamicStatDep(sim, feralApDep)
			if hotwDep != nil {
				druid.EnableDynamicStatDep(sim, hotwDep)
			}

			if !druid.Env.MeasuringStats {
				druid.AutoAttacks.SetReplaceMHSwing(nil)
				druid.AutoAttacks.EnableAutoSwing(sim)
				druid.manageCooldownsEnabled()
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			druid.form = Humanoid
			druid.SetCurrentPowerBar(core.ManaBar)
			druid.energyOnLeavingCat = druid.CurrentEnergy()
			druid.leftCatFormAt = sim.CurrentTime

			druid.AutoAttacks.SetMH(druid.WeaponFromMainHand())

			druid.PseudoStats.ThreatMultiplier /= 0.71
			// FOREVER: Feline Swiftness is not in the client's trees.
			// druid.AddStatDynamic(sim, stats.Dodge, -2*float64(druid.Talents.FelineSwiftness))
			druid.SetShapeshift(nil)

			druid.AddStatsDynamic(sim, predBonus.Invert())
			druid.AddStatsDynamic(sim, statBonus.Invert())
			druid.AddStatsDynamic(sim, thickHideArmor.Invert())
			druid.DisableDynamicStatDep(sim, agiApDep)
			druid.DisableDynamicStatDep(sim, feralApDep)
			if hotwDep != nil {
				druid.DisableDynamicStatDep(sim, hotwDep)
			}

			if !druid.Env.MeasuringStats {
				druid.AutoAttacks.SetReplaceMHSwing(nil)
				druid.AutoAttacks.EnableAutoSwing(sim)
				druid.manageCooldownsEnabled()

			}
		},
	})

	energyMetrics := druid.NewEnergyMetrics(actionID)

	druid.RegisterResetEffect(func(sim *core.Simulation) {
		druid.energyOnLeavingCat = 0
		druid.leftCatFormAt = 0
	})

	// The spell is registered from its trainer level, 20; the aura stays
	// so effects that read it need no level check.
	if int(druid.Level) < CatFormLevel[0] {
		return
	}

	druid.CatForm = druid.RegisterSpell(Any, core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,

		RequiredLevel: CatFormLevel[0],

		// CatFormManaCost (constants_auto_gen.go) reads 0 for this
		// spell in 1.60.1.70009 spellconst/druid.json; the
		// percent-of-base-mana model below is kept because no nonzero
		// flat cost exists to replace it with.
		ManaCost: core.ManaCostOptions{
			BaseCost:   0.55,
			Multiplier: 100 - 10*druid.Talents.NaturalShapeshifter,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			ModifyCast: func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
				if druid.CatFormAura.IsActive() {
					cast.GCD = 0
					spell.Cost.Multiplier -= 100
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			if druid.CatFormAura.IsActive() {
				druid.CancelShapeshift(sim)
				spell.Cost.Multiplier += 100
			} else {
				shiftEnergy := furorCatFormEnergy(druid.Talents.Furor, druid.energyOnLeavingCat, sim.CurrentTime-druid.leftCatFormAt)
				energyDelta := shiftEnergy - druid.CurrentEnergy()

				if energyDelta > 0 {
					druid.AddEnergy(sim, energyDelta, energyMetrics)
				} else {
					druid.SpendEnergy(sim, -energyDelta, energyMetrics)
				}

				druid.CatFormAura.Activate(sim)
			}
		},
	})
}

func (druid *Druid) manageCooldownsEnabled() {
	// Disable cooldowns not usable in form and/or delay others
	if druid.StartingForm.Matches(Cat | Bear) {
		for _, mcd := range druid.disabledMCDs {
			mcd.Enable()
		}
		druid.disabledMCDs = nil

		if druid.InForm(Humanoid) {
			// Disable cooldown that incurs a gcd, so we dont get stuck out of form when we dont need to (Greater Drums)
			for _, mcd := range druid.GetMajorCooldowns() {
				if mcd.Spell.DefaultCast.GCD > 0 {
					mcd.Disable()
					druid.disabledMCDs = append(druid.disabledMCDs, mcd)
				}
			}
		}
	}
}

// moonkinFormCritChance is the form's party aura (spell 24907, apply
// aura 290 "+3% critical strike chance", whose area includes the druid):
// the client's text for the form is armor, Omen of Clarity and this aura,
// and nothing else. The Classic port left a comment describing a Season of
// Discovery form (cheaper Moonfire, periodic crits, spell damage) that
// this client does not have and registered no effect, so the capstone
// talent measured as worth nothing.
const moonkinFormCritChance = 3

// moonkinFormSpellDamage is the form's "increasing Arcane and Nature damage
// done by 10%" (passive 24905 effect 3, aura 79, school mask 72), Moonfury's
// bonus moved into the form by client 1.60.1.71309.
const moonkinFormSpellDamage = 1.10

// moonkinFormSchools are the schools the form's damage bonus multiplies.
var moonkinFormSchools = [...]stats.SchoolIndex{stats.SchoolIndexArcane, stats.SchoolIndexNature}

// scaleMoonkinFormSchools multiplies the form's schools' damage by factor.
func (druid *Druid) scaleMoonkinFormSchools(factor float64) {
	for _, school := range moonkinFormSchools {
		druid.PseudoStats.SchoolDamageDealtMultiplier[school] *= factor
	}
}

func (druid *Druid) registerMoonkinFormSpell() {
	if !druid.Talents.MoonkinForm {
		return
	}

	actionID := core.ActionID{SpellID: 24858}

	critBonus := stats.Stats{stats.Crit: moonkinFormCritChance * core.CritRatingPerCritChance}

	druid.MoonkinFormAura = druid.RegisterAura(core.Aura{
		Label:    "Moonkin Form",
		ActionID: actionID,
		Duration: core.NeverExpires,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if !druid.Env.MeasuringStats && druid.form != Humanoid {
				druid.CancelShapeshift(sim)
			}
			druid.form = Moonkin
			druid.scaleMoonkinFormSchools(moonkinFormSpellDamage)
			if !druid.raidHasMoonkinAura {
				druid.AddStatsDynamic(sim, critBonus)
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			druid.form = Humanoid
			druid.scaleMoonkinFormSchools(1 / moonkinFormSpellDamage)
			if !druid.raidHasMoonkinAura {
				druid.AddStatsDynamic(sim, critBonus.Invert())
			}
		},
	})

	druid.MoonkinForm = druid.RegisterSpell(Any, core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,

		RequiredLevel: MoonkinFormLevel[0],

		// MoonkinFormManaCost (constants_auto_gen.go) reads 0 for this
		// spell in 1.60.1.70009 spellconst/druid.json; the
		// percent-of-base-mana model below is kept because no nonzero
		// flat cost exists to replace it with.
		ManaCost: core.ManaCostOptions{
			BaseCost:   0.35,
			Multiplier: 100 - 10*druid.Talents.NaturalShapeshifter,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			druid.MoonkinFormAura.Activate(sim)
		},
	})
}
