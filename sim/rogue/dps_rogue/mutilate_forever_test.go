package dpsrogue

import (
	"math"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

// The Mutilate preset's talents (tools/dps_report/req/rogue__mutilate.json).
const mutilatePresetTalents = "00530320251451031-320303-005"

func newMutilateRogueSim(t *testing.T, seconds float64) (*core.Simulation, *DpsRogue) {
	return newMutilateRogueSimWith(t, seconds, 18816) // Perdition's Blade, a dagger
}

func newMutilateRogueSimWith(t *testing.T, seconds float64, offHandID int32) (*core.Simulation, *DpsRogue) {
	return newMutilateRogueSimTalents(t, seconds, offHandID, mutilatePresetTalents)
}

func newMutilateRogueSimTalents(t *testing.T, seconds float64, offHandID int32, talents string) (*core.Simulation, *DpsRogue) {
	return newMutilateRogueSimRaid(t, seconds, offHandID, talents, &proto.Debuffs{}, 1)
}

// numRogues of the same rogue in a party, given the debuffs; it returns the first.
func newMutilateRogueSimRaid(t *testing.T, seconds float64, offHandID int32, talents string, debuffs *proto.Debuffs, numRogues int) (*core.Simulation, *DpsRogue) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotOffHand+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 18805} // Core Hound Tooth, a dagger
	items[proto.ItemSlot_ItemSlotOffHand] = &proto.ItemSpec{Id: offHandID}
	raid := core.SinglePlayerRaidProto(nil, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs)
	raid.Parties[0].Players = nil
	for range numRogues {
		raid.Parties[0].Players = append(raid.Parties[0].Players, &proto.Player{
			Race:          proto.Race_RaceHuman,
			Class:         proto.Class_ClassRogue,
			Level:         60,
			TalentsString: talents,
			Equipment:     &proto.EquipmentSpec{Items: items},
			Rotation:      &proto.APLRotation{},
			Spec:          DefaultRogue,
		})
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: seconds, Targets: []*proto.Target{{Level: 63, MobType: proto.MobType_MobTypeHumanoid}}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	rogue := sim.Raid.Parties[0].Players[0].(*DpsRogue)
	if rogue.Mutilate == nil || rogue.Talents.SealFate == 0 {
		t.Fatal("the preset's talents give no Mutilate or no Seal Fate")
	}
	return sim, rogue
}

// "Mutilate will trigger this exactly once if either or both hands generates a critical
// strike" (World of Warcraft: Forever class deep dive, Rogue). With both halves always
// critting, Seal Fate's chance per Mutilate is its own chance, not 1-(1-p)².
func TestForeverSealFateOncePerMutilate(t *testing.T) {
	const casts = 3000
	// Seal Fate 1/3 (33%), the preset's talents otherwise.
	sim, rogue := newMutilateRogueSimTalents(t, casts+10, 18816, "00530320251451011-320303-005")
	rogue.AddStatDynamic(sim, stats.MeleeCrit, 200*core.CritRatingPerCritChance)
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	target := rogue.CurrentTarget

	extra, landed := 0, 0
	for i := 0; i < casts; i++ {
		sim.AddPendingAction(&core.PendingAction{
			NextActionAt: core.DurationFromSeconds(float64(i) + 1),
			OnAction: func(sim *core.Simulation) {
				rogue.SpendComboPoints(sim, rogue.Mutilate)
				rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
				rogue.SetGCDTimer(sim, sim.CurrentTime)
				before := rogue.ComboPoints()
				if !rogue.Mutilate.Cast(sim, target) {
					t.Fatalf("Mutilate didn't cast at %s", sim.CurrentTime)
				}
				if gained := rogue.ComboPoints() - before; gained >= 2 {
					landed++
					extra += int(gained) - 2
				}
			},
		})
	}
	for !sim.Step() {
	}

	p := []float64{0, 0.33, 0.66, 1}[rogue.Talents.SealFate]
	rate := float64(extra) / float64(landed)
	// 3000 Bernoulli trials: the standard error is under 0.01.
	if math.Abs(rate-p) > 0.03 {
		t.Errorf("Seal Fate gave %.3f extra combo points a Mutilate, want %.2f (twice-rolled would be %.3f)", rate, p, 1-(1-p)*(1-p))
	}
}

// Cold Blood covers both halves of a Mutilate and is spent once by it.
func TestForeverColdBloodBothMutilateHalves(t *testing.T) {
	sim, rogue := newMutilateRogueSim(t, 60)
	if rogue.ColdBlood == nil {
		t.Skip("the preset's talents have no Cold Blood")
	}
	target := rogue.CurrentTarget
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	if !rogue.ColdBlood.Cast(sim, target) {
		t.Fatal("Cold Blood didn't cast")
	}
	coldBlood := rogue.GetAura("Cold Blood")
	oh := rogue.GetSpell(rogue.Mutilate.ActionID.WithTag(2))
	ohCrits := oh.SpellMetrics()[target.UnitIndex].Crits
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if !rogue.Mutilate.Cast(sim, target) {
		t.Fatal("Mutilate didn't cast")
	}
	if coldBlood.IsActive() {
		t.Error("Cold Blood still up after Mutilate")
	}
	if got := oh.SpellMetrics()[target.UnitIndex].Crits - ohCrits; got != 1 {
		t.Errorf("Mutilate's off hand half under Cold Blood: %d crits, want 1", got)
	}
}

