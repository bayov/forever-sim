package dps

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/warlock"
)

func newWarlockSim(t *testing.T, talents string, options *proto.WarlockOptions) (*core.Simulation, *DpsWarlock) {
	player := &proto.Player{
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarlock,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Spec:          &proto.Player_Warlock{Warlock: &proto.Warlock{Options: options}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 120, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*DpsWarlock)
}

func castNow(t *testing.T, sim *core.Simulation, lock *DpsWarlock, spell *core.Spell) {
	lock.SetGCDTimer(sim, sim.CurrentTime)
	lock.Hardcast.Expires = sim.CurrentTime
	if !spell.Cast(sim, lock.CurrentTarget) {
		t.Fatalf("at %s: %s didn't cast", sim.CurrentTime, spell.ActionID)
	}
}

func at(sim *core.Simulation, seconds float64, fn func(sim *core.Simulation)) {
	sim.AddPendingAction(&core.PendingAction{NextActionAt: core.DurationFromSeconds(seconds), OnAction: fn})
}

func runSim(sim *core.Simulation) {
	for !sim.Step() {
	}
}

// TestWarlockBanesAndCurses checks that a bane and a curse share the target under Forever, and
// that a second bane takes the first one's place. Spell hit is maxed so nothing misses.
func TestWarlockBanesAndCurses(t *testing.T) {
	sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{})
	target := lock.CurrentTarget
	agony := lock.BaneOfAgony[len(lock.BaneOfAgony)-1]

	at(sim, 0.5, func(sim *core.Simulation) {
		lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		castNow(t, sim, lock, lock.CurseOfElements)
	})
	at(sim, 3, func(sim *core.Simulation) { castNow(t, sim, lock, agony) })
	at(sim, 6, func(sim *core.Simulation) {
		if !lock.CurseOfElementsAuras.Get(target).IsActive() || !agony.Dot(target).IsActive() {
			t.Errorf("Curse of the Elements up %v, Bane of Agony up %v, want both",
				lock.CurseOfElementsAuras.Get(target).IsActive(), agony.Dot(target).IsActive())
		}
		castNow(t, sim, lock, lock.BaneOfDoom)
	})
	at(sim, 9, func(sim *core.Simulation) {
		if agony.Dot(target).IsActive() || !lock.BaneOfDoom.Dot(target).IsActive() {
			t.Errorf("Bane of Agony up %v, Bane of Doom up %v, want only Doom",
				agony.Dot(target).IsActive(), lock.BaneOfDoom.Dot(target).IsActive())
		}
		if !lock.CurseOfElementsAuras.Get(target).IsActive() {
			t.Errorf("Bane of Doom took Curse of the Elements off")
		}
	})
	runSim(sim)
}

// TestWarlockDemonicPact checks the Imp sacrificed before the pull: its 15% Shadow damage stays
// with the Succubus out only with Demonic Pact, and goes with any demon out without it. When
// it stays it is up from the reset, before any pre-pull cast, not from the pull.
func TestWarlockDemonicPact(t *testing.T) {
	const withPact = "-0305003131221001351"
	const withoutPact = "-030500313122100135"
	for _, c := range []struct {
		talents string
		summon  proto.WarlockOptions_Summon
		want    bool
	}{
		{withPact, proto.WarlockOptions_Succubus, true},
		{withoutPact, proto.WarlockOptions_Succubus, false},
		{withoutPact, proto.WarlockOptions_NoSummon, true},
	} {
		sim, lock := newWarlockSim(t, c.talents, &proto.WarlockOptions{Summon: c.summon, SacrificedPet: proto.WarlockOptions_Imp})
		if upAtReset := lock.DemonicSacrificeAuras[lock.Imp].IsActive(); upAtReset != c.want {
			t.Errorf("%s with demon %s: Burning Shadow up before the pull %v, want %v", c.talents, c.summon, upAtReset, c.want)
		}
		var up bool
		at(sim, 1, func(sim *core.Simulation) {
			up = lock.DemonicSacrificeAuras[lock.Imp].IsActive()
		})
		runSim(sim)
		if up != c.want {
			t.Errorf("%s with demon %s: Burning Shadow up %v, want %v", c.talents, c.summon, up, c.want)
		}
	}
}

// TestWarlockSiphonLifeCrits checks that Siphon Life's ticks can crit under Forever, like the
// warlock's other damage over time spells (forever-bugs #303, fixed for the client after 70338).
func TestWarlockSiphonLifeCrits(t *testing.T) {
	sim, lock := newWarlockSim(t, "00000000000001", &proto.WarlockOptions{})
	siphonLife := lock.SiphonLife[len(lock.SiphonLife)-1]

	at(sim, 0.5, func(sim *core.Simulation) {
		lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		lock.AddStatDynamic(sim, stats.SpellCrit, 100*core.SpellCritRatingPerCritChance)
		castNow(t, sim, lock, siphonLife)
	})
	runSim(sim)

	metrics := siphonLife.SpellMetrics()[lock.CurrentTarget.UnitIndex]
	if metrics.CritTicks == 0 || metrics.Ticks != 0 {
		t.Errorf("Siphon Life at 100%% crit: %d crit ticks and %d plain ticks, want only crits", metrics.CritTicks, metrics.Ticks)
	}
}

