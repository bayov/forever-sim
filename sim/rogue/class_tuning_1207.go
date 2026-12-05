package rogue

// Blizzard 2026-12-04 class tuning (t/2438971, Kaivax), live Dec 7: the rogue lines, Forever only
// (standards 37; Classic keeps its values).
//
// "X damage increased by N%" is modelled as a multiplier on the ability's base damage: its flat
// spell values and its attack power coefficient together, before any talent, buff or debuff. That
// is how the earlier hotfixes of this kind landed here: Wrack's "damage reduced by 30%" (push
// 113766, sim/warlock/wrack.go) scaled both its base and its coefficient by 0.7, and the Dec 4
// hunter hotfix scaled Arcane Shot's base 280 -> 196 (x0.7). A server change of this kind edits
// the spell's effect values, so every percent modifier (Vile Poisons, Coup de Grace, Aggression,
// Serrated Blades, Opportunity, Hemorrhage) still multiplies on top of it, as the sim's
// DamageMultiplier product does for all of them. Because every modifier here multiplies, scaling
// the base equals one more multiplier on the final damage; we write it on the base so it stays
// right if a flat additive bonus is ever added after it.
const (
	hotfix1207EviscerateBase = 1.11
	hotfix1207DeadlyPoison   = 1.35
	hotfix1207InstantPoison  = 1.20
	hotfix1207GarroteBase    = 1.18
	hotfix1207RuptureBase    = 1.18

	// Death Mark's cap on stored damage +50%: on the whole tooltip cap, (base + per point + attack
	// power per point) x (1 + melee crit), as the post names no part (notes.md, Rogue, Need to Verify).
	hotfix1207DeathMarkCap = 1.5

	// Boot Knife: when it triggers, the next finishing move costs 10 Energy less.
	hotfix1207BootKnifeFinisherDiscount = 10
)

// hotfix1207 returns the Dec 7 multiplier under Forever and 1 elsewhere.
func (rogue *Rogue) hotfix1207(multiplier float64) float64 {
	if !rogue.Env.IsForever() {
		return 1
	}
	return multiplier
}
