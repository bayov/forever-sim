package dpsrogue

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// The rogue lines of Blizzard's November 2 development notes and client 1.60.1.70753
// (orchestration/round_70753/rogue.md).

// Poised: the rogue opens the fight at full Energy, so the first ability costs 10 less, and the
// buff is gone after it.
func TestForeverPoisedFirstAbility(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1) // Brutality Blade, Core Hound Tooth
	target := rogue.CurrentTarget
	if !rogue.PoisedAura.IsActive() {
		t.Fatal("Poised isn't up at the pull")
	}
	for i, want := range []float64{35, 45} {
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		if got := rogue.SinisterStrike.Cost.GetCurrentCost(); got != want {
			t.Errorf("Sinister Strike %d costs %.0f, want %.0f", i+1, got, want)
		}
		rogue.SinisterStrike.Cast(sim, target)
	}
	if rogue.PoisedAura.IsActive() {
		t.Error("Poised is still up after a Sinister Strike")
	}
}

// Poised comes back at the pull when a prepull ability spent it and the Energy filled up again,
// and stays off when the Energy didn't.
func TestForeverPoisedAtThePull(t *testing.T) {
	for _, refill := range []bool{true, false} {
		sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
		rogue.PoisedAura.Deactivate(sim)
		rogue.SpendEnergy(sim, 40, rogue.EnergyRefundMetrics)
		if refill {
			rogue.AddEnergy(sim, 40, rogue.EnergyRefundMetrics)
		}
		for sim.CurrentTime <= 0 {
			sim.Step()
		}
		if rogue.PoisedAura.IsActive() != refill {
			t.Errorf("full Energy at the pull %v: Poised up %v", refill, rogue.PoisedAura.IsActive())
		}
	}
}

// Shank (server hotfix push 113483, 1329549 at level 60): 5 Energy, gives back 25, 10 sec cooldown,
// always hits (no miss, dodge or parry). Since the November 19 hotfix (push 114268) it procs poisons and
// weapon effects.
func TestForeverShank(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
	if rogue.Shank == nil {
		t.Fatal("no Shank at level 60")
	}
	if rogue.Shank.SpellID != 1329549 {
		t.Errorf("Shank's spell ID is %d, want 1329549", rogue.Shank.SpellID)
	}
	if rogue.Shank.Flags.Matches(core.SpellFlagSuppressWeaponProcs | core.SpellFlagSuppressEquipProcs) {
		t.Error("Shank still suppresses weapon or equip procs (cleared by hotfix push 114268)")
	}
	target := rogue.CurrentTarget
	rogue.PoisedAura.Deactivate(sim)
	rogue.AddStatDynamic(sim, stats.MeleeHit, -20*core.MeleeHitRatingPerHitChance)
	for i := 0; i < 300; i++ {
		rogue.SpendEnergy(sim, rogue.CurrentEnergy(), rogue.EnergyRefundMetrics)
		rogue.AddEnergy(sim, 50, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.Shank.CD.Reset()
		if !rogue.Shank.Cast(sim, target) {
			t.Fatal("Shank didn't cast")
		}
		if math.Abs(rogue.CurrentEnergy()-70) > 1e-6 {
			t.Fatalf("Energy after a Shank is %.1f, want 70", rogue.CurrentEnergy())
		}
	}
	if m := rogue.Shank.SpellMetrics()[target.UnitIndex]; m.Dodges+m.Parries != 0 {
		t.Errorf("Shank was dodged or parried %d times", m.Dodges+m.Parries)
	}
	if misses := rogue.Shank.SpellMetrics()[target.UnitIndex].Misses; misses != 0 {
		t.Errorf("Shank missed %d times", misses)
	}
	if got := rogue.Shank.CD.Duration; got != 10*time.Second {
		t.Errorf("Shank's cooldown is %s, want 10s", got)
	}
}

// Shank strikes for 50% of the off hand's weapon damage at the weapon's own speed, not normalized
// (user ruling 2026-12-23, Forever's Warcraft Logs: a 1.3 speed dagger's Shanks read an implied speed
// of 1.31, a 1.8 sword's 1.79). The off hand here is a 3.0 speed weapon of 100 damage.
func TestForeverShankWeaponSpeed(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "", 18832, 18805, 1)
	target := rogue.CurrentTarget
	target.AddStatsDynamic(sim, stats.Stats{stats.Armor: -target.GetStat(stats.Armor)})
	rogue.Shank.BonusCritRating -= 1000 * core.CritRatingPerCritChance
	rogue.PseudoStats.InFrontOfTarget = false
	oh := rogue.AutoAttacks.OH()
	oh.BaseDamageMin, oh.BaseDamageMax, oh.SwingSpeed = 100, 100, 3.0
	ap := rogue.Shank.MeleeAttackPower(target)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if !rogue.Shank.Cast(sim, target) {
		t.Fatal("Shank didn't cast")
	}
	// The attacker multiplier holds the spell's own: 50%, the off hand's Dual Wield Specialization.
	got := rogue.Shank.SpellMetrics()[target.UnitIndex].TotalDamage /
		rogue.Shank.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeOffHand], false)
	want := 0.5 * (100 + 3.0*ap/oh.AttackPowerPerDPS) // the off hand's halving
	if math.Abs(got-want) > 1 {                       // the hit is rounded
		t.Errorf("Shank's base damage is %.2f, want %.2f at the weapon's speed (%.2f normalized)", got, want,
			0.5*(100+oh.NormalizedSwingSpeed*ap/oh.AttackPowerPerDPS))
	}
}

