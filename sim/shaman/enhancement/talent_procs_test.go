package enhancement

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/shaman"
)

// Elemental Devastation 3/3, Elemental Focus and Lava Burst, then Flurry 5/5, Stormstrike
// and Maelstrom Weapon 5/5.
const talentProcTalents = "0030001000001-00000000005100005"

const (
	flurry               = "Flurry"
	maelstromWeapon      = "Maelstrom Weapon"
	elementalDevastation = "Elemental Devastation"
)

// TestOrcShamanTalentProcs checks what triggers Flurry, Maelstrom Weapon and Elemental
// Devastation, which spells Clearcasting makes free, and what uses up Flurry's charges and
// Maelstrom Weapon's stacks, on a level 60 shaman with all four talents.
func TestOrcShamanTalentProcs(t *testing.T) {
	t.Run("triggers", testTalentProcTriggers)
	t.Run("Clearcasting spells", testClearcastingSpells)
	t.Run("Flurry charges", testFlurryCharges)
	t.Run("Maelstrom Weapon stacks", testMaelstromWeaponStacks)
}

// A melee crit (white hit, Stormstrike or Windfury Weapon attack) gives Flurry, and any
// landed melee hit can give a Maelstrom Weapon stack (10 a minute at 5/5, 58% a hit with
// a 3.5 sec weapon). A spell crit gives Elemental Devastation, but not a Fire Nova crit (the
// beta, shaman_audit.md 4.13). The Flametongue damage, Searing Totem attacks and Lightning
// Shield orbs give none of them, and neither does Lightning Bolt without Forever's Totem of
// the Storm. We force each outcome 60 times.
func testTalentProcTriggers(t *testing.T) {
	const rolls = 60
	sim, enh := weaponSim{level: 60, talents: talentProcTalents, weapon: &proto.ItemSpec{Id: darkEdge}, imbue: proto.WeaponImbue_WindfuryWeapon, totem: proto.TotemWeaponBuff_TotemWeaponBuffFlametongue, seconds: 60}.start()
	procs := map[string]*core.Aura{
		flurry:               enh.GetAura("Flurry Proc"),
		maelstromWeapon:      enh.MaelstromWeaponAura,
		elementalDevastation: enh.GetAura("Elemental Devastation Proc"),
	}
	for name, aura := range procs {
		if aura == nil {
			t.Fatalf("no %s", name)
		}
	}
	// We roll each attack on its own, without the Windfury and Flametongue Totem procs it
	// would bring.
	enh.GetAura("Windfury Imbue").Deactivate(sim)
	enh.GetAura("Flametongue Totem Raid (Rank 4)").Deactivate(sim)

	white := enh.AutoAttacks.MHAuto()
	melee := []string{flurry, maelstromWeapon}
	type attack struct {
		name    string
		spell   *core.Spell
		outcome core.HitOutcome
		procs   []string
	}
	attacks := []attack{
		{"white hit", white, core.OutcomeHit, []string{maelstromWeapon}},
		{"white crit", white, core.OutcomeCrit, melee},
		{"white miss", white, core.OutcomeMiss, nil},
		{"Stormstrike", enh.Stormstrike, core.OutcomeHit, []string{maelstromWeapon}},
		{"Stormstrike crit", enh.Stormstrike, core.OutcomeCrit, melee},
		{"Windfury Weapon attack", enh.WindfuryWeaponMH, core.OutcomeHit, []string{maelstromWeapon}},
		{"Windfury Weapon attack crit", enh.WindfuryWeaponMH, core.OutcomeCrit, melee},
		{"Flametongue Totem crit", lastSpell(enh, core.FlametongueTotemProcSpellId[:], 1), core.OutcomeCrit, nil},
		{"Searing Totem crit", lastSpell(enh, shaman.SearingTotemAttackSpellId[:], 0), core.OutcomeCrit, nil},
		{"Lightning Shield orb crit", topRank(t, "Lightning Shield", enh.LightningShieldProcs), core.OutcomeCrit, nil},
	}
	for _, spell := range []struct {
		name  string
		ranks []*core.Spell
	}{
		{"Earth Shock", enh.EarthShock},
		{"Flame Shock", enh.FlameShock},
		{"Frost Shock", enh.FrostShock},
		{"Lightning Bolt", enh.LightningBolt},
		{"Chain Lightning", enh.ChainLightning},
	} {
		top := topRank(t, spell.name, spell.ranks)
		attacks = append(attacks,
			attack{spell.name, top, core.OutcomeHit, nil},
			attack{spell.name + " crit", top, core.OutcomeCrit, []string{elementalDevastation}})
	}
	// Fire Nova's hits are a proc, which Elemental Devastation doesn't hear.
	attacks = append(attacks, attack{"Fire Nova crit", topRank(t, "Fire Nova", enh.FireNovaHits), core.OutcomeCrit, nil})

	for _, a := range attacks {
		seen := map[string]bool{}
		for range rolls {
			a.spell.CalcAndDealDamage(sim, enh.CurrentTarget, 100, forcedOutcome(a.outcome))
			for name, aura := range procs {
				if aura.IsActive() {
					seen[name] = true
					aura.Deactivate(sim)
				}
			}
		}
		for _, name := range []string{flurry, maelstromWeapon, elementalDevastation} {
			if want := slices.Contains(a.procs, name); seen[name] != want {
				t.Errorf("%s triggered %s: %t, want %t", a.name, name, seen[name], want)
			}
		}
	}
}

