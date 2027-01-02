package main

import (
	"fmt"

	"github.com/wowsims/classic/sim/core/proto"
)

// The cooldown rules every rogue rotation shares, with the knobs that tune them.
//
// Adrenaline Rush is the anchor of the big window. The timed buffs that multiply with
// the extra energy (Blood Fury, Elune's Light) wait for it whenever the wait costs them
// no use. Cold Blood is spent by the next hit and Eureka! lasts 8 sec, so they wait for a
// 5 point Eviscerate, which also lines them up with each other. Blade Flurry and Berserking are
// auto attack speed, which does not feed the energy window, so they go on cooldown
// unless the optimizer finds that holding them helps.

var (
	sinisterStrike = spellIDRank(11294, 8)
	sliceAndDice   = spellIDRank(6774, 2)
	eviscerate     = spellID(31016)
	adrenalineRush = spellID(13750)
	bladeFlurry    = spellID(13877)
	coldBlood      = spellID(14177)
	thistleTea     = itemID(7676)
	bloodFury      = spellID(20572)
	berserking     = spellIDTag(26297, 2)
	elunesLight    = spellID(1259799)
	eureka         = spellID(1259812)
	earthstrike    = itemID(21180)
	// The Level 60 presets' synthetic on-use trinket (+335 attack power, 20 sec, 2 min, standards 1b).
	synthTrinket = itemID(994202)
	sapper       = itemID(10646)
	landMine     = itemID(4395)
	// Shank has no client spell yet; the sim's ID (sim/rogue/shank.go).
	shank = spellID(1329549)
)

// The 15 second buffs are only worth a cast when the fight lasts that long after it.
var buffDuration = seconds(15)

func rogueCooldownKnobs() []Knob {
	return []Knob{
		{Name: "sndRefresh", Default: 3, Min: 1, Max: 9, Step: 2},
		// A fresh Slice and Dice (none up) waits for this many combo points. At 60 a 1 point
		// one goes up at once. At level 20 a Backstab is 60 energy, so a point comes every
		// 6 sec and a 1 point Slice and Dice (9 sec) is gone before the next point: the
		// rogue would refresh it forever and never reach a Rupture. Waiting for 4 points
		// (18 sec) is worth 1.4 DPS there. The refresh before it drops stays at 5 points,
		// every lower value lost.
		{Name: "sndCp", Default: 1, Min: 1, Max: 5, Step: 1},
		// The refresh before Slice and Dice drops waits for this many combo points. Below 5
		// a short refresh goes out instead of letting Slice and Dice drop and come back at 1.
		{Name: "sndRefreshCp", Default: 5, Min: 2, Max: 5, Step: 1},
		{Name: "arEnergy", Default: 59, Min: 39, Max: 99, Step: 10},
		{Name: "arSnd", Default: 1, Min: 0, Max: 18, Step: 3},
		{Name: "bfSnd", Default: 1, Min: 0, Max: 24, Step: 3},
		{Name: "bfHoldForAr", Default: 0, Min: 0, Max: 1, Step: 1},
		{Name: "cbSnd", Default: 6, Min: 0, Max: 24, Step: 3},
		// Cold Blood at this many combo points: 5, or lower for a build that Eviscerates below 5
		// (evisCp), where a fifth point comes too seldom to use Cold Blood on cooldown.
		{Name: "cbCp", Default: 5, Min: 3, Max: 5, Step: 1},
		// Build to 5 points for a Cold Blood Eviscerate while Cold Blood is ready, instead
		// of spending them on a Rupture. Only matters with a Rupture threshold under 5.
		{Name: "cbPool", Default: 0, Min: 0, Max: 1, Step: 1},
		{Name: "eurekaSnd", Default: 8, Min: 0, Max: 12, Step: 2},
		// Eureka! right before a 5 point Eviscerate (5), or on cooldown (0). Below 60 the
		// finishers go out at 3 points and 5 never comes.
		{Name: "eurekaCp", Default: 5, Min: 0, Max: 5, Step: 5},
		{Name: "teaEnergy", Default: 10, Min: 0, Max: 50, Step: 10},
		// Thistle Tea only with Death Mark ready within this many seconds (the 6 sec it stores damage
		// for), so its Energy goes into the next mark. 0 any time.
		{Name: "teaDeathMark", Default: 0, Min: 0, Max: 10, Step: 2},
		{Name: "bloodFurySnd", Default: 0, Min: 0, Max: 24, Step: 4},
		{Name: "bloodFuryHoldForAr", Default: 1, Min: 0, Max: 1, Step: 1},
		// Blood Fury waits for Blade Flurry instead (with bloodFuryHoldForAr=0) when the wait
		// costs no use, so its attack power goes on the extra swings.
		{Name: "bloodFuryHoldForBf", Default: 0, Min: 0, Max: 1, Step: 1},
		{Name: "trinketSnd", Default: 0, Min: 0, Max: 24, Step: 4},
		{Name: "trinketHoldForAr", Default: 0, Min: 0, Max: 1, Step: 1},
		{Name: "eluneHoldForAr", Default: 1, Min: 0, Max: 1, Step: 1},
		{Name: "berserkingHoldForBf", Default: 0, Min: 0, Max: 1, Step: 1},
		{Name: "evisEnergy", Default: 79, Min: 59, Max: 99, Step: 10},
		// The Eviscerate finisher's combo points. 5, but Mutilate builds land on 4 often enough
		// that waiting for a fifth wastes points.
		{Name: "evisCp", Default: 5, Min: 3, Max: 5, Step: 1},
		{Name: "bfPrepull", Default: 0, Min: 0, Max: 1, Step: 1},
		// Shank (November 2 development notes: 5 Energy, gives back 25 at 60, 10 sec cooldown, and
		// Venom's 6 sec buff with the talent) at this much energy or less, so the Energy it gives back
		// isn't capped. 0 for never.
		{Name: "shankEnergy", Default: 75, Min: 0, Max: 100, Step: 5},
		// Windfury Totem timing (standards 17: under Forever every landed main hand hit rolls the
		// totem, behind a 100 ms internal cooldown that a white swing's proc starts). mhGap keeps the
		// main hand builders and Eviscerate this many sec clear of a main hand swing, so a swing's
		// proc can't eat their roll; 0 for no gap.
		{Name: "mhGap", Default: 0, Min: 0, Max: 0.2, Step: 0.1},
		// The builders wait for the last preSwing sec before a main hand swing, unless energy is at
		// preSwingEnergy or the fight is in its last 6 sec: a totem proc off a builder brings its
		// 1 sec attack power buff to the white swing that follows. 0 for no wait.
		{Name: "preSwing", Default: 0, Min: 0, Max: 1, Step: 0.25},
		{Name: "preSwingEnergy", Default: 80, Min: 40, Max: 100, Step: 10},
		// The same wait for Eviscerate, which goes out anyway at 90 energy or in the last 6 sec.
		{Name: "evisPreSwing", Default: 0, Min: 0, Max: 1, Step: 0.25},
	}
}

