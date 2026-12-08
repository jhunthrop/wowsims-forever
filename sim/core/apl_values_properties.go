package core

import (
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

type APLValueChannelClipDelay struct {
	DefaultAPLValueImpl
	unit *Unit
}

func (rot *APLRotation) newValueChannelClipDelay(config *proto.APLValueChannelClipDelay) APLValue {
	return &APLValueChannelClipDelay{
		unit: rot.unit,
	}
}
func (value *APLValueChannelClipDelay) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeDuration
}
func (value *APLValueChannelClipDelay) GetDuration(sim *Simulation) time.Duration {
	return value.unit.ChannelClipDelay
}
func (value *APLValueChannelClipDelay) String() string {
	return "Channel Clip Delay()"
}

type APLValueFrontOfTarget struct {
	DefaultAPLValueImpl
	unit *Unit
}

func (rot *APLRotation) newValueFrontOfTarget(config *proto.APLValueFrontOfTarget) APLValue {
	return &APLValueFrontOfTarget{
		unit: rot.unit,
	}
}
func (value *APLValueFrontOfTarget) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeBool
}
func (value *APLValueFrontOfTarget) GetBool(sim *Simulation) bool {
	return value.unit.PseudoStats.InFrontOfTarget
}
func (value *APLValueFrontOfTarget) String() string {
	return "Front of Target()"
}

// APLValueDistanceToTarget is how far the character stands from its
// target, in the sim's yards (melee range is MaxMeleeAttackDistance, a
// ranged weapon fires from MinRangedAttackDistance). It changes as an APL
// move walks, a yard at a time.
type APLValueDistanceToTarget struct {
	DefaultAPLValueImpl
	unit *Unit
}

func (rot *APLRotation) newValueDistanceToTarget(_ *proto.APLValueDistanceToTarget) APLValue {
	return &APLValueDistanceToTarget{
		unit: rot.unit,
	}
}
func (value *APLValueDistanceToTarget) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeFloat
}
func (value *APLValueDistanceToTarget) GetFloat(_ *Simulation) float64 {
	return value.unit.DistanceFromTarget
}
func (value *APLValueDistanceToTarget) String() string {
	return "Distance To Target()"
}
