package elemental

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common/clientsetbonus"
	"github.com/wowsims/classic/sim/common/clientsetbonus/clientsetbonustest"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/shaman"
)

var spiritcallersStormSetID = shaman.ItemSetTheSpiritcallersStorm.ID

// spiritcallersStormShaman is an elemental shaman wearing pieces of The
// Spiritcaller's Storm.
func spiritcallersStormShaman(t *testing.T, race proto.Race, talents string, pieces int) *shaman.Shaman {
	t.Helper()
	player := core.WithSpec(&proto.Player{
		Class:         proto.Class_ClassShaman,
		Race:          race,
		Level:         60,
		Buffs:         core.FullBuffs.Player,
		TalentsString: talents,
	}, &proto.Player_ElementalShaman{
		ElementalShaman: &proto.ElementalShaman{Options: &proto.ElementalShaman_Options{}},
	})
	sim := clientsetbonustest.PrePulledSim(t, player, spiritcallersStormSetID, pieces)
	agent, ok := sim.Raid.Parties[0].Players[0].(shaman.ShamanAgent)
	if !ok {
		t.Fatal("the raid's first player is not a shaman agent")
	}
	return agent.GetShaman()
}

// The flat bonuses are read on an Orc with no talents, so no racial or
// talent multiplier scales the set's amounts.
func TestSpiritcallersStormFlatBonusesMatchTheRows(t *testing.T) {
	clientsetbonustest.AssertAutomaticTotalsAtTwoAndFour(t, spiritcallersStormSetID, func(pieces int) *core.Character {
		return spiritcallersStormShaman(t, proto.Race_RaceOrc, "", pieces).GetCharacter()
	})
}

// 5P: "Reduces the cooldown on your Lightning Mastery spell by 30 sec"
// (client 1.60.1.71309; Lava Burst, which no shaman can learn, before).
func TestSpiritcallersStormFivePieceShortensLightningMastery(t *testing.T) {
	row := clientsetbonus.SpellAt(spiritcallersStormSetID, clientsetbonus.FivePieces)
	want := time.Duration(core.MustClientSpellRow(row).Effects[0].Points) * time.Millisecond
	talents := elementalTalentString(nodeLightningMastery, 1)

	four := spiritcallersStormShaman(t, proto.Race_RaceOrc, talents, 4)
	five := spiritcallersStormShaman(t, proto.Race_RaceOrc, talents, 5)
	if got := five.LightningMastery.CD.Duration - four.LightningMastery.CD.Duration; got != want {
		t.Errorf("five pieces change Lightning Mastery's cooldown by %v, the row says %v", got, want)
	}
}