// rogueCooldowns holds the shared rules built from one set of knobs. A template lays
// them out around its own builders and finishers.
type rogueCooldowns struct {
	// sliceAndDice is the Slice and Dice line, the first thing in every rotation.
	sliceAndDice *proto.APLListItem
	// cooldowns are the lines between Slice and Dice and the finishers, in order.
	cooldowns []*proto.APLListItem
	// fivePointEviscerate is true when the next action can be a 5 point Eviscerate.
	fivePointEviscerate value
	// notRefreshing is true when the next finisher is not going to be a Slice and Dice
	// refresh for a waiting cooldown. Nil when no cooldown waits on Slice and Dice.
	notRefreshing value
	// evisWhen is the condition on the plain 5 point Eviscerate.
	evisWhen value
	// ruptureHold is true while Rupture and the Slice and Dice refresh should leave the
	// points alone, nil when nothing is waiting on them.
	ruptureHold value
	// holdNotes is the sentence for the lines ruptureHold is on, empty when it is nil.
	holdNotes string
	// prepull holds the Blade Flurry prepull when the knob asks for one.
	prepull []*proto.APLPrepullAction
	// sndUp is true while Slice and Dice is up, nil for a rotation without it (the snd knob of the
	// Backstab templates at 0), so the lines that wait for it drop the wait.
	sndUp value
	// sndAtLeast is true with that many sec of Slice and Dice left, nil for 0 sec or a rotation
	// without it.
	sndAtLeast func(secs float64) value
	// shank is the Shank line a template puts before its builder, nil when the knob turns it off.
	shank *proto.APLListItem
	// builderTiming is the swing timing (mhGap, preSwing) a template adds to its builder's
	// condition, nil when both knobs are off; builderTimingNotes says it in words.
	builderTiming      value
	builderTimingNotes string
}

