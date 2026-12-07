package item_sets

// The Forever class variants of the Tier 0 sets, and the Soulforge and
// Virtuous sets, which carry the same bonus spells at the same models.
func init() {
	registerClientSets(
		// Feralheart Raiment.
		clientSet{
			id:     1667,
			models: map[int32]bonusModel{450608: wildheartReturns},
			noSim:  map[int32]string{1302708: noSimStruckUtility},
		},
		// Beastmaster Armor.
		clientSet{
			id:     1669,
			models: map[int32]bonusModel{450577: manaOnAutoattack},
			noSim:  map[int32]string{1302712: noSimStruckUtility},
		},
		// Sorcerer's Regalia.
		clientSet{
			id:     1671,
			models: map[int32]bonusModel{450527: manaOnSpellcast},
			noSim:  map[int32]string{27867: noSimStruckUtility},
		},
		// Soulforge Armor.
		clientSet{
			id:     1673,
			models: map[int32]bonusModel{450625: spellPowerBurst},
			noSim:  map[int32]string{1302716: noSimStruckUtility},
		},
		// Vestments of the Virtuous.
		clientSet{
			id:     1675,
			models: map[int32]bonusModel{450576: manaOnSpellcast},
			noSim:  map[int32]string{27778: noSimStruckUtility},
		},
		// Darkmantle Armor.
		clientSet{
			id:     1676,
			models: map[int32]bonusModel{27787: resourceOnMeleeHit},
			noSim: map[int32]string{
				21347:   noSimMovement,
				1302698: noSimStruckUtility,
			},
		},
		// The Five Thunders.
		clientSet{
			id:     1679,
			models: map[int32]bonusModel{450626: spellPowerBurst},
			noSim:  map[int32]string{1302718: noSimStruckUtility},
		},
		// Deathmist Raiment.
		clientSet{
			id: 1681,
			noSim: map[int32]string{
				450585: noSimSelfHeal,
				27780:  noSimStruckUtility,
			},
		},
		// Battlegear of Heroism.
		clientSet{
			id:     1778,
			models: map[int32]bonusModel{450587: resourceOnMeleeHit},
			noSim: map[int32]string{
				21347:   noSimMovement,
				1302721: noSimStruckUtility,
			},
		},
		// The vanilla ids of the Tier 0.5 class sets (511 to 519) left Phase 1
		// in client 1.60.1.71309: no obtainable piece carries them, and the
		// Forever variants above hold all eight pieces.
	)
}