// Clearcasting makes the next damage spell free: the shocks, Lightning Bolt, Chain
// Lightning, Lava Burst and Fire Nova. Those are the spells in its spell family mask in
// client 70291, and the same spells give it when we cast them. Totems, Lightning Shield and
// Stormstrike still cost mana.
func testClearcastingSpells(t *testing.T) {
	sim, enh := weaponSim{level: 60, talents: talentProcTalents, weapon: &proto.ItemSpec{Id: darkEdge}, imbue: proto.WeaponImbue_WindfuryWeapon, seconds: 60}.start()
	enh.ClearcastingAura.Activate(sim)
	for _, spell := range []struct {
		name  string
		ranks []*core.Spell
		free  bool
	}{
		{"Earth Shock", enh.EarthShock, true},
		{"Flame Shock", enh.FlameShock, true},
		{"Frost Shock", enh.FrostShock, true},
		{"Lightning Bolt", enh.LightningBolt, true},
		{"Chain Lightning", enh.ChainLightning, true},
		{"Fire Nova", enh.FireNova, true},
		{"Lightning Shield", enh.LightningShield, false},
		{"Searing Totem", enh.SearingTotem, false},
		{"Stormstrike", []*core.Spell{enh.Stormstrike}, false},
	} {
		cost := topRank(t, spell.name, spell.ranks).Cost.GetCurrentCost()
		if free := cost == 0; free != spell.free {
			t.Errorf("%s costs %.0f under Clearcasting, want free: %t", spell.name, cost, spell.free)
		}
	}
}

// White swings and Windfury Weapon's attacks use Flurry's charges, at most one per 0.5 sec;
// Stormstrike and Windfury Totem's swing don't (EV-0010). A crit uses none and gives all 3 back;
// a Windfury Weapon attack in its instant uses one, but not after a Windfury Weapon crit. The buff
// runs out after 15 sec when we don't swing (clients 70291 and 1.15.9).
func testFlurryCharges(t *testing.T) {
	sim, enh := weaponSim{level: 60, talents: talentProcTalents, weapon: &proto.ItemSpec{Id: darkEdge}, imbue: proto.WeaponImbue_WindfuryWeapon, seconds: 30}.start()
	sim.PrePull()
	// Combat start turns the swings on, so we turn them off after it.
	at(sim, 0.5, enh.AutoAttacks.CancelAutoSwing)
	enh.GetAura("Windfury Imbue").Deactivate(sim)
	flurryAura := enh.GetAura("Flurry Proc")
	white := enh.AutoAttacks.MHAuto()

	roll := func(spell *core.Spell, outcome core.HitOutcome) {
		spell.CalcAndDealDamage(sim, enh.CurrentTarget, 100, forcedOutcome(outcome))
	}
	check := func(seconds float64, fn func(), want int32) {
		at(sim, seconds, func(sim *core.Simulation) {
			fn()
			if got := flurryAura.GetStacks(); got != want {
				t.Errorf("at %s: %d Flurry charges, want %d", sim.CurrentTime, got, want)
			}
		})
	}
	totemSwing := func(outcome core.HitOutcome) func() {
		return func() {
			restore := enh.AutoAttacks.SetExtraAttackSourceForTest(core.ActionID{SpellID: core.WindfuryBuffSpellId[3]})
			roll(white, outcome)
			restore()
		}
	}
	check(1, func() {
		flurryAura.Activate(sim)
		flurryAura.SetStacks(sim, 3)
		roll(enh.Stormstrike, core.OutcomeHit)
		totemSwing(core.OutcomeHit)()
		totemSwing(core.OutcomeDodge)()
	}, 3)
	check(1.1, func() { roll(enh.WindfuryWeaponMH, core.OutcomeHit) }, 2)
	check(1.4, func() { roll(white, core.OutcomeHit) }, 2)
	check(2, func() { roll(white, core.OutcomeCrit) }, 3)
	check(3, func() { roll(white, core.OutcomeHit) }, 2)
	check(4, func() { roll(white, core.OutcomeDodge) }, 1)
	check(5, func() { roll(white, core.OutcomeHit) }, 0)

	// A white crit spends none and a Windfury Weapon attack in its instant spends one.
	check(6, func() {
		roll(white, core.OutcomeCrit)
		roll(enh.WindfuryWeaponMH, core.OutcomeHit)
		roll(enh.WindfuryWeaponMH, core.OutcomeHit)
	}, 2)
	// After a Windfury Weapon crit the next one in its instant spends none, nor does a white swing.
	check(7, func() {
		roll(enh.WindfuryWeaponMH, core.OutcomeCrit)
		roll(enh.WindfuryWeaponMH, core.OutcomeHit)
		roll(white, core.OutcomeHit)
	}, 3)
	// The totem's crit gives the charges back.
	check(8, func() { roll(white, core.OutcomeHit) }, 2)
	check(9, func() { totemSwing(core.OutcomeCrit)() }, 3)

	check(10, func() {
		flurryAura.Activate(sim)
		flurryAura.SetStacks(sim, 3)
	}, 3)
	check(24.9, func() {}, 3)
	check(25.1, func() {}, 0)
	runSim(sim)
}

