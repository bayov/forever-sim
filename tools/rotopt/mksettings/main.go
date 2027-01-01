// mksettings writes the RaidSimRequest JSON the rotation optimizer sims against, built
// from the UI's shipped pieces instead of a hand export: a gear set and a rotation from
// the spec's ui folder, a talent string, and the level 60 raid the enhancement presets
// document (both blessings, Judgement of Wisdom, every debuff, the Phase 1 consumes).
// The rogue gets Strength of Earth and Windfury Totem on top. The target is the
// UI's Level 60 boss (level 63, 3731 armor, no creature type). Below 60 it is instead the UI's
// Level 20 build: a boss two levels up (see lowLevelTarget) soloed with no raid buffs or
// debuffs, Thistle Tea and Instant Poison for the rogue, Rockbiter and the boss on the
// shaman so Lightning Shield fires, and the boss on the paladin too (Retribution Aura).
// Everyone gets Blessing of Kings, because a group at that level almost always has a
// paladin in it.
//
//	go run --tags=with_db ./tools/rotopt/mksettings -spec rogue -gear combat_sinister_strike_prebis \
//	    -apl combat_sinister_strike -talents 00530310501-32003311201515231 -race Human -out ss60.json
//	go run --tags=with_db ./tools/rotopt/mksettings -spec enh -gear phase_2 -apl optimized \
//	    -talents 0505331-055030031005112251 -race Orc -out enh60.json
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"google.golang.org/protobuf/encoding/protojson"
	goproto "google.golang.org/protobuf/proto"
)

// The raid damage on a DPS player in a level 60 raid fight, a copy of ui/core/preset_utils.tsx
// LEVEL_60_RAID_DAMAGE. TestLevel60RaidDamage fails when the two differ.
const (
	level60RaidDamageHitsPerMinute = 2
	level60RaidDamagePerHit        = 2400
)