// TestWarlockBaneOfAgonyKeepsItsSnapshot checks that under Forever Bane of Agony's ticks keep the
// spell power and damage multipliers of its cast, while Corruption's read them at each tick (user
// ruling 2026-12-22, from the user's logs, Nov 5 to Dec 13, against the 2026-11-02 notes' "now
// correctly dynamically updates its damage"). Shadow power and a Shadow damage multiplier gained
// mid-DoT leave the bane's next tick as it was and raise Corruption's.
func TestWarlockBaneOfAgonyKeepsItsSnapshot(t *testing.T) {
	sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{})
	target := lock.CurrentTarget
	agony := last(lock.BaneOfAgony)
	corruption := last(lock.Corruption)
	nextTick := func(spell *core.Spell) float64 {
		dot := spell.Dot(target)
		if !dot.IsActive() {
			t.Fatalf("at %s: %s is not up", sim.CurrentTime, spell.ActionID)
		}
		return dot.CalcSnapshotDamage(sim, target, spell.OutcomeExpectedMagicAlwaysHit).Damage
	}

	at(sim, 0.5, func(sim *core.Simulation) {
		lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		castNow(t, sim, lock, agony)
	})
	at(sim, 2, func(sim *core.Simulation) { castNow(t, sim, lock, corruption) })
	at(sim, 7, func(sim *core.Simulation) {
		agonyBefore, corruptionBefore := nextTick(agony), nextTick(corruption)
		lock.AddStatDynamic(sim, stats.ShadowPower, 1000)
		lock.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexShadow] *= 1.2
		agonyAfter, corruptionAfter := nextTick(agony), nextTick(corruption)
		if math.Abs(agonyAfter-agonyBefore) > 1e-9 {
			t.Errorf("Bane of Agony's next tick moved from %.2f to %.2f, want it kept", agonyBefore, agonyAfter)
		}
		if corruptionAfter < 1.2*corruptionBefore+100 {
			t.Errorf("Corruption's next tick went from %.2f to %.2f, want it to read the new spell power and multiplier", corruptionBefore, corruptionAfter)
		}
	})
	runSim(sim)
}

// TestWarlockBaneOfAgonyRampByTime checks that under Forever Bane of Agony's base steps by elapsed
// thirds of its 24 sec, not by tick number, so Wrack's added ticks leave the steps where they were
// (user ruling 2026-12-23, Forever's Warcraft Logs: a tick at 8 s still low and at 9 s mid, the
// second step at 16/17 s). Two Wracks run through the second to the eighteenth second, so the bane
// ticks every second there and its 4th tick comes at 7 s, its 8th at 11 s. A recast starts it over.
func TestWarlockBaneOfAgonyRampByTime(t *testing.T) {
	sim, lock := newWarlockSim(t, "00000000000000001", &proto.WarlockOptions{})
	target := lock.CurrentTarget
	agony := last(lock.BaneOfAgony)
	dot := agony.Dot(target)
	base := func() float64 {
		return dot.SnapshotBaseDamage - dot.BonusCoefficient*agony.GetBonusDamage(target)
	}

	first := 0.0
	at(sim, 0.5, func(sim *core.Simulation) {
		lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		castNow(t, sim, lock, agony)
	})
	at(sim, 2.6, func(sim *core.Simulation) { first = base() })
	at(sim, 6.6, func(sim *core.Simulation) { castNow(t, sim, lock, lock.Wrack) })
	at(sim, 12.7, func(sim *core.Simulation) { castNow(t, sim, lock, lock.Wrack) })
	for _, c := range []struct {
		seconds float64 // just after the tick at elapsed seconds - 0.6
		want    float64 // the base as a share of the first tick's
	}{{8.6, 1}, {9.6, 2}, {16.6, 2}, {17.6, 3}, {24.6, 3}} {
		at(sim, c.seconds, func(sim *core.Simulation) {
			if got := base() / first; math.Abs(got-c.want) > 1e-9 {
				t.Errorf("at %.1fs (tick %d): Bane of Agony's base is %.3f of its first tick's, want %.0f", c.seconds, dot.TickCount, got, c.want)
			}
		})
	}
	at(sim, 26, func(sim *core.Simulation) { castNow(t, sim, lock, agony) })
	at(sim, 28.1, func(sim *core.Simulation) {
		if got := base() / first; math.Abs(got-1) > 1e-9 {
			t.Errorf("after a recast: Bane of Agony's base is %.3f of its first tick's, want 1", got)
		}
	})
	runSim(sim)
}

// TestWarlockSiphonLifePartialResists checks that under Forever Siphon Life's ticks are partly
// resisted in tenths like the other damage over time spells, not resisted whole on the cast (user
// ruling 2026-12-22: 9 of its ticks on resisting mobs lost exactly 9 to 10%).
func TestWarlockSiphonLifePartialResists(t *testing.T) {
	sim, lock := newWarlockSim(t, "00000000000001", &proto.WarlockOptions{})
	siphonLife := last(lock.SiphonLife)
	if siphonLife.Flags.Matches(core.SpellFlagBinary) {
		t.Fatalf("Siphon Life is binary under Forever")
	}

	for i := range 4 {
		at(sim, 0.5+30*float64(i), func(sim *core.Simulation) {
			if i == 0 {
				lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
				lock.CurrentTarget.AddStatDynamic(sim, stats.ShadowResistance, 300)
			}
			castNow(t, sim, lock, siphonLife)
		})
	}
	runSim(sim)

	metrics := siphonLife.SpellMetrics()[lock.CurrentTarget.UnitIndex]
	if metrics.ResistedTicks+metrics.ResistedCritTicks == 0 {
		t.Errorf("Siphon Life on a target with 300 Shadow resistance: no tick of %d partly resisted", metrics.Ticks+metrics.CritTicks)
	}
}

// TestWarlockCurseOfRecklessnessLands checks that the warlock's own Curse of Recklessness goes on
// the target and stays for its 2 min (the Curse of Recklessness duty presets keep it up).
func TestWarlockCurseOfRecklessnessLands(t *testing.T) {
	sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{})
	target := lock.CurrentTarget

	at(sim, 0.5, func(sim *core.Simulation) {
		lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		castNow(t, sim, lock, lock.CurseOfRecklessness)
	})
	at(sim, 60, func(sim *core.Simulation) {
		if !lock.CurseOfRecklessnessAuras.Get(target).IsActive() {
			t.Errorf("Curse of Recklessness not up 59.5 sec after the cast")
		}
	})
	runSim(sim)
}