// Lightning Bolt uses all the Maelstrom Weapon stacks, and Chain Lightning uses none.
func testMaelstromWeaponStacks(t *testing.T) {
	sim, enh := weaponSim{level: 60, talents: talentProcTalents, weapon: &proto.ItemSpec{Id: darkEdge}, imbue: proto.WeaponImbue_WindfuryWeapon, seconds: 10}.start()
	sim.PrePull()
	// Combat start turns the swings on, so we turn them off after it.
	at(sim, 0.5, enh.AutoAttacks.CancelAutoSwing)
	mw := enh.MaelstromWeaponAura
	at(sim, 1, func(sim *core.Simulation) {
		mw.Activate(sim)
		mw.SetStacks(sim, 5)
		castNow(t, sim, enh, topRank(t, "Chain Lightning", enh.ChainLightning))
	})
	// 5 stacks at 5/5 make Lightning Bolt instant.
	at(sim, 5, func(sim *core.Simulation) {
		if got := mw.GetStacks(); got != 5 {
			t.Errorf("Chain Lightning left %d Maelstrom Weapon stacks, want 5", got)
		}
		castNow(t, sim, enh, topRank(t, "Lightning Bolt", enh.LightningBolt))
	})
	at(sim, 5.1, func(sim *core.Simulation) {
		if mw.IsActive() {
			t.Errorf("Lightning Bolt left %d Maelstrom Weapon stacks, want 0", mw.GetStacks())
		}
	})
	runSim(sim)
}

// forcedOutcome gives every roll the outcome, and no damage when it doesn't land.
func forcedOutcome(outcome core.HitOutcome) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, attackTable *core.AttackTable) {
		result.Outcome = outcome
		if !result.Landed() {
			result.Damage = 0
		}
	}
}

