package rogue

// Blizzard 2026-12-04 class tuning (t/2438971, Kaivax), live Dec 7: the rogue lines, Forever only
// (standards 37; Classic keeps its values).
//
// The tuning reached the launch realms as server hotfix push 114623 (2026-12-05) over client
// 1.60.1.71309. It edits the spells' own effect values (SpellEffect EffectBasePointsF and
// EffectPointsPerResource, Variance unchanged): "Eviscerate damage increased by 11%" is every rank's
// base and per combo point value raised about 11% and rounded (rank 8, 11300: 96 -> 107 and
// 151 -> 168 a point), and the same for the poisons, Garrote and Rupture. So each line is a change to
// the base value, not a multiplier on the final damage: every talent modifier (Vile Poisons, Coup de
// Grace, Aggression, Serrated Blades, Opportunity, Hemorrhage) multiplies on top of it as before, and
// the attack power shares are server side and in no client row (the push changes no coefficient
// field). Level 60 logs (2026-12-21) show the shares of the poisons, Rupture and Garrote rose by the
// same percent as their damage (poisons.go, rupture.go, garrote.go); Eviscerate's share is the one of
// the user's ruling (eviscerate.go). The tables below are the client values of 71309 + push 114623.

// One rank's client damage values: EffectBasePointsF, Variance and EffectPointsPerResource. The
// damage rolls between base x (1 - variance/2) and base x (1 + variance/2), plus perPoint a combo
// point.
type clientDamage struct {
	base, variance, perPoint float64
}

// The low end and the width of the roll, before the combo points.
func (d clientDamage) roll() (low, width float64) {
	return d.base * (1 - d.variance/2), d.base * d.variance
}

// Eviscerate by the level its rank is taught (2098, 6760, 6761, 6762, 8623, 8624, 11299, 11300; Forever
// has no rank 9, 31016).
var foreverEviscerate1207 = map[int32]clientDamage{
	1: {3, 1.3333333730698, 6}, 8: {8, 1.1428571939468, 12}, 16: {14, 1.0769231319427, 21},
	24: {22, 1, 34}, 32: {33, 1, 50}, 40: {49, 1, 79}, 48: {75, 1, 122}, 56: {107, 1, 168},
}

// Instant Poison's hit by the level the poison is made at (the effect spells 8680, 8685, 8689,
// 11335, 11336, 11337).
var foreverInstantPoison1207 = map[int32]clientDamage{
	20: {18, 0.27272728085518, 0}, 28: {28, 0.2352941185236, 0}, 36: {40, 0.23999999463558, 0},
	44: {61, 0.23684211075306, 0}, 52: {85, 0.24761904776096, 0}, 60: {106, 0.2769230902195, 0},
}

// Deadly Poison's tick a stack (2818, 2819, 11353, 11354; Forever has no rank 5, 25349).
var foreverDeadlyPoisonTick1207 = map[int32]float64{30: 8, 38: 12, 46: 19, 54: 24}

// Garrote's tick (703, 8631, 8632, 8633, 11289, 11290).
var foreverGarroteTick1207 = map[int32]float64{14: 28, 22: 40, 30: 55, 38: 70, 46: 87, 54: 109}

// Rupture's tick: base + perPoint x combo points (1943, 8639, 8640, 11273, 11274, 11275). The old
// rows give the tooltip totals the sim had (rank 6: (35 + 4.73 x 5) x 8 ticks = 469).
var foreverRuptureTick1207 = map[int32]clientDamage{
	20: {6, 0, 1.39}, 28: {8, 0, 2.1}, 36: {13, 0, 2.8}, 44: {19, 0, 3.49}, 52: {26, 0, 4.89}, 60: {41, 0, 5.58},
}

const (
	// Death Mark's cap on stored damage +50%: push 114623 rewrites SpellDescriptionVariables 1021 so
	// $coup, the tooltip's last factor on the whole cap ((base + per point + 4% attack power a point)
	// x (1 + melee crit)), is 1.5, or 1.5 x Coup de Grace with the talent.
	hotfix1207DeathMarkCap = 1.5

	// Boot Knife (1329285, push 114623): when it triggers, the next finishing move costs 10 Energy
	// less (aura 107, SPELLMOD_COST -10 on Eviscerate, Rupture, Slice and Dice, Expose Armor, Kidney
	// Shot and Death Mark), one charge, 10 sec (DurationIndex 1).
	hotfix1207BootKnifeFinisherDiscount = 10
)

// hotfix1207 returns the Dec 7 multiplier under Forever and 1 elsewhere.
func (rogue *Rogue) hotfix1207(multiplier float64) float64 {
	if !rogue.Env.IsForever() {
		return 1
	}
	return multiplier
}