// TestWarlockShadowMastery checks Shadow Mastery at 5/5: 10% on Shadow Bolt's damage and on
// Corruption's ticks (2% a point since client 1.60.1.70425, 1% before).
func TestWarlockShadowMastery(t *testing.T) {
	_, without := newWarlockSim(t, "", &proto.WarlockOptions{})
	_, with := newWarlockSim(t, "0000000000000005", &proto.WarlockOptions{})
	last := func(spells []*core.Spell) *core.Spell { return spells[len(spells)-1] }

	if got := last(with.ShadowBolt).ImpactDamageMultiplierAdditive / last(without.ShadowBolt).ImpactDamageMultiplierAdditive; got < 1.0999 || got > 1.1001 {
		t.Errorf("Shadow Mastery 5/5 makes Shadow Bolt x%.3f, want x1.10", got)
	}
	if got := last(with.Corruption).PeriodicDamageMultiplierAdditive / last(without.Corruption).PeriodicDamageMultiplierAdditive; got < 1.0999 || got > 1.1001 {
		t.Errorf("Shadow Mastery 5/5 makes Corruption's ticks x%.3f, want x1.10", got)
	}
}

// TestWarlockPushbackProtection checks Intensity and Fel Concentration at 3/3: a 70% chance to
// ignore a hit's pushback on the spells in their client masks, Incinerate among Intensity's since
// push 114320 (Blizzard hotfixes of November 20, 2026).
func TestWarlockPushbackProtection(t *testing.T) {
	_, intensity := newWarlockSim(t, "--0000000030000001", &proto.WarlockOptions{})
	_, felConcentration := newWarlockSim(t, "00000003", &proto.WarlockOptions{})
	last := func(spells []*core.Spell) *core.Spell { return spells[len(spells)-1] }

	for _, c := range []struct {
		name  string
		spell *core.Spell
		want  float64
	}{
		{"Intensity: Shadow Bolt", last(intensity.ShadowBolt), 0.70},
		{"Intensity: Immolate", last(intensity.Immolate), 0.70},
		{"Intensity: Incinerate", last(intensity.Incinerate), 0.70},
		{"Fel Concentration: Drain Life", last(felConcentration.DrainLife), 0.70},
		{"Fel Concentration: Shadow Bolt", last(felConcentration.ShadowBolt), 0},
	} {
		if got := c.spell.PushbackReduction; got < c.want-1e-9 || got > c.want+1e-9 {
			t.Errorf("%s: pushback reduction %.2f, want %.2f", c.name, got, c.want)
		}
	}
}

// TestWarlockDemonCrit checks that a demon's melee and spell crit are its master's spell crit and
// nothing of its own, also after the warlock gains crit (the user's logs after the 2026-11-24
// hotfix: a Succubus's melee crit 10.28%, beside the same owners' Lash of Pain at 7.9%).
func TestWarlockDemonCrit(t *testing.T) {
	for _, summon := range []proto.WarlockOptions_Summon{proto.WarlockOptions_Succubus, proto.WarlockOptions_Imp, proto.WarlockOptions_Felhunter} {
		sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: summon})
		check := func(when string) {
			if got, want := lock.ActivePet.GetStat(stats.SpellCrit), lock.GetStat(stats.SpellCrit); got != want {
				t.Errorf("%s %s: spell crit %.3f, want the warlock's %.3f", summon, when, got, want)
			}
			if got, want := lock.ActivePet.GetStat(stats.MeleeCrit), lock.GetStat(stats.SpellCrit)/core.SpellCritRatingPerCritChance*core.CritRatingPerCritChance; math.Abs(got-want) > 1e-9 {
				t.Errorf("%s %s: melee crit %.3f, want the warlock's spell crit (%.3f)", summon, when, got, want)
			}
		}
		if lock.GetStat(stats.SpellCrit) <= 0 {
			t.Fatalf("the warlock has no spell crit to pass on")
		}
		check("at the pull")
		at(sim, 1, func(sim *core.Simulation) {
			lock.AddStatDynamic(sim, stats.SpellCrit, 5*core.SpellCritRatingPerCritChance)
			lock.AddStatDynamic(sim, stats.MeleeCrit, 5*core.CritRatingPerCritChance)
		})
		at(sim, 2, func(sim *core.Simulation) { check("after +5% spell and melee crit") })
		runSim(sim)
	}
}