// sinceMainHandSwing is the time since the last main hand swing began its timer. An extra
// attack leaves the swing timer alone under Forever (standards 28), so it does not count.
func sinceMainHandSwing() value {
	return sub(mainHandSwingTime(), mainHandTimeToNext())
}

// swingTiming is the condition the mhGap and preSwing style knobs put on a main hand ability:
// clear of the swing by gap sec, and within before sec of the next swing unless energy is at
// override or the fight is ending. Nil when both are 0.
func swingTiming(gap, before, override float64) value {
	var gapCond, beforeCond value
	if gap > 0 {
		gapCond = ge(sinceMainHandSwing(), seconds(gap))
	}
	if before > 0 {
		beforeCond = or(le(mainHandTimeToNext(), seconds(before)), ge(energy(), num(override)), lt(remainingTime(), seconds(6)))
	}
	if gapCond == nil && beforeCond == nil {
		return nil
	}
	return and(gapCond, beforeCond)
}

func swingTimingNotes(gap, before, override float64) string {
	s := ""
	if gap > 0 {
		s += fmt.Sprintf(" Not within %g sec after a main hand swing, so a Windfury Totem proc from the swing can't take its roll.", gap)
	}
	if before > 0 {
		s += fmt.Sprintf(" Within %g sec before the next main hand swing (or at %g energy, or in the last 6 sec), so a Windfury Totem proc's attack power reaches that swing.", before, override)
	}
	return s
}

