package shaman

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// FOREVER: the client's trait trees replaced vanilla's, so some of the
// talents this file reaches for no longer exist under these names, and
// some changed their rank count and so their proto type. Their behaviour
// is rewritten when this spec is brought up, in rankings-population order
// (design section 2.3). Every site is commented rather than deleted, so
// the diff shows a reviewer exactly what the old tree did, and each is
// left reading the value an untalented character would have read - which
// is what a talent nobody can now take is worth.

// Forever's per-rank rates (1.60.1.70291 talents/shaman.json): Ancestral
// Knowledge "Increases your Intellect by 2%" (vanilla: +1% maximum Mana),
// Anticipation "Increases your chance to dodge by an additional 2%"
// (vanilla 1%) and Toughness "Increases your Stamina by 2%" (vanilla:
// armor from items). Flurry's is its trait curve 85300 (TraitDefinition
// 134208, spell 16256 effect 0), 6/12/18/24/30 since client 1.60.1.70755
// (5/10/15/20/25 before; vanilla 10 + 5 a rank).
const (
	ancestralKnowledgeIntellectPerRank = 0.02
	anticipationDodgePerRank           = 2.0
	toughnessStaminaPerRank            = 0.02
	flurryAttackSpeedPerRank           = 0.06
)

func (shaman *Shaman) ApplyTalents() {
	// Elemental Talents
	shaman.applyConcussion()
	shaman.applyElementalFocus()
	shaman.applyElementalDevastation()
	shaman.applyImprovedFireTotems()
	shaman.applyElementalFury()
	shaman.applyCallOfThunder()
	shaman.registerLightningMasteryCD()
	shaman.applyElementalAlacrity()
	shaman.applyEyeOfTheStorm()
	shaman.applyHealingFocus()

	// Enhancement Talents
	shaman.applyFlurry()
	shaman.applyMentalDexterity()
	shaman.applyMentalQuickness()
	shaman.applyShamanisticFocus()
	shaman.applySpiritWeapons()
	shaman.applyImprovedStormstrike()
	shaman.applyMaelstromWeapon()
	shaman.registerRageOfTheFarseer()

	if shaman.Talents.AncestralKnowledge > 0 {
		shaman.MultiplyStat(stats.Intellect, 1.0+ancestralKnowledgeIntellectPerRank*float64(shaman.Talents.AncestralKnowledge))
	}

	/*
		shaman.AddStat(stats.Block, 1*float64(shaman.Talents.ShieldSpecialization))
	*/

	shaman.AddStat(stats.Crit, core.CritRatingPerCritChance*1*float64(shaman.Talents.ThunderingStrikes))

	shaman.AddStat(stats.Dodge, anticipationDodgePerRank*float64(shaman.Talents.Anticipation))

	shaman.MultiplyStat(stats.Stamina, 1+toughnessStaminaPerRank*float64(shaman.Talents.Toughness))

	/*
		if shaman.Talents.Parry {
			shaman.PseudoStats.CanParry = true
		}
	*/

	// TODO: Check whether this does what it should.
	// From all I've seen this appears to not actually be a school modifier at all, but instead simply applies
	// to all attacks done with a weapon. The weaponmask seems to take precedence and the school mask is actually ignored.
	// Will also be the case for similar talents like the one for retribution.
	/*
		shaman.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1 + (.02 * float64(shaman.Talents.WeaponMastery))
	*/

	// Restoration Talents
	shaman.applyRestorationTalents()
	shaman.registerNaturesSwiftnessCD()
	shaman.registerWaterShieldSpell()

	shaman.applyUnmodeledTalents()
}

func (shaman *Shaman) applyConcussion() {
	if shaman.Talents.Concussion == 0 {
		return
	}

	additiveMultiplier := 0.01 * float64(shaman.Talents.Concussion)
	// The client's Concussion text and class mask (spell 16035) name
	// Lightning Bolt, Chain Lightning and Earth Shock only; Flame Shock
	// and Frost Shock sat in this list from the Classic tree and drew a
	// bonus they do not have.
	affectedSpellCodes := []int32{SpellCode_ShamanLightningBolt, SpellCode_ShamanChainLightning, SpellCode_ShamanEarthShock}

	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if slices.Contains(affectedSpellCodes, spell.SpellCode) {
			spell.DamageMultiplierAdditive += additiveMultiplier
		}
	})
}
func (shaman *Shaman) callOfFlameMultiplier() float64 {
	return 1 + .05*float64(shaman.Talents.CallOfFlame)
}

func (shaman *Shaman) applyElementalFocus() {
	if !shaman.Talents.ElementalFocus {
		return
	}

	var affectedSpells []*core.Spell

	shaman.ClearcastingAura = shaman.RegisterAura(core.Aura{
		Label:     "Clearcasting",
		ActionID:  core.ActionID{SpellID: 16246},
		Duration:  time.Second * 15,
		MaxStacks: 1,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			affectedSpells = shaman.getClearcastingSpells()
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) {
				if spell.Cost != nil {
					spell.Cost.Multiplier -= 100
				}
			})
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) {
				if spell.Cost != nil {
					spell.Cost.Multiplier += 100
				}
			})
		},
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			if newStacks == 0 {
				aura.Deactivate(sim)
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// The cast that procced the charge does not spend it. Any other
			// cast does, an instant at the proc's own moment included.
			if shaman.clearcastingProc.IsFrom(sim, spell) {
				return
			}

			if aura.GetStacks() > 0 && shaman.isShamanDamagingSpell(spell) {
				aura.RemoveStack(sim)
			}
		},
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Elemental Focus Trigger",
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if shaman.isShamanDamagingSpell(spell) && sim.Proc(0.10, "Elemental Focus") {
				shaman.ProcClearcasting(sim, spell)
			}
		},
	}))
}