func main() {
	spec := flag.String("spec", "rogue", "one of the specs registered in spec_*.go: "+strings.Join(specNames(), ", "))
	gear := flag.String("gear", "", "gear set name under ui/<spec>/gear_sets")
	apl := flag.String("apl", "", "rotation name under ui/<spec>/apls")
	talents := flag.String("talents", "", "talent string")
	race := flag.String("race", "Human", "race name as in the proto enum, without the Race prefix")
	level := flag.Int("level", 60, "player level: 60 for the raid, anything lower for a dungeon boss two levels up")
	bonusTalents := flag.Int("bonus-talents", 0, "extra talent points beyond the level's, 5 for the Forever beta at level 20")
	blessing := flag.String("blessing", "kings", "the ret paladin's own blessing below level 60: kings, might or wisdom")
	targets := flag.Int("targets", 1, "number of enemies, copies of the level's target")
	duration := flag.Float64("duration", 0, "fight length in seconds, 170 at level 60 and 60 below it when left out")
	out := flag.String("out", "", "file to write, stdout when empty")
	sunder := flag.String("sunder", "ramp", "the raid's Sunder Armor at level 60: ramp (a warrior tank stacks it from the pull, standard 32), full (5 stacks at the pull) or none")
	sunderPull := flag.Int("sunder-pull", -1, "with -sunder ramp, how many other DPS warriors cast one Sunder on their first GCD; -1 is the typical raid's one (none for a warrior, whose own pull Sunder is that one)")
	flag.Parse()

	raceValue, ok := proto.Race_value["Race"+*race]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown race %q\n", *race)
		os.Exit(1)
	}

	improved := proto.TristateEffect_TristateEffectImproved
	raidBuffs := &proto.RaidBuffs{
		ArcaneBrilliance:    true,
		BattleShout:         improved,
		BloodPact:           improved,
		DevotionAura:        improved,
		DivineSpirit:        true,
		FireResistanceAura:  true,
		FrostResistanceAura: true,
		GiftOfTheWild:       improved,
		LeaderOfThePack:     true,
		MoonkinAura:         true,
		PowerWordFortitude:  improved,
		RetributionAura:     improved,
		// No Sanctity Aura: it isn't in Forever's Retribution tree, and the sim ignores it under Forever.
		ShadowProtection: true,
		Thorns:           improved,
		TrueshotAura:     true,
		// No Salvation: Forever removed it (2026-10-30 hotfix); it only lowered threat.
	}
	individualBuffs := &proto.IndividualBuffs{
		BlessingOfKings:  true,
		BlessingOfMight:  improved,
		BlessingOfWisdom: improved,
	}
	debuffs := &proto.Debuffs{
		CurseOfElements:     true,
		CurseOfRecklessness: true,
		// No Curse of Shadow: Forever has none (its Curse of the Elements covers Shadow and Arcane).
		CurseOfWeakness:        improved,
		DemoralizingRoar:       improved,
		DemoralizingShout:      improved,
		FaerieFire:             true,
		InsectSwarm:            true,
		JudgementOfLight:       true,
		JudgementOfTheCrusader: improved,
		JudgementOfWisdom:      true,
		ScorpidSting:           true,
		SunderArmor:            true,
		ThunderClap:            improved,
	}

	setup, ok := specs[*spec]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown spec %q, want one of %s\n", *spec, strings.Join(specNames(), ", "))
		os.Exit(1)
	}
	if setup.raid != nil {
		setup.raid(raidBuffs, individualBuffs, debuffs)
	}
	consumes := setup.consumes()
	partyBuffs := &proto.PartyBuffs{}
	if setup.partyBuffs != nil {
		partyBuffs = setup.partyBuffs()
	}

	encounter := &proto.Encounter{
		Duration:             170,
		DurationVariation:    20,
		ExecuteProportion_20: 0.2,
		ExecuteProportion_25: 0.25,
		ExecuteProportion_35: 0.35,
		// A low level encounter has no raid damage.
		RaidDamageHitsPerMinute: level60RaidDamageHitsPerMinute,
		RaidDamagePerHit:        level60RaidDamagePerHit,
		// The fight is in Hyjal Summit or the Barrow Deeps (ui/core/preset_utils.tsx
		// LEVEL_60_ZONE), where the natural flasks give their bonus.
		NaturalFlaskZone: true,
		Targets: []*proto.Target{{
			Id:      213336,
			Name:    "Level 60",
			Level:   63,
			MobType: proto.MobType_MobTypeUnknown,
			Stats: stats.Stats{
				stats.AttackPower: 805,
				stats.Armor:       3731,
				stats.Health:      127393,
			}.ToFloatArray(),
			MinBaseDamage: 3000,
			DamageSpread:  0.3333,
			SwingSpeed:    2,
			ParryHaste:    true,
		}},
	}
	var tanks []*proto.UnitReference
	if *level < 60 {
		raidBuffs = &proto.RaidBuffs{}
		individualBuffs = &proto.IndividualBuffs{BlessingOfKings: true}
		debuffs = &proto.Debuffs{}
		encounter = &proto.Encounter{
			Duration:             60,
			DurationVariation:    5,
			ExecuteProportion_20: 0.2,
			ExecuteProportion_25: 0.25,
			ExecuteProportion_35: 0.35,
			Targets:              []*proto.Target{lowLevelTarget(int32(*level))},
		}
		consumes = &proto.Consumes{}
		if setup.lowLevel != nil {
			low, err := setup.lowLevel(*blessing)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if low.consumes != nil {
				consumes = low.consumes
			}
			if low.buffs != nil {
				individualBuffs = low.buffs
			}
			if low.tankSelf {
				tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
			}
		}
	}
	if *duration > 0 {
		encounter.Duration = *duration
	}
	for len(encounter.Targets) < *targets {
		encounter.Targets = append(encounter.Targets, goproto.Clone(encounter.Targets[0]).(*proto.Target))
	}

	player := &proto.Player{
		Race:               proto.Race(raceValue),
		Level:              int32(*level),
		BonusTalentPoints:  int32(*bonusTalents),
		Equipment:          core.GetGearSet(setup.uiDir+"/gear_sets", *gear).GearSet,
		TalentsString:      *talents,
		Consumes:           consumes,
		Buffs:              individualBuffs,
		Profession1:        proto.Profession_Engineering,
		Profession2:        proto.Profession_Alchemy,
		Rotation:           core.GetAplRotation(setup.uiDir+"/apls", *apl).Rotation,
		DistanceFromTarget: 5,
		ReactionTimeMs:     200,
		// 115 ms from a channel's end to the next cast for every class, the presets' (user rulings
		// 2026-12-27; Warcraft Logs medians after a full channel: Mind Flay 116 ms, Arcane Missiles
		// 146, Wrack 128, against 0 to 1 ms between hard casts).
		ChannelClipDelayMs: 115,
	}
	if setup.professions[0] != proto.Profession_ProfessionUnknown {
		player.Profession1, player.Profession2 = setup.professions[0], setup.professions[1]
	}
	setup.withSpec(player)
	fitStonesToWeapons(player)
	if *level >= 60 {
		if err := setSunder(debuffs, *sunder, *sunderPull, player.Class); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	raid := core.SinglePlayerRaidProto(player, partyBuffs, raidBuffs, debuffs)
	raid.Tanks = tanks
	request := &proto.RaidSimRequest{
		Raid:      raid,
		Encounter: encounter,
		SimOptions: &proto.SimOptions{
			Iterations: 1000,
			RandomSeed: 1,
			Ruleset:    proto.Ruleset_RulesetForever,
		},
	}

	data, err := protojson.MarshalOptions{Multiline: true}.Marshal(request)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
		os.Exit(1)
	}
	if *out == "" {
		os.Stdout.Write(data)
		return
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write: %v\n", err)
		os.Exit(1)
	}
}

