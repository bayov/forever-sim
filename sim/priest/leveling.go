package priest

import "github.com/wowsims/classic/sim/core"

// PriestSpellRange is the reach of the priest's attacks in yards (Smite, Holy Fire, Shadow Word:
// Pain, Mind Blast, Shadow Word: Death, Devouring Plague and Penance, SpellRange 30 in the
// client). Only a grinding session reads it (docs/leveling_sim.md): there a spell can't reach a mob
// further out, so we pull from 30 yards or walk closer first. Holy Reach and Shadow Reach would
// stretch it, but they aren't simulated.
const PriestSpellRange = 30

// MindFlayRange is Mind Flay's shorter reach, 20 yards.
const MindFlayRange = 20

// The attack spells as rank families (core.RegisterSpellRanks), so a leveling rotation can name
// the top rank and cast the highest one we know at our level (docs/leveling_plan.md, Ranks). The
// heals have theirs in healing.go.
func init() {
	for _, ids := range [][]int32{SmiteSpellId[1:], HolyFireSpellId[1:], ShadowWordPainSpellId[1:], MindBlastSpellId[1:],
		MindFlaySpellId[1:], ShadowWordDeathSpellId[1:], DevouringPlagueSpellId[1:], PenanceSpellId[1:]} {
		core.RegisterSpellRanks(ids...)
	}
}