// TestWarlockDemonStatInheritance checks Warlock Pet Scaling's shares (wowsims/forever's): 0.17
// attack power and 0.10 spell damage a point of the warlock's spell damage, its spell hit whole and
// 8/17 of it as melee hit, 2 health a point of its Stamina (the 2026-11-02 notes, was 7.5), 35% of
// its armor and MP5 from its Intellect (0.30 for the Imp, 0.10 for the others), also after the
// warlock gains stats. The Imp's mana is 576 + 5 a point of its Intellect, and no demon gets regen
// from its Spirit.
func TestWarlockDemonStatInheritance(t *testing.T) {
	near := func(a, b float64) bool { return a-b < 1e-6 && b-a < 1e-6 }
	for _, c := range []struct {
		summon       proto.WarlockOptions_Summon
		mp5PerOwnInt float64
	}{{proto.WarlockOptions_Succubus, 0.10}, {proto.WarlockOptions_Imp, 0.30}} {
		sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: c.summon})
		pet := lock.ActivePet
		before := pet.GetStats()
		owner := lock.GetStats()

		if got, want := pet.GetStat(stats.MP5), owner[stats.Intellect]*c.mp5PerOwnInt; !near(got, want) {
			t.Errorf("%s: MP5 %.2f, want %.2f", c.summon, got, want)
		}
		if got, want := pet.GetStat(stats.MeleeHit)/core.MeleeHitRatingPerHitChance, owner[stats.SpellHit]/core.SpellHitRatingPerHitChance*8/17; !near(got, want) {
			t.Errorf("%s: melee hit %.3f%%, want %.3f%%", c.summon, got, want)
		}
		if got := pet.ManaRegenPerSecondWhileNotCasting(); !near(got, pet.GetStat(stats.MP5)/5) {
			t.Errorf("%s: regen %.3f a second out of casting, want only its MP5's %.3f", c.summon, got, pet.GetStat(stats.MP5)/5)
		}
		if c.summon == proto.WarlockOptions_Imp {
			if got, want := pet.MaxMana(), 576+5*pet.GetStat(stats.Intellect); !near(got, want) {
				t.Errorf("Imp: mana %.1f, want %.1f", got, want)
			}
		}

		at(sim, 1, func(sim *core.Simulation) {
			lock.AddStatsDynamic(sim, stats.Stats{
				stats.ShadowPower: 100,
				stats.SpellHit:    2 * core.SpellHitRatingPerHitChance,
				stats.Stamina:     10,
				stats.Armor:       200,
			})
		})
		at(sim, 2, func(sim *core.Simulation) {
			after := pet.GetStats()
			for _, s := range []struct {
				name string
				stat stats.Stat
				want float64
			}{
				{"attack power", stats.AttackPower, 17},
				{"spell damage", stats.SpellDamage, 10},
				{"spell hit", stats.SpellHit, 2 * core.SpellHitRatingPerHitChance},
				{"melee hit", stats.MeleeHit, 2 * 8.0 / 17 * core.MeleeHitRatingPerHitChance},
				{"armor", stats.Armor, 70},
			} {
				if got := after[s.stat] - before[s.stat]; !near(got, s.want) {
					t.Errorf("%s: +100 Shadow power, +2%% hit, +200 armor: %s +%.3f, want +%.3f", c.summon, s.name, got, s.want)
				}
			}
			// The warlock's Stamina is worth 10 health to it, the demon's share 7.5 a point.
			if got, want := after[stats.Health]-before[stats.Health], 2*(lock.GetStat(stats.Stamina)-owner[stats.Stamina]); !near(got, want) {
				t.Errorf("%s: +10 Stamina: health +%.2f, want +%.2f", c.summon, got, want)
			}
		})
		runSim(sim)
	}
}

// TestWarlockDemonAttackPower checks a demon's own attack power and swing under Forever (user ruling
// 2026-12-23, our advanced combat logs and Forever's Warcraft Logs): the Succubus, Voidwalker and
// Felhunter sit on 283 at level 60 past the warlock's 0.17 share (236 to Dec 1, 283 from Dec 2), none
// from the Felhunter's Strength; hotfix push 114504's x1.2 (ExpectedStat 60.4529 to 72.5435) goes on
// the weapon alone, and the swing is the Dec 8 hotfix's 0.83 (the Succubi's hits from Dec 9).
func TestWarlockDemonAttackPower(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	for _, c := range []struct {
		summon   proto.WarlockOptions_Summon
		min, max float64
	}{
		{proto.WarlockOptions_Succubus, 0.698 * 72.5435 * 2 * (1 - 0.215), 0.698 * 72.5435 * 2 * (1 + 0.215)},
		{proto.WarlockOptions_Voidwalker, 0.494 * 72.5435 * 2 * (1 - 0.264), 0.494 * 72.5435 * 2 * (1 + 0.264)},
		{proto.WarlockOptions_Felhunter, 70 * 72.5435 / 60.4529, 97 * 72.5435 / 60.4529},
	} {
		summon := c.summon
		sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: summon})
		pet := lock.ActivePet
		owner := lock.GetStats()
		share := 0.17 * (owner[stats.SpellPower] + owner[stats.SpellDamage] + max(owner[stats.FirePower], owner[stats.ShadowPower]))
		if got := pet.GetStat(stats.AttackPower) - share; !near(got, 283) {
			t.Errorf("%s: own attack power %.2f, want 283", summon, got)
		}
		if got, want := pet.AutoAttacks.MHAuto().DamageMultiplier, 0.83; !near(got, want) {
			t.Errorf("%s: swing multiplier %.4f, want %.4f", summon, got, want)
		}
		if mh := pet.AutoAttacks.MH(); !near(mh.BaseDamageMin, c.min) || !near(mh.BaseDamageMax, c.max) {
			t.Errorf("%s: weapon %.2f to %.2f, want %.2f to %.2f", summon, mh.BaseDamageMin, mh.BaseDamageMax, c.min, c.max)
		}
		before := pet.GetStat(stats.AttackPower)
		at(sim, 1, func(sim *core.Simulation) { pet.AddStatDynamic(sim, stats.Strength, 50) })
		at(sim, 2, func(sim *core.Simulation) {
			if got := pet.GetStat(stats.AttackPower); !near(got, before) {
				t.Errorf("%s: +50 Strength moved attack power %.2f to %.2f", summon, before, got)
			}
		})
		runSim(sim)
	}
}

// TestWarlockDemonSchoolPowerInheritance checks that a demon's share of its master's spell damage is
// worked out from the master's totals, as wowsims/forever does (af11e5e9ff): it takes the larger of
// Fire and Shadow power, so +100 Shadow power with a Firestone's 21 Fire power up is worth 79, and a
// Shadow power buff that falls off leaves the demon as it was.
func TestWarlockDemonSchoolPowerInheritance(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	for _, c := range []struct {
		imbue proto.WarlockOptions_WeaponImbue
		gain  float64
	}{{proto.WarlockOptions_NoWeaponImbue, 100}, {proto.WarlockOptions_Firestone, 79}} {
		sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus, WeaponImbue: c.imbue})
		pet := lock.ActivePet
		before := pet.GetStats()

		at(sim, 1, func(sim *core.Simulation) { lock.AddStatDynamic(sim, stats.ShadowPower, 100) })
		at(sim, 2, func(sim *core.Simulation) {
			after := pet.GetStats()
			if got, want := after[stats.AttackPower]-before[stats.AttackPower], 0.17*c.gain; !near(got, want) {
				t.Errorf("%s: +100 Shadow power: attack power +%.3f, want +%.3f", c.imbue, got, want)
			}
			if got, want := after[stats.SpellDamage]-before[stats.SpellDamage], 0.10*c.gain; !near(got, want) {
				t.Errorf("%s: +100 Shadow power: spell damage +%.3f, want +%.3f", c.imbue, got, want)
			}
			lock.AddStatDynamic(sim, stats.ShadowPower, -100)
		})
		at(sim, 3, func(sim *core.Simulation) {
			after := pet.GetStats()
			for _, stat := range []stats.Stat{stats.AttackPower, stats.SpellDamage} {
				if !near(after[stat], before[stat]) {
					t.Errorf("%s: after the Shadow power falls off, stat %d is %.3f, want %.3f", c.imbue, stat, after[stat], before[stat])
				}
			}
		})
		runSim(sim)
	}
}