// TestOrcShamanElementalDevastationBuff checks what Elemental Devastation's buff gives (shaman_audit.md
// 8.6).
//
// A spell crit gives 3% melee crit a point for 10 sec. The client has one buff, 30165, for every
// rank, and its talent curve gives 3, 6 and 9%. On the beta the buff lasted 10.0 sec. We crit
// with Earth Shock at 1 sec and look at our melee crit until the buff is gone.
func TestOrcShamanElementalDevastationBuff(t *testing.T) {
	for _, points := range []int{1, 3} {
		// Elemental Devastation.
		sim, enh := newShamanSim(newOrcShaman(60, fmt.Sprintf("00%d", points), &proto.EnhancementShaman_Options{}), &proto.Debuffs{}, 15)
		buff := enh.GetAura("Elemental Devastation Proc")
		if buff == nil {
			t.Fatalf("%d points: no Elemental Devastation Proc", points)
		}
		if buff.ActionID.SpellID != 30165 {
			t.Errorf("%d points: the buff is %s, want 30165", points, buff.ActionID)
		}
		crit := func() float64 { return enh.GetStat(stats.MeleeCrit) / core.CritRatingPerCritChance }
		base := crit()
		check := func(label string, want float64) {
			if got := crit() - base; math.Abs(got-want) > 1e-9 {
				t.Errorf("%d points, %s: melee crit is up %.2f%%, want %.2f%%", points, label, got, want)
			}
		}
		earthShock := topRank(t, "Earth Shock", enh.EarthShock)
		at(sim, 1, func(sim *core.Simulation) {
			earthShock.CalcAndDealDamage(sim, enh.CurrentTarget, 100, forcedOutcome(core.OutcomeCrit))
			check("after the crit", 3*float64(points))
		})
		at(sim, 10.99, func(sim *core.Simulation) { check("at 9.99 sec", 3*float64(points)) })
		at(sim, 11.01, func(sim *core.Simulation) {
			check("at 10.01 sec", 0)
			if buff.IsActive() {
				t.Errorf("%d points: the buff is still up after %s", points, 10*time.Second)
			}
		})
		runSim(sim)
	}
}

// TestOrcShamanFieryWeaponGivesNoElementalDevastation checks that a Fiery Weapon crit never gives
// Elemental Devastation, whatever attack set it off, while a shock crit still does.
//
// Fiery Weapon's hit (13897) is a proc, and Elemental Devastation's row lacks Can Proc From Procs.
// On Warcraft Logs 0 of 36 lone Fiery Weapon crits from 4 Enhancement shamans with it at 3/3 gave
// the buff (2026-12-20). The sim gave it when Stormstrike or a Windfury attack set off the proc.
// We land each attack until Fiery Weapon has crit 20 times, with 50% more spell crit so it crits
// often. The attacks themselves never crit, so any buff we see came from the Fiery Weapon crit.
func TestOrcShamanFieryWeaponGivesNoElementalDevastation(t *testing.T) {
	sim, enh := weaponSim{level: 60, talents: talentProcTalents, weapon: &proto.ItemSpec{Id: darkEdge, Enchant: 803}, imbue: proto.WeaponImbue_WindfuryWeapon, seconds: 60}.start()
	buff := enh.GetAura("Elemental Devastation Proc")
	fiery := enh.GetSpell(core.ActionID{SpellID: 13897})
	if buff == nil || fiery == nil {
		t.Fatalf("Elemental Devastation Proc %v, Fiery Weapon %v", buff, fiery)
	}
	enh.GetAura("Windfury Imbue").Deactivate(sim)
	enh.AddStatsDynamic(sim, stats.Stats{stats.SpellCrit: 50 * core.SpellCritRatingPerCritChance})
	target := enh.CurrentTarget

	for _, a := range []struct {
		name  string
		spell *core.Spell
	}{
		{"white hit", enh.AutoAttacks.MHAuto()},
		{"Stormstrike", enh.Stormstrike},
		{"Windfury Weapon attack", enh.WindfuryWeaponMH},
	} {
		fieryCrits, gave := 0, 0
		for range 5000 {
			before := fiery.SpellMetrics()[target.UnitIndex].Crits
			a.spell.CalcAndDealDamage(sim, target, 100, forcedOutcome(core.OutcomeHit))
			if fiery.SpellMetrics()[target.UnitIndex].Crits > before {
				fieryCrits++
				if buff.IsActive() {
					gave++
				}
			}
			buff.Deactivate(sim)
			if fieryCrits == 20 {
				break
			}
		}
		if fieryCrits < 20 {
			t.Errorf("%s: only %d Fiery Weapon crits", a.name, fieryCrits)
		}
		if gave > 0 {
			t.Errorf("%s: %d of %d Fiery Weapon crits gave Elemental Devastation, want 0", a.name, gave, fieryCrits)
		}
	}

	for _, shock := range []struct {
		name  string
		ranks []*core.Spell
	}{
		{"Earth Shock", enh.EarthShock},
		{"Flame Shock", enh.FlameShock},
		{"Frost Shock", enh.FrostShock},
	} {
		topRank(t, shock.name, shock.ranks).CalcAndDealDamage(sim, target, 100, forcedOutcome(core.OutcomeCrit))
		if !buff.IsActive() {
			t.Errorf("a %s crit gave no Elemental Devastation", shock.name)
		}
		buff.Deactivate(sim)
	}
}