// Venom is a passive now: a Shank gives 30% more poison damage for 6 sec, and 20% more procs to Deadly
// Wound and Instant Poison (server hotfix push 113483, 1310703 effect 2's class mask 268558336 holds
// Instant's bit 8192).
func TestForeverVenomFromShank(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "00000000000001", 18805, 18816, 1) // Venom only; Core Hound Tooth, Perdition's Blade
	if rogue.VenomAura == nil {
		t.Fatal("the talents give no Venom")
	}
	target := rogue.CurrentTarget
	base := rogue.GetDeadlyPoisonProcChance()
	baseInstant := rogue.GetInstantPoisonProcChance()
	for !rogue.VenomAura.IsActive() {
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.Shank.CD.Reset()
		rogue.Shank.Cast(sim, target)
	}
	if got := rogue.GetDeadlyPoisonProcChance() - base; math.Abs(got-0.2) > 1e-9 {
		t.Errorf("Venom adds %.2f to the poison chance, want 0.20", got)
	}
	if got := rogue.GetInstantPoisonProcChance() - baseInstant; math.Abs(got-0.2) > 1e-9 {
		t.Errorf("Venom adds %.2f to Instant Poison's chance, want 0.20", got)
	}
	if got := rogue.VenomAura.RemainingDuration(sim); got != 6*time.Second {
		t.Errorf("Venom lasts %s, want 6s", got)
	}
}

// Venom goes up before its Shank's damage, so the off hand's poison rolls on the Shank's hit with
// Venom already up (wowsims/forever's EV-0222).
func TestForeverVenomBeforeShankDamage(t *testing.T) {
	options := DefaultRogue.Rogue.Options
	DefaultRogue.Rogue.Options = &proto.RogueOptions{OffHandPoison: proto.WeaponImbue_InstantPoison}
	defer func() { DefaultRogue.Rogue.Options = options }()
	sim, rogue := newForeverRogueSim(t, "00000000000001", 18805, 18816, 1) // Venom only
	poison := rogue.GetAura("Instant Poison")
	if rogue.VenomAura == nil || poison == nil || rogue.Shank == nil {
		t.Fatal("no Venom, Shank or off-hand Instant Poison")
	}
	heard := 0
	onHit := poison.OnSpellHitDealt
	poison.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if spell == rogue.Shank {
			heard++
			if !rogue.VenomAura.IsActive() {
				t.Errorf("the Shank's hit reached its poison with Venom down")
			}
		}
		onHit(aura, sim, spell, result)
	}
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	rogue.Shank.Cast(sim, rogue.CurrentTarget)
	if heard != 1 {
		t.Fatalf("the poison heard %d Shank hits, want 1", heard)
	}
}

