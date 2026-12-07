package rogue

import (
	"github.com/wowsims/classic/sim/common/clientdamage"
	"github.com/wowsims/classic/sim/core"
)

// The client's damage for every rogue ability that has a flat, direct or
// periodic amount, one clientdamage.Effect per rank, indexed by the same
// rank label as the ability files. Where the generated <Spell>BaseDamage
// row is the effect the ability rolls for the ids it registers, the table
// is read from it; the rest are stated from the client file, per the
// comment above each. spellconst_damage_test.go checks every rank against
// the vendored client file. A weapon-percent spell's weapon share is
// modelled in its ability file; the table here is only the flat the
// client adds to it. The per-combo-point terms the client's rank text
// states (Eviscerate, Rupture) are not in the vendored file's columns and
// stay in their ability files.

var (
	SinisterStrikeDamage = generatedDamage(SinisterStrikeBaseDamage[:], SinisterStrikePointsPerLevel[:], SinisterStrikeLevel[:], SinisterStrikeMaxLevel[:])
	AmbushDamage         = generatedDamage(AmbushBaseDamage[:], AmbushPointsPerLevel[:], AmbushLevel[:], AmbushMaxLevel[:])
	RuptureTickDamage    = generatedDamage(RuptureBaseDamage[:], RupturePointsPerLevel[:], RuptureLevel[:], RuptureMaxLevel[:])
	GougeDamage          = generatedDamage(GougeBaseDamage[:], GougePointsPerLevel[:], GougeLevel[:], GougeMaxLevel[:])
	KickDamage           = generatedDamage(KickBaseDamage[:], KickPointsPerLevel[:], KickLevel[:], KickMaxLevel[:])

	// BackstabDamage is indexed by the engine's rank: the generator
	// emits the client's nine, rank 9 being the AQ id (25300) the engine's
	// eighth slot casts with AQ content.
	BackstabDamage = engineRanks(
		generatedDamage(BackstabBaseDamage[:], BackstabPointsPerLevel[:], BackstabLevel[:], BackstabMaxLevel[:]),
		8, core.TernaryInt(core.IncludeAQ, BackstabRanks, BackstabRanks-1))

	// EviscerateDamage is indexed by the engine's rank; its ninth slot is
	// the AQ rank (31016) or, without AQ content, rank 8's terms.
	EviscerateDamage = engineRanks(
		generatedDamage(EviscerateBaseDamage[:], EvisceratePointsPerLevel[:], EviscerateLevel[:], EviscerateMaxLevel[:]),
		EviscerateRanks, core.TernaryInt(core.IncludeAQ, EviscerateRanks, EviscerateRanks-1))
)

func generatedDamage(rolls [][]float64, perLevel []float64, spellLevels, maxLevels []int) []clientdamage.Effect {
	return clientdamage.FromTable(rolls, perLevel, spellLevels, maxLevels)
}

// engineRanks keeps ranks 0 through topRank-1 of a generated table and
// puts the table's clientTopRank in slot topRank, the way the engine's
// top rank slot follows the AQ content flag.
func engineRanks(effects []clientdamage.Effect, topRank, clientTopRank int) []clientdamage.Effect {
	ranks := append([]clientdamage.Effect(nil), effects[:topRank]...)
	return append(ranks, effects[clientTopRank])
}

// MutilateDamage is effect 121's flat bonus of the hand strikes (399960,
// 1241585, 1241586 and their off-hand twins): the generated
// MutilateBaseDamage reads a mix of the talent spell and its sub-spells.
var MutilateDamage = [mutilateRanks + 1]clientdamage.Effect{
	{},
	{Amount: 44, SpellLevel: 40},
	{Amount: 63, SpellLevel: 50},
	{Amount: 88, SpellLevel: 60},
}

// GarroteTickDamage is the per-tick amount of the spellbook ids the engine
// registers (703, 8631-8633, 11289, 11290). The generated GarroteBaseDamage
// reads the 462724-462730 family, which client 1.60.1.71309 left at 24 to 92
// a tick while it raised the spellbook ids to 28 to 109.
var GarroteTickDamage = []clientdamage.Effect{
	{},
	{Amount: 28, SpellLevel: 14},
	{Amount: 40, SpellLevel: 22},
	{Amount: 55, SpellLevel: 30},
	{Amount: 70, SpellLevel: 38},
	{Amount: 87, SpellLevel: 46},
	{Amount: 109, SpellLevel: 54},
}

// InstantPoisonDamage is the roll of the "Instant Poison" damage spells
// (8680, 8685, 8689, 11335, 11336, 11337), where the client keeps the
// proc's hit apart from the weapon-enchant spells the engine registers
// (8679 and the rest). Each is about a quarter of its centre wide; client
// 1.60.1.71309 raised every rank by about a fifth (88 to 106 at rank 6).
var InstantPoisonDamage = [instantPoisonRanks + 1]clientdamage.Effect{
	{},
	{Amount: 18, Variance: 0.272727, SpellLevel: 20},
	{Amount: 28, Variance: 0.235294, SpellLevel: 28},
	{Amount: 40, Variance: 0.24, SpellLevel: 36},
	{Amount: 61, Variance: 0.236842, SpellLevel: 44},
	{Amount: 85, Variance: 0.247619, SpellLevel: 52},
	{Amount: 106, Variance: 0.276923, SpellLevel: 60},
}

// DeadlyPoisonTickDamage is the per-tick amount of the spells Forever's
// Deadly Poison enchants apply (SpellItemEnchantment 7, 8, 626, 627, 2630
// trigger 2818, 2819, 11353, 11354, 25349), indexed by the engine's rank;
// its fifth slot is the AQ rank or, without AQ content, rank 4's amount.
// The 434312-434316 family the generated constants name is Season of
// Discovery's (9 to 34 a tick) and no Forever enchant applies it.
var DeadlyPoisonTickDamage = [deadlyPoisonRanks + 1]clientdamage.Effect{
	{},
	{Amount: 6, SpellLevel: 30},
	{Amount: 9, SpellLevel: 38},
	{Amount: 14, SpellLevel: 46},
	{Amount: 18, SpellLevel: 54},
	core.Ternary(core.IncludeAQ, clientdamage.Effect{Amount: 23, SpellLevel: 60}, clientdamage.Effect{Amount: 18, SpellLevel: 54}),
}

const (
	instantPoisonRanks = 6
	deadlyPoisonRanks  = 5
)
