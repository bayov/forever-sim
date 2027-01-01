package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

func TestValueConst(t *testing.T) {
	sim := &Simulation{}
	unit := &Unit{}
	rot := &APLRotation{
		unit: unit,
	}

	stringVal := rot.newValueConst(&proto.APLValueConst{Val: "test str"})
	if stringVal.GetString(sim) != "test str" {
		t.Fatalf("Unexpected string value %s", stringVal.GetString(sim))
	}

	intVal := rot.newValueConst(&proto.APLValueConst{Val: "10"})
	if intVal.GetInt(sim) != 10 {
		t.Fatalf("Unexpected int value %d", intVal.GetInt(sim))
	}

	floatVal := rot.newValueConst(&proto.APLValueConst{Val: "10.123"})
	if floatVal.GetFloat(sim) != 10.123 {
		t.Fatalf("Unexpected float value %f", floatVal.GetFloat(sim))
	}

	durVal := rot.newValueConst(&proto.APLValueConst{Val: "10.123s"})
	if durVal.GetDuration(sim) != time.Millisecond*10123 {
		t.Fatalf("Unexpected duration value %s", durVal.GetDuration(sim))
	}

	coercedDurVal := rot.coerceTo(floatVal, proto.APLValueType_ValueTypeDuration)
	if _, ok := coercedDurVal.(*APLValueConst); !ok {
		t.Fatalf("Failed to skip coerce wrapper for duration value")
	}
	if coercedDurVal.GetDuration(sim) != time.Millisecond*10123 {
		t.Fatalf("Unexpected coerced duration value %s", coercedDurVal.GetDuration(sim))
	}
}

// Values of one type that the rotation can't know ahead, like an aura's stacks. Reading one as
// another type panics, as it does for the real ones.
type (
	aplTestInt struct {
		DefaultAPLValueImpl
		val int32
	}
	aplTestFloat struct {
		DefaultAPLValueImpl
		val float64
	}
	aplTestDuration struct {
		DefaultAPLValueImpl
		val time.Duration
	}
)

func (v *aplTestInt) Type() proto.APLValueType       { return proto.APLValueType_ValueTypeInt }
func (v *aplTestInt) GetInt(*Simulation) int32       { return v.val }
func (v *aplTestInt) String() string                 { return "int" }
func (v *aplTestFloat) Type() proto.APLValueType     { return proto.APLValueType_ValueTypeFloat }
func (v *aplTestFloat) GetFloat(*Simulation) float64 { return v.val }
func (v *aplTestFloat) String() string               { return "float" }
func (v *aplTestDuration) Type() proto.APLValueType  { return proto.APLValueType_ValueTypeDuration }
func (v *aplTestDuration) GetDuration(*Simulation) time.Duration {
	return v.val
}
func (v *aplTestDuration) String() string { return "duration" }