// TestWarlockPercentModsMultiply checks that the percent damage rows on a spell are each their own
// factor (wowsims/forever fef2bcaebd, #377): Aftermath 5/5 with Agonizing Flames 3/3 makes Immolate's
// hit 1.5 x 1.1 = 1.65 and its ticks 1.1, Improved Corruption 5/5 with Shadow Mastery 5/5 makes
// Corruption's ticks 1.1 x 1.1 = 1.21, and Cataclysm 3/3 is a 0.9 cost factor on Shadow Bolt.
func TestWarlockPercentModsMultiply(t *testing.T) {
	_, without := newWarlockSim(t, "", &proto.WarlockOptions{})
	_, destro := newWarlockSim(t, "--0000350003", &proto.WarlockOptions{})
	_, affli := newWarlockSim(t, "0050000000000005", &proto.WarlockOptions{})
	last := func(spells []*core.Spell) *core.Spell { return spells[len(spells)-1] }
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"Immolate's hit", last(destro.Immolate).ImpactDamageMultiplierAdditive / last(without.Immolate).ImpactDamageMultiplierAdditive, 1.65},
		{"Immolate's ticks", last(destro.Immolate).PeriodicDamageMultiplierAdditive / last(without.Immolate).PeriodicDamageMultiplierAdditive, 1.1},
		{"Corruption's ticks", last(affli.Corruption).PeriodicDamageMultiplierAdditive / last(without.Corruption).PeriodicDamageMultiplierAdditive, 1.21},
		{"Shadow Bolt's cost", last(destro.ShadowBolt).Cost.Factor / last(without.ShadowBolt).Cost.Factor, 0.9},
		{"Rain of Fire's hit", last(destro.RainOfFire).ImpactDamageMultiplierAdditive / last(without.RainOfFire).ImpactDamageMultiplierAdditive, 1.1},
	} {
		if !near(c.got, c.want) {
			t.Errorf("%s: x%.4f, want x%.4f", c.name, c.got, c.want)
		}
	}
}

// TestWarlockConflagrateMiss checks that a Conflagrate that misses leaves Immolate burning and one
// that lands consumes it (wowsims/forever conflagrate.go).
func TestWarlockConflagrateMiss(t *testing.T) {
	for _, lands := range []bool{false, true} {
		sim, lock := newWarlockSim(t, "--00000000001", &proto.WarlockOptions{})
		immolate := last(lock.Immolate)
		at(sim, 0.5, func(sim *core.Simulation) {
			lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
			castNow(t, sim, lock, immolate)
		})
		at(sim, 3, func(sim *core.Simulation) {
			if !immolate.Dot(lock.CurrentTarget).IsActive() {
				t.Fatalf("Immolate not up before Conflagrate (mana %.0f)", lock.CurrentMana())
			}
			if !lands {
				lock.AddStatDynamic(sim, stats.SpellHit, -300*core.SpellHitRatingPerHitChance)
			}
			// Not castNow: Immolate's cast is over, and moving its end to now would complete it again.
			lock.SetGCDTimer(sim, sim.CurrentTime)
			if !last(lock.Conflagrate).Cast(sim, lock.CurrentTarget) {
				t.Fatalf("Conflagrate didn't cast")
			}
		})
		at(sim, 4, func(sim *core.Simulation) {
			if up := immolate.Dot(lock.CurrentTarget).IsActive(); up == lands {
				t.Errorf("Conflagrate landing %v: Immolate up %v, want %v", lands, up, !lands)
			}
		})
		runSim(sim)
	}
}

// TestWarlockDecimation checks Decimation 2/2: Shadow Bolt and Searing Pain hit for 6% more as a
// factor on the hit at any target health (EV-0232), and only a Searing Pain that lands with the
// fight under 35% gives the Soul Fire buff (wowsims/forever 13b1bd31c5).
func TestWarlockDecimation(t *testing.T) {
	for _, c := range []struct{ under, lands bool }{{true, false}, {true, true}, {false, true}} {
		under, lands := c.under, c.lands
		player := &proto.Player{
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarlock,
			Level:         60,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: "-000000000002",
			Rotation:      &proto.APLRotation{},
			Spec:          &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.WarlockOptions{}}},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  &proto.Encounter{Duration: 60, ExecuteProportion_35: core.TernaryFloat64(under, 1, 0), Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		lock := sim.Raid.Parties[0].Players[0].(*DpsWarlock)

		at(sim, 0.5, func(sim *core.Simulation) {
			if got := last(lock.ShadowBolt).ImpactDamageMultiplierAdditive; math.Abs(got-1.06) > 1e-9 {
				t.Errorf("Shadow Bolt's hit, fight under 35%% %v: x%.4f, want x1.06", under, got)
			}
			lock.AddStatDynamic(sim, stats.SpellHit, core.TernaryFloat64(lands, 20, -300)*core.SpellHitRatingPerHitChance)
			castNow(t, sim, lock, last(lock.SearingPain))
		})
		at(sim, 3, func(sim *core.Simulation) {
			if up := lock.DecimationAura.IsActive(); up != (lands && under) {
				t.Errorf("Searing Pain landing %v under 35%% %v: Decimation up %v, want %v", lands, under, up, lands && under)
			}
		})
		runSim(sim)
	}
}

