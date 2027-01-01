package mage

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

// Technically 4 different items
const ManaGemRanks = 4

var ManaGemItemId = [ManaGemRanks + 1]int32{0, 5514, 5513, 8007, 8008}
var ManaGemManaRestored = [ManaGemRanks + 1][]float64{{0, 0}, {375, 425}, {550, 650}, {775, 925}, {1000, 1200}}
var ManaGemLevel = [ManaGemRanks + 1]int{0, 23, 38, 48, 58}

func (mage *Mage) registerManaGemCD() {
	mage.ManaGem = make([]*core.Spell, ManaGemRanks+1)

	for rank := 1; rank <= ManaGemRanks; rank++ {
		config := mage.newManaGemCooldown(rank)

		if config.RequiredLevel <= int(mage.Level) {
			mage.ManaGem[rank] = mage.RegisterSpell(config)
			minMana, maxMana := ManaGemManaRestored[rank][0], ManaGemManaRestored[rank][1]

			mage.AddMajorCooldown(core.MajorCooldown{
				Spell:    mage.ManaGem[rank],
				Priority: int32(minMana),
				Type:     core.CooldownTypeMana,
				ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
					// Only pop if we have less than the max mana provided by the potion minus 1mp5 tick.
					totalRegen := character.ManaRegenPerSecondWhileCasting() * 2
					return character.MaxMana()-(character.CurrentMana()+totalRegen) >= maxMana && !mage.hasBiggerThanManaGem(rank)
				},
			})
		}
	}
}

// hasBiggerThanManaGem is whether we can still use something that restores more mana than the gem and
// shares its cooldown. Then the gem waits, so the cooldown always goes to the biggest restore we have
// left, Ruby before Citrine, Jade and Agate (user ruling 2027-01-01). Each item still waits until we
// miss all it can restore. Without this the Agate went first, as soon as we missed 425 mana.
//
// The Demonic Rune (900 to 1500 mana) gives more on average than any gem and never runs out, so with
// one in the consumables the gems only go when we lack the health for it. An item that the rotation
// casts on its own isn't among the major cooldowns and holds nothing back.
func (mage *Mage) hasBiggerThanManaGem(rank int) bool {
	for bigger := rank + 1; bigger <= ManaGemRanks; bigger++ {
		if gem := mage.GetMajorCooldown(core.ActionID{ItemID: ManaGemItemId[bigger]}); gem != nil && gem.IsEnabled() {
			return true
		}
	}
	return mage.GetMajorCooldown(core.DemonicRuneActionID) != nil && mage.HasHealthForDemonicRune()
}

func (mage *Mage) newManaGemCooldown(rank int) core.SpellConfig {
	itemID := ManaGemItemId[rank]
	manaRestoredLow := ManaGemManaRestored[rank][0]
	manaRestoredHigh := ManaGemManaRestored[rank][1]

	actionID := core.ActionID{ItemID: itemID}
	manaMetrics := mage.NewManaMetrics(actionID)

	var remainingManaGems int
	mage.RegisterResetEffect(func(sim *core.Simulation) {
		remainingManaGems = 1
	})

	return core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagAPL,

		RequiredLevel: ManaGemLevel[rank],

		Cast: core.CastConfig{
			// The gems share the runes' cooldown: the 70338 client gives the gems and Demonic and
			// Dark Rune one item category (1153, 2 min) and one spell category (30).
			CD: core.Cooldown{
				Timer:    mage.GetConjuredCD(),
				Duration: time.Minute * 2,
			},
			// Replenish Mana's spell category 30: 60 s with Demonic Rune and the Healthstones (the
			// runes already wait the 2 min above). Robe of the Archmage doesn't share it: Forever's
			// logs have 160 gem and robe uses within 60 s (user ruling 2026-12-25).
			SharedCD: core.Cooldown{
				Timer:    mage.GetReplenishCategoryCD(),
				Duration: time.Minute,
			},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			mage.AddMana(sim, sim.Roll(manaRestoredLow, manaRestoredHigh), manaMetrics)

			remainingManaGems--
			if remainingManaGems == 0 {
				// Disable this cooldown since we're out of this gem.
				mage.GetMajorCooldown(actionID).Disable()
			}
		},

		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return remainingManaGems != 0
		},
	}
}