// A product or a quotient keeps its units: a duration stays one when a number scales it, whether
// the number is a fraction, a whole one or not a constant, and on either side of a product. Until
// 2027-01-01 a duration times a fraction was 0, one divided by a fraction stopped the sim, and a
// number that wasn't a constant panicked. Anything divided by 0 is 0.
func TestValueMath(t *testing.T) {
	const (
		intType      = proto.APLValueType_ValueTypeInt
		floatType    = proto.APLValueType_ValueTypeFloat
		durationType = proto.APLValueType_ValueTypeDuration
		add          = proto.APLValueMath_OpAdd
		sub          = proto.APLValueMath_OpSub
		mul          = proto.APLValueMath_OpMul
		div          = proto.APLValueMath_OpDiv
	)
	sim := &Simulation{}
	rot := &APLRotation{unit: &Unit{}}
	constant := func(val string) APLValue { return rot.newValueConst(&proto.APLValueConst{Val: val}) }
	i := func(val int32) APLValue { return &aplTestInt{val: val} }
	f := func(val float64) APLValue { return &aplTestFloat{val: val} }
	d := func(val time.Duration) APLValue { return &aplTestDuration{val: val} }

	for _, tc := range []struct {
		name     string
		lhs      APLValue
		op       proto.APLValueMath_MathOperator
		rhs      APLValue
		wantType proto.APLValueType
		want     float64 // in seconds for a duration
	}{
		{"duration * fraction", d(10 * time.Second), mul, constant("0.2"), durationType, 2},
		{"fraction * duration", constant("0.2"), mul, d(10 * time.Second), durationType, 2},
		{"duration * percentage", d(10 * time.Second), mul, constant("20%"), durationType, 2},
		{"constant duration * fraction", constant("10s"), mul, constant("2.5"), durationType, 25},
		{"duration * int", d(10 * time.Second), mul, constant("4"), durationType, 40},
		{"int * duration", constant("4"), mul, d(10 * time.Second), durationType, 40},
		{"duration * stacks", d(1500 * time.Millisecond), mul, i(3), durationType, 4.5},
		{"stacks * duration", i(3), mul, d(1500 * time.Millisecond), durationType, 4.5},
		{"duration * float", d(10 * time.Second), mul, f(0.25), durationType, 2.5},
		{"duration / int", d(10 * time.Second), div, constant("5"), durationType, 2},
		{"duration / fraction", d(10 * time.Second), div, constant("0.5"), durationType, 20},
		{"duration / stacks", d(10 * time.Second), div, i(4), durationType, 2.5},
		{"duration * 0", d(10 * time.Second), mul, constant("0"), durationType, 0},
		{"duration / 0", d(10 * time.Second), div, constant("0"), durationType, 0},
		{"duration / no stacks", d(10 * time.Second), div, i(0), durationType, 0},
		{"duration / duration", d(9 * time.Second), div, constant("2s"), floatType, 4.5},
		{"duration / no duration", d(9 * time.Second), div, d(0), floatType, 0},
		{"int * int", i(3), mul, constant("4"), intType, 12},
		{"int / int", i(7), div, constant("2"), intType, 3},
		{"int / 0", i(7), div, i(0), intType, 0},
		{"int * fraction", i(3), mul, constant("0.5"), floatType, 1.5},
		{"fraction * int", constant("0.5"), mul, i(3), floatType, 1.5},
		{"float * int", f(1.5), mul, i(3), floatType, 4.5},
		{"int / fraction", i(3), div, constant("0.5"), floatType, 6},
		{"float / int", f(1.5), div, constant("3"), floatType, 0.5},
		{"float / 0", f(1.5), div, constant("0"), floatType, 0},
		{"duration + int", d(3 * time.Second), add, constant("2"), durationType, 5},
		{"int - duration", constant("5"), sub, d(3 * time.Second), durationType, 2},
	} {
		value := rot.newMath(tc.op, tc.lhs, tc.rhs)
		if value == nil {
			t.Errorf("%s: no value", tc.name)
			continue
		}
		if value.Type() != tc.wantType {
			t.Errorf("%s: type %s, want %s", tc.name, value.Type(), tc.wantType)
			continue
		}
		// A comparison reads it as a float or a duration too.
		if got := rot.coerceTo(value, floatType).GetFloat(sim); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: %f, want %f", tc.name, got, tc.want)
		}
		if got := rot.coerceTo(value, durationType).GetDuration(sim); tc.wantType == durationType && got != DurationFromSeconds(tc.want) {
			t.Errorf("%s: %s, want %fs", tc.name, got, tc.want)
		}
	}

	for _, tc := range []struct {
		name string
		lhs  APLValue
		op   proto.APLValueMath_MathOperator
		rhs  APLValue
	}{
		{"duration * duration", d(time.Second), mul, constant("2s")},
		{"int / duration", i(3), div, d(time.Second)},
		{"float / duration", constant("0.5"), div, d(time.Second)},
	} {
		rot.curWarnings = nil
		if value := rot.newMath(tc.op, tc.lhs, tc.rhs); value != nil || len(rot.curWarnings) != 1 {
			t.Errorf("%s: value %v and warnings %v, want no value and a warning", tc.name, value, rot.curWarnings)
		}
	}
}