// Ghostly Strike lets the next Ambush or Garrote within 7 sec go without Stealth.
func TestForeverGhostlyStrikeOpener(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, subtletyPresetTalents, 18805, 18805, 1)
	if rogue.GhostlyStrike == nil {
		t.Fatal("the talents give no Ghostly Strike")
	}
	target := rogue.CurrentTarget
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if rogue.Ambush.CanCast(sim, target) {
		t.Fatal("Ambush is castable out of Stealth")
	}
	rogue.GhostlyStrike.Cast(sim, target)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if !rogue.Ambush.CanCast(sim, target) || !rogue.Garrote.CanCast(sim, target) {
		t.Fatal("Ambush or Garrote isn't castable after Ghostly Strike")
	}
	rogue.Ambush.Cast(sim, target)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	if rogue.Garrote.CanCast(sim, target) {
		t.Error("Garrote is still castable after the Ambush spent Ghostly Strike's opening")
	}
}

// Under Forever an avoided Ghostly Strike gives neither the dodge buff nor the opener; one that
// lands gives both (user ruling 2026-12-27).
func TestForeverGhostlyStrikeAvoided(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, subtletyPresetTalents, 18805, 18805, 1)
	if rogue.GhostlyStrike == nil {
		t.Fatal("the talents give no Ghostly Strike")
	}
	target := rogue.CurrentTarget
	dodge := rogue.GetAura("Ghostly Strike Buff")
	table := rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand]
	savedMiss := table.BaseMissChance
	defer func() { table.BaseMissChance = savedMiss }()
	for _, lands := range []bool{false, true} {
		// Every strike misses, or none does (and it can't be dodged or parried from behind with
		// the expertise).
		table.BaseMissChance = core.TernaryFloat64(lands, -1, 2)
		rogue.PseudoStats.InFrontOfTarget = false
		rogue.AddStatDynamic(sim, stats.Expertise, 100*core.ExpertiseRatingPerExpertiseChance)
		rogue.GhostlyStrike.CD.Reset()
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.GhostlyStrike.Cast(sim, target)
		rogue.AddStatDynamic(sim, stats.Expertise, -100*core.ExpertiseRatingPerExpertiseChance)
		metrics := rogue.GhostlyStrike.SpellMetrics()[target.UnitIndex]
		if landed := metrics.Hits+metrics.Crits > 0; landed != lands {
			t.Fatalf("Ghostly Strike landed %v, want %v", landed, lands)
		}
		if dodge.IsActive() != lands || rogue.GhostlyStrikeOpenerAura.IsActive() != lands {
			t.Errorf("strike landed %v: dodge buff up %v, opener up %v", lands, dodge.IsActive(), rogue.GhostlyStrikeOpenerAura.IsActive())
		}
	}
}