// TestWarlockSpellstone checks that Major Spellstone gives its 21 damage to Shadow spells only
// (1237165 effect 0: Misc 32 since client 1.60.1.70630, was 36, Fire | Shadow).
func TestWarlockSpellstone(t *testing.T) {
	_, without := newWarlockSim(t, "", &proto.WarlockOptions{})
	_, with := newWarlockSim(t, "", &proto.WarlockOptions{WeaponImbue: proto.WarlockOptions_Spellstone})
	for stat, want := range map[stats.Stat]float64{stats.FirePower: 0, stats.ShadowPower: 21} {
		if got := with.GetStat(stat) - without.GetStat(stat); got != want {
			t.Errorf("Major Spellstone: stat %d +%.0f, want +%.0f", stat, got, want)
		}
	}
}

func last(spells []*core.Spell) *core.Spell { return spells[len(spells)-1] }

// TestWarlockSummonSwap checks a summon cast mid-fight: the demon out stays, stunned for Summoning
// Disorientation's 6 sec from the start of the cast, until the 10 sec cast ends and the new demon
// replaces it (wowsims/forever summon.go, d7968fbd13).
func TestWarlockSummonSwap(t *testing.T) {
	sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus})
	summonImp := lock.GetSpell(core.ActionID{SpellID: 688})
	at(sim, 1, func(sim *core.Simulation) {
		castNow(t, sim, lock, summonImp)
	})
	check := func(when float64, wantPet *warlock.WarlockPet, wantStun bool) {
		at(sim, when, func(sim *core.Simulation) {
			if lock.ActivePet != wantPet || !wantPet.IsEnabled() {
				t.Errorf("at %.1f s: %s out (enabled %v), want %s", when, lock.ActivePet.Name, lock.ActivePet.IsEnabled(), wantPet.Name)
			}
			if stunned := lock.Succubus.SummonStunAura.IsActive(); stunned != wantStun {
				t.Errorf("at %.1f s: Succubus stunned %v, want %v", when, stunned, wantStun)
			}
		})
	}
	check(3, lock.Succubus, true)
	check(8, lock.Succubus, false)
	check(12, lock.Imp, false)
	at(sim, 12, func(sim *core.Simulation) {
		if lock.Succubus.IsEnabled() {
			t.Errorf("Succubus still out after the Imp's summon")
		}
	})
	runSim(sim)
}

// TestWarlockSummonCostFactors checks that Master Summoner's 20% a point and Fel Domination's 50%
// multiply on a summon's cost (wowsims/forever fef2bcaebd): 0.6 x 0.5 at 2/2.
func TestWarlockSummonCostFactors(t *testing.T) {
	sim, lock := newWarlockSim(t, "-0000000000201", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp})
	summon := lock.GetSpell(core.ActionID{SpellID: 712})
	if got := summon.Cost.Factor; math.Abs(got-0.6) > 1e-9 {
		t.Errorf("Master Summoner 2/2: cost x%.4f, want x0.6", got)
	}
	lock.GetAura("Fel Domination").Activate(sim)
	if got := summon.Cost.Factor; math.Abs(got-0.3) > 1e-9 {
		t.Errorf("Master Summoner 2/2 and Fel Domination: cost x%.4f, want x0.3", got)
	}
}

// TestWarlockDemonicBrandAlwaysHits checks that Demonic Brand's damage never misses: both rows
// (1293697, 1293698) carry ATTR_EX_3_ALWAYS_HIT.
func TestWarlockDemonicBrandAlwaysHits(t *testing.T) {
	sim, lock := newWarlockSim(t, "-00000000000003", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp})
	brand := lock.Imp.GetSpell(core.ActionID{SpellID: 1293695})
	target := lock.CurrentTarget
	at(sim, 1, func(sim *core.Simulation) {
		lock.Imp.AddStatDynamic(sim, stats.SpellHit, -300*core.SpellHitRatingPerHitChance)
		for range 100 {
			brand.Cast(sim, target)
		}
		if m := brand.SpellMetrics()[target.UnitIndex]; m.Misses != 0 || m.Hits+m.Crits != 100 {
			t.Errorf("Demonic Brand at -300%% hit: %d misses, %d hits and %d crits in 100", m.Misses, m.Hits, m.Crits)
		}
	})
	runSim(sim)
}

// TestWarlockImpFireboltTravel checks that the Imp's Firebolt flies at its rows' Speed 16 from the
// warlock's distance, up to its 30 yd range, and has no cooldown (wowsims/forever a21497c37b).
func TestWarlockImpFireboltTravel(t *testing.T) {
	_, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp})
	firebolt := lock.Imp.GetSpell(core.ActionID{SpellID: 11763})
	if firebolt.MissileSpeed != 16 || firebolt.CD.Timer != nil {
		t.Errorf("Firebolt: speed %.0f, cooldown %v, want 16 and none", firebolt.MissileSpeed, firebolt.CD.Timer != nil)
	}
	if got, want := lock.Imp.StartDistanceFromTarget, min(lock.StartDistanceFromTarget, 30); got != want {
		t.Errorf("Imp's distance %.0f, want %.0f", got, want)
	}
}