// ProcClearcasting is Elemental Focus's proc from spell: one charge of
// Clearcasting (16246).
func (shaman *Shaman) ProcClearcasting(sim *core.Simulation, spell *core.Spell) {
	shaman.clearcastingProc = core.ProcSource{Spell: spell, At: sim.CurrentTime}
	shaman.ClearcastingAura.Activate(sim)
	shaman.ClearcastingAura.SetStacks(sim, shaman.ClearcastingAura.MaxStacks)
}

func (shaman *Shaman) isShamanDamagingSpell(spell *core.Spell) bool {
	return spell.Flags.Matches(SpellFlagShaman) && spell.ProcMask.Matches(core.ProcMaskSpellDamage)
}

func (shaman *Shaman) getClearcastingSpells() []*core.Spell {
	return core.FilterSlice(
		shaman.Spellbook,
		func(spell *core.Spell) bool {
			return spell != nil && shaman.isShamanDamagingSpell(spell)
		},
	)
}

// elementalDevastationBuffSpellID is Elemental Devastation's buff: client
// 1.60.1.70707 has one talent spell (30160) with a trait curve and one
// buff, 30165, at every rank.
func elementalDevastationBuffSpellID(_ int32) int32 { return 30165 }

func (shaman *Shaman) applyElementalDevastation() {
	if shaman.Talents.ElementalDevastation == 0 {
		return
	}

	spellID := elementalDevastationBuffSpellID(shaman.Talents.ElementalDevastation)
	critBonus := 3.0 * float64(shaman.Talents.ElementalDevastation) * core.CritRatingPerCritChance
	// The client's text and effect (spell 30165, apply aura 52) grant melee
	// crit chance only.
	procAura := shaman.NewTemporaryStatsAura("Elemental Devastation Proc", core.ActionID{SpellID: spellID}, stats.Stats{stats.MeleeCrit: critBonus}, time.Second*10)

	shaman.RegisterAura(core.Aura{
		Label:    "Elemental Devastation",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskSpellDamage) && result.Outcome.Matches(core.OutcomeCrit) {
				procAura.Activate(sim)
			}
		},
	})
}

func (shaman *Shaman) applyImprovedFireTotems() {
	/*
		if shaman.Talents.ImprovedFireTotems == 0 {
			return
		}

		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanFireNova {
				for _, dot := range spell.Dots() {
					if dot == nil {
						continue
					}

					dot.TickLength -= time.Second * time.Duration(shaman.Talents.ImprovedFireTotems)
				}
			} else if spell.SpellCode == SpellCode_ShamanMagmaTotem {
				spell.ThreatMultiplier *= 1.0 - (0.25 * float64(shaman.Talents.ImprovedFireTotems))
			}
		})
	*/
}

const (
	elementalFuryCritDamageBonusPerRank = 0.2
	elementalFuryMaxRank                = 5
)

func clampRank(rank int32, maxRank int32) int32 {
	return min(max(rank, 0), maxRank)
}

func (shaman *Shaman) applyElementalFury() {
	// FOREVER: Elemental Fury has ranks in the client's trees, so the field
	// is an int32 now rather than a bool.
	if shaman.Talents.ElementalFury == 0 {
		return
	}

	// "Increases the critical strike damage bonus ... by 20%" per rank, five
	// ranks, so +100% only at 5/5; the Classic one-rank +100% it replaced
	// gave every rank the full bonus.
	critDamageBonus := elementalFuryCritDamageBonusPerRank * float64(clampRank(shaman.Talents.ElementalFury, elementalFuryMaxRank))

	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if elementalFuryApplies(spell) {
			spell.CritDamageBonus += critDamageBonus
		}
	})
}

// elementalFuryApplies reports whether Elemental Fury (16089) raises the
// spell's crit damage bonus. The client's class mask names the shaman's
// Fire, Frost and Nature damage spells and the Searing Totem's and Magma
// Totem's damage, which is dealt by child spells (the Searing Totem's
// Attack, the Magma Totem's pulse) that carry no shaman or totem flag;
// it does not name the healing spells.
func elementalFuryApplies(spell *core.Spell) bool {
	if spell.DefenseType != core.DefenseTypeMagic || spell.ProcMask.Matches(core.ProcMaskSpellHealing) {
		return false
	}
	switch spell.SpellCode {
	case SpellCode_ShamanSearingTotemAttack, SpellCode_ShamanMagmaTotem:
		return true
	}
	return spell.Flags.Matches(SpellFlagShaman)
}