func buildRogueCooldowns(k Knobs) rogueCooldowns {
	// A rotation with no Slice and Dice (the Backstab templates' snd knob at 0; the other
	// templates have no such knob and always keep it).
	snd, hasSndKnob := k["snd"]
	noSnd := hasSndKnob && snd == 0
	// Slice and Dice left, or nil when the knob is 0 so the rule drops out entirely.
	sndAtLeast := func(secs float64) value {
		if secs == 0 || noSnd {
			return nil
		}
		return ge(auraRemainingTime(sliceAndDice), seconds(secs))
	}
	// Adrenaline Rush is 31 points into Combat and Blade Flurry 21, so their lines only
	// exist once the build can have them. A line for a spell the character lacks would
	// only warn, but a condition that mentions one is quietly dropped by the sim, and
	// the Slice and Dice window clause below would come out as a bare "5 combo points"
	// once every cooldown in it is missing: at level 20 that refreshed Slice and Dice on
	// every 5 points and never let Cold Blood fire.
	hasAdrenalineRush := maxTalentPoints >= 31
	hasBladeFlurry := maxTalentPoints >= 21
	// When a cooldown wants a long Slice and Dice, a 5 point refresh goes out first so
	// the cooldown is not waiting on a 1 point one to run out. The Slice and Dice check
	// goes through the spell's time to ready (zero once it is ready) so that a cooldown the
	// character does not have (Blood Fury on a Gnome, no Earthstrike) takes its whole
	// clause out instead of leaving a bare Slice and Dice check behind.
	var waiting []value
	for _, w := range []struct {
		spell *proto.ActionID
		snd   float64
		has   bool
	}{
		{adrenalineRush, k["arSnd"], hasAdrenalineRush},
		{bladeFlurry, k["bfSnd"], hasBladeFlurry},
		{bloodFury, k["bloodFurySnd"], true},
		{earthstrike, k["trinketSnd"], true},
		{synthTrinket, k["trinketSnd"], true},
	} {
		if w.snd > 0 && w.has {
			waiting = append(waiting, and(
				spellIsReady(w.spell),
				gt(spellUsesRemaining(w.spell, buffDuration), num(0)),
				lt(add(auraRemainingTime(sliceAndDice), spellTimeToReady(w.spell)), seconds(w.snd)),
			))
		}
	}
	// The sim drops a clause that names a spell the character does not know, so with none of
	// the waiting cooldowns in the build every clause would go and leave a bare "5 combo
	// points" that takes every finisher (a Mutilate or Seal Fate build has no Adrenaline
	// Rush). The constant false keeps the window rule false then.
	var sndForWindow value
	if len(waiting) > 0 && !noSnd {
		sndForWindow = and(ge(comboPoints(), num(5)), or(append(waiting, lt(num(1), num(0)))...))
	}

	c := rogueCooldowns{sndAtLeast: sndAtLeast}
	if !noSnd {
		c.sndUp = auraIsActive(sliceAndDice)
	}
	// While Cold Blood is ready the 5 points are for its Eviscerate: neither Rupture nor
	// the Slice and Dice refresh gets them. Slice and Dice goes back up on the point
	// Ruthlessness leaves after the Eviscerate.
	if k["cbPool"] == 1 {
		c.ruptureHold = not(spellIsReady(coldBlood))
	}
	// Enough for a full Eviscerate. Cold Blood and Eureka! wait for this.
	c.fivePointEviscerate = and(
		ge(comboPoints(), num(5)),
		ge(energy(), spellCurrentCost(eviscerate)),
	)
	// Not when the next finisher is going to be that Slice and Dice refresh instead.
	if sndForWindow != nil {
		c.notRefreshing = not(sndForWindow)
	}
	holdFor := func(spell *proto.ActionID, anchor *proto.ActionID, hold bool) value {
		if !hold || (anchor == adrenalineRush && !hasAdrenalineRush) || (anchor == bladeFlurry && !hasBladeFlurry) {
			return nil
		}
		return alignedWith(spell, anchor)
	}

	// The notes say what the knobs made of the line, so the file reads right in the UI.
	sndNotes := fmt.Sprintf("Slice and Dice up at any combo points, refresh at %g when it is about to drop", k["sndRefreshCp"])
	if k["sndCp"] > 1 {
		sndNotes = fmt.Sprintf("Slice and Dice at %g combo points once it is down (a short one at fewer points would eat every point before a Rupture), refresh at %g when it is about to drop", k["sndCp"], k["sndRefreshCp"])
	}
	if sndForWindow != nil {
		sndNotes += " or when Adrenaline Rush is waiting on a longer one"
	}
	sndNotes += "."
	if c.ruptureHold != nil {
		c.holdNotes = " While Cold Blood is ready the points are kept for its Eviscerate. Without the talent ignore the warning on this line."
		sndNotes += c.holdNotes
	}
	c.sliceAndDice = cast(sliceAndDice, or(
		and(ge(comboPoints(), num(k["sndCp"])), not(auraIsActive(sliceAndDice)), ge(remainingTime(), seconds(6))),
		and(ge(comboPoints(), num(k["sndRefreshCp"])), lt(auraRemainingTime(sliceAndDice), seconds(k["sndRefresh"])), gt(remainingTime(), seconds(9)), c.ruptureHold),
		sndForWindow,
	), sndNotes)
	if noSnd {
		c.sliceAndDice = nil
	}

	// Forever regenerates energy continuously, so there is no tick to line Adrenaline
	// Rush up with: a tick's worth of energy no longer arrives in one lump.
	if hasAdrenalineRush {
		c.cooldowns = append(c.cooldowns, cast(adrenalineRush, and(
			lt(energy(), num(k["arEnergy"])),
			sndAtLeast(k["arSnd"]),
		), "Adrenaline Rush anchors the big window. Cast it low on energy so none of the extra regen is wasted."))
	}
	if hasBladeFlurry {
		c.cooldowns = append(c.cooldowns, cast(bladeFlurry, and(
			sndAtLeast(k["bfSnd"]),
			holdFor(bladeFlurry, adrenalineRush, k["bfHoldForAr"] == 1),
		), "Blade Flurry is auto attack speed and does not feed the energy window, so it goes on cooldown."))
	}
	eurekaLine := cast(eureka, and(c.fivePointEviscerate, sndAtLeast(k["eurekaSnd"]), c.notRefreshing),
		"Gnome. Eureka! right before a 5 point Eviscerate, so its 8 sec of 10% more damage start with it. Other races can ignore the warning on this line.")
	if k["eurekaCp"] == 0 {
		eurekaLine = cast(eureka, sndAtLeast(k["eurekaSnd"]),
			"Gnome. Eureka! on cooldown: for 8 sec, abilities cost 10% less and hit 10% harder. Other races can ignore the warning on this line.")
	}
	sapperNotes := "Goblin Sapper Charge on cooldown once Slice and Dice is up."
	if noSnd {
		sapperNotes = "Goblin Sapper Charge on cooldown."
	}
	berserkingNotes := "Berserking is auto attack speed, so it goes on cooldown."
	if k["berserkingHoldForBf"] == 1 && hasBladeFlurry {
		berserkingNotes = "Berserking waits for Blade Flurry when the wait costs no use."
	}
	coldBloodEviscerate := c.fivePointEviscerate
	coldBloodNotes := "Cold Blood is spent by the next hit, so only ever right before a 5 point Eviscerate."
	if cp := k["cbCp"]; cp < 5 {
		coldBloodEviscerate = and(ge(comboPoints(), num(cp)), ge(energy(), spellCurrentCost(eviscerate)))
		coldBloodNotes = fmt.Sprintf("Cold Blood is spent by the next hit, so only ever right before an Eviscerate, from %g combo points.", cp)
	}
	bloodFuryHold := holdFor(bloodFury, adrenalineRush, k["bloodFuryHoldForAr"] == 1)
	bloodFuryNotes := timedBuffNotes("Blood Fury", k["bloodFuryHoldForAr"] == 1 && hasAdrenalineRush, k["bloodFurySnd"])
	if k["bloodFuryHoldForAr"] == 0 && k["bloodFuryHoldForBf"] == 1 && hasBladeFlurry {
		bloodFuryHold = holdFor(bloodFury, bladeFlurry, true)
		bloodFuryNotes = "Blood Fury waits for Blade Flurry when the wait costs no use."
	}
	teaWhen, teaNotes := le(energy(), num(k["teaEnergy"])), "Thistle Tea when there is room for the 100 energy."
	if secs := k["teaDeathMark"]; secs > 0 {
		teaWhen = and(teaWhen, le(spellTimeToReady(deathMark), seconds(secs)))
		teaNotes = fmt.Sprintf("Thistle Tea at %g energy or less with Death Mark ready within %g sec, so its Energy goes into the next mark.", k["teaEnergy"], secs)
	}
	c.cooldowns = append(c.cooldowns,
		cast(coldBlood, and(coldBloodEviscerate, sndAtLeast(k["cbSnd"]), c.notRefreshing), coldBloodNotes),

		eurekaLine,

		cast(bloodFury, and(sndAtLeast(k["bloodFurySnd"]), bloodFuryHold),
			"Orc. "+bloodFuryNotes+" Other races can ignore the warning on this line."),

		cast(elunesLight, holdFor(elunesLight, adrenalineRush, k["eluneHoldForAr"] == 1),
			"Night Elf. "+timedBuffNotes("Elune's Light", k["eluneHoldForAr"] == 1 && hasAdrenalineRush, 0)+" Other races can ignore the warning on this line."),

		cast(berserking, holdFor(berserking, bladeFlurry, k["berserkingHoldForBf"] == 1),
			"Troll. "+berserkingNotes+" Other races can ignore the warning on this line."),

		cast(earthstrike, and(sndAtLeast(k["trinketSnd"]), holdFor(earthstrike, adrenalineRush, k["trinketHoldForAr"] == 1)),
			timedBuffNotes("Earthstrike", k["trinketHoldForAr"] == 1 && hasAdrenalineRush, k["trinketSnd"])+" Without the trinket ignore the warning on this line."),
		cast(synthTrinket, and(sndAtLeast(k["trinketSnd"]), holdFor(synthTrinket, adrenalineRush, k["trinketHoldForAr"] == 1)),
			timedBuffNotes("The on-use trinket", k["trinketHoldForAr"] == 1 && hasAdrenalineRush, k["trinketSnd"])+" Without the trinket ignore the warning on this line."),

		cast(thistleTea, teaWhen, teaNotes),

		// The Land Mine's 1 sec cast restarts both swing timers from its end, so it goes right after a
		// main hand swing (rotations auditor, +0.6 to +1.5). It shares the explosives cooldown with the
		// Sapper, so the Sapper needs its own line first or it would never go out.
		cast(sapper, c.sndUp, sapperNotes),
		cast(landMine, and(c.sndUp, ge(mainHandTimeToNext(), sub(mainHandSwingTime(), seconds(0.4)))),
			"Goblin Land Mine right after a main hand swing, so its 1 sec cast loses no swing time."),

		autocastOtherCooldowns(c.sndUp, "Anything not listed above (trinkets)."),
	)

	// Without Slice and Dice up, Eviscerate waits for high energy so the points go to Slice and
	// Dice instead. A rotation without Slice and Dice has nothing to keep them for.
	var evisSndWait value
	if !noSnd {
		evisSndWait = or(auraIsActive(sliceAndDice), ge(energy(), num(k["evisEnergy"])), lt(remainingTime(), seconds(6)))
	}
	// A 5 point Eviscerate, or whatever points are left in the last seconds of the fight,
	// which are lost otherwise (+4 DPS at 180 sec, rotation audit 2026-10-12).
	c.evisWhen = or(
		and(
			ge(comboPoints(), num(k["evisCp"])),
			evisSndWait,
		),
		and(ge(comboPoints(), num(1)), lt(remainingTime(), seconds(3))),
	)

	evisTiming := swingTiming(k["mhGap"], k["evisPreSwing"], 90)
	if evisTiming != nil {
		c.evisWhen = or(and(c.evisWhen, evisTiming), and(ge(comboPoints(), num(1)), lt(remainingTime(), seconds(3))))
	}
	c.builderTiming = swingTiming(k["mhGap"], k["preSwing"], k["preSwingEnergy"])
	c.builderTimingNotes = swingTimingNotes(k["mhGap"], k["preSwing"], k["preSwingEnergy"])

	if k["shankEnergy"] > 0 {
		c.shank = cast(shank, le(energy(), num(k["shankEnergy"])), fmt.Sprintf(
			"Shank on cooldown at %g energy or less, so the Energy it gives back fits; with Venom it also keeps the poisons' buff up.", k["shankEnergy"]))
	}

	if k["bfPrepull"] == 1 {
		c.prepull = []*proto.APLPrepullAction{prepull(bladeFlurry, 1)}
	}
	return c
}

