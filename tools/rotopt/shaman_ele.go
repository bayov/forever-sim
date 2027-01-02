package main

import (
	"fmt"
	"math"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/shaman"
)

// Elemental under Forever rules, a caster at range in a raid. Every line names the highest rank
// the player's level knows, except the Lightning Bolt that downranks when the mana runs low.
// Lines for spells the build cannot have (Mana Tide Totem) only warn, and a knob at 0 drops its
// line entirely.
//
// The shaman stands 20 yards or more from the boss, so Searing Totem (20 yards) is the only fire
// totem that reaches it. Magma Totem and Fire Nova hit around the totem (8 and 10 yards), so the
// template leaves them out.
//
// The burst is Lightning Mastery (the 30-point talent since client 70425, Elemental Mastery until
// the November 2 development notes; Lava Burst is gone with them), the racials and the
// trinkets, which go out on cooldown with the other cooldowns (potions, Demonic Rune, Nature's
// Swiftness), unless berserkingAfterMastery holds Troll Berserking.
type shamanEle struct{}

func init() {
	templates["shaman_ele"] = shamanEle{}
}

func (shamanEle) Knobs() []Knob {
	return []Knob{
		// 0 none, 1 Mana Spring Totem.
		{Name: "waterTotem", Default: 1, Min: 0, Max: 1, Step: 1},
		// Mana Tide Totem (the Restoration talent) once the shaman is down to this much mana,
		// 0 never. It takes Mana Spring Totem's place for its 12 sec.
		{Name: "manaTideMana", Default: 0, Min: 0, Max: 80, Step: 20},
		// 0 none, 1 Searing Totem.
		{Name: "fireTotem", Default: 1, Min: 0, Max: 1, Step: 1},
		// No new fire totem with less than this long to go, its mana is better in a bolt.
		{Name: "fireTotemMinTime", Default: 20, Min: 10, Max: 30, Step: 10},
		// Flame Shock whenever its DoT is down, 0 never.
		{Name: "flameShock", Default: 1, Min: 0, Max: 1, Step: 1},
		// 0 never, 1 Chain Lightning on cooldown (on one target a 2.5 sec cast for 1.45 times a
		// Lightning Bolt's damage and 2.25 times its mana, on a 6 sec cooldown that Lightning
		// Mastery takes away), 2 only while Lightning Mastery is up, 3 just ahead of the Lightning Bolt
		// filler while Lightning Mastery isn't up (under it the bolts are 1.5 sec casts).
		{Name: "chainLightning", Default: 1, Min: 0, Max: 3, Step: 1},
		// With chainLightning 3: only while the mana left after it still pays for Lightning Bolts to the
		// end of the fight, or while Clearcasting makes it free.
		{Name: "chainLightningSpare", Default: 0, Min: 0, Max: 1, Step: 1},
		// Chain Lightning only above this much mana, or while Clearcasting makes it free.
		{Name: "chainLightningMana", Default: 0, Min: 0, Max: 80, Step: 10},
		// Earth Shock on the shared shock cooldown when Flame Shock does not need it, 0 never.
		{Name: "earthShock", Default: 0, Min: 0, Max: 1, Step: 1},
		// Shocks only above this much mana.
		{Name: "shockMana", Default: 0, Min: 0, Max: 80, Step: 10},
		// Once the mana runs low, Lightning Bolt drops this many ranks to save mana, 0 never.
		// Forever gave the low ranks close to full coefficients.
		{Name: "lightningBoltDownrank", Default: 0, Min: 0, Max: 4, Step: 1},
		// "Runs low" is below lightningBoltDownrankMana percent, or, with
		// lightningBoltDownrankManaPerSec above 0, once the mana would no longer last the rest of
		// the fight at that many mana a second (as Smite's smiteManaRate). The percent floor only
		// stands in for that: it comes too late in a long fight (the pool is spent on top-rank
		// bolts before the floor, then the low rank cannot stretch what is left) and needlessly in
		// the last seconds of a short one. While Mana Tide Totem (manaTideMana) is still to come,
		// its mana counts as mana in hand, or the bolts downrank for mana the tide will give. The
		// per-second rule never downranks under Clearcasting, when the top rank costs nothing.
		{Name: "lightningBoltDownrankMana", Default: 20, Min: 10, Max: 60, Step: 10},
		{Name: "lightningBoltDownrankManaPerSec", Default: 0, Min: 0, Max: 40, Step: 2},
		// 1 puts the totems down in the prepull actions.
		{Name: "prepullTotems", Default: 1, Min: 0, Max: 1, Step: 1},
		// 1 starts a Lightning Bolt 2.9 sec before the pull, so it lands just after the fight
		// starts. The totems go down around it.
		{Name: "prepullBolt", Default: 0, Min: 0, Max: 1, Step: 1},
		// 1 casts Earth Shock at the end of the fight, once a Lightning Bolt (its cast and about 1
		// sec of flight) would no longer land in time.
		{Name: "earthShockFinish", Default: 0, Min: 0, Max: 1, Step: 1},
		// Mana Spring Totem is only recast with this many seconds left (0 always).
		{Name: "waterTotemMinTime", Default: 0, Min: 0, Max: 30, Step: 10},
		// Flame Shock only with this many seconds left (0 always): a DoT put up at the very end
		// ticks too few times for its mana and GCD.
		{Name: "flameShockMinTime", Default: 0, Min: 0, Max: 12, Step: 3},
		// 1 keeps Lightning Shield up (raid damage that hits the shaman fires its orbs), recast in
		// the fight after the end-of-fight Earth Shock, only above shieldMinMana% mana and with
		// shieldMinTime sec left (0 for no gate).
		{Name: "shield", Default: 0, Min: 0, Max: 1, Step: 1},
		{Name: "shieldMinMana", Default: 0, Min: 0, Max: 80, Step: 10},
		{Name: "shieldMinTime", Default: 0, Min: 0, Max: 120, Step: 30},
		// 1 puts the shield up 1.5 sec before the first prepull action.
		{Name: "prepullShield", Default: 0, Min: 0, Max: 1, Step: 1},
		// 1 holds Troll Berserking (10% cast speed, 15 sec) until Lightning Mastery has run out.
		// Both come off cooldown together, and under Lightning Mastery Lightning Bolt is a 1.5 sec
		// cast (2 sec without Elemental Alacrity) that Berserking can only take under the 1.5 sec
		// GCD, so the autocast at the pull wastes it. 0 adds no line (Berserking goes out with the autocast).
		{Name: "berserkingAfterMastery", Default: 0, Min: 0, Max: 1, Step: 1},
	}
}