// TestWarlockRainOfFireJudgementOfWisdom checks that a Rain of Fire cast pays Judgement of Wisdom
// (half the time, once for the debuffed enemy) and that its waves pay none (EV-0116).
func TestWarlockRainOfFireJudgementOfWisdom(t *testing.T) {
	player := &proto.Player{
		Race:      proto.Race_RaceOrc,
		Class:     proto.Class_ClassWarlock,
		Level:     60,
		Equipment: &proto.EquipmentSpec{},
		Rotation:  &proto.APLRotation{},
		Spec:      &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.WarlockOptions{}}},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{JudgementOfWisdom: true}),
		Encounter:  &proto.Encounter{Duration: 4000, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	lock := sim.Raid.Parties[0].Players[0].(*DpsWarlock)
	rof := last(lock.RainOfFire)
	rof.Cost.Multiplier = 0

	const casts = 400
	for i := range casts {
		at(sim, float64(i)*9+1, func(sim *core.Simulation) { castNow(t, sim, lock, rof) })
	}
	at(sim, casts*9+1, func(sim *core.Simulation) {})
	for sim.CurrentTime < core.DurationFromSeconds(casts*9) && !sim.Step() {
	}
	if lock.JowManaMetrics == nil {
		t.Fatal("Rain of Fire never paid Judgement of Wisdom")
	}
	if paid := float64(lock.JowManaMetrics.Events) / casts; paid < 0.4 || paid > 0.6 {
		t.Errorf("Judgement of Wisdom paid %.2f times a cast, want about 0.5 (the cast's roll, no waves)", paid)
	}
}

// TestWarlockLifeTapImprovedOnlyMana checks that Improved Life Tap 2/2 raises only the mana Life Tap
// gives (client 1.60.1.71427 and hotfix push 114858): rank 6 at 60 takes 424 health plus Spirit
// and gives 20% more mana than that.
func TestWarlockLifeTapImprovedOnlyMana(t *testing.T) {
	sim, lock := newWarlockSim(t, "2", &proto.WarlockOptions{})
	lifeTap := last(lock.LifeTap)
	want := 424 + lock.GetStat(stats.Spirit)

	sim.Encounter.TargetUnits[0].CurrentTarget = &lock.Unit // so the tap costs health
	lock.SpendMana(sim, lock.CurrentMana(), lock.NewManaMetrics(core.ActionID{OtherID: 1}))
	health, mana := lock.CurrentHealth(), lock.CurrentMana()
	castNow(t, sim, lock, lifeTap)
	if got := health - lock.CurrentHealth(); math.Abs(got-want) > 1e-6 {
		t.Errorf("Life Tap took %.1f health, want %.1f", got, want)
	}
	if got := lock.CurrentMana() - mana; math.Abs(got-want*1.2) > 1e-6 {
		t.Errorf("Life Tap gave %.1f mana, want %.1f", got, want*1.2)
	}
}

// TestWarlockDemonsFollowOwnerHaste checks that under Forever a demon casts at the warlock's cast
// speed and swings at its melee speed, as they stand when it comes out and as they change after
// (user ruling 2026-12-27; Forever's Warcraft Logs: the Imp's Firebolt casts x0.91 under the owner's
// Berserking, and Minor Haste on the owner speeds the demons' casts and swings by 1%).
func TestWarlockDemonsFollowOwnerHaste(t *testing.T) {
	// Major Spellstone hastes the warlock's casts before the pull.
	sim, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: proto.WarlockOptions_Imp, WeaponImbue: proto.WarlockOptions_Spellstone})
	firebolt := lock.Imp.GetSpell(core.ActionID{SpellID: 11763})
	base := firebolt.DefaultCast.CastTime
	ownerSpeed := lock.PseudoStats.CastSpeedMultiplier
	if ownerSpeed <= 1 {
		t.Fatalf("the warlock's cast speed is x%.3f with Major Spellstone, want above 1", ownerSpeed)
	}
	castTime := func() float64 { return firebolt.CastTime().Seconds() }
	if got, want := castTime(), base.Seconds()/ownerSpeed; math.Abs(got-want) > 1e-6 {
		t.Errorf("Firebolt casts in %.4f s at the warlock's x%.3f, want %.4f", got, ownerSpeed, want)
	}
	lock.MultiplyCastSpeed(1.1)
	if got, want := castTime(), base.Seconds()/ownerSpeed/1.1; math.Abs(got-want) > 1e-6 {
		t.Errorf("Firebolt casts in %.4f s with the warlock's cast speed up 10%%, want %.4f", got, want)
	}
	lock.MultiplyCastSpeed(1 / 1.1)
	if got, want := castTime(), base.Seconds()/ownerSpeed; math.Abs(got-want) > 1e-6 {
		t.Errorf("Firebolt casts in %.4f s after the 10%% ran out, want %.4f", got, want)
	}

	// The Succubus swings at the warlock's melee speed, and the Imp keeps none of it once dismissed.
	swing := lock.Succubus.SwingSpeed()
	lock.Imp.Disable(sim, false)
	lock.Succubus.Enable(sim, lock.Succubus)
	if lock.Imp.PseudoStats.CastSpeedMultiplier != 1 {
		t.Errorf("the dismissed Imp keeps cast speed x%.4f, want x1", lock.Imp.PseudoStats.CastSpeedMultiplier)
	}
	lock.MultiplyAttackSpeed(sim, 1.01)
	if got, want := lock.Succubus.SwingSpeed(), swing*lock.SwingSpeed(); math.Abs(got-want) > 1e-9 {
		t.Errorf("the Succubus swings at x%.4f with the warlock's melee speed up 1%%, want x%.4f", got, want)
	}
	if got, want := lock.Succubus.PseudoStats.CastSpeedMultiplier, lock.PseudoStats.CastSpeedMultiplier; math.Abs(got-want) > 1e-9 {
		t.Errorf("the Succubus casts at x%.4f, want the warlock's x%.4f", got, want)
	}
}

