package main

import (
	"fmt"

	"github.com/wowsims/classic/sim/core/proto"
)

// The Protection warrior tank under Forever rules, sword and board in Defensive Stance, scored with
// -tank (docs/tank_sim.md, docs/tank_warrior.md). It decides what a tank decides: Shield Block's
// upkeep, which of its own debuffs to keep up (Demoralizing Shout and Thunder Clap: tankscore.OwnDebuffs
// takes the raid's off, and its Sunder Armor ramp), the order of Shield Slam and Revenge, what Rage
// goes to Sunder Armor and Heroic Strike, Bloodrage and the opener. Nothing in it reads the tank's
// health (the replay that scores survival can't follow it): Shield Wall goes on a timer or not at all,
// and Last Stand stays out.
type warriorTank struct{}

var (
	defensiveStance   = spellID(71)
	shieldBlock       = spellID(2565)
	shieldSlam        = spellIDRank(23925, 4)
	revenge           = spellIDRank(11601, 5)
	thunderClap       = spellIDRank(11581, 6)
	demoralizingShout = spellIDRank(11556, 5)
	shieldWall        = spellID(871)
	stoneform         = spellID(20594)
)

func (warriorTank) Knobs() []Knob {
	return []Knob{
		// Shield Block: 1 whenever its buff is down, 2 on cooldown (a recast refreshes both charges),
		// 0 never.
		{Name: "shieldBlock", Default: 1, Min: 0, Max: 2, Step: 1},
		// Shield Block above this much Rage only (0: whenever it's ready).
		{Name: "sbRage", Default: 0, Min: 0, Max: 40, Step: 10},
		// Demoralizing Shout kept up, refreshed under demoRefresh seconds left (0: never).
		{Name: "demo", Default: 1, Min: 0, Max: 1, Step: 1},
		{Name: "demoRefresh", Default: 3, Min: 0, Max: 9, Step: 3},
		// Thunder Clap kept up, refreshed under tcRefresh seconds left (0: never). 2: on cooldown, for
		// its damage and threat too.
		{Name: "tc", Default: 1, Min: 0, Max: 2, Step: 1},
		{Name: "tcRefresh", Default: 2, Min: 0, Max: 8, Step: 2},
		// The debuffs ahead of Shield Slam and Revenge (1) or after them (0).
		{Name: "debuffsFirst", Default: 1, Min: 0, Max: 1, Step: 1},
		// Revenge ahead of Shield Slam (1) or after it (0).
		{Name: "revengeFirst", Default: 0, Min: 0, Max: 1, Step: 1},
		// Sunder Armor up to 5 stacks, then refreshed in its last 3 sec (1), or only as the filler (0).
		{Name: "sunderUp", Default: 1, Min: 0, Max: 1, Step: 1},
		// Sunder Armor as the filler above this much Rage (0: never).
		{Name: "sunderRage", Default: 40, Min: 0, Max: 60, Step: 5},
		// Heroic Strike on the next swing above this much Rage (100: never).
		{Name: "hsRage", Default: 50, Min: 20, Max: 100, Step: 10},
		// Slam above this much Rage (0: never), ahead of the Sunder Armor filler: the November 2 notes'
		// 15 sec cooldown, a 1.5 sec cast that resets the swing (Improved Slam is out of a tank's reach).
		{Name: "slamRage", Default: 0, Min: 0, Max: 80, Step: 20},
		// Bloodrage below this much Rage (0: never). It costs 20% of base health.
		{Name: "bloodrageRage", Default: 30, Min: 0, Max: 70, Step: 10},
		// Reckless Swings (1329555, Fury row 4, hotfix push 113539: 15 sec, a 1 sec GCD, the next 4 melee
		// swings give 5 more Rage each, 25% of base health) below this much Rage, 0 never (the default:
		// no searched build takes the talent), 100 on cooldown. Without the talent the line does nothing.
		{Name: "recklessSwingsRage", Default: 0, Min: 0, Max: 100, Step: 10},
		// The opener: 0 none, 1 Bloodrage before the pull, 2 Charge (from Defensive Stance with
		// Vanguard, or from Battle Stance and back: chargeFrom), 3 both.
		{Name: "opener", Default: 0, Min: 0, Max: 3, Step: 1},
		// Where the opener's Charge goes from: 0 Defensive Stance (needs Vanguard), 1 Battle Stance.
		{Name: "chargeFrom", Default: 0, Min: 0, Max: 1, Step: 1},
		// The Mighty Rage Potion: 0 never, 1 at the pull, 2 below potionRage Rage.
		{Name: "potion", Default: 0, Min: 0, Max: 2, Step: 1},
		{Name: "potionRage", Default: 20, Min: 10, Max: 40, Step: 10},
		// Shield Wall on a timer: 0 never, 1 at the pull, 2 in the last wallAt seconds (a 1 s grid:
		// the last 17 s beat 12 at Balanced and Max survival, tank_rotations-20261104-2).
		{Name: "shieldWall", Default: 0, Min: 0, Max: 2, Step: 1},
		{Name: "wallAt", Default: 12, Min: 6, Max: 60, Step: 1},
		// Windfury Totem timing (warriorWfGate): 1 keeps Shield Slam, Revenge, Sunder Armor and the
		// other instant main hand strikes out of the 0.1 sec after a main hand swing, 2 also out of the
		// 0.1 sec before the next one. 0 any time.
		{Name: "wfGate", Default: 0, Min: 0, Max: 2, Step: 1},
		// The on-use trinket (the synthetic set's armor one or the DPS set's attack power one): 0 on
		// cooldown, else held for the last trinketAt seconds when the wait costs no use.
		{Name: "trinketAt", Default: 0, Min: 0, Max: 60, Step: 5},
		// Blood Fury, Berserking and Elune's Light (15 sec; 2, 3 and 3 min) and Eureka! (8 sec, 2 min): 0 on cooldown from
		// the pull, 1 with the on-use trinket (cast while its buff is up, or when waiting for it would lose
		// a use), 2 held for the last racialAt seconds unless the wait costs a use, 3 from racialAt seconds
		// into the fight. Forever's Berserking is a flat 10% (racials_forever.go) and the score's replay
		// can't read health, so there is no low-health timing to search.
		{Name: "racial", Default: 0, Min: 0, Max: 3, Step: 1},
		{Name: "racialAt", Default: 30, Min: 5, Max: 60, Step: 5},
		{Name: "stoneformAt", Default: 0, Min: 0, Max: 60, Step: 10},
	}
}