// callOfThunderCritPercent is Call of Thunder's one rank (node 104760,
// spell 16120 effect 0: aura 107, misc 7 the crit chance modifier, 5
// points, class mask word 0 = 3, Lightning Bolt and Chain Lightning) in
// client 1.60.1.70755, where it took Lava Burst's place in the tree.
const callOfThunderCritPercent = 5.0

func (shaman *Shaman) applyCallOfThunder() {
	if !shaman.Talents.CallOfThunder {
		return
	}
	shaman.AddStaticMod(core.SpellModConfig{
		Kind:       core.SpellMod_BonusCrit_Flat,
		ClassMask:  ShamanSpellMaskLightningBolt | ShamanSpellMaskChainLightning,
		FloatValue: callOfThunderCritPercent * core.CritRatingPerCritChance,
	})
}

// lightningMasteryCastTimeReduction is Lightning Mastery's flat cut to
// Lightning Bolt's cast time (spell 16166, effect 0: aura 107 on misc
// value 10, the cast time modifier, -500 ms, class mask {1, 4096}: word 0
// bit 0 is Lightning Bolt, word 1 bit 12 the removed Lava Burst).
const lightningMasteryCastTimeReduction = 500 * time.Millisecond

// lightningMasteryDuration is SpellMisc DurationIndex 8 (15000 ms); the
// cooldown is the generated 120000 ms (180000 before 1.60.1.71309).
const lightningMasteryDuration = 15 * time.Second

// registerLightningMasteryCD is Forever's Lightning Mastery (node 104758,
// spell 16166, prereq Call of Thunder since 1.60.1.70755, which renamed
// Elemental Mastery and took Lava Burst out of it): "Gain mastery over
// Lightning, reducing the cast time of your Lightning Bolt spell by 0.5
// sec, and removing the cooldown from your Chain Lightning spell. Lasts 15
// sec." Effect 1 is aura 108 misc 11 (cooldown) -100% on class mask word
// 0 = 2, Chain Lightning. The cut is flat, on the pre-haste base cast time
// like Elemental Alacrity's, so it is applied to DefaultCast and handed
// back exactly when the aura fades; Chain Lightning's cooldown is zeroed
// (and any running one finished) for the same window.
func (shaman *Shaman) registerLightningMasteryCD() {
	if !shaman.Talents.LightningMastery {
		return
	}

	actionID := core.ActionID{SpellID: LightningMasterySpellId[0]}
	var lightningBolts []*core.Spell
	var chainLightning []*core.Spell
	var cutBy = map[*core.Spell]time.Duration{}
	var chainCD time.Duration

	lmAura := shaman.RegisterAura(core.Aura{
		Label:    "Lightning Mastery",
		ActionID: actionID,
		Duration: lightningMasteryDuration,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			lightningBolts = core.FilterSlice(shaman.Spellbook, func(spell *core.Spell) bool {
				return spell.SpellCode == SpellCode_ShamanLightningBolt
			})
			chainLightning = core.FilterSlice(shaman.Spellbook, func(spell *core.Spell) bool {
				return spell.SpellCode == SpellCode_ShamanChainLightning
			})
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range lightningBolts {
				cut := min(lightningMasteryCastTimeReduction, spell.DefaultCast.CastTime)
				cutBy[spell] = cut
				spell.DefaultCast.CastTime -= cut
			}
			for _, spell := range chainLightning {
				chainCD = spell.CD.Duration
				spell.CD.Duration = 0
				spell.CD.Reset()
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range lightningBolts {
				spell.DefaultCast.CastTime += cutBy[spell]
			}
			for _, spell := range chainLightning {
				spell.CD.Duration = chainCD
			}
		},
	})

	shaman.LightningMastery = shaman.RegisterSpell(core.SpellConfig{
		ActionID:       actionID,
		ClassSpellMask: ShamanSpellMaskLightningMastery,
		Flags:          core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    shaman.NewTimer(),
				Duration: time.Duration(LightningMasteryCooldownMS[0]) * time.Millisecond,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			lmAura.Activate(sim)
		},
	})

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: shaman.LightningMastery,
		Type:  core.CooldownTypeDPS,
	})
}

func (shaman *Shaman) registerNaturesSwiftnessCD() {
	if !shaman.Talents.NaturesSwiftness {
		return
	}
	actionID := core.ActionID{SpellID: 16188}
	cdTimer := shaman.NewTimer()
	cd := time.Minute * 3

	var affectedSpells []*core.Spell

	nsAura := shaman.RegisterAura(core.Aura{
		Label:    "Natures Swiftness",
		ActionID: actionID,
		Duration: core.NeverExpires,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			affectedSpells = core.FilterSlice(
				shaman.Spellbook,
				func(spell *core.Spell) bool {
					return spell != nil && spell.SpellSchool.Matches(core.SpellSchoolNature) && spell.DefaultCast.CastTime > 0
				},
			)
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) { spell.CastTimeMultiplier -= 1 })
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			core.Each(affectedSpells, func(spell *core.Spell) { spell.CastTimeMultiplier += 1 })
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell.SpellSchool.Matches(core.SpellSchoolNature) && spell.DefaultCast.CastTime > 0 {
				// Remove the buff and put skill on CD
				aura.Deactivate(sim)
				cdTimer.Set(sim.CurrentTime + cd)
				shaman.UpdateMajorCooldowns()
			}
		},
	})

	nsSpell := shaman.RegisterSpell(core.SpellConfig{
		ActionID:      actionID,
		Flags:         core.SpellFlagNoOnCastComplete,
		RequiredLevel: 1,
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    cdTimer,
				Duration: cd,
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			// A temporary cast speed buff already shortens the cast NS would
			// make instant, so the cooldown is better kept.
			return !shaman.HasTemporarySpellCastSpeedIncrease()
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			nsAura.Activate(sim)
		},
	})

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: nsSpell,
		Type:  core.CooldownTypeDPS,
		// A healer spends Nature's Swiftness by hand on an emergency heal;
		// autocast would burn it on the first cast of the fight.
		ShouldActivate: func(_ *core.Simulation, _ *core.Character) bool {
			return len(shaman.HealingWave) == 0
		},
	})
}