// Ghostly Strike's weapon damage is normalized under Forever (client spell 14278's
// E_NORMALIZED_WEAPON_DMG, user ruling 2026-12-23): with Brutality Blade, a 2.5 sec sword, it adds
// attack power at 2.4 sec. The added attack power keeps the two speeds' ranges apart.
func TestForeverGhostlyStrikeNormalized(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, subtletyPresetTalents, 18832, 18805, 1)
	if rogue.GhostlyStrike == nil {
		t.Fatal("the talents give no Ghostly Strike")
	}
	target := rogue.CurrentTarget
	target.AddStatsDynamic(sim, stats.Stats{stats.Armor: -target.GetStat(stats.Armor)})
	rogue.GhostlyStrike.BonusCritRating -= 1000 * core.CritRatingPerCritChance
	rogue.PseudoStats.InFrontOfTarget = false
	rogue.AddStatDynamic(sim, stats.AttackPower, 28000)
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	rogue.AddStatDynamic(sim, stats.Expertise, 20*core.ExpertiseRatingPerExpertiseChance)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	mh := rogue.AutoAttacks.MH()
	if mh.NormalizedSwingSpeed != 2.4 || mh.SwingSpeed != 2.5 {
		t.Fatalf("Brutality Blade swings at %v, normalized %v, want 2.5 and 2.4", mh.SwingSpeed, mh.NormalizedSwingSpeed)
	}
	ap := rogue.GhostlyStrike.MeleeAttackPower(target)
	low := mh.BaseDamageMin + mh.NormalizedSwingSpeed*ap/mh.AttackPowerPerDPS
	high := mh.BaseDamageMax + mh.NormalizedSwingSpeed*ap/mh.AttackPowerPerDPS
	rogue.GhostlyStrike.Cast(sim, target)
	metrics := rogue.GhostlyStrike.SpellMetrics()[target.UnitIndex]
	if metrics.Hits != 1 {
		t.Fatalf("Ghostly Strike landed %d hits, want 1", metrics.Hits)
	}
	got := metrics.TotalDamage / rogue.GhostlyStrike.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], false)
	if got < low-1e-6 || got > high+1e-6 {
		t.Errorf("Ghostly Strike hit for %.2f before multipliers, want between %.2f and %.2f", got, low, high)
	}
}

// Hemorrhage raises the rogue's Garrote too: by 40% since the Dec 7 tuning (Blizzard 2026-12-04 class
// tuning (t/2438971), was 15%), on Garrote's tick of 109 (server hotfix push 114623).
func TestForeverHemorrhageGarrote(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, subtletyPresetTalents, 18805, 18805, 1)
	target := rogue.CurrentTarget
	dot := rogue.Garrote.Dot(target)
	dot.Apply(sim)
	metrics := &rogue.Garrote.SpellMetrics()[target.UnitIndex]
	rogue.HemorrhageAuras.Get(target).Activate(sim)
	ap := rogue.Garrote.MeleeAttackPower(target)
	multiplier := rogue.Garrote.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], true)
	want := (109 + 0.0354*ap) * 1.40 * multiplier
	dot.TickOnce(sim)
	if got := metrics.TotalDamage; math.Abs(got-want) >= 1 {
		t.Errorf("Garrote under Hemorrhage ticks for %.3f, want %.3f", got, want)
	}
}

// Mutilate's halves strike for 100% of (weapon damage + 88) at level 60 (Blizzard 2026-12-04 class
// tuning (t/2438971), live Dec 7; 90% since server hotfix push 113483, 75% of weapon damage + 67
// before): against a target with no armor or poison, the same seed and no crits, the damage is the
// weapon part plus 88.
func TestForeverMutilateHundredPercent(t *testing.T) {
	sim, rogue := newMutilateRogueSim(t, 600)
	target := rogue.CurrentTarget
	target.AddStatsDynamic(sim, stats.Stats{stats.Armor: -target.GetStat(stats.Armor)})
	rogue.Mutilate.BonusCritRating -= 1000 * core.CritRatingPerCritChance
	rogue.PseudoStats.InFrontOfTarget = false
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	rogue.AddStatDynamic(sim, stats.Expertise, 20*core.ExpertiseRatingPerExpertiseChance)
	rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
	rogue.SetGCDTimer(sim, sim.CurrentTime)
	mh := rogue.AutoAttacks.MH()
	ap := rogue.Mutilate.MeleeAttackPower(target)
	low := mh.BaseDamageMin + mh.NormalizedSwingSpeed*ap/mh.AttackPowerPerDPS
	high := mh.BaseDamageMax + mh.NormalizedSwingSpeed*ap/mh.AttackPowerPerDPS
	rogue.Mutilate.Cast(sim, target)
	got := rogue.Mutilate.SpellMetrics()[target.UnitIndex].TotalDamage / // the attacker multiplier holds the spell's own (Opportunity)
		rogue.Mutilate.AttackerDamageMultiplier(rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand], false)
	if got < 88+low-1e-6 || got > 88+high+1e-6 {
		t.Errorf("a Mutilate main hand half hit for %.2f, want between %.2f and %.2f", got, 88+low, 88+high)
	}
}