var (
	tankBulwarkTrinket = itemID(990617)
	tankSapper         = itemID(10646)
)

// heldForLast holds an on-use cooldown for the last at seconds of the fight unless the wait costs a
// use. A use counts when it starts with at least min(at, buff) seconds left, buff being the effect's
// duration: with a fixed buff, an at under it never counted the held use, so every at below buff
// acted like 0 (tank_mechanics-20261104-16).
func heldForLast(spell *proto.ActionID, at, buff float64) value {
	return or(
		le(remainingTime(), seconds(at)),
		gt(spellUsesLostByDelay(spell, sub(remainingTime(), seconds(at)), seconds(min(at, buff))), num(0)),
	)
}

// tankTrinketLines use whichever on-use trinket is worn.
func tankTrinketLines(k Knobs) []*proto.APLListItem {
	var items []*proto.APLListItem
	for _, trinket := range []*proto.ActionID{tankBulwarkTrinket, battleTrinket} {
		var when value
		note := "The on-use trinket. Ignore the warning on the trinket that isn't worn."
		if k["trinketAt"] > 0 {
			note = fmt.Sprintf("The on-use trinket, held for the last %d sec unless the wait costs a use. Ignore the warning on the trinket that isn't worn.", int(k["trinketAt"]))
			when = heldForLast(trinket, k["trinketAt"], 20)
		}
		items = append(items, cast(trinket, when, note))
	}
	return items
}

