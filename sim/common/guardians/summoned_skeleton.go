package guardians

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// https://www.wowhead.com/forever/item=17067/ancient-cornerstone-grimoire
// https://www.wowhead.com/forever/item=13353/book-of-the-dead
//
// Use: Summon Skeleton (17490) puts up a Summoned Skeleton (creature 11200) for 60 sec that melees
// our target. Under Forever only (user ruling 2026-12-30, Forever's Warcraft Logs): over 6 fights
// it only swings, every 2.0 sec (median 2.004), with normal hits of 125 to 165 before armor (mean
// 142); of 162 swings 64 glanced, 10 missed, 9 were dodged and 2 crit, the table of a creature of
// our level on a level 63 boss. Its damage is credited to the owner, about 2,500 to 2,900 a summon.
// That is wowsims/forever's swing too (sim/common/forever/item_guardians.go:43): the level 60
// creature auto attack dps of 72.5435 (since Blizzard's Dec 1 hotfix) times the 2.0 sec swing,
// 145, varying by 14%. It takes none of the owner's stats, nor the party's buffs, as a guardian
// (core/buffs.go applyPetBuffEffects; wowsims/forever's totems skip guardians too, buffs/totems.go:53),
// which the logs' mean of 142 bears out. The target's armor debuffs do reach it: its hits kept 0.892 of
// their damage at 976 armor, so Sunder Armor and Faerie Fire move the Arcane preset (compsearch's drops.json).
var (
	AncientCornerstoneGrimoire = int32(17067)
	BookOfTheDead              = int32(13353)
)

const (
	summonedSkeletonHit      = 72.5435 * 2.0
	summonedSkeletonVariance = 0.14
)

type SummonedSkeleton struct {
	core.Pet
}

func NewSummonedSkeleton(character *core.Character) *SummonedSkeleton {
	skeleton := &SummonedSkeleton{
		Pet: core.NewPet("Summoned Skeleton", character, stats.Stats{}, func(stats.Stats) stats.Stats { return stats.Stats{} }, false, true),
	}
	skeleton.Level = character.Level

	skeleton.EnableAutoAttacks(skeleton, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: summonedSkeletonHit * (1 - summonedSkeletonVariance),
			BaseDamageMax: summonedSkeletonHit * (1 + summonedSkeletonVariance),
			SwingSpeed:    2.0,
			SpellSchool:   core.SpellSchoolPhysical,
		},
		AutoSwingMelee: true,
	})

	return skeleton
}

func (skeleton *SummonedSkeleton) Initialize() {
}

func (skeleton *SummonedSkeleton) ExecuteCustomRotation(sim *core.Simulation) {
	// The guard the other guardians use (barov_servant.go).
	if skeleton.AutoAttacks.NextAttackAt() != sim.CurrentTime+skeleton.AutoAttacks.MainhandSwingSpeed() && skeleton.AutoAttacks.NextAnyAttackAt()-1 > sim.CurrentTime {
		skeleton.WaitUntil(sim, skeleton.AutoAttacks.NextAttackAt()-1)
	}
}

func (skeleton *SummonedSkeleton) Reset(sim *core.Simulation) {
	skeleton.Disable(sim)
}

func (skeleton *SummonedSkeleton) OnPetDisable(sim *core.Simulation) {
}

func (skeleton *SummonedSkeleton) GetPet() *core.Pet {
	return &skeleton.Pet
}

// HoldsSkeletonSummoner is whether the character holds an off-hand that summons the skeleton.
func HoldsSkeletonSummoner(character *core.Character) bool {
	id := character.OffHand().ID
	return id == AncientCornerstoneGrimoire || id == BookOfTheDead
}

// The environment isn't set yet, so the skeleton is built under every ruleset; only Forever's use
// (common/item_effects.go) puts it up.
func constructSummonedSkeleton(character *core.Character) {
	if !HoldsSkeletonSummoner(character) {
		return
	}
	character.AddPet(NewSummonedSkeleton(character))
}