// Flawless Execution takes 15 off Eviscerate; Aggression 3/3 raises Sinister Strike and Eviscerate
// by 30% (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7; was 15%) and no longer Backstab.
func TestForeverFlawlessExecutionAndAggression(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "-00000000000103", 18805, 18805, 1)
	if !rogue.Talents.FlawlessExecution || rogue.Talents.Aggression != 3 {
		t.Fatal("the talents give no Flawless Execution or no Aggression 3")
	}
	rogue.PoisedAura.Deactivate(sim)
	if got := rogue.Eviscerate.Cost.GetCurrentCost(); got != 20 {
		t.Errorf("Eviscerate costs %.0f, want 20", got)
	}
	if got := rogue.SinisterStrike.DamageMultiplier; math.Abs(got-1.30) > 1e-9 {
		t.Errorf("Sinister Strike's multiplier is %.3f, want 1.30", got)
	}
	if got := rogue.Eviscerate.DamageMultiplier; math.Abs(got-1.30) > 1e-9 {
		t.Errorf("Eviscerate's multiplier is %.3f, want 1.30 (Aggression alone)", got)
	}
	if got := rogue.Backstab.DamageMultiplier; math.Abs(got-1.5) > 1e-9 {
		t.Errorf("Backstab's multiplier is %.3f, want 1.5", got)
	}
}

// Death Mark (client 1325758 at 60): 12% of the rogue's damage to the target a combo point is
// stored for 6 sec, Rupture and Garrote twice and nothing of the poisons or other magic (EV-0192),
// then dealt up to (156 + 245 a point + 4% attack power
// a point) x (1 + the sheet's melee crit) x 1.5, the current tooltip. Coup de Grace 3/3 raises the
// rate and the cap by 20%, once: the payout is min(stored, cap), not min(stored, cap) x 1.2 again
// (user ruling 2026-12-25, Forever's Warcraft Logs: 205 of 249 marks exactly 1.200, none 1.44).
func TestForeverDeathMark(t *testing.T) {
	// Death Mark and Coup de Grace 3/3, nothing else.
	sim, rogue := newForeverRogueSim(t, "-3-000000000000000001", 18805, 18805, 1)
	if rogue.DeathMark == nil {
		t.Fatal("the talents give no Death Mark")
	}
	target := rogue.CurrentTarget
	for sim.CurrentTime <= 0 {
		sim.Step()
	}
	rogue.AutoAttacks.CancelAutoSwing(sim) // only the Garrote below is stored
	rogue.AddStatDynamic(sim, stats.MeleeHit, 20*core.MeleeHitRatingPerHitChance)
	detonation := rogue.GetSpell(core.ActionID{SpellID: 1325758, Tag: 1})
	for _, points := range []int32{1, 5} {
		for !rogue.DeathMarkAuras.Get(target).IsActive() {
			rogue.AddComboPoints(sim, points-rogue.ComboPoints(), target, rogue.DeathMark.ComboPointMetrics())
			rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
			rogue.SetGCDTimer(sim, sim.CurrentTime)
			rogue.DeathMark.CD.Reset()
			rogue.DeathMark.Cast(sim, target)
		}
		ap := rogue.DeathMark.MeleeAttackPower(target)
		damageCap := (156 + 245*float64(points) + 0.04*float64(points)*ap) * (1 + rogue.GetStat(stats.MeleeCrit)/core.CritRatingPerCritChance/100) * 1.5
		// 1000 damage of Garrote is 2 x 12% x points x 1.2 stored; Instant Poison, Nature, stores
		// nothing (EV-0192).
		rogue.Garrote.CalcAndDealPeriodicDamage(sim, target, 1000, rogue.Garrote.OutcomeAlwaysHitNoHitCounter)
		rogue.InstantPoison.CalcAndDealDamage(sim, target, 1000, rogue.InstantPoison.OutcomeAlwaysHitNoHitCounter)
		dealt := rogue.Garrote.SpellMetrics()[target.UnitIndex].TotalDamage
		rogue.Garrote.SpellMetrics()[target.UnitIndex].TotalDamage = 0
		before := detonation.SpellMetrics()[target.UnitIndex].TotalDamage
		for rogue.DeathMarkAuras.Get(target).IsActive() {
			sim.Step()
		}
		got := detonation.SpellMetrics()[target.UnitIndex].TotalDamage - before
		want := min(dealt*2*0.12*float64(points)*1.2, damageCap*1.2)
		if math.Abs(got-want) > 1 { // damage is whole numbers
			t.Errorf("a %d point Death Mark dealt %.2f, want %.2f (stored from %.1f, cap %.1f)", points, got, want, dealt, damageCap)
		}
	}
}