// tankRacialLines cast the offensive racial actives (Orc, Troll, Night Elf, Gnome) under the racial knob: an
// APL casts no major cooldown it doesn't name, so without these lines a tank never used them.
func tankRacialLines(k Knobs) []*proto.APLListItem {
	var items []*proto.APLListItem
	for _, r := range []struct {
		spell *proto.ActionID
		name  string
		buff  float64
	}{{bloodFury, "Blood Fury", 15}, {berserking, "Berserking", 15}, {elunesLight, "Elune's Light", 15}, {eureka, "Eureka!", 8}} {
		var when value
		note := r.name + " on cooldown."
		switch k["racial"] {
		case 1:
			// The attack power trinket only: the armor one moves nothing the racials scale.
			when = or(auraIsActive(battleTrinket),
				gt(spellUsesLostByDelay(r.spell, spellTimeToReady(battleTrinket), seconds(r.buff)), num(0)))
			note = r.name + " with the attack power trinket's buff, unless waiting for it costs a use."
		case 2:
			when = heldForLast(r.spell, k["racialAt"], r.buff)
			note = fmt.Sprintf("%s held for the last %d sec unless the wait costs a use.", r.name, int(k["racialAt"]))
		case 3:
			when = ge(currentTime(), seconds(k["racialAt"]))
			note = fmt.Sprintf("%s from %d sec into the fight.", r.name, int(k["racialAt"]))
		}
		items = append(items, cast(r.spell, when, note+" Other races can ignore the warning on this line."))
	}
	// The Dwarf's Stoneform (10% less Physical damage for 8 sec, 3 min, on the GCD): never at 0 (a
	// GCD at the pull costs more early threat than it saves healing), else on cooldown from stoneformAt
	// sec into the fight, on a timer since the score can't follow health.
	if k["stoneformAt"] > 0 {
		items = append(items, cast(stoneform, ge(currentTime(), seconds(k["stoneformAt"])),
			"Stoneform on cooldown, after the opening, for its 10% less Physical damage. Other races can ignore the warning on this line."))
	}
	return items
}