func (shaman *Shaman) applyFlurry() {
	if shaman.Talents.Flurry == 0 {
		return
	}

	talentAura := shaman.makeFlurryAura(shaman.Talents.Flurry)

	// This must be registered before the below trigger because in-game a crit weapon swing consumes a stack before the refresh, so you end up with:
	// 3 => 2
	// refresh
	// 2 => 3
	shaman.makeFlurryConsumptionTrigger(talentAura)

	shaman.RegisterAura(core.Aura{
		Label:    "Flurry Proc Trigger",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskMelee) && result.Outcome.Matches(core.OutcomeCrit) {
				talentAura.Activate(sim)
				if talentAura.IsActive() {
					talentAura.SetStacks(sim, 3)
				}
				return
			}
		},
	})
}

// These are separated out because of the T1 Shaman Tank 2P that can proc Flurry separately from the talent.
// It triggers the max-rank Flurry aura but with dodge, parry, or block.
// flurryAttackSpeed is the attack speed multiplier Flurry grants at a rank.
func flurryAttackSpeed(points int32) float64 {
	return 1 + flurryAttackSpeedPerRank*float64(points)
}

// flurryBuffDuration is the Flurry buff's SpellMisc DurationIndex 8 (15 s)
// in client 1.60.1.70707.
const flurryBuffDuration = 15 * time.Second

// flurryBuffSpellID is Flurry's buff: 1.60.1.70707 has one talent spell
// (16256) with a trait curve and one buff, 16257, at every rank.
func flurryBuffSpellID(_ int32) int32 { return 16257 }

func (shaman *Shaman) makeFlurryAura(points int32) *core.Aura {
	if points == 0 {
		return nil
	}

	spellID := flurryBuffSpellID(points)
	attackSpeed := flurryAttackSpeed(points)

	aura := shaman.GetOrRegisterAura(core.Aura{
		Label:     fmt.Sprintf("Flurry Proc (%d)", spellID),
		ActionID:  core.ActionID{SpellID: spellID},
		Duration:  flurryBuffDuration,
		MaxStacks: 3,
	})

	aura.NewExclusiveEffect("Flurry", true, core.ExclusiveEffect{
		Priority: attackSpeed,
		OnGain: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			shaman.MultiplyMeleeSpeed(sim, attackSpeed)
		},
		OnExpire: func(ee *core.ExclusiveEffect, sim *core.Simulation) {
			shaman.MultiplyMeleeSpeed(sim, 1/(attackSpeed))
		},
	})

	return aura
}

// With the Warden T1 2pc it's possible to have 2 different Flurry auras if using less than 5/5 points in Flurry.
// The two different buffs don't stack whatsoever. Instead the stronger aura takes precedence and each one is only refreshed by the corresponding triggers.
func (shaman *Shaman) makeFlurryConsumptionTrigger(flurryAura *core.Aura) *core.Aura {
	icd := core.Cooldown{
		Timer:    shaman.NewTimer(),
		Duration: time.Millisecond * 500,
	}
	return core.MakePermanent(shaman.GetOrRegisterAura(core.Aura{
		Label: fmt.Sprintf("Flurry Consume Trigger - %d", flurryAura.ActionID.SpellID),
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Remove a stack.
			if flurryAura.IsActive() && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) && icd.IsReady(sim) {
				icd.Use(sim)
				flurryAura.RemoveStack(sim)
			}
		},
	}))
}

func (shaman *Shaman) totemManaMultiplier() int32 {
	return 100 - 5*shaman.Talents.TotemicFocus
}

// elementalAlacrityCastTimeReduction is Elemental Alacrity's three
// ranks (talents/shaman.json node 104771): "Reduces the cast time of
// your Lightning Bolt and Chain Lightning spells by 0.17/0.33/0.50 sec."
// (trait curve 85216; 1.60.1.70755 took Lava Burst out of the text with
// the spell). A flat reduction to the pre-haste base cast time, applied
// once at registration - not a percentage, so it cannot reuse
// CastTimeMultiplier the way Nature's Swiftness does above.
var elementalAlacrityCastTimeReduction = [4]time.Duration{0, 170 * time.Millisecond, 330 * time.Millisecond, 500 * time.Millisecond}