// Cold Blood stays up when its strike is dodged or parried and is spent by the next one that lands
// (user ruling 2026-12-23, Forever's Warcraft Logs: 5 dodged or parried Mutilates and 2 Eviscerates
// kept it).
func TestForeverColdBloodKeptOnDodge(t *testing.T) {
	sim, rogue := newMutilateRogueSim(t, 60)
	if rogue.ColdBlood == nil {
		t.Skip("the preset's talents have no Cold Blood")
	}
	target := rogue.CurrentTarget
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	if !rogue.ColdBlood.Cast(sim, target) {
		t.Fatal("Cold Blood didn't cast")
	}
	coldBlood := rogue.GetAura("Cold Blood")
	tables := rogue.AttackTables[target.UnitIndex]
	mhDodge, ohDodge := tables[proto.CastType_CastTypeMainHand].BaseDodgeChance, tables[proto.CastType_CastTypeOffHand].BaseDodgeChance
	tables[proto.CastType_CastTypeMainHand].BaseDodgeChance, tables[proto.CastType_CastTypeOffHand].BaseDodgeChance = 1, 1
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if !rogue.Mutilate.Cast(sim, target) {
		t.Fatal("Mutilate didn't cast")
	}
	if m := rogue.Mutilate.SpellMetrics()[target.UnitIndex]; m.Dodges != 1 {
		t.Fatalf("the Mutilate wasn't dodged (%d dodges)", m.Dodges)
	}
	if !coldBlood.IsActive() {
		t.Error("a dodged Mutilate spent Cold Blood")
	}

	tables[proto.CastType_CastTypeMainHand].BaseDodgeChance, tables[proto.CastType_CastTypeOffHand].BaseDodgeChance = mhDodge, ohDodge
	rogue.AddStatDynamic(sim, stats.Expertise, 20*core.ExpertiseRatingPerExpertiseChance)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if !rogue.Mutilate.Cast(sim, target) {
		t.Fatal("the second Mutilate didn't cast")
	}
	if coldBlood.IsActive() {
		t.Error("Cold Blood still up after a Mutilate that landed")
	}
}

// Mutilate's +50% counts any poison on the target, from anyone, under Forever (user ruling
// 2026-12-23, Forever's Warcraft Logs: a hunter's Serpent Sting alone made 123 of the rogue's
// Mutilates hit poisoned, another rogue's poison 7): the given Serpent Sting (Debuffs.serpent_sting)
// the given Scorpid Sting (Debuffs.scorpid_sting, user ruling 2026-12-23) and another unit's poison
// debuff count.
func TestForeverMutilateAnyPoison(t *testing.T) {
	// A main hand half's damage on the first Mutilate of a fresh sim, with no crit, armor or weapon
	// damage range.
	firstHit := func(debuffs *proto.Debuffs, otherPoison bool) float64 {
		sim, rogue := newMutilateRogueSimRaid(t, 60, 18816, mutilatePresetTalents, debuffs, 2)
		target := rogue.CurrentTarget
		target.AddStatsDynamic(sim, stats.Stats{stats.Armor: -target.GetStat(stats.Armor)})
		rogue.Mutilate.BonusCritRating -= 1000 * core.CritRatingPerCritChance
		rogue.PseudoStats.InFrontOfTarget = false
		rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
		rogue.AddStatDynamic(sim, stats.Expertise, 20*core.ExpertiseRatingPerExpertiseChance)
		mh := rogue.AutoAttacks.MH()
		mh.BaseDamageMin, mh.BaseDamageMax = 100, 100
		if otherPoison {
			// The other rogue's Deadly Poison, its dot tagged a poison (core.PoisonDebuffTag).
			other := sim.Raid.Parties[0].Players[1].(*DpsRogue)
			othersPoisonUp := func() bool {
				for _, aura := range target.GetAurasWithTag(core.PoisonDebuffTag) {
					if aura.IsActive() && aura.Owner == &other.Unit {
						return true
					}
				}
				return false
			}
			for i := 0; i < 20 && !othersPoisonUp(); i++ { // it can be resisted
				other.DeadlyPoison.Cast(sim, target)
			}
			if !othersPoisonUp() {
				t.Fatal("the other rogue's Deadly Poison isn't on the target")
			}
		}
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		if !rogue.Mutilate.Cast(sim, target) {
			t.Fatal("Mutilate didn't cast")
		}
		return rogue.Mutilate.SpellMetrics()[target.UnitIndex].TotalDamage
	}
	clean := firstHit(&proto.Debuffs{}, false)
	for _, c := range []struct {
		name    string
		debuffs *proto.Debuffs
		other   bool
		want    float64
	}{
		{"a hunter's Serpent Sting (given)", &proto.Debuffs{SerpentSting: true}, false, 1.5},
		{"another unit's poison", &proto.Debuffs{}, true, 1.5},
		{"the given Scorpid Sting", &proto.Debuffs{ScorpidSting: true}, false, 1.5},
	} {
		// The game rounds each hit, so the ratio is off by up to 0.5 of a ~300 damage hit.
		if got := firstHit(c.debuffs, c.other) / clean; math.Abs(got-c.want) > 0.005 {
			t.Errorf("Mutilate under %s: %.4f of a clean hit, want %.2f", c.name, got, c.want)
		}
	}
}

// Mutilate needs a dagger in both hands: the client asks for one on the cast and both
// halves (SpellEquippedItems 1310705 to 1310707), and the class deep dive says "both must
// be daggers".
func TestForeverMutilateNeedsOffHandDagger(t *testing.T) {
	sim, rogue := newMutilateRogueSimWith(t, 60, 18832) // Brutality Blade, a sword
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if rogue.Mutilate.CanCast(sim, rogue.CurrentTarget) {
		t.Error("Mutilate can be cast with a sword in the off hand")
	}
}
