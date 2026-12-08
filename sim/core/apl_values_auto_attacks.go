package core

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

type APLValueAutoTimeToNext struct {
	DefaultAPLValueImpl
	unit     *Unit
	autoType proto.APLValueAutoTimeToNext_AttackType
}

func (rot *APLRotation) newValueAutoTimeToNext(config *proto.APLValueAutoTimeToNext) APLValue {
	return &APLValueAutoTimeToNext{
		unit:     rot.unit,
		autoType: config.AutoType,
	}
}
func (value *APLValueAutoTimeToNext) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeDuration
}
func (value *APLValueAutoTimeToNext) GetDuration(sim *Simulation) time.Duration {
	switch value.autoType {
	case proto.APLValueAutoTimeToNext_Melee:
		return max(0, value.unit.AutoAttacks.NextAttackAt()-sim.CurrentTime)
	case proto.APLValueAutoTimeToNext_MainHand:
		return max(0, value.unit.AutoAttacks.MainhandSwingAt()-sim.CurrentTime)
	case proto.APLValueAutoTimeToNext_OffHand:
		return max(0, value.unit.AutoAttacks.OffhandSwingAt()-sim.CurrentTime)
	case proto.APLValueAutoTimeToNext_Ranged:
		return max(0, value.unit.AutoAttacks.NextRangedAttackAt()-sim.CurrentTime)
	}
	// defaults to Any
	return max(0, value.unit.AutoAttacks.NextAnyAttackAt()-sim.CurrentTime)
}
func (value *APLValueAutoTimeToNext) String() string {
	return "Auto Time To Next"
}

type APLValueAutoSwingTime struct {
	DefaultAPLValueImpl
	unit     *Unit
	autoType proto.APLValueAutoSwingTime_SwingType
}

func (rot *APLRotation) newValueAutoSwingTime(config *proto.APLValueAutoSwingTime) APLValue {
	return &APLValueAutoSwingTime{
		unit:     rot.unit,
		autoType: config.AutoType,
	}
}
func (value *APLValueAutoSwingTime) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeDuration
}
func (value *APLValueAutoSwingTime) GetDuration(sim *Simulation) time.Duration {
	switch value.autoType {
	case proto.APLValueAutoSwingTime_MainHand:
		return max(0, value.unit.AutoAttacks.MainhandSwingSpeed())
	case proto.APLValueAutoSwingTime_OffHand:
		return max(0, value.unit.AutoAttacks.OffhandSwingSpeed())
	case proto.APLValueAutoSwingTime_Ranged:
		return max(0, value.unit.AutoAttacks.RangedSwingSpeed())
	}
	// defaults to 0
	return 0
}
func (value *APLValueAutoSwingTime) String() string {
	return "Auto Swing Time"
}

// APLValueAutoTimeSinceLast is the time since a weapon last attacked: a
// melee swing (white, or the special that replaced it) or a shot leaving
// the ranged weapon. Melee is the more recent of the two hands, Any the
// most recent of all three. Before the first attack of the kind it reads
// as never (NeverExpires), so "has X happened since Y" comparisons hold
// from the pull.
type APLValueAutoTimeSinceLast struct {
	DefaultAPLValueImpl
	unit     *Unit
	autoType proto.APLValueAutoTimeSinceLast_AttackType
}

func (rot *APLRotation) newValueAutoTimeSinceLast(config *proto.APLValueAutoTimeSinceLast) APLValue {
	return &APLValueAutoTimeSinceLast{
		unit:     rot.unit,
		autoType: config.AutoType,
	}
}
func (value *APLValueAutoTimeSinceLast) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeDuration
}
func (value *APLValueAutoTimeSinceLast) GetDuration(sim *Simulation) time.Duration {
	aa := &value.unit.AutoAttacks
	switch value.autoType {
	case proto.APLValueAutoTimeSinceLast_MainHand:
		return mostRecentAttack(sim, &aa.mh)
	case proto.APLValueAutoTimeSinceLast_OffHand:
		return mostRecentAttack(sim, &aa.oh)
	case proto.APLValueAutoTimeSinceLast_Melee:
		return mostRecentAttack(sim, &aa.mh, &aa.oh)
	case proto.APLValueAutoTimeSinceLast_Ranged:
		return mostRecentAttack(sim, &aa.ranged)
	}
	// defaults to Any
	return mostRecentAttack(sim, &aa.mh, &aa.oh, &aa.ranged)
}
func (value *APLValueAutoTimeSinceLast) String() string {
	return fmt.Sprintf("Auto Time Since Last(%s)", value.autoType)
}

// mostRecentAttack is the time since the latest attack among weapons, or
// NeverExpires if none has attacked this iteration.
func mostRecentAttack(sim *Simulation, weapons ...*WeaponAttack) time.Duration {
	since := NeverExpires
	for _, wa := range weapons {
		if d, ok := wa.sinceLastAttack(sim); ok {
			since = min(since, d)
		}
	}
	return since
}