func (shaman *Shaman) applyElementalAlacrity() {
	if shaman.Talents.ElementalAlacrity == 0 {
		return
	}

	reduction := elementalAlacrityCastTimeReduction[rankIndex(shaman.Talents.ElementalAlacrity, len(elementalAlacrityCastTimeReduction))]
	affectedSpellCodes := []int32{SpellCode_ShamanLightningBolt, SpellCode_ShamanChainLightning}
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if slices.Contains(affectedSpellCodes, spell.SpellCode) && spell.DefaultCast.CastTime > 0 {
			spell.DefaultCast.CastTime = max(0, spell.DefaultCast.CastTime-reduction)
		}
	})
}

// eyeOfTheStormPushbackReduction is Eye of the Storm's three ranks
// (talents/shaman.json node 104763): "Gives your Lightning Bolt and Chain
// Lightning spells a 23/47/70% chance to not lose casting time when you
// take damage." (trait curve 85224; Lava Burst left the text in
// 1.60.1.70755). sim/core/cast.go's applySpellPushback
// already reads Spell.PushbackReduction as exactly this chance to
// avoid a pushback entirely; this talent is the first to ever set it.
var eyeOfTheStormPushbackReduction = [4]float64{0, 0.23, 0.47, 0.70}

func (shaman *Shaman) applyEyeOfTheStorm() {
	if shaman.Talents.EyeOfTheStorm == 0 {
		return
	}

	reduction := eyeOfTheStormPushbackReduction[rankIndex(shaman.Talents.EyeOfTheStorm, len(eyeOfTheStormPushbackReduction))]
	affectedSpellCodes := []int32{SpellCode_ShamanLightningBolt, SpellCode_ShamanChainLightning}
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if slices.Contains(affectedSpellCodes, spell.SpellCode) {
			spell.PushbackReduction += reduction
		}
	})
}

// healingFocusPushbackReduction is Healing Focus's three ranks (node
// 104792): "Gives your healing spells a 23/47/70% chance to not lose
// casting time when you take damage." The healer takes raid-wide pulses
// mid-cast, and core's pushback reads this chance off the spell being
// cast. The modifier's client mask (16181 effect 0) names Healing Wave,
// Lesser Healing Wave and Chain Heal.
var healingFocusPushbackReduction = [4]float64{0, 0.23, 0.47, 0.70}

func (shaman *Shaman) applyHealingFocus() {
	if shaman.Talents.HealingFocus == 0 {
		return
	}
	reduction := healingFocusPushbackReduction[rankIndex(shaman.Talents.HealingFocus, len(healingFocusPushbackReduction))]
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if spell.ClassSpellMask&(ShamanSpellMaskHealingWave|ShamanSpellMaskLesserHealingWave|ShamanSpellMaskChainHeal) != 0 {
			spell.PushbackReduction += reduction
		}
	})
}

// lightningOverloadChance is Lightning Overload's three ranks
// (talents/shaman.json node 104759): "Gives your Lightning Bolt and
// Chain Lightning spells a 10/20/30% chance to cast a second, similar
// spell on the same target at no additional cost that causes half
// damage and no threat." lightning_bolt.go and chain_lightning.go call
// rollLightningOverload from inside their own ApplyEffects and, on a
// proc, deal a second hit through the SAME spell object with the rank's
// own overload roll and coefficient (the client's 4084xx rows, which the
// 1.60.1.70755 push left at half the old bolt's numbers, so "half damage"
// is now well under half), rather than this file registering a cloned
// spell: a second call through the original spell automatically
// carries every multiplier ("a second, similar spell") the primary
// hit already has - Concussion, Call of Thunder, Elemental Fury, gear,
// buffs - instead of a clone that has to be kept in sync by hand. The
// tooltip's "no threat" has no DPS effect in this engine (threat is
// tracked separately from the damage the sim reports) and is not
// modeled. The chances are trait curve 85227 (TraitDefinition 134220,
// spell 408438 effect 0), 10/20/30 since client 1.60.1.70755 (3/7/10
// before).
var lightningOverloadChance = [4]float64{0, 0.10, 0.20, 0.30}

// AtLightningOverloadCoefficient runs hit with spell's spell-power
// coefficient swapped for the overload row's own (LightningBoltOverload*
// and ChainLightningOverload*: 0.357 and 0.2855 at the top ranks), then
// restores it. Exported so the elemental package's tests can check the
// swap without forcing the proc. The overload is the cast rank's own spell,
// so the swapped coefficient takes Forever's level-gap rule
// (core.LevelPenalty) at the cast rank's learn level, as the bolt's does.
func (shaman *Shaman) AtLightningOverloadCoefficient(spell *core.Spell, coefficient float64, hit func()) {
	enteringCoefficient := spell.BonusCoefficient
	spell.BonusCoefficient = coefficient * core.LevelPenalty(spell.RequiredLevel, int(shaman.Level))
	hit()
	spell.BonusCoefficient = enteringCoefficient
}

func (shaman *Shaman) rollLightningOverload(sim *core.Simulation) bool {
	if shaman.Talents.LightningOverload == 0 {
		return false
	}
	return sim.Proc(lightningOverloadChance[rankIndex(shaman.Talents.LightningOverload, len(lightningOverloadChance))], "Lightning Overload")
}