// Death Mark is Always Hit (client 1325758 Attributes[3] 0x40000): against a target that dodges
// everything it still lands, spends the combo points and pays out. With the store over the cap the
// payout is the tooltip's cap, (156 + 245 x 5 + 0.04 x 5 x attack power) x (1 + melee crit / 100),
// x 1.5 since the Dec 7 tuning (Blizzard 2026-12-04 class tuning (t/2438971): the cap on stored
// damage +50%), x 1.2 for Coup de Grace 3/3, and never crits (wowsims/forever's death_mark.go).
func TestForeverDeathMarkAlwaysHitsAndPaysTheCap(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "-3-000000000000000001", 18805, 18805, 1)
	target := rogue.CurrentTarget
	for sim.CurrentTime <= 0 {
		sim.Step()
	}
	rogue.AutoAttacks.CancelAutoSwing(sim)
	rogue.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand].BaseDodgeChance = 1
	rogue.AddStatDynamic(sim, stats.MeleeCrit, 50*core.CritRatingPerCritChance)
	detonation := rogue.GetSpell(core.ActionID{SpellID: 1325758, Tag: 1})
	for i := 0; i < 20; i++ {
		rogue.AddComboPoints(sim, 5-rogue.ComboPoints(), target, rogue.DeathMark.ComboPointMetrics())
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.DeathMark.CD.Reset()
		if !rogue.DeathMark.Cast(sim, target) || !rogue.DeathMarkAuras.Get(target).IsActive() || rogue.ComboPoints() != 0 {
			t.Fatalf("cast %d: Death Mark didn't land against a target that dodges everything", i)
		}
		ap := rogue.DeathMark.MeleeAttackPower(target)
		crit := rogue.GetStat(stats.MeleeCrit) / core.CritRatingPerCritChance
		want := (156 + 245*5 + 0.04*5*ap) * (1 + crit/100) * 1.5 * 1.2
		rogue.Garrote.CalcAndDealPeriodicDamage(sim, target, 100000, rogue.Garrote.OutcomeAlwaysHitNoHitCounter)
		before := detonation.SpellMetrics()[target.UnitIndex].TotalDamage
		for rogue.DeathMarkAuras.Get(target).IsActive() {
			sim.Step()
		}
		if got := detonation.SpellMetrics()[target.UnitIndex].TotalDamage - before; math.Abs(got-want) > 1 {
			t.Fatalf("cast %d: Death Mark paid %.2f, want the cap %.2f", i, got, want)
		}
	}
	if crits := detonation.SpellMetrics()[target.UnitIndex].Crits; crits != 0 {
		t.Errorf("Death Mark's payout crit %d times at 50%% more crit, want never", crits)
	}
}

