package hunter

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// Blizzard's hotfixes of 2026-12-08 and the server hotfix rows of build 71346 (wago.tools).

// Hunter Pet Scaling (415429), SpellEffect 1377932: aura 344 at -20, the pet's auto attacks only, -17 since
// push 114915.
func TestForeverHotfix20261208PetAutoAttack(t *testing.T) {
	_, hunter := newHunterSim(t, "", nil)
	if hunter.pet == nil {
		t.Fatal("no pet")
	}
	want := 0.83
	if got := hunter.pet.AutoAttacks.MHAuto().DamageMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("pet auto attack damage multiplier %v, want %v", got, want)
	}
	for _, spell := range hunter.pet.Spellbook {
		if spell != hunter.pet.AutoAttacks.MHAuto() && spell.DamageMultiplier != 1 && spell.DamageMultiplier != 0 {
			t.Errorf("pet ability %v has damage multiplier %v, want the auto attack's cut to leave it", spell.ActionID, spell.DamageMultiplier)
		}
	}
}

// Wildstalker Armor 5-piece, SpellEffect 1326293 (push 114860): Strider Kick's cooldown is 1 sec
// shorter too.
func TestForeverHotfix20261208WildstalkerStriderKick(t *testing.T) {
	sim, hunter, _ := newWeaveSim(t, "level60_phase1_synthetic_survival", SurvivalTalents, 5)
	if hunter.StriderKick == nil {
		t.Fatal("no Strider Kick")
	}
	before := hunter.StriderKick.CD.Duration
	wildstalkerArmorBonuses[5](sim.Raid.Parties[0].Players[0])
	if got := hunter.StriderKick.CD.Duration; got != before-time.Second {
		t.Errorf("Strider Kick cooldown %v with the 5-piece, want %v", got, before-time.Second)
	}
}

// Wildstalker Armor 4-piece: the 36 attack power against Beasts counts for ranged attacks too since
// client 1.60.1.71542 (spell 1380440, user ruling 2026-12-27), and nothing against other targets.
func TestForeverWildstalkerFourPieceRangedVersusBeasts(t *testing.T) {
	pieces := map[proto.ItemSlot]int32{
		proto.ItemSlot_ItemSlotHands: 280893, // Wildstalker's Gauntlets
		proto.ItemSlot_ItemSlotFeet:  280894, // Wildstalker's Greaves
		proto.ItemSlot_ItemSlotLegs:  280895, // Wildstalker's Legguards
		proto.ItemSlot_ItemSlotChest: 280896, // Wildstalker's Breastplate
	}
	specs := make([]*proto.ItemSpec, 17)
	for i := range specs {
		specs[i] = &proto.ItemSpec{Id: pieces[proto.ItemSlot(i)]}
	}
	for _, mobType := range []proto.MobType{proto.MobType_MobTypeBeast, proto.MobType_MobTypeHumanoid} {
		target := core.NewDefaultTarget()
		target.MobType = mobType
		player := &proto.Player{
			Class:     proto.Class_ClassHunter,
			Race:      proto.Race_RaceHuman,
			Level:     60,
			Equipment: &proto.EquipmentSpec{Items: specs},
			Spec:      PlayerOptionsCat,
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, nil),
			Encounter:  &proto.Encounter{Duration: 60, Targets: []*proto.Target{target}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		hunter := sim.Raid.Parties[0].Players[0].(HunterAgent).GetHunter()
		want := core.TernaryFloat64(mobType == proto.MobType_MobTypeBeast, 36, 0)
		for _, castType := range []proto.CastType{proto.CastType_CastTypeMainHand, proto.CastType_CastTypeRanged} {
			if got := hunter.AttackTables[hunter.CurrentTarget.UnitIndex][castType].BonusAttackPowerTaken; got != want {
				t.Errorf("%s, %s: %.0f attack power from the 4-piece, want %.0f", mobType, castType, got, want)
			}
		}
	}
}