// mentalDexterityAttackPowerPercent is Mental Dexterity's three ranks
// (talents/shaman.json node 104755) after Blizzard's 10 November hotfix
// (t/2403040, Enhancement): "Intellect to Attack Power conversion ratio
// reduced to 33/66/100% (was 50/100/150%)". Push 113722 states it in the
// 1.60.1.70938 data: trait curve 85272 (CurvePoint 251264 to 251266) is
// 33/66/100 for spell 415140 effect 0. The generated tables carry no trait
// curve, only the top rank's amount, so TestMentalDexterityIsTheClientRow
// checks rank 3 against the vendored client row and the curve's lower
// points stay stated here.
var mentalDexterityAttackPowerPercent = [4]float64{0, 0.33, 0.66, 1.0}

func (shaman *Shaman) applyMentalDexterity() {
	if shaman.Talents.MentalDexterity == 0 {
		return
	}
	shaman.AddStatDependency(stats.Intellect, stats.AttackPower, mentalDexterityAttackPowerPercent[rankIndex(shaman.Talents.MentalDexterity, len(mentalDexterityAttackPowerPercent))])
}

// mentalQuicknessSpellDamagePercent is Mental Quickness's two ranks
// (talents/shaman.json node 104744): "Increases your spell damage and
// healing by up to 15/30% of your Intellect." Both stats.SpellDamage
// and stats.HealingPower get the dependency because the tooltip names
// both (client 30812: aura 174 damage 30 and aura 175 healing 30).
var mentalQuicknessSpellDamagePercent = [3]float64{0, 0.15, 0.30}

func (shaman *Shaman) applyMentalQuickness() {
	if shaman.Talents.MentalQuickness == 0 {
		return
	}
	pct := mentalQuicknessSpellDamagePercent[rankIndex(shaman.Talents.MentalQuickness, len(mentalQuicknessSpellDamagePercent))]
	shaman.AddStatDependency(stats.Intellect, stats.SpellDamage, pct)
	shaman.AddStatDependency(stats.Intellect, stats.HealingPower, pct)
}

// applyShamanisticFocus is Shamanistic Focus's one rank
// (talents/shaman.json node 104749, max_rank 1): "Reduces the mana
// cost of your Shock and Lightning Shield spells by 45%." Matches the
// same subtractive-percentage-points-from-100 convention Convection's
// own ManaCostOptions.Multiplier already uses in shocks.go, applied
// after the fact so it stacks with Convection instead of overwriting it.
func (shaman *Shaman) applyShamanisticFocus() {
	if !shaman.Talents.ShamanisticFocus {
		return
	}

	affectedSpellCodes := []int32{SpellCode_ShamanEarthShock, SpellCode_ShamanFlameShock, SpellCode_ShamanFrostShock, SpellCode_ShamanLightningShield}
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if slices.Contains(affectedSpellCodes, spell.SpellCode) && spell.Cost != nil {
			spell.Cost.Multiplier -= 45
		}
	})
}

// applySpiritWeapons is Spirit Weapons's one rank (talents/shaman.json
// node 104745, max_rank 1): "Gives a chance to parry enemy melee
// attacks, reduces all threat generated by your attacks by 30% while
// Rockbiter Weapon is not active, and increases all threat generated
// by 30% while Rockbiter Weapon is active." Only the parry grant is
// modeled: sim/core/character.go already gives every character a
// baseline 5% stats.Parry that only matters once PseudoStats.CanParry
// is true, and this is Elemental/Enhancement DPS-relevant because
// Improved Stormstrike's cooldown reset triggers on exactly this -
// the shaman's own Dodge or Parry outcome against an incoming attack
// (applyImprovedStormstrike below). The threat halves are a threat
// mechanic this engine's DPS sim does not compute and are not modeled.
func (shaman *Shaman) applySpiritWeapons() {
	if !shaman.Talents.SpiritWeapons {
		return
	}
	shaman.PseudoStats.CanParry = true
}

// improvedStormstrikeChance is Improved Stormstrike's two ranks
// (talents/shaman.json node 104742, prereq Stormstrike 1/1): "When you
// Stormstrike, you have a 50/100% chance to gain 50% mana regeneration
// while casting spells for 15 sec, and Stormstrike's cooldown has a
// 50/100% chance to reset each time you Dodge or Parry." Both halves
// share one roll chance per rank in the client text, so one table
// drives both triggers below.
var improvedStormstrikeChance = [3]float64{0, 0.5, 1.0}

func (shaman *Shaman) applyImprovedStormstrike() {
	if shaman.Talents.ImprovedStormstrike == 0 {
		return
	}
	chance := improvedStormstrikeChance[rankIndex(shaman.Talents.ImprovedStormstrike, len(improvedStormstrikeChance))]

	// "50% mana regeneration while casting" is the same mechanic
	// Priest's Meditation/Shadow Form grant through
	// PseudoStats.SpiritRegenRateCasting (sim/priest/talents.go); here
	// it is a 15-second buff rather than a passive, triggered off
	// Stormstrike rather than always active.
	manaRegenAura := shaman.RegisterAura(core.Aura{
		Label:    "Improved Stormstrike",
		ActionID: core.ActionID{SpellID: ImprovedStormstrikeSpellId[0]},
		Duration: time.Second * 15,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			shaman.PseudoStats.SpiritRegenRateCasting += 0.5
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			shaman.PseudoStats.SpiritRegenRateCasting -= 0.5
		},
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Improved Stormstrike Trigger",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanStormstrike && sim.Proc(chance, "Improved Stormstrike Mana Regen") {
				manaRegenAura.Activate(sim)
			}
		},
		OnSpellHitTaken: func(_ *core.Aura, sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			if shaman.Stormstrike == nil || !result.Outcome.Matches(core.OutcomeDodge|core.OutcomeParry) {
				return
			}
			if sim.Proc(chance, "Improved Stormstrike Reset") {
				shaman.Stormstrike.CD.Timer.Set(sim.CurrentTime)
			}
		},
	}))
}

