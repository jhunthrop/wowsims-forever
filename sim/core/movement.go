package core

import (
	"container/heap"
	"math"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

type MoveModifier struct {
	ActionId *ActionID
	Modifier float64
}

type MoveHeap []MoveModifier

func (h MoveHeap) Len() int           { return len(h) }
func (h MoveHeap) Less(i, j int) bool { return h[i].Modifier > h[j].Modifier }
func (h MoveHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MoveHeap) Push(x any) {
	*h = append(*h, x.(MoveModifier))
}

func (h *MoveHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func (h *MoveHeap) activeModifier() float64 {
	heap := *h
	if len(heap) < 1 {
		panic("Movement Heaps should never be missing their base case!!!")
	}
	n := heap[0]
	return n.Modifier
}

func (h *MoveHeap) Find(actionId *ActionID) int {
	for i, mod := range *h {
		if mod.ActionId == actionId {
			return i
		}
	}
	return -1
}

func (move *MovementHandler) addMoveSpeedModifier(moveHeap *MoveHeap, moveMod MoveModifier) {
	heap.Push(moveHeap, moveMod)
	move.updateMoveSpeed()
}

func (move *MovementHandler) removeMoveSpeedModifier(moveHeap *MoveHeap, actionID *ActionID) {
	index := moveHeap.Find(actionID)
	if index == -1 {
		return
	}
	heap.Remove(moveHeap, index)
	move.updateMoveSpeed()
}

func (move *MovementHandler) updateMoveSpeed() {
	move.MoveSpeed = move.baseSpeed * move.getActveModifier(move.moveSpeedBonuses) * (1 - move.getActveModifier(move.moveSpeedPenalties))
}

func (move *MovementHandler) getActveModifier(moveHeap *MoveHeap) float64 {
	return moveHeap.activeModifier()
}

type MovementHandler struct {
	Moving    bool
	MoveSpeed float64

	// CastingBlocked is set while a casting-only movement window is open:
	// spells with a cast time are refused and melee continues. It is
	// separate from Moving because Moving also means "out of range", and
	// a casting-only window never leaves melee.
	CastingBlocked bool

	// walk numbers the walk in progress; a step of an older walk (one an
	// encounter movement window cut off) does nothing.
	walk int

	baseSpeed          float64
	moveAura           *Aura
	moveSpell          *Spell
	moveSpeedBonuses   *MoveHeap
	moveSpeedPenalties *MoveHeap
}

func (unit *Unit) initMovement() {
	unit.MovementHandler = &MovementHandler{
		moveSpeedBonuses: &MoveHeap{
			MoveModifier{
				Modifier: 1,
			},
		},
		moveSpeedPenalties: &MoveHeap{
			MoveModifier{
				Modifier: 0,
			},
		},
		baseSpeed: 7.0,
	}
	unit.MovementHandler.updateMoveSpeed()

	unit.MovementHandler.moveAura = unit.GetOrRegisterAura(Aura{
		Label:     "Movement",
		ActionID:  ActionID{OtherID: proto.OtherAction_OtherActionMove},
		Duration:  NeverExpires,
		MaxStacks: 30,

		OnGain: func(aura *Aura, sim *Simulation) {
			if unit.IsChanneling(sim) {
				unit.ChanneledDot.Cancel(sim)
			}
			unit.AutoAttacks.CancelAutoSwing(sim)
			unit.MovementHandler.Moving = true
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			unit.MovementHandler.Moving = false
			unit.AutoAttacks.EnableAutoSwing(sim)

			// Simulate the delay from starting attack
			unit.AutoAttacks.DelayMeleeBy(sim, time.Millisecond*50)
		},
	})

	unit.MovementHandler.moveSpell = unit.GetOrRegisterSpell(SpellConfig{
		ActionID: ActionID{OtherID: proto.OtherAction_OtherActionMove},
		Flags:    SpellFlagMeleeMetrics,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			unit.MovementHandler.moveAura.Activate(sim)
			unit.MovementHandler.moveAura.SetStacks(sim, int32(unit.DistanceFromTarget))
		},
	})
}

func (unit *Unit) IsMoving() bool {
	return unit.MovementHandler.Moving
}

// IsCastingBlocked reports whether a cast with a cast time may start. It
// is what the cast gates ask; IsMoving stays the question "is this unit
// out of position", which item and talent code asks for other reasons.
func (unit *Unit) IsCastingBlocked() bool {
	return unit.MovementHandler.Moving || unit.MovementHandler.CastingBlocked
}

// InterruptCast cancels an in-progress hardcast or channel. The cost is
// already spent and is not refunded, which is what a real interrupt does
// and what a movement window models.
func (unit *Unit) InterruptCast(sim *Simulation) {
	if unit.IsChanneling(sim) {
		unit.ChanneledDot.Cancel(sim)
	}
	if !unit.IsCasting(sim) {
		return
	}
	if sim.Log != nil {
		unit.Log(sim, "Cast of %s interrupted", unit.Hardcast.ActionID)
	}
	unit.Hardcast = Hardcast{Expires: startingCDTime}
	if unit.hardcastAction != nil {
		unit.hardcastAction.Cancel(sim)
		unit.hardcastAction = nil
	}
}

// reset clears the per-iteration movement state. Unit.reset calls it, so
// a window left open by an aborted iteration cannot leak into the next.
func (move *MovementHandler) reset() {
	move.Moving = false
	move.CastingBlocked = false
}

// MoveTo walks the unit to moveRange yards from its target. The walk goes
// a yard at a time, the last step whatever fraction is left, so it ends
// exactly at moveRange (a weave walks from 5 to 11.67). Each step is timed
// at the speed the unit has as it starts it, so a speed change during the
// walk (Strider Kick's 30% for 3 s) takes effect from the next yard.
func (unit *Unit) MoveTo(moveRange float64, sim *Simulation) {
	if moveRange == unit.DistanceFromTarget {
		return
	}

	unit.MovementHandler.moveSpell.Cast(sim, unit.CurrentTarget)
	unit.MovementHandler.walk++
	unit.stepToward(sim, moveRange, unit.MovementHandler.walk)
}

// walkStepYards is the longest single step of a walk.
const walkStepYards = 1.0

func (unit *Unit) stepToward(sim *Simulation, moveRange float64, walk int) {
	remaining := moveRange - unit.DistanceFromTarget
	step := math.Copysign(min(walkStepYards, math.Abs(remaining)), remaining)

	StartDelayedAction(sim, DelayedActionOptions{
		DoAt: sim.CurrentTime + DurationFromSeconds(math.Abs(step)/unit.MovementHandler.MoveSpeed),
		OnAction: func(sim *Simulation) {
			if walk != unit.MovementHandler.walk {
				return
			}
			if math.Abs(moveRange-unit.DistanceFromTarget) <= walkStepYards {
				unit.DistanceFromTarget = moveRange
			} else {
				unit.DistanceFromTarget += step
			}
			unit.MovementHandler.moveAura.SetStacks(sim, int32(unit.DistanceFromTarget))

			if unit.DistanceFromTarget == moveRange {
				unit.MovementHandler.moveAura.Deactivate(sim)
				return
			}
			unit.stepToward(sim, moveRange, walk)
		},
	})
}

// A move speed increase of 30% should be represented as 1.30 and a move speed slow of 70% should be respresented as 0.70
func (unit *Unit) AddMoveSpeedModifier(actionId *ActionID, modifier float64) {
	moveSpeedMod := MoveModifier{
		ActionId: actionId,
		Modifier: modifier,
	}
	if moveSpeedMod.Modifier < 1 {
		unit.MovementHandler.addMoveSpeedModifier(unit.MovementHandler.moveSpeedPenalties, moveSpeedMod)
	} else {
		unit.MovementHandler.addMoveSpeedModifier(unit.MovementHandler.moveSpeedBonuses, moveSpeedMod)
	}

}

func (unit *Unit) RemoveMoveSpeedModifier(actionID *ActionID) {
	unit.MovementHandler.removeMoveSpeedModifier(unit.MovementHandler.moveSpeedPenalties, actionID)
	unit.MovementHandler.removeMoveSpeedModifier(unit.MovementHandler.moveSpeedBonuses, actionID)
}