// The boss a low level character fights: a dungeon boss two levels above them, soloed.
//
// At the two levels our leveling presets use, it is a real boss with its armor from the
// 1.12 creature data: Mutanus the Devourer (Wailing Caverns, level 22) for a level 20
// character, and Interrogator Vishas (Scarlet Monastery Graveyard, level 32) for level 30.
// Below level 20 it stays Mutanus.
//
// At every other level we use a generic boss two levels up, because many levels have no
// melee dungeon boss of their own. Its armor is what the 1.12 data gives a warrior class
// elite of that level (bossArmor). Before this, every character from level 30 to 59 fought
// Vishas, so a level 57 character never missed and its hit weighed nothing.
//
// Health only sets when the execute phases start, so it is a round number. The melee
// damage is what Lightning Shield, Retribution Aura and the paladin's Deflection see.
func lowLevelTarget(level int32) *proto.Target {
	target := &proto.Target{
		Id:      3654,
		Name:    "Mutanus the Devourer",
		Level:   22,
		MobType: proto.MobType_MobTypeHumanoid,
		Stats: stats.Stats{
			stats.Armor:  922,
			stats.Health: 20000,
		}.ToFloatArray(),
		MinBaseDamage: 40,
		DamageSpread:  0.3333,
		SwingSpeed:    2,
		ParryHaste:    true,
	}
	switch {
	case level <= 20:
	case level == 30:
		target.Id = 3983
		target.Name = "Interrogator Vishas"
		target.Level = 32
		target.Stats = stats.Stats{
			stats.Armor:  1063,
			stats.Health: 30000,
		}.ToFloatArray()
		target.MinBaseDamage = 52
	default:
		bossLevel := min(level+2, 61)
		target.Id = 0
		target.Name = fmt.Sprintf("Dungeon boss (level %d)", bossLevel)
		target.Level = bossLevel
		target.Stats = stats.Stats{
			stats.Armor:  bossArmor[bossLevel],
			stats.Health: float64(20000 + 1000*(bossLevel-22)),
		}.ToFloatArray()
		target.MinBaseDamage = bossMinDamage(bossLevel)
	}
	return target
}

