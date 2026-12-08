package core

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

// A weave rotation steps in and out of melee, so it has to ask where it
// stands: distanceToTarget reads the unit's own distance, in the sim's yards.
func TestValueDistanceToTargetReadsTheUnitsDistance(t *testing.T) {
	sim := &Simulation{}
	unit := &Unit{DistanceFromTarget: 11.67}
	rot := &APLRotation{unit: unit}

	value := rot.newValueDistanceToTarget(&proto.APLValueDistanceToTarget{})
	if value.Type() != proto.APLValueType_ValueTypeFloat {
		t.Fatalf("type = %v, want float", value.Type())
	}
	if got := value.GetFloat(sim); got != 11.67 {
		t.Fatalf("distanceToTarget = %v, want 11.67", got)
	}
	unit.DistanceFromTarget = 5
	if got := value.GetFloat(sim); got != 5 {
		t.Fatalf("distanceToTarget after a walk = %v, want 5", got)
	}
}

// autoTimeSinceLast is the weave's clock: "Auto Shot has gone off since my
// last swing" is since(Ranged) < since(MainHand). Before the first attack of a
// kind it reads as never, so a rotation that waits for one does not mistake
// the pull for a recent attack.
func TestValueAutoTimeSinceLastReadsEachWeaponsLastAttack(t *testing.T) {
	sim := &Simulation{CurrentTime: 10 * time.Second}
	unit := &Unit{}
	unit.AutoAttacks.mh.markAttacked(7 * time.Second)
	unit.AutoAttacks.oh.markAttacked(8 * time.Second)
	unit.AutoAttacks.ranged.markAttacked(9500 * time.Millisecond)
	rot := &APLRotation{unit: unit}

	for _, tc := range []struct {
		kind proto.APLValueAutoTimeSinceLast_AttackType
		want time.Duration
	}{
		{proto.APLValueAutoTimeSinceLast_MainHand, 3 * time.Second},
		{proto.APLValueAutoTimeSinceLast_OffHand, 2 * time.Second},
		{proto.APLValueAutoTimeSinceLast_Melee, 2 * time.Second},
		{proto.APLValueAutoTimeSinceLast_Ranged, 500 * time.Millisecond},
		{proto.APLValueAutoTimeSinceLast_Any, 500 * time.Millisecond},
	} {
		value := rot.newValueAutoTimeSinceLast(&proto.APLValueAutoTimeSinceLast{AutoType: tc.kind})
		if value.Type() != proto.APLValueType_ValueTypeDuration {
			t.Fatalf("%v: type = %v, want duration", tc.kind, value.Type())
		}
		if got := value.GetDuration(sim); got != tc.want {
			t.Errorf("autoTimeSinceLast(%v) = %s, want %s", tc.kind, got, tc.want)
		}
	}
}

func TestValueAutoTimeSinceLastIsNeverBeforeTheFirstAttack(t *testing.T) {
	sim := &Simulation{CurrentTime: 2 * time.Second}
	unit := &Unit{}
	unit.AutoAttacks.mh.markAttacked(time.Second)
	rot := &APLRotation{unit: unit}

	ranged := rot.newValueAutoTimeSinceLast(&proto.APLValueAutoTimeSinceLast{AutoType: proto.APLValueAutoTimeSinceLast_Ranged})
	if got := ranged.GetDuration(sim); got != NeverExpires {
		t.Errorf("autoTimeSinceLast(Ranged) with no shot yet = %s, want never", got)
	}
	any := rot.newValueAutoTimeSinceLast(&proto.APLValueAutoTimeSinceLast{AutoType: proto.APLValueAutoTimeSinceLast_Any})
	if got := any.GetDuration(sim); got != time.Second {
		t.Errorf("autoTimeSinceLast(Any) = %s, want the main hand's 1s", got)
	}

	unit.AutoAttacks.resetLastAttacks()
	main := rot.newValueAutoTimeSinceLast(&proto.APLValueAutoTimeSinceLast{AutoType: proto.APLValueAutoTimeSinceLast_MainHand})
	if got := main.GetDuration(sim); got != NeverExpires {
		t.Errorf("autoTimeSinceLast(MainHand) after an iteration reset = %s, want never", got)
	}
}