// Death Mark stores none of Windfury Totem's strikes (user ruling 2026-12-25, Forever's Warcraft
// Logs: of 467 marks with totem hits in the window, 334 match exactly without them and 0 with them).
// With the totem up and only white swings, each payout is 12% x 5 x 1.2 of the physical damage the
// rogue dealt the target in the window less the totem's.
func TestForeverDeathMarkSkipsWindfuryTotem(t *testing.T) {
	sim, rogue := newForeverRogueSimBuffs(t, proto.Race_RaceOrc, "-3-000000000000000001",
		map[proto.ItemSlot]int32{proto.ItemSlot_ItemSlotMainHand: 18832, proto.ItemSlot_ItemSlotOffHand: 18805}, 1,
		&proto.RaidBuffs{TotemWeaponBuff: proto.TotemWeaponBuff_TotemWeaponBuffWindfury})
	target := rogue.CurrentTarget
	detonation := rogue.GetSpell(core.ActionID{SpellID: 1325758, Tag: 1})
	storage := rogue.GetAura("Death Mark Storage")
	var physical, totem float64
	totemHits := 0
	onHit := storage.OnSpellHitDealt
	storage.OnSpellHitDealt = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Damage > 0 && spell != detonation && spell != rogue.DeathMark && spell.SpellSchool.Matches(core.SpellSchoolPhysical) &&
			rogue.DeathMarkAuras.Get(result.Target).IsActive() {
			if spell.ProcMask == core.ProcMaskMeleeMHAuto && rogue.AutoAttacks.IsWindfuryTotemAttack() {
				totem += result.Damage
				totemHits++
			} else {
				physical += result.Damage
			}
		}
		onHit(aura, sim, spell, result)
	}
	for sim.CurrentTime <= 0 {
		sim.Step()
	}
	windows := 0
	for windows < 5 && sim.CurrentTime < 500*time.Second {
		rogue.AddComboPoints(sim, 5-rogue.ComboPoints(), target, rogue.DeathMark.ComboPointMetrics())
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.DeathMark.CD.Reset()
		physical, totem, totemHits = 0, 0, 0
		if !rogue.DeathMark.Cast(sim, target) {
			t.Fatal("Death Mark didn't cast")
		}
		before := detonation.SpellMetrics()[target.UnitIndex].TotalDamage
		for rogue.DeathMarkAuras.Get(target).IsActive() {
			sim.Step()
		}
		got := detonation.SpellMetrics()[target.UnitIndex].TotalDamage - before
		want := physical * 0.12 * 5 * 1.2
		if math.Abs(got-want) > 1 {
			t.Fatalf("Death Mark paid %.2f, want %.2f (physical %.0f, totem %.0f in %d strikes)", got, want, physical, totem, totemHits)
		}
		if totemHits > 0 {
			windows++
		}
	}
	if windows < 5 {
		t.Fatalf("only %d marks saw a Windfury Totem strike", windows)
	}
}

// Death Mark's cap reads attack power and crit live: each store is clamped to the cap as it stands
// then, as wowsims/forever's death_mark.go has it (user ruling 2026-12-25, Forever's Warcraft Logs:
// where attack power changed or Leader of the Pack dropped inside the mark, the payout fit the later
// value). A store made after attack power rose is capped at the higher cap; a store already at the
// cap gets nothing from a later rise.
func TestForeverDeathMarkCapIsLive(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "-3-000000000000000001", 18805, 18805, 1)
	target := rogue.CurrentTarget
	for sim.CurrentTime <= 0 {
		sim.Step()
	}
	rogue.AutoAttacks.CancelAutoSwing(sim)
	detonation := rogue.GetSpell(core.ActionID{SpellID: 1325758, Tag: 1})
	capNow := func() float64 {
		ap := rogue.DeathMark.MeleeAttackPower(target)
		crit := rogue.GetStat(stats.MeleeCrit) / core.CritRatingPerCritChance
		return (156 + 245*5 + 0.04*5*ap) * (1 + crit/100) * 1.5 * 1.2
	}
	mark := func(name string, beforeStore, afterStore float64) {
		rogue.AddComboPoints(sim, 5-rogue.ComboPoints(), target, rogue.DeathMark.ComboPointMetrics())
		rogue.AddEnergy(sim, 100, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.DeathMark.CD.Reset()
		if !rogue.DeathMark.Cast(sim, target) {
			t.Fatalf("%s: Death Mark didn't cast", name)
		}
		rogue.AddStatDynamic(sim, stats.AttackPower, beforeStore)
		want := capNow()
		rogue.Garrote.CalcAndDealPeriodicDamage(sim, target, 100000, rogue.Garrote.OutcomeAlwaysHitNoHitCounter)
		rogue.AddStatDynamic(sim, stats.AttackPower, afterStore)
		before := detonation.SpellMetrics()[target.UnitIndex].TotalDamage
		for rogue.DeathMarkAuras.Get(target).IsActive() {
			sim.Step()
		}
		rogue.AddStatDynamic(sim, stats.AttackPower, -beforeStore-afterStore)
		if got := detonation.SpellMetrics()[target.UnitIndex].TotalDamage - before; math.Abs(got-want) > 1 {
			t.Errorf("%s: Death Mark paid %.2f, want %.2f", name, got, want)
		}
	}
	mark("attack power +2000 after the cast", 2000, 0)
	mark("attack power +2000 after the store", 0, 2000)
}