// Improved Sayaad raises only Lash of Pain's base damage, 50 at rank 6, 10% a point, and nothing of
// what spell power adds (user ruling 2027-01-01, Forever's Warcraft Logs, 21 warlocks).
func TestWarlockImprovedSayaadRaisesOnlyTheBase(t *testing.T) {
	// The Demonology build has Improved Sayaad 3/3; the same build with 0 is read off the first.
	damage := func(points int32, spellPower float64) float64 {
		sim, lock := newWarlockSim(t, TalentsDemonology, &proto.WarlockOptions{Summon: proto.WarlockOptions_Succubus})
		lash := lock.ActivePet.GetSpell(core.ActionID{SpellID: 11780})
		if lash == nil {
			t.Fatal("no Lash of Pain")
		}
		if got := lock.Talents.ImprovedSayaad; got != 3 {
			t.Fatalf("Improved Sayaad %d in the Demonology build, want 3", got)
		}
		if got := lash.BaseDamageMultiplierAdditive; math.Abs(got-1.3) > 1e-9 {
			t.Errorf("Lash of Pain's base multiplier %.2f at 3/3, want 1.3", got)
		}
		lash.BaseDamageMultiplierAdditive = 1 + 0.1*float64(points)
		lash.Unit.AddStatDynamic(sim, stats.SpellDamage, spellPower)
		return lash.CalcDamage(sim, lock.CurrentTarget, 50, lash.OutcomeAlwaysHit).Damage
	}
	for _, spellPower := range []float64{0, 500} {
		got := damage(3, spellPower) - damage(0, spellPower)
		if want := damage(3, 0) - damage(0, 0); math.Abs(got-want) > 1e-6 || got <= 0 {
			t.Errorf("3 points add %.2f to Lash of Pain at +%.0f spell damage, want %.2f at any", got, spellPower, want)
		}
	}
}

// A demon's spells lose no crit to a level 63 target, where the warlock's own lose 2.1 points, and its
// swings have 5% crit of their own and take the whole 4.8 (user ruling 2027-01-02, Forever's Warcraft
// Logs: -0.1 points [-1.4, +1.4] for the demons' spells against 2.4 for their owners', and the swings
// -0.1 [-0.9, +0.7] off the warlock's crit).
func TestWarlockDemonCritAgainstABoss(t *testing.T) {
	for _, c := range []struct {
		summon proto.WarlockOptions_Summon
		spell  int32
		melee  bool
	}{
		{proto.WarlockOptions_Succubus, 11780, true},
		{proto.WarlockOptions_Felhunter, 0, true},
		{proto.WarlockOptions_Voidwalker, 0, true},
		{proto.WarlockOptions_Imp, 11763, false},
	} {
		_, lock := newWarlockSim(t, "", &proto.WarlockOptions{Summon: c.summon})
		boss, demon := lock.CurrentTarget, lock.ActivePet
		owner := lock.GetStat(stats.SpellCrit) / (100 * core.SpellCritRatingPerCritChance)
		if c.spell != 0 {
			spell := demon.GetSpell(core.ActionID{SpellID: c.spell})
			if spell == nil {
				t.Fatalf("%s has no spell %d", c.summon, c.spell)
			}
			if got := spell.SpellCritChance(boss); math.Abs(got-owner) > 1e-9 {
				t.Errorf("%s's spell crits %.4f, want the warlock's whole %.4f", c.summon, got, owner)
			}
		}
		bolt := last(lock.ShadowBolt)
		if got, want := bolt.SpellCritChance(boss), owner+bolt.BonusCritRating/(100*core.SpellCritRatingPerCritChance)-0.021; math.Abs(got-want) > 1e-9 {
			t.Errorf("Shadow Bolt crits %.4f, want %.4f", got, want)
		}
		if c.melee {
			table := demon.AttackTables[boss.UnitIndex][proto.CastType_CastTypeMainHand]
			if got := demon.AutoAttacks.MHAuto().PhysicalCritChance(table); math.Abs(got-(owner+0.05-0.048)) > 1e-9 {
				t.Errorf("%s's swing crits %.4f, want %.4f", c.summon, got, owner+0.05-0.048)
			}
		}
	}
}

// The heals of Siphon Life and Drain Life are what they drain times core.LevelPayoutShare, 0.9164 on a
// level 63 target (user ruling 2027-01-02, Forever's Warcraft Logs).
func TestWarlockLeechHealsLoseByLevel(t *testing.T) {
	sim, lock := newWarlockSim(t, "00000000000001", &proto.WarlockOptions{})
	target := lock.CurrentTarget
	siphonLife, drainLife, deathCoil := last(lock.SiphonLife), last(lock.DrainLife), last(lock.DeathCoil)
	at(sim, 0.5, func(sim *core.Simulation) {
		lock.AddStatDynamic(sim, stats.SpellHit, 20*core.SpellHitRatingPerHitChance)
		lock.AddStatDynamic(sim, stats.Health, 100000)
		castNow(t, sim, lock, siphonLife)
	})
	at(sim, 2, func(sim *core.Simulation) { castNow(t, sim, lock, deathCoil) })
	at(sim, 35, func(sim *core.Simulation) { castNow(t, sim, lock, drainLife) })
	runSim(sim)

	healed := func(spell *core.Spell, tag int32) float64 {
		if tag == 0 {
			total := 0.0
			for _, m := range lock.Metrics.ToProto().Resources {
				if m.Type == proto.ResourceType_ResourceTypeHealth && m.Id.GetSpellId() == spell.SpellID {
					total += m.Gain
				}
			}
			return total
		}
		return lock.GetSpell(spell.ActionID.WithTag(tag)).SpellMetrics()[lock.UnitIndex].TotalHealing
	}
	for _, c := range []struct {
		name  string
		spell *core.Spell
		tag   int32
	}{{"Siphon Life", siphonLife, 0}, {"Drain Life", drainLife, 1}, {"Death Coil", deathCoil, 1}} {
		dealt := c.spell.SpellMetrics()[target.UnitIndex].TotalDamage
		// Each heal is booked in whole points.
		if got, want := healed(c.spell, c.tag), dealt*4365/4763; dealt == 0 || math.Abs(got-want) > 10 {
			t.Errorf("%s dealt %.0f and healed %.1f, want %.1f", c.name, dealt, got, want)
		}
	}
}