// Maelstrom Weapon (node 104741, five ranks) after Blizzard's 10 November
// hotfix (t/2403040, Enhancement): "Maelstrom Weapon now grants 20% reduced
// cast time and Mana cost per application at all ranks (was 4/8/12/16/20%
// reduced cast time and Mana cost), and chance to activate now increases
// with rank and activates 6/7/8/9/10 times per minute (was 20 times per
// minute regardless of rank)." The tooltip line that follows is the PPM
// rule on the main hand's speed: "5 points ... a 3.6 speed weapon ... 60%
// chance to activate on swing", 10 x 3.6 / 60. Push 113722 states both in
// the 1.60.1.70938 data: curve 85306 is -20 at every rank (408498 effect 0;
// the stack 408505 takes -20 off cast time and cost, five stacks, 30 s) and
// a new curve 128299 (TraitDefinitionEffectPoints 25235) gives 408498 effect
// 1 its 6/7/8/9/10 by rank. TestMaelstromWeaponIsTheClientRow checks the
// stack against the vendored client rows; the rate stays stated here, since
// the generated tables carry no trait curve.
//
// 408498 is used as the per-rank display id (matching talents_auto_gen.go's
// TalentSpellIDs, not the "Maelstrom Weapon"-named spell 409946 the
// constants generator picked instead - 409946 is a wrapper that just
// applies 408498, per its own aura/amount pair in that same file).
const maelstromWeaponPerStackPercent = int32(20)
const maelstromWeaponDisplaySpellId = 408498
const maelstromWeaponMaxStacks = int32(5)
const maelstromWeaponDuration = 30 * time.Second

// maelstromWeaponPPM is the rate by rank, 6/7/8/9/10 a minute.
var maelstromWeaponPPM = [6]float64{0, 6, 7, 8, 9, 10}

// MaelstromWeaponChance is the chance a damaging hit by spell grants a
// Maelstrom Weapon stack: a melee hit rolls the rank's rate on the weapon's
// speed, and Lightning Bolt, once Totem of the Storm lets it trigger the
// talent, the main hand's chance less the relic's reduction.
func (shaman *Shaman) maelstromWeaponChance(spell *core.Spell) float64 {
	switch {
	case spell.ProcMask.Matches(core.ProcMaskMelee):
		return shaman.maelstromWeaponPPMM.Chance(spell.ProcMask)
	case spell.SpellCode == SpellCode_ShamanLightningBolt:
		return shaman.LightningBoltMaelstromFactor * shaman.maelstromWeaponPPMM.Chance(core.ProcMaskMeleeMHAuto)
	default:
		return 0
	}
}

func (shaman *Shaman) applyMaelstromWeapon() {
	if shaman.Talents.MaelstromWeapon == 0 {
		return
	}

	perStackPercent := maelstromWeaponPerStackPercent
	perStackCastFraction := float64(perStackPercent) / 100.0
	ppm := maelstromWeaponPPM[rankIndex(shaman.Talents.MaelstromWeapon, len(maelstromWeaponPPM))]

	var maelstromProc core.ProcSource
	var lightningBoltSpells []*core.Spell
	shaman.OnSpellRegistered(func(spell *core.Spell) {
		if spell.SpellCode == SpellCode_ShamanLightningBolt {
			lightningBoltSpells = append(lightningBoltSpells, spell)
		}
	})

	maelstromAura := shaman.RegisterAura(core.Aura{
		Label:     "Maelstrom Weapon",
		ActionID:  core.ActionID{SpellID: maelstromWeaponDisplaySpellId},
		Duration:  maelstromWeaponDuration,
		MaxStacks: maelstromWeaponMaxStacks,
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			delta := newStacks - oldStacks
			for _, spell := range lightningBoltSpells {
				if spell.Cost != nil {
					spell.Cost.Multiplier -= delta * perStackPercent
				}
				spell.CastTimeMultiplier -= float64(delta) * perStackCastFraction
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// A new stack resets the aura's duration, so comparing the
			// remaining time to the full duration let a bolt cast at a
			// stack's own moment (the rotation acts right after the
			// swing that gave the fifth) keep every stack. Only a bolt
			// whose own hit gave the stack (Totem of the Storm) keeps it.
			if maelstromProc.IsFrom(sim, spell) {
				return
			}
			if spell.SpellCode != SpellCode_ShamanLightningBolt {
				return
			}
			aura.Deactivate(sim)
		},
	})
	shaman.MaelstromWeaponAura = maelstromAura

	// A dormant marker carries the talent's rank as its ActionID tag (the
	// stacking buff keeps the bare id), so a rotation can tell a partial
	// Maelstrom Weapon, whose five-stack Lightning Bolt still costs mana,
	// from 5/5 with auraIsKnown, as mage reads Missile Barrage's rank. It is
	// never activated: auraIsKnown only asks whether the aura is registered,
	// and a tagged permanent trigger would print a 100%-uptime "Maelstrom
	// Weapon" line in the aura metrics (sim-accuracy round 20).
	shaman.RegisterAura(core.Aura{
		Label:    "Maelstrom Weapon Rank",
		ActionID: core.ActionID{SpellID: maelstromWeaponDisplaySpellId}.WithTag(shaman.Talents.MaelstromWeapon),
		Duration: core.NeverExpires,
	})

	core.MakePermanent(shaman.RegisterAura(core.Aura{
		Label: "Maelstrom Weapon Trigger",
		OnReset: func(_ *core.Aura, _ *core.Simulation) {
			shaman.maelstromWeaponPPMM = shaman.AutoAttacks.NewPPMManager(ppm, core.ProcMaskMelee)
		},
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			chance := shaman.maelstromWeaponChance(spell)
			if chance == 0 || result.Damage <= 0 {
				return
			}
			if !sim.Proc(chance, "Maelstrom Weapon") {
				return
			}
			maelstromProc = core.ProcSource{Spell: spell, At: sim.CurrentTime}
			maelstromAura.Activate(sim)
			maelstromAura.AddStack(sim)
		},
	}))
}

