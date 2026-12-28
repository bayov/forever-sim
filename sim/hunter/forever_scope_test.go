//go:build with_db

package hunter

import (
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// SAF-T Ultra Precision Scope (enchant 8720) gives 2% crit with ranged weapons: on the hunter's
// ranged attacks only, not on melee, spells, the hunter's crit stats or the pet.
func TestForeverPrecisionScope(t *testing.T) {
	newSim := func(enchant int32) *Hunter {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{Id: common.Stoneshatter, Enchant: enchant}
		player := &proto.Player{
			Class:     proto.Class_ClassHunter,
			Race:      proto.Race_RaceHuman,
			Level:     60,
			Equipment: &proto.EquipmentSpec{Items: items},
			Spec: &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{
				PetType: proto.Hunter_Options_Cat, PetUptime: 1, PetAttackSpeed: proto.Hunter_Options_Two,
			}}},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		return sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
	}
	without, with := newSim(0), newSim(8720)

	ranged := with.AutoAttacks.RangedAuto().BonusCritRating - without.AutoAttacks.RangedAuto().BonusCritRating
	if want := 2.0 * core.CritRatingPerCritChance; ranged != want {
		t.Errorf("the scope adds %v crit to Auto Shot, want %v", ranged, want)
	}
	if got := with.AutoAttacks.MHAuto().BonusCritRating - without.AutoAttacks.MHAuto().BonusCritRating; got != 0 {
		t.Errorf("the scope adds %v crit to melee swings, want 0", got)
	}
	for _, stat := range []stats.Stat{stats.MeleeCrit, stats.SpellCrit} {
		if got := with.GetStat(stat) - without.GetStat(stat); got != 0 {
			t.Errorf("the scope adds %v to the hunter's %v, want 0", got, stat)
		}
		if got := with.pet.GetStat(stat) - without.pet.GetStat(stat); got != 0 {
			t.Errorf("the scope adds %v to the pet's %v, want 0", got, stat)
		}
	}
}
