//go:build with_db

package hunter

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// Marksman Bands, Stoneshatter, Sash of the Grand Hunt and Infernal Trickster Leggings each give 1%
// hit with ranged weapons in Forever, and Trueaim Gauntlets 3%. It goes on the hunter's ranged
// shots, not on melee or the hunter's hit stat, and the pet and the hawk inherit it as the rest of
// the hunter's hit (user ruling 2026-12-28, Forever's Warcraft Logs; wowsims/forever's inheritedHit).
func TestForeverRangedHitItems(t *testing.T) {
	newSim := func(equip bool) *Hunter {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		if equip {
			items[proto.ItemSlot_ItemSlotWrist].Id = common.MarksmanBands
			items[proto.ItemSlot_ItemSlotWaist].Id = common.SashOfTheGrandHunt
			items[proto.ItemSlot_ItemSlotRanged].Id = common.Stoneshatter
			items[proto.ItemSlot_ItemSlotHands].Id = common.TrueaimGauntlets
			items[proto.ItemSlot_ItemSlotLegs].Id = common.InfernalTricksterLeggings
		}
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
	without, with := newSim(false), newSim(true)

	const hit = 7 * core.MeleeHitRatingPerHitChance
	ranged := with.AutoAttacks.RangedAuto().BonusHitRating - without.AutoAttacks.RangedAuto().BonusHitRating
	if ranged != hit {
		t.Errorf("the items add %v hit to Auto Shot, want %v", ranged, hit)
	}
	if got := with.AutoAttacks.MHAuto().BonusHitRating - without.AutoAttacks.MHAuto().BonusHitRating; got != 0 {
		t.Errorf("the items add %v hit to melee swings, want 0", got)
	}
	for _, stat := range []stats.Stat{stats.MeleeHit, stats.SpellHit} {
		if got := with.GetStat(stat) - without.GetStat(stat); got != 0 {
			t.Errorf("the items add %v to the hunter's %v, want 0", got, stat)
		}
	}
	if got := with.pet.GetStat(stats.MeleeHit) - without.pet.GetStat(stats.MeleeHit); got != hit {
		t.Errorf("the items add %v to the pet's melee hit, want %v", got, hit)
	}
	wantSpell := 7.0 * 17 / 8 * core.SpellHitRatingPerHitChance
	if got := with.pet.GetStat(stats.SpellHit) - without.pet.GetStat(stats.SpellHit); math.Abs(got-wantSpell) > 1e-9 {
		t.Errorf("the items add %v to the pet's spell hit, want %v", got, wantSpell)
	}
	hawk := func(h *Hunter) float64 { return h.hawkStatInheritance(stats.Stats{})[stats.MeleeHit] }
	if got := hawk(with) - hawk(without); got != hit {
		t.Errorf("the items add %v to the hawk's melee hit, want %v", got, hit)
	}
}
