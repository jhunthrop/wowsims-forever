package core

import (
	"math"
	"testing"
	"time"
)

// walkSim is movementSim with no encounter movement: the only walking is
// the test's own MoveTo.
func walkSim(t *testing.T) (*Simulation, *Unit) {
	t.Helper()
	return movementSim(t, nil)
}

// stepUntilStopped runs the event loop until the unit stops walking or
// the deadline passes, and returns when it stopped.
func stepUntilStopped(t *testing.T, sim *Simulation, unit *Unit, deadline time.Duration) time.Duration {
	t.Helper()
	for unit.IsMoving() && sim.CurrentTime < deadline {
		if sim.Step() {
			break
		}
	}
	if unit.IsMoving() {
		t.Fatalf("still walking at %s (distance %v)", sim.CurrentTime, unit.DistanceFromTarget)
	}
	return sim.CurrentTime
}

// A walk to a distance that is not a whole number of yards away used to
// stop one partial yard short and never end: the steps were whole yards
// and the walk only ended on an exact match. A weave walks from melee (5)
// to the ranged minimum (11.67), so it must arrive exactly, at the unit's
// speed (7 yd/s).
func TestMoveToArrivesExactlyAtAFractionalDistance(t *testing.T) {
	sim, unit := walkSim(t)
	start := sim.CurrentTime

	unit.MoveTo(MinRangedAttackDistance, sim)
	if !unit.IsMoving() {
		t.Fatal("IsMoving() = false right after MoveTo")
	}
	stopped := stepUntilStopped(t, sim, unit, 5*time.Second)

	if unit.DistanceFromTarget != MinRangedAttackDistance {
		t.Errorf("DistanceFromTarget = %v, want exactly %v", unit.DistanceFromTarget, MinRangedAttackDistance)
	}
	want := DurationFromSeconds((MinRangedAttackDistance - 5) / 7)
	if got := stopped - start; absDuration(got-want) > time.Millisecond {
		t.Errorf("walk took %s, want %s at 7 yd/s", got, want)
	}

	unit.MoveTo(MaxMeleeAttackDistance, sim)
	stepUntilStopped(t, sim, unit, 10*time.Second)
	if unit.DistanceFromTarget != MaxMeleeAttackDistance {
		t.Errorf("walking back in: DistanceFromTarget = %v, want %v", unit.DistanceFromTarget, MaxMeleeAttackDistance)
	}
}

// A speed buff that lands during a walk speeds up the rest of it: each
// yard is timed at the speed the unit has when it starts that yard.
func TestMoveToPicksUpASpeedChangeMidWalk(t *testing.T) {
	sim, unit := walkSim(t)
	start := sim.CurrentTime
	buff := ActionID{SpellID: 1}

	unit.AddMoveSpeedModifier(&buff, 1.30)
	unit.MoveTo(12, sim)
	stopped := stepUntilStopped(t, sim, unit, 5*time.Second)

	want := DurationFromSeconds(7 / (7 * 1.30))
	if got := stopped - start; absDuration(got-want) > time.Millisecond {
		t.Errorf("a 30%%-faster walk of 7 yd took %s, want %s", got, want)
	}
	unit.RemoveMoveSpeedModifier(&buff)
	if got := unit.MovementHandler.MoveSpeed; math.Abs(got-7) > 1e-9 {
		t.Errorf("MoveSpeed after the buff = %v, want 7", got)
	}
}

// The ranged minimum is Forever's: Auto Shot's SpellRange row 114 ("Hunter
// Range", client 1.60.1.71309) has an 8 yd minimum counted between the two
// units' combat reaches, and melee range is the two reaches plus 4/3 yd. In
// the sim's distance, where melee range is 5, a shot fires from
// 5 + 8 - 4/3 = 11.67 yd out.
func TestMinRangedAttackDistanceIsForeversDeadZone(t *testing.T) {
	want := 5 + 8 - 4.0/3.0
	if math.Abs(MinRangedAttackDistance-want) > 1e-9 {
		t.Errorf("MinRangedAttackDistance = %v, want %v", MinRangedAttackDistance, want)
	}
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