// registerRageOfTheFarseer is the Enhancement tree's tier-6 bool
// talent (talents/shaman.json node 104740, max_rank 1, prereq Mental
// Quickness 2/2): "Increases your attack speed by 30% for 25 sec." -
// an activated burst cooldown with a 180000ms (3 min) cooldown that is
// datamined (spellconst/shaman.json spell 425336's SpellCooldowns.csv
// row) rather than stated in the rank text. Melee attack speed only:
// an earlier revision also raised casting speed, on the strength of
// pre-beta datamining, and Forever's 24 September 2026 beta notes
// removed exactly that ("Rage of the Farseer no longer speeds up your
// spellcasting"); build 1.60.1.70009's own rank text names attack
// speed alone.
func (shaman *Shaman) registerRageOfTheFarseer() {
	if !shaman.Talents.RageOfTheFarseer {
		return
	}

	actionID := core.ActionID{SpellID: RageOfTheFarseerSpellId[0]}
	const hasteBonus = 1.30
	cdTimer := shaman.NewTimer()

	rotfAura := shaman.RegisterAura(core.Aura{
		Label:    "Rage of the Farseer",
		ActionID: actionID,
		Duration: time.Second * 25,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			shaman.MultiplyAttackSpeed(sim, hasteBonus)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			shaman.MultiplyAttackSpeed(sim, 1/hasteBonus)
		},
	})

	shaman.RageOfTheFarseer = shaman.RegisterSpell(core.SpellConfig{
		ActionID:        actionID,
		Flags:           SpellFlagShaman | core.SpellFlagAPL | core.SpellFlagNoOnCastComplete,
		RequiredLevel:   1,
		RelatedSelfBuff: rotfAura,
		Cast: core.CastConfig{
			// FOREVER: spellconst/shaman.json spell 425336's gcd_ms is 0 -
			// a cooldown-only burst ability the client flags GCD-less, the
			// same shape as Warlock's Bane of Havoc.
			DefaultCast: core.Cast{GCD: 0},
			CD: core.Cooldown{
				Timer:    cdTimer,
				Duration: time.Minute * 3,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			rotfAura.Activate(sim)
		},
	})

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: shaman.RageOfTheFarseer,
		Type:  core.CooldownTypeDPS,
	})
}

// applyUnmodeledTalents reads every remaining talent proto field this
// package does not otherwise touch, each with the reason it is not
// worth a DPS-sim behaviour. "Every talent the engine does not model
// is named with the reason rather than dropped" (AGENTS.md).
func (shaman *Shaman) applyUnmodeledTalents() {
	t := shaman.Talents
	_ = t.ElementalWarding      // reduces damage taken from Fire/Frost/Nature; no outgoing-DPS effect.
	_ = t.ElementalReach        // spell range and Flame Shock range only; the sim has no positioning.
	_ = t.Earthbound            // Earthbind Totem immobilize is a CC utility, not damage.
	_ = t.EarthsGrasp           // Stoneclaw Totem health and Earthbind Totem radius; no DPS effect.
	_ = t.ImprovedGhostWolf     // Ghost Wolf cast time and indoor use; a travel buff, not combat.
	_ = t.ImprovedReincarnation // Reincarnation cooldown and return amount; the sim has no death, so no ankh.
	_ = t.AncestralHealing      // +armor on a healed target for 15 s after a healing crit; the raid damage model's hits are plain health loss that ignores armor, so it changes no healing outcome.
}

// rankIndex clamps a talent rank to a per-rank table's last entry, the
// same guard sim/mage/talents.go carries: a talent string written for an
// older tree can carry a rank the current table does not have, and a
// panic there takes the whole character build down with it.
func rankIndex(rank int32, tableLen int) int {
	if i := int(rank); i >= 0 && i < tableLen {
		return i
	}
	return tableLen - 1
}
