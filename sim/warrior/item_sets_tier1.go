package warrior

import (
	"github.com/wowsims/classic/sim/common/clientsetbonus"
	"github.com/wowsims/classic/sim/core"
)

// tier1ClassMasks says which engine spell each family of the Warrior 5P
// rows is: Bloodrage (client word 0, 256) and Last Stand (word 1, bit 19).
// Client 1.60.1.71309 moved the 5P bonuses from Recklessness and Shield
// Wall to these.
var tier1ClassMasks = core.ClassMaskTable{
	{Client: core.ClientClassMask{256}, Engine: WarriorSpellMaskBloodrage},
	{Client: core.ClientClassMask{0, 1 << 19}, Engine: WarriorSpellMaskLastStand},
}

// Battlegear of Glory is Forever's Tier 1 Arms and Fury warrior set (client
// ItemSet 2102, build 1.60.1.70009). The 2-piece haste and the 4-piece
// attack power against Humanoids are flat bonuses applied from the
// client's rows.
const (
	battlegearOfGlorySetID      int32 = 2102
	battlegearIntimidatingShout int32 = 1301069
	battlegearBloodrageBonus    int32 = 1301721
	battleplateOfGlorySetID     int32 = 2103
	battleplateChallengingShout int32 = 1301071
	battleplateLastStandBonus   int32 = 1301722
)

var ItemSetBattlegearOfGlory = core.NewClientItemSet(core.ClientSetModel{
	ID: battlegearOfGlorySetID,
	Effects: map[int32]core.ApplyEffect{
		// Reduces the cooldown on your Bloodrage ability by 30 sec.
		battlegearBloodrageBonus: clientsetbonus.StaticMod(battlegearOfGlorySetID, clientsetbonus.FivePieces, tier1ClassMasks),
	},
	NoSim: map[int32]string{
		battlegearIntimidatingShout: "reduces the cooldown of Intimidating Shout, crowd control the sim never casts",
	},
})

// Battleplate of Glory is Forever's Tier 1 Protection warrior set (client
// ItemSet 2103). The 2-piece defense and the 4-piece expertise are flat
// bonuses applied from the client's rows.
var ItemSetBattleplateOfGlory = core.NewClientItemSet(core.ClientSetModel{
	ID: battleplateOfGlorySetID,
	Effects: map[int32]core.ApplyEffect{
		// Reduces the cooldown on your Last Stand ability by 60 sec.
		battleplateLastStandBonus: clientsetbonus.StaticMod(battleplateOfGlorySetID, clientsetbonus.FivePieces, tier1ClassMasks),
	},
	NoSim: map[int32]string{
		battleplateChallengingShout: "reduces the cooldown of Challenging Shout, a taunt the sim never casts",
	},
})