// timedBuffNotes says what a timed buff's line waits for, from the same knobs as its
// condition.
func timedBuffNotes(name string, holdsForAr bool, snd float64) string {
	switch {
	case holdsForAr && snd > 0:
		return fmt.Sprintf("%s waits for Adrenaline Rush when the wait costs no use, and for a Slice and Dice with %g sec left.", name, snd)
	case holdsForAr:
		return name + " waits for Adrenaline Rush when the wait costs no use."
	case snd > 0:
		return fmt.Sprintf("%s waits for a Slice and Dice with %g sec left.", name, snd)
	}
	return name + " on cooldown."
}

// builderWhen is the condition for the filler builder: within afterSwing sec after a main
// hand swing, or once energy reaches pooledEnergy, and always in the last 6 sec. Both knobs at
// 0 means on every GCD it can afford. Under Forever an extra attack (Hack and Slash, Windfury
// Totem) swings at once and leaves the swing timer alone (standards 28, since 2026-10-30), so a
// proc gives the same free swing wherever in the swing the builder lands, and timing the builder
// after a swing only delays it. Classic restarts the swing on an extra attack, which is what the
// after swing timing was for.
func builderWhen(afterSwing, pooledEnergy float64) value {
	if afterSwing == 0 && pooledEnergy == 0 {
		return nil
	}
	var swing, pooled value
	if afterSwing > 0 {
		swing = gt(mainHandTimeToNext(), sub(mainHandSwingTime(), seconds(afterSwing)))
	}
	if pooledEnergy > 0 {
		pooled = ge(energy(), num(pooledEnergy))
	}
	return or(swing, pooled, lt(remainingTime(), seconds(6)))
}

// builderNotes says when the builder goes out, from the same knobs as builderWhen.
func builderNotes(name string, afterSwing, pooledEnergy float64) string {
	switch {
	case afterSwing > 0 && pooledEnergy > 0:
		return fmt.Sprintf("%s within %g sec after a main hand swing, or at %g energy, and in the last 6 sec.", name, afterSwing, pooledEnergy)
	case afterSwing > 0:
		return fmt.Sprintf("%s within %g sec after a main hand swing, and in the last 6 sec.", name, afterSwing)
	case pooledEnergy > 0:
		return fmt.Sprintf("%s at %g energy, and in the last 6 sec.", name, pooledEnergy)
	}
	return name + " whenever it is affordable."
}

// alignedWith is true when spell can go out now without giving up an overlap with the
// anchor: the anchor is up, it is never coming back, or waiting for it would cost the
// spell a use. Spells this gates wait for the anchor otherwise.
func alignedWith(spell *proto.ActionID, anchor *proto.ActionID) value {
	return or(
		auraIsActive(anchor),
		eq(spellUsesRemaining(anchor, buffDuration), num(0)),
		gt(spellUsesLostByDelay(spell, spellTimeToReady(anchor), buffDuration), num(0)),
	)
}