// bossArmor is the armor of a warrior class elite at each level from 22 to 61, from the
// cmangos 1.12 creature data (the most common value among dungeon elites of that one
// level). Levels with no such elite (23, 31, 34 to 39, 41, 44 and 49) are filled in
// between their neighbours. Paladin class bosses like Vishas have about 84% of it.
var bossArmor = map[int32]float64{
	22: 922, 23: 957, 24: 992, 25: 1026, 26: 1061, 27: 1097, 28: 1130, 29: 1165,
	30: 1200, 31: 1234, 32: 1270, 33: 1304, 34: 1338, 35: 1373, 36: 1480, 37: 1593,
	38: 1709, 39: 1834, 40: 1964, 41: 2105, 42: 2246, 43: 2397, 44: 2561, 45: 2725,
	46: 2780, 47: 2835, 48: 2888, 49: 2944, 50: 2999, 51: 3052, 52: 3108, 53: 3163,
	54: 3216, 55: 3271, 56: 3327, 57: 3380, 58: 3435, 59: 3489, 60: 3791, 61: 4091,
}

// bossMinDamage is the generic boss's lowest melee hit at a level. It goes in straight
// lines between typical dungeon bosses' 1.12 damage, scaled by the same 1.25 that takes
// Mutanus (32) and Vishas (42) to the 40 and 52 we use for them.
func bossMinDamage(level int32) float64 {
	points := [][2]float64{{22, 32}, {32, 45}, {40, 55}, {45, 75}, {52, 88}, {59, 100}, {61, 106}}
	l := float64(level)
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if l <= b[0] {
			return 1.25 * (a[1] + (b[1]-a[1])*(l-a[0])/(b[0]-a[0]))
		}
	}
	return 1.25 * points[len(points)-1][1]
}

// fitStonesToWeapons puts each hand's stone on a weapon it fits: a sharpening stone on an edged
// weapon, a Dense Weightstone (the same +8 damage) on a blunt one, and none on an empty hand
// (core.ImbueFitsWeapon, from the stones' SpellEquippedItems). The specs name sharpening stones for
// both hands; the gear set says what each hand holds.
func fitStonesToWeapons(player *proto.Player) {
	if player.Consumes == nil || player.Equipment == nil {
		return
	}
	fit := func(slot proto.ItemSlot, imbue *proto.WeaponImbue) {
		var weaponType proto.WeaponType
		if int(slot) < len(player.Equipment.Items) && player.Equipment.Items[slot] != nil {
			weaponType = core.ItemsByID[player.Equipment.Items[slot].Id].WeaponType
		}
		switch {
		case core.ImbueFitsWeapon(*imbue, weaponType):
		case weaponType == proto.WeaponType_WeaponTypeUnknown:
			*imbue = proto.WeaponImbue_WeaponImbueUnknown
		case *imbue == proto.WeaponImbue_DenseSharpeningStone && core.ImbueFitsWeapon(proto.WeaponImbue_DenseWeightstone, weaponType):
			*imbue = proto.WeaponImbue_DenseWeightstone
		default:
			fmt.Fprintf(os.Stderr, "warning: %v doesn't fit the %v's %v\n", *imbue, slot, weaponType)
		}
	}
	fit(proto.ItemSlot_ItemSlotMainHand, &player.Consumes.MainHandImbue)
	fit(proto.ItemSlot_ItemSlotOffHand, &player.Consumes.OffHandImbue)
}

// setSunder gives the raid's Sunder Armor (standard 32). The typical raid has two warriors, a
// tank and a DPS warrior: the tank stacks it once a GCD from the pull and the DPS warrior casts
// one on its first GCD, so it is up to 5 in 3 to 4 GCDs. A warrior preset's own pull Sunder is
// that DPS warrior's, so its raid has only the tank.
func setSunder(debuffs *proto.Debuffs, mode string, pull int, class proto.Class) error {
	switch mode {
	case "full":
		debuffs.SunderArmor = true
	case "none":
		debuffs.SunderArmor = false
	case "ramp":
		if pull < 0 {
			pull = core.TernaryInt(class == proto.Class_ClassWarrior, 0, 1)
		}
		debuffs.SunderArmor = false
		debuffs.SunderRamp = &proto.SunderRamp{Tank: true, PullSunders: int32(pull)}
	default:
		return fmt.Errorf("unknown -sunder %q, want ramp, full or none", mode)
	}
	return nil
}