func (shamanEle) Build(k Knobs) *proto.APLRotation {
	searingTotem := rankID(shaman.SearingTotemLevel[:], shaman.SearingTotemSpellId[:])
	manaSpringTotem := rankID(shaman.ManaSpringTotemLevel[:], shaman.ManaSpringTotemSpellId[:])
	manaTideTotem := rankID(shaman.ManaTideTotemLevel[:], shaman.ManaTideTotemSpellId[:])
	earthShock := rankID(shaman.EarthShockLevel[:], shaman.EarthShockSpellId[:])
	flameShock := rankID(shaman.FlameShockLevel[:], shaman.FlameShockSpellId[:])
	lightningBolt := rankID(shaman.LightningBoltLevel[:], shaman.LightningBoltSpellId[:])
	chainLightning := rankID(shaman.ChainLightningLevel[:], shaman.ChainLightningSpellId[:])
	lightningMastery := spellID(16166)
	lightningShield := rankID(shaman.LightningShieldLevel[:], shaman.LightningShieldSpellId[:])

	manaFloor := func(pct float64) value {
		if pct == 0 {
			return nil
		}
		return ge(currentManaPercent(), num(pct/100))
	}

	var items []*proto.APLListItem
	var totems []*proto.ActionID
	items = append(items, autocastOtherCooldowns(nil, "Racials, trinkets, potions, Demonic Rune and Nature's Swiftness on cooldown."))
	if k["berserkingAfterMastery"] == 1 {
		items = append(items, cast(berserking, and(not(auraIsActive(lightningMastery)), not(spellIsReady(lightningMastery))),
			"Troll. Berserking once Lightning Mastery has run out: under it the bolts are short casts and the GCD takes the haste. Other races ignore the warning on this line."))
	}
	if k["manaTideMana"] > 0 {
		items = append(items, cast(manaTideTotem, le(currentManaPercent(), num(k["manaTideMana"]/100)),
			"Mana Tide Totem once the mana runs low. Without the talent ignore the warning on this line."))
	}
	if k["waterTotem"] == 1 {
		totems = append(totems, manaSpringTotem)
		when := not(auraIsActive(manaSpringTotem))
		if k["manaTideMana"] > 0 {
			// Mana Spring would knock the tide down at once, so it waits for it to end.
			when = and(when, not(auraIsActive(manaTideTotem)))
		}
		notes := "Mana Spring Totem whenever it is down."
		if t := k["waterTotemMinTime"]; t > 0 {
			when = andAlso(when, ge(remainingTime(), seconds(t)))
			notes = fmt.Sprintf("Mana Spring Totem whenever it is down, with %.0f sec or more of the fight left.", t)
		}
		items = append(items, cast(manaSpringTotem, when, notes))
	}
	if k["fireTotem"] == 1 {
		totems = append(totems, searingTotem)
		items = append(items, cast(searingTotem, and(
			not(dotIsActive(searingTotem)),
			ge(remainingTime(), seconds(k["fireTotemMinTime"])),
		), "Searing Totem whenever it is down, unless the fight is about to end. It reaches 20 yards."))
	}
	if k["flameShock"] == 1 {
		when, notes := and(not(dotIsActive(flameShock)), manaFloor(k["shockMana"])), "Flame Shock when its DoT is down."
		if t := k["flameShockMinTime"]; t > 0 {
			when = andAlso(when, ge(remainingTime(), seconds(t)))
			notes = fmt.Sprintf("Flame Shock when its DoT is down, with %.0f sec or more of the fight left.", t)
		}
		items = append(items, cast(flameShock, when, notes))
	}
	if c := k["chainLightning"]; c == 1 || c == 2 {
		when := manaFloor(k["chainLightningMana"])
		if when != nil {
			// The sim drops a condition on an aura the build does not have, which leaves just
			// the mana floor without Elemental Focus.
			when = or(when, auraIsActive(clearcasting))
		}
		notes := "Chain Lightning on cooldown: on one target it hits for 1.45 times a Lightning Bolt."
		if c == 2 {
			when = and(auraIsActive(lightningMastery), when)
			notes = "Chain Lightning while Lightning Mastery takes its cooldown away: on one target it hits for 1.45 times a Lightning Bolt, for 2.25 times the mana."
		}
		items = append(items, cast(chainLightning, when, notes))
	}
	if k["earthShock"] == 1 {
		when := manaFloor(k["shockMana"])
		if k["flameShock"] == 1 {
			// Flame Shock shares the shock cooldown, so Earth Shock only goes when the DoT will
			// still be up once the cooldown is back.
			when = and(when, gt(dotRemainingTime(flameShock), seconds(6)))
		}
		items = append(items, cast(earthShock, when, "Earth Shock on the shock cooldown."))
	}
	if k["earthShockFinish"] == 1 {
		items = append(items, cast(earthShock, lt(remainingTime(), add(spellCastTime(lightningBolt), seconds(1))),
			"Earth Shock when a Lightning Bolt would not land before the end."))
	}
	if k["shield"] == 1 {
		when := not(auraIsActive(lightningShield))
		notes := "Lightning Shield when it is down."
		if m, t := k["shieldMinMana"], k["shieldMinTime"]; m > 0 || t > 0 {
			when = and(when, manaFloor(m), ge(remainingTime(), seconds(t)))
			notes = fmt.Sprintf("Lightning Shield again with %.0f%% of the mana or more and %.0f sec of the fight to go.", m, t)
		}
		items = append(items, cast(lightningShield, when, notes+" Raid damage that hits the shaman fires its orbs at the target, three to a cast, at most one every 3.5 sec."))
	}
	if r := int(k["lightningBoltDownrank"]); r > 0 {
		top := len(shaman.LightningBoltLevel) - 1
		for top > 0 && shaman.LightningBoltLevel[top] > int(playerLevel) {
			top--
		}
		low := spellID(shaman.LightningBoltSpellId[max(1, top-r)])
		if rate := k["lightningBoltDownrankManaPerSec"]; rate > 0 {
			need := mul(remainingTime(), num(rate))
			when := lt(currentMana(), need)
			notes := fmt.Sprintf("A lower rank of Lightning Bolt once the mana would not last the rest of the fight at %.0f mana a second.", rate)
			if k["manaTideMana"] > 0 {
				// Mana Tide Totem's four ticks, counted while the totem is ready.
				tide := 4 * shaman.ManaTideTotemManaRestore[core.HighestRankAt(playerLevel, shaman.ManaTideTotemLevel[:])]
				when = or(
					and(spellIsReady(manaTideTotem), lt(currentMana(), sub(need, num(tide)))),
					and(not(spellIsReady(manaTideTotem)), when))
				notes = fmt.Sprintf("A lower rank of Lightning Bolt once the mana, with Mana Tide Totem's %.0f while it is ready, would not last the rest of the fight at %.0f mana a second.", tide, rate)
			}
			// Clearcasting makes the next bolt free, and a free bolt saves no mana by being a lower
			// rank.
			when = and(when, not(auraIsActive(clearcasting)))
			items = append(items, cast(low, when, notes+" Not while Clearcasting makes the top rank free."))
		} else {
			items = append(items, cast(low, lt(currentManaPercent(), num(k["lightningBoltDownrankMana"]/100)),
				"A lower rank of Lightning Bolt once the mana runs low."))
		}
	}
	if k["chainLightning"] == 3 {
		when := not(auraIsActive(lightningMastery))
		notes := "Chain Lightning on cooldown ahead of Lightning Bolt: it hits harder even on one target. Not while Lightning Mastery shortens the bolts."
		if k["chainLightningSpare"] == 1 {
			boltsLeft := div(remainingTime(), spellCastTime(lightningBolt))
			boltToTheEnd := add(mul(boltsLeft, spellCurrentCost(lightningBolt)), spellCurrentCost(chainLightning))
			when = and(when, or(ge(currentMana(), boltToTheEnd), auraIsActive(clearcasting)))
			notes += " Only when the mana it leaves still pays for Lightning Bolts to the end, or when Clearcasting makes it free."
		}
		items = append(items, cast(chainLightning, when, notes))
	}
	items = append(items, cast(lightningBolt, nil, "Lightning Bolt."))

	rot := rotation(items...)
	// The bolt starts 2.9 sec before the pull. Its 2 sec cast (Elemental Alacrity 3) ends 0.9 sec
	// before the pull, and the missile flies 1 sec from 20 yards, so it lands 0.1 sec into the fight.
	// The other totems go down one totem GCD (1 sec) apart before it. Searing Totem goes down right
	// after it, 0.9 sec before the pull: its first attack comes 2.5 sec later, after the pull, and
	// the standard only counts damage from the pull on.
	boltLead := 0.0
	if k["prepullBolt"] == 1 {
		boltLead = 2.9
	}
	if k["prepullTotems"] == 1 {
		var early []*proto.ActionID
		for _, id := range totems {
			if k["prepullBolt"] == 1 && id == searingTotem {
				continue
			}
			early = append(early, id)
		}
		for i, id := range early {
			rot.PrepullActions = append(rot.PrepullActions, prepull(id, boltLead+float64(len(early)-i)))
		}
	}
	if k["prepullBolt"] == 1 {
		rot.PrepullActions = append(rot.PrepullActions, prepull(lightningBolt, boltLead))
		if k["prepullTotems"] == 1 && k["fireTotem"] == 1 {
			rot.PrepullActions = append(rot.PrepullActions, prepull(searingTotem, math.Round((boltLead-2)*10)/10))
		}
	}
	// The shield goes up a 1.5 sec GCD before the earliest prepull action.
	if k["shield"] == 1 && k["prepullShield"] == 1 {
		first := boltLead
		if k["prepullTotems"] == 1 {
			for _, id := range totems {
				if k["prepullBolt"] != 1 || id != searingTotem {
					first++
				}
			}
		}
		rot.PrepullActions = append([]*proto.APLPrepullAction{prepull(lightningShield, math.Round((first+1.5)*10)/10)}, rot.PrepullActions...)
	}
	return rot
}