// Boot Knife 5/5 makes every Shank add 2 combo points; Flash of Steel 5/5 adds 15 Energy and takes
// 2 sec off the cooldown; Composure 2/2 makes Poised take 20 off.
func TestForeverShankTalentsAndComposure(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "-000000000200000005-00000000000000005", 18805, 18805, 1)
	target := rogue.CurrentTarget
	if got := rogue.SinisterStrike.Cost.GetCurrentCost(); got != 25 {
		t.Errorf("Sinister Strike under Poised with Composure 2/2 costs %.0f, want 25", got)
	}
	rogue.PoisedAura.Deactivate(sim)
	if got := rogue.Shank.CD.Duration; got != 8*time.Second {
		t.Errorf("Shank's cooldown is %s, want 8s", got)
	}
	for rogue.ComboPoints() == 0 {
		rogue.SpendEnergy(sim, rogue.CurrentEnergy(), rogue.EnergyRefundMetrics)
		rogue.AddEnergy(sim, 50, rogue.EnergyRefundMetrics)
		rogue.SetGCDTimer(sim, sim.CurrentTime)
		rogue.Shank.CD.Reset()
		rogue.Shank.Cast(sim, target)
	}
	if rogue.ComboPoints() != 2 || rogue.CurrentEnergy() != 85 {
		t.Errorf("a landed Shank left %d combo points and %.0f Energy, want 2 and 85", rogue.ComboPoints(), rogue.CurrentEnergy())
	}
}

// Blood Splatter: a 5 point Rupture has 3 more ticks (16 + 6 sec), Garrote 3 more (18 + 9 sec).
func TestForeverBloodSplatter(t *testing.T) {
	sim, rogue := newForeverRogueSim(t, "00000001", 18805, 18805, 1)
	if got := rogue.RuptureTicks(5); got != 11 {
		t.Errorf("a 5 point Rupture has %d ticks, want 11", got)
	}
	dot := rogue.Garrote.Dot(rogue.CurrentTarget)
	dot.Apply(sim)
	if got := dot.RemainingDuration(sim); got != 27*time.Second {
		t.Errorf("Garrote lasts %s, want 27s", got)
	}
}

// The re-ranked talents: Lethality 10% a rank, Dual Wield Specialization 50% (25% until hotfix push 114623, Dec 7), Opportunity 4%,
// Relentless Strikes 4% a combo point a rank.
func TestForeverReRankedTalents(t *testing.T) {
	// Malice 5, Lethality 2; Precision 3, Dual Wield Specialization 2; Opportunity 5.
	_, rogue := newForeverRogueSim(t, "00500000200000000-00000300000000200-005", 18805, 18805, 1)
	if got := rogue.SinisterStrike.CritDamageBonus; math.Abs(got-1.2) > 1e-9 {
		t.Errorf("Lethality 2/2 gives a crit damage bonus of x%.2f, want x1.20", got)
	}
	if got := rogue.AutoAttacks.OHConfig().DamageMultiplier; math.Abs(got-2.0) > 1e-9 {
		t.Errorf("Dual Wield Specialization 2/2 makes the off hand x%.2f, want x2.0", got)
	}
	if got := rogue.Backstab.DamageMultiplier; math.Abs(got-1.5*1.2) > 1e-9 {
		t.Errorf("Backstab with Opportunity 5/5 is x%.3f, want x1.8", got)
	}
}