func (warriorTank) Build(k Knobs) *proto.APLRotation {
	var items []*proto.APLListItem
	if k["bloodrageRage"] > 0 {
		items = append(items, cast(bloodrage, lt(currentRage(), num(k["bloodrageRage"])), "Bloodrage for Rage (20% of base health)."))
	}
	if k["recklessSwingsRage"] > 0 {
		var below value
		if k["recklessSwingsRage"] < 100 {
			below = lt(currentRage(), num(k["recklessSwingsRage"]))
		}
		items = append(items, cast(recklessSwings, below,
			"Reckless Swings for the Rage of the next 4 swings (25% of base health). Without the talent ignore the warning on this line."))
	}
	switch k["potion"] {
	case 1:
		items = append(items, cast(potion, nil, "Mighty Rage Potion at the pull."))
	case 2:
		items = append(items, cast(potion, lt(currentRage(), num(k["potionRage"])), "Mighty Rage Potion when short of Rage."))
	}
	items = append(items, tankTrinketLines(k)...)
	items = append(items, tankRacialLines(k)...)
	// The gear search ranks trinkets on this rotation, and the lines above press only the two on-use
	// trinkets they name.
	items = append(items, tankDefensiveUseLines(warriorDefensiveUseAt)...)
	items = append(items, autocastOtherCooldowns(nil, "Any other on-use trinket on cooldown from the pull, off the global cooldown."))
	// The presets' Goblin Sapper Charge (standards 11, round 4): right after the trinkets, once a fight.
	items = append(items, cast(tankSapper, nil, "Goblin Sapper Charge on cooldown (once a fight): its threat at the pull (docs/tank_warrior.md, Round 4 consumables)."))
	switch k["shieldWall"] {
	case 1:
		items = append(items, cast(shieldWall, nil, "Shield Wall at the pull (on a timer: the score can't follow health)."))
	case 2:
		items = append(items, cast(shieldWall, le(remainingTime(), seconds(k["wallAt"])), "Shield Wall for the end of the fight."))
	}
	if k["shieldBlock"] > 0 {
		var when value
		if k["shieldBlock"] == 1 {
			when = not(auraIsActive(shieldBlock))
		}
		if k["sbRage"] > 0 {
			when = and(when, ge(currentRage(), num(k["sbRage"])))
		}
		items = append(items, cast(shieldBlock, when, "Shield Block: 2 blocks over 7 sec on a 5 sec cooldown."))
	}

	var debuffs []*proto.APLListItem
	if k["demo"] == 1 {
		debuffs = append(debuffs, cast(demoralizingShout, and(
			lt(targetAuraRemainingTime(demoralizingShout), seconds(k["demoRefresh"])),
			gt(remainingTime(), targetAuraRemainingTime(demoralizingShout)),
		), "Demoralizing Shout kept up: the tank applies its own."))
	}
	switch k["tc"] {
	case 1:
		debuffs = append(debuffs, cast(thunderClap, and(
			lt(targetAuraRemainingTime(thunderClap), seconds(k["tcRefresh"])),
			gt(remainingTime(), targetAuraRemainingTime(thunderClap)),
		), "Thunder Clap kept up: the tank applies its own slow."))
	case 2:
		debuffs = append(debuffs, cast(thunderClap, nil, "Thunder Clap on cooldown."))
	}
	strikes := []*proto.APLListItem{
		cast(shieldSlam, nil, "Shield Slam on cooldown."),
		cast(revenge, nil, "Revenge after a block, dodge or parry."),
	}
	if k["revengeFirst"] == 1 {
		strikes[0], strikes[1] = strikes[1], strikes[0]
	}
	if k["debuffsFirst"] == 1 {
		items = append(items, debuffs...)
		items = append(items, strikes...)
	} else {
		items = append(items, strikes...)
		items = append(items, debuffs...)
	}
	if k["sunderUp"] == 1 {
		items = append(items, cast(sunderArmor, and(
			or(lt(targetAuraNumStacks(sunderArmor), num(5)), lt(targetAuraRemainingTime(sunderArmor), seconds(3))),
			gt(remainingTime(), targetAuraRemainingTime(sunderArmor)),
		), "Sunder Armor to 5 stacks, refreshed in its last 3 sec."))
	}
	if k["hsRage"] < 100 {
		items = append(items, cast(heroicStrikeNext, ge(currentRage(), num(k["hsRage"])), "Heroic Strike with Rage to spare."))
	}
	if k["slamRage"] > 0 {
		items = append(items, cast(slam, ge(currentRage(), num(k["slamRage"])), "Slam (15 sec cooldown under Forever) with Rage to spare."))
	}
	if k["sunderRage"] > 0 {
		items = append(items, cast(sunderArmor, ge(currentRage(), num(k["sunderRage"])), "Sunder Armor as the filler, for its threat."))
	}
	items = append(items, cast(defensiveStance, not(auraIsActive(defensiveStance)), "Defensive Stance kept up: the tank's stance."))

	items = warriorWfGate(k, items, shieldSlam, revenge, sunderArmor)
	rot := rotation(items...)
	opener := int(k["opener"])
	if opener&1 != 0 {
		rot.PrepullActions = append(rot.PrepullActions, prepull(bloodrage, 3))
	}
	switch {
	case opener&2 != 0 && k["chargeFrom"] == 0:
		// Vanguard: Charge from Defensive Stance, keeping all its Rage.
		rot.PrepullActions = append(rot.PrepullActions, prepull(defensiveStance, 1), prepull(charge, 0.5))
	case opener&2 != 0:
		// Without Vanguard: from Battle Stance and back, Tactical Mastery keeping 10 Rage (and 5 a
		// point of Improved Tactical Mastery).
		rot.PrepullActions = append(rot.PrepullActions,
			prepull(battleStance, 2.5), prepull(charge, 1.5), prepull(defensiveStance, 0.5))
	default:
		rot.PrepullActions = append(rot.PrepullActions, prepull(defensiveStance, 1))
	}
	return rot
}

func init() {
	templates["warrior_tank"] = warriorTank{}
}
