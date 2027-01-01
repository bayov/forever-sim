//go:build with_db

package common_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/mage"
)

// takeSwing lands one of the target's white swings on m with the outcome.
func takeSwing(sim *core.Simulation, m *mage.Mage, outcome core.HitOutcome) {
	result := m.CurrentTarget.AutoAttacks.MHAuto().CalcAndDealDamage(sim, &m.Unit, 1, func(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		result.Outcome = outcome
		if !result.Landed() {
			result.Damage = 0
		}
	})
	m.GainHealth(sim, result.Damage, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
}

// Vigilance Charm (1302264): 20% Dodge for 20 sec or until 3 dodges, 6 min cooldown, 20 sec on the
// defensive trinkets' shared one.
func TestForeverVigilanceCharm(t *testing.T) {
	sim, m := newForeverMageTank(t, common.VigilanceCharm)
	use := m.GetMajorCooldown(core.ActionID{ItemID: common.VigilanceCharm})
	if use == nil || !use.Type.Matches(core.CooldownTypeSurvival) {
		t.Fatal("no defensive use on Vigilance Charm")
	}
	if use.Spell.CD.Duration != 6*time.Minute || use.Spell.SharedCD.Duration != 20*time.Second || use.Spell.SharedCD.Timer != m.GetDefensiveTrinketCD() {
		t.Errorf("Vigilance Charm's cooldowns are %v and %v shared, want 6 min and 20 sec on the defensive trinkets", use.Spell.CD.Duration, use.Spell.SharedCD.Duration)
	}
	buff := m.GetAura("Vigilant")
	before := m.GetStat(stats.Dodge)
	dodge := func() float64 { return m.GetStat(stats.Dodge) - before }
	if !use.Spell.Cast(sim, &m.Unit) {
		t.Fatal("Vigilance Charm didn't cast")
	}
	if got := dodge(); math.Abs(got-20) > 1e-9 || buff.Duration != 20*time.Second {
		t.Errorf("Vigilant gives %.1f Dodge for %v, want 20 for 20 sec", got, buff.Duration)
	}
	for _, outcome := range []core.HitOutcome{core.OutcomeHit, core.OutcomeMiss, core.OutcomeParry, core.OutcomeBlock} {
		takeSwing(sim, m, outcome)
	}
	if got := buff.GetStacks(); got != 3 {
		t.Fatalf("%d dodges left after attacks we didn't dodge, want 3", got)
	}
	takeSwing(sim, m, core.OutcomeDodge)
	takeSwing(sim, m, core.OutcomeDodge)
	if got := dodge(); !buff.IsActive() || math.Abs(got-20) > 1e-9 {
		t.Errorf("after 2 dodges Vigilant gives %.1f Dodge, want 20 still", got)
	}
	takeSwing(sim, m, core.OutcomeDodge)
	if got := dodge(); buff.IsActive() || math.Abs(got) > 1e-9 {
		t.Errorf("after 3 dodges Vigilant gives %.1f Dodge, want it gone", got)
	}
}

// The Lion Horn of Stormwind (20847): 5% on each melee hit taken, once in 60 sec, for 725 bonus armor
// over 30 sec (18946).
func TestForeverLionHornOfStormwind(t *testing.T) {
	sim, m := newForeverMageTank(t, common.LionHornOfStormwind)
	buff := m.GetAura("The Lion Horn of Stormwind")
	if buff == nil || buff.Duration != 30*time.Second {
		t.Fatal("no 30 sec Lion Horn buff")
	}
	before := m.GetStat(stats.Armor)
	const hits = 20000
	procs := 0
	for range hits {
		sim.CurrentTime += 61 * time.Second // past the cooldown every time
		takeSwing(sim, m, core.OutcomeDodge)
		if buff.IsActive() {
			t.Fatal("a dodged swing procced the horn")
		}
		takeSwing(sim, m, core.OutcomeHit)
		if !buff.IsActive() {
			continue
		}
		procs++
		if got := m.GetStat(stats.Armor) - before; math.Abs(got-725) > 1e-6 {
			t.Fatalf("the horn gives %.1f armor, want 725", got)
		}
		buff.Deactivate(sim)
		for range 50 {
			takeSwing(sim, m, core.OutcomeHit)
		}
		if buff.IsActive() {
			t.Fatal("the horn procced again within its 60 sec cooldown")
		}
	}
	if rate := float64(procs) / hits; math.Abs(rate-0.05) > 0.007 {
		t.Errorf("the horn procced on %.2f%% of melee hits taken, want 5%%", 100*rate)
	}
}

// bossHit has the target deal damage of the school to m after every reduction but a shield's, and
// returns what got through.
func bossHit(sim *core.Simulation, m *mage.Mage, school core.SpellSchool, damage float64) float64 {
	spell := m.CurrentTarget.GetOrRegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 900000 + int32(school)},
		SpellSchool: school,
		Flags:       core.SpellFlagIgnoreResists | core.SpellFlagIgnoreModifiers,
		ProcMask:    core.ProcMaskEmpty,

		DamageMultiplier: 1,
	})
	return spell.CalcAndDealDamage(sim, &m.Unit, damage, func(_ *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		result.Outcome = core.OutcomeHit
	}).Damage
}

// shieldAura is the aura of m's own absorb.
func shieldAura(m *mage.Mage, label string) *core.Aura {
	return m.GetAura(fmt.Sprintf("%s-%d", label, m.UnitIndex))
}

// Each tank trinket's use has the client's cooldowns (ItemEffect), on the category's timer, and its
// kind: a defensive one is a survival cooldown, which needs a line in a tank's rotation.
func TestForeverTankTrinketCooldowns(t *testing.T) {
	defensive := (*core.Character).GetDefensiveTrinketCD
	burst := (*core.Character).GetOffensiveTrinketCD
	conjured := (*core.Character).GetConjuredCD
	arathi := (*core.Character).GetArathiTrinketCD
	for _, c := range []struct {
		name     string
		id       int32
		cdType   core.CooldownType
		cooldown time.Duration
		category func(*core.Character) *core.Timer
		shared   time.Duration
	}{
		{"Defender's Grip Stabilizer", common.DefendersGripStabilizer, core.CooldownTypeSurvival, 6 * time.Minute, burst, 15 * time.Second},
		{"Lucky Shovelnose Tuft", common.LuckyShovelnoseTuft, core.CooldownTypeSurvival, 5 * time.Minute, defensive, 15 * time.Second},
		{"Toy Soldier", common.ToySoldier, core.CooldownTypeSurvival, 5 * time.Minute, defensive, 20 * time.Second},
		{"Smoking Heart of the Mountain", common.SmokingHeart, core.CooldownTypeSurvival, 6 * time.Minute, nil, 0},
		{"Prismcharm", common.Prismcharm, core.CooldownTypeSurvival, 5 * time.Minute, defensive, 30 * time.Second},
		{"Glimmering Mithril Insignia", common.GlimmeringMithrilInsignia, core.CooldownTypeSurvival, 10 * time.Minute, nil, 0},
		{"Seed of Eternity", common.SeedOfEternity, core.CooldownTypeSurvival, 6 * time.Minute, nil, 0},
		{"Mark of Tyranny", common.MarkOfTyranny, core.CooldownTypeSurvival, 5 * time.Minute, defensive, 15 * time.Second},
		{"Arena Grand Master", common.ArenaGrandMaster, core.CooldownTypeSurvival, 9 * time.Minute, defensive, 20 * time.Second},
		{"Mark of Resolution", common.MarkOfResolution, core.CooldownTypeSurvival, 5 * time.Minute, defensive, 10 * time.Second},
		{"Talisman of Arathor", common.TalismanOfArathor, core.CooldownTypeSurvival, 3 * time.Minute, arathi, 3 * time.Minute},
		{"Defiler's Talisman", common.DefilersTalisman, core.CooldownTypeSurvival, 3 * time.Minute, arathi, 3 * time.Minute},
		{"Talisman of Arathor (48)", common.TalismanOfArathor48, core.CooldownTypeSurvival, 3 * time.Minute, arathi, 3 * time.Minute},
		{"Defiler's Talisman (48)", common.DefilersTalisman48, core.CooldownTypeSurvival, 3 * time.Minute, arathi, 3 * time.Minute},
		{"Lifestone", common.Lifestone, core.CooldownTypeSurvival, 8 * time.Minute, defensive, 20 * time.Second},
		{"Ankh of Life", common.AnkhOfLife, core.CooldownTypeSurvival, 5 * time.Minute, conjured, 2 * time.Minute},
		{"Behemoth Bones", common.BehemothBones, core.CooldownTypeSurvival, 5 * time.Minute, defensive, 20 * time.Second},
		{"Major Recombobulator", common.MajorRecombobulator, core.CooldownTypeSurvival, 5 * time.Minute, conjured, 2 * time.Minute},
		{"Earthen Sigil", common.EarthenSigil, core.CooldownTypeMana, 3 * time.Minute, nil, 0},
		{"Heart of the Scale", common.HeartOfTheScale, core.CooldownTypeDPS, 30 * time.Minute, nil, 0},
		{"Thunderbrew's Boot Flask", common.BootFlask, core.CooldownTypeDPS, 5 * time.Minute, nil, 0},
	} {
		_, m := newForeverMageTank(t, c.id)
		use := m.GetInitialMajorCooldown(core.ActionID{ItemID: c.id})
		if use.Spell == nil {
			t.Errorf("%s has no use", c.name)
			continue
		}
		if use.Type != c.cdType || use.Spell.CD.Duration != c.cooldown || use.Spell.SharedCD.Duration != c.shared {
			t.Errorf("%s is type %d with %v and %v shared, want %d with %v and %v", c.name, use.Type, use.Spell.CD.Duration, use.Spell.SharedCD.Duration,
				c.cdType, c.cooldown, c.shared)
		}
		if c.category != nil && use.Spell.SharedCD.Timer != c.category(m.GetCharacter()) {
			t.Errorf("%s shares another category's cooldown", c.name)
		}
	}
}

// A use's buff gives its stats for its time, and takes them off again.
func TestForeverTankTrinketBuffs(t *testing.T) {
	resistances := func(amount float64) stats.Stats {
		return stats.Stats{stats.ArcaneResistance: amount, stats.FireResistance: amount, stats.FrostResistance: amount,
			stats.NatureResistance: amount, stats.ShadowResistance: amount}
	}
	for _, c := range []struct {
		aura     string
		id       int32
		duration time.Duration
		bonus    stats.Stats
	}{
		{"Stabilized", common.DefendersGripStabilizer, 15 * time.Second, stats.Stats{stats.Block: 8}},
		{"Lucky Shovelnose Snout", common.LuckyShovelnoseTuft, 15 * time.Second, stats.Stats{stats.Dodge: 5}},
		{"Toy Soldier", common.ToySoldier, 20 * time.Second, stats.Stats{stats.Dodge: 3}},
		{"Heart of the Mountain", common.SmokingHeart, 20 * time.Second, stats.Stats{stats.Armor: 520, stats.BonusArmor: 520}},
		{"Prismstone", common.Prismcharm, 30 * time.Second, resistances(27)},
		{"Fearless", common.GlimmeringMithrilInsignia, 30 * time.Second, resistances(10)},
		{"Heart of the Scale", common.HeartOfTheScale, 5 * time.Minute, stats.Stats{stats.FireResistance: 20}},
	} {
		sim, m := newForeverMageTank(t, c.id)
		buff := m.GetAura(c.aura)
		before := m.GetStats()
		if !m.GetMajorCooldown(core.ActionID{ItemID: c.id}).Spell.Cast(sim, &m.Unit) {
			t.Fatalf("%s didn't cast", c.aura)
		}
		if buff.Duration != c.duration {
			t.Errorf("%s lasts %v, want %v", c.aura, buff.Duration, c.duration)
		}
		for stat, want := range c.bonus {
			if got := m.GetStats()[stat] - before[stat]; math.Abs(got-want) > 1e-6 {
				t.Errorf("%s gives %.1f %s, want %.1f", c.aura, got, stats.Stat(stat).StatName(), want)
			}
		}
		buff.Deactivate(sim)
		for stat := range c.bonus {
			if got := m.GetStats()[stat] - before[stat]; math.Abs(got) > 1e-6 {
				t.Errorf("%s leaves %.1f %s", c.aura, got, stats.Stat(stat).StatName())
			}
		}
	}
}

// Seed of Eternity (1308118): each heal we take gets 252 times its coefficient more.
func TestForeverSeedOfEternity(t *testing.T) {
	sim, m := newForeverMageTank(t, common.SeedOfEternity)
	heal := m.GetOrRegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 900100},
		SpellSchool:      core.SpellSchoolHoly,
		ProcMask:         core.ProcMaskEmpty,
		DamageMultiplier: 1,
		BonusCoefficient: 0.5,
	})
	healed := func() float64 { return heal.CalcHealing(sim, &m.Unit, 1000, heal.OutcomeHealing).Damage }
	before := healed()
	m.GetMajorCooldown(core.ActionID{ItemID: common.SeedOfEternity}).Spell.Cast(sim, &m.Unit)
	if got := healed() - before; math.Abs(got-126) > 1e-6 {
		t.Errorf("a heal with a 0.5 coefficient gets %.1f more, want 126", got)
	}
	if got := m.GetAura("Seed of Eternity").Duration; got != 20*time.Second {
		t.Errorf("Seed of Eternity lasts %v, want 20 sec", got)
	}
	m.GetAura("Seed of Eternity").Deactivate(sim)
	if got := healed() - before; math.Abs(got) > 1e-6 {
		t.Errorf("after Seed of Eternity a heal gets %.1f more, want none", got)
	}
}

// Mark of Tyranny (1287842): 620 max health and health for 15 sec. Its fade takes the 620 off both,
// down to 1 health.
func TestForeverMarkOfTyranny(t *testing.T) {
	sim, m := newForeverMageTank(t, common.MarkOfTyranny)
	use := m.GetMajorCooldown(core.ActionID{ItemID: common.MarkOfTyranny}).Spell
	buff := m.GetAura("Bastion of Tyranny")
	maxHealth := m.MaxHealth()
	for _, c := range []struct{ missing, lost, left float64 }{
		{missing: 500, lost: 100, left: maxHealth - 600},
		{missing: 0, lost: 0, left: maxHealth},
		{missing: maxHealth - 100, lost: 300, left: 1}, // at 100, up to 720, down to 420
	} {
		use.CD.Reset()
		use.SharedCD.Reset()
		m.GainHealth(sim, maxHealth, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
		m.RemoveHealth(sim, c.missing)
		if !use.Cast(sim, &m.Unit) {
			t.Fatal("Mark of Tyranny didn't cast")
		}
		if got := m.CurrentHealth(); math.Abs(m.MaxHealth()-maxHealth-620) > 1e-6 || math.Abs(got-(maxHealth-c.missing+620)) > 1e-6 {
			t.Errorf("under Bastion of Tyranny we have %.0f of %.0f health, want %.0f of %.0f", got, m.MaxHealth(), maxHealth-c.missing+620, maxHealth+620)
		}
		m.RemoveHealth(sim, c.lost)
		buff.Deactivate(sim)
		if got := m.CurrentHealth(); math.Abs(m.MaxHealth()-maxHealth) > 1e-6 || math.Abs(got-c.left) > 1e-6 {
			t.Errorf("after it we have %.0f of %.0f health, want %.0f of %.0f", got, m.MaxHealth(), c.left, maxHealth)
		}
	}
	if buff.Duration != 15*time.Second {
		t.Errorf("Bastion of Tyranny lasts %v, want 15 sec", buff.Duration)
	}
}

// The absorbs take the client's amount (base * (1 +- variance/2)) off hits of their schools.
func TestForeverTankTrinketAbsorbs(t *testing.T) {
	for _, c := range []struct {
		name     string
		id       int32
		duration time.Duration
		magic    bool
		lo, hi   float64
	}{
		{"Aura of Protection (19024)", common.ArenaGrandMaster, 20 * time.Second, true, 1012.5, 1687.5},
		{"Physical Protection (17759)", common.MarkOfResolution, 10 * time.Second, false, 546, 1014},
		{"Damage Absorb (20071)", common.TalismanOfArathor, 15 * time.Second, false, 693, 847},
		{"Damage Absorb (20072)", common.DefilersTalisman, 15 * time.Second, false, 693, 847},
		{"Damage Absorb (21115)", common.DefilersTalisman48, 15 * time.Second, false, 567.7, 692.3},
		{"Damage Absorb (21117)", common.TalismanOfArathor48, 15 * time.Second, false, 567.7, 692.3},
	} {
		sim, m := newForeverMageTank(t, c.id)
		use := m.GetMajorCooldown(core.ActionID{ItemID: c.id}).Spell
		buff := shieldAura(m, c.name)
		if buff == nil || buff.Duration != c.duration {
			t.Fatalf("no %v shield %s", c.duration, c.name)
		}
		lo, hi := math.Inf(1), math.Inf(-1)
		for range 400 {
			use.CD.Reset()
			use.SharedCD.Reset()
			use.Cast(sim, &m.Unit)
			if !c.magic {
				if got := bossHit(sim, m, core.SpellSchoolFire, 100); math.Abs(got-100) > 1e-6 {
					t.Fatalf("%s let %.1f of 100 Fire damage through, want all of it", c.name, got)
				}
			} else if got := bossHit(sim, m, core.SpellSchoolFire, 100); got > 1e-6 {
				t.Fatalf("%s let %.1f of 100 Fire damage through, want none", c.name, got)
			}
			absorbed := 5000 - bossHit(sim, m, core.SpellSchoolPhysical, 5000)
			if c.magic {
				absorbed += 100
			}
			if buff.IsActive() {
				t.Fatalf("%s is still up after it absorbed %.1f", c.name, absorbed)
			}
			lo, hi = min(lo, absorbed), max(hi, absorbed)
			m.GainHealth(sim, 1e6, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
		}
		spread := c.hi - c.lo
		if lo < c.lo-0.1 || hi > c.hi+0.1 || lo > c.lo+0.05*spread || hi < c.hi-0.05*spread {
			t.Errorf("%s absorbs %.1f to %.1f, want %.1f to %.1f", c.name, lo, hi, c.lo, c.hi)
		}
	}
}

// Uther's Strength (8397): 2% on each melee hit taken for a 216 damage shield (10368), 15 sec.
func TestForeverUthersStrength(t *testing.T) {
	sim, m := newForeverMageTank(t, common.UthersStrength)
	shield := shieldAura(m, "Uther's Light")
	if shield == nil || shield.Duration != 15*time.Second {
		t.Fatal("no 15 sec Uther's Light shield")
	}
	const hits = 40000
	procs := 0
	for range hits {
		takeSwing(sim, m, core.OutcomeParry)
		if shield.IsActive() {
			t.Fatal("a parried swing procced Uther's Strength")
		}
		takeSwing(sim, m, core.OutcomeHit)
		if !shield.IsActive() {
			continue
		}
		procs++
		if got := 1000 - bossHit(sim, m, core.SpellSchoolShadow, 1000); math.Abs(got-216) > 1e-6 {
			t.Fatalf("Uther's Light absorbs %.1f, want 216", got)
		}
		m.GainHealth(sim, 1e6, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
	}
	if rate := float64(procs) / hits; math.Abs(rate-0.02) > 0.003 {
		t.Errorf("Uther's Strength procced on %.2f%% of melee hits taken, want 2%%", 100*rate)
	}
}

// The heals heal us for the client's amount, and Major Recombobulator restores mana too.
func TestForeverTankTrinketHeals(t *testing.T) {
	for _, c := range []struct {
		name           string
		id             int32
		lo, hi         float64
		manaLo, manaHi float64
	}{
		{"Lifestone", common.Lifestone, 640, 960, 0, 0},
		{"Ankh of Life", common.AnkhOfLife, 810, 990, 0, 0},
		{"Behemoth Bones", common.BehemothBones, 479.75, 530.25, 0, 0},
		{"Major Recombobulator", common.MajorRecombobulator, 624.75, 1041.25, 228, 380},
	} {
		sim, m := newForeverMageTank(t, c.id)
		m.PseudoStats.SchoolBonusCritChance = [stats.SchoolLen]float64{}
		m.AddStatDynamic(sim, stats.SpellCrit, -1000) // no crits
		use := m.GetMajorCooldown(core.ActionID{ItemID: c.id}).Spell
		lo, hi, manaLo, manaHi := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for range 400 {
			use.CD.Reset()
			use.SharedCD.Reset()
			m.RemoveHealth(sim, 1100)
			m.SpendMana(sim, 400, m.NewManaMetrics(core.ActionID{SpellID: 900101}))
			health, mana := m.CurrentHealth(), m.CurrentMana()
			use.Cast(sim, &m.Unit)
			lo, hi = min(lo, m.CurrentHealth()-health), max(hi, m.CurrentHealth()-health)
			manaLo, manaHi = min(manaLo, m.CurrentMana()-mana), max(manaHi, m.CurrentMana()-mana)
			m.GainHealth(sim, 1e6, m.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
			m.AddMana(sim, 1e6, m.NewManaMetrics(core.ActionID{SpellID: 900101}))
		}
		within := func(what string, lo, hi, wantLo, wantHi float64) {
			if spread := wantHi - wantLo; lo < wantLo-0.01 || hi > wantHi+0.01 || lo > wantLo+0.05*spread || hi < wantHi-0.05*spread {
				t.Errorf("%s restores %.1f to %.1f %s, want %.1f to %.1f", c.name, lo, hi, what, wantLo, wantHi)
			}
		}
		within("health", lo, hi, c.lo, c.hi)
		within("mana", manaLo, manaHi, c.manaLo, c.manaHi)
	}
}

// runFor runs the sim's pending actions for d.
func runFor(sim *core.Simulation, d time.Duration) {
	for end := sim.CurrentTime + d; sim.CurrentTime < end; {
		sim.Step()
	}
}

// Earthen Sigil (24884): 40 mana every sec for 10 sec, once we're 400 short.
func TestForeverEarthenSigil(t *testing.T) {
	sim, m := newForeverMageTank(t, common.EarthenSigil)
	use := m.GetMajorCooldown(core.ActionID{ItemID: common.EarthenSigil})
	if use.ShouldActivate(sim, m.GetCharacter()) {
		t.Error("Earthen Sigil goes off at full mana")
	}
	m.SpendMana(sim, 450, m.NewManaMetrics(core.ActionID{SpellID: 900101}))
	if !use.ShouldActivate(sim, m.GetCharacter()) {
		t.Error("Earthen Sigil doesn't go off 450 mana short")
	}
	restored := func() (total float64, ticks int32) {
		for _, r := range m.Metrics.ToProto().Resources {
			if r.Id.GetItemId() == common.EarthenSigil {
				total += r.Gain
				ticks += r.Events
			}
		}
		return
	}
	use.Spell.Cast(sim, &m.Unit)
	runFor(sim, 15*time.Second)
	if total, ticks := restored(); math.Abs(total-400) > 1e-6 || ticks != 10 {
		t.Errorf("Earthen Sigil restores %.0f mana in %d ticks, want 400 in 10", total, ticks)
	}
}

// Heart of the Scale (17275): 20 Fire damage to whoever hits us in melee.
// Thunderbrew's Boot Flask (12257): 75 Fire damage a sec for 5 sec, twice that to Plants.
func TestForeverTankTrinketDamage(t *testing.T) {
	sim, m := newForeverMageTank(t, common.HeartOfTheScale)
	shield := m.GetSpell(core.ActionID{SpellID: 17275})
	casts := func(spell *core.Spell) int32 { return spell.SpellMetrics()[m.CurrentTarget.UnitIndex].Casts }
	takeSwing(sim, m, core.OutcomeHit)
	if got := casts(shield); got != 0 {
		t.Errorf("Heart of the Scale's shield hit back %d times before its use", got)
	}
	m.GetMajorCooldown(core.ActionID{ItemID: common.HeartOfTheScale}).Spell.Cast(sim, &m.Unit)
	for range 200 {
		takeSwing(sim, m, core.OutcomeHit)
		takeSwing(sim, m, core.OutcomeDodge)
	}
	metrics := shield.SpellMetrics()[m.CurrentTarget.UnitIndex]
	if metrics.Casts != 200 || metrics.Hits == 0 || math.Abs(metrics.TotalDamage-20*float64(metrics.Hits)) > 1e-6 {
		t.Errorf("Heart of the Scale hit back %d times for %.1f over %d hits, want 200 times for 20 a hit", metrics.Casts, metrics.TotalDamage, metrics.Hits)
	}

	for _, c := range []struct {
		family proto.MobFamily
		damage float64
	}{{proto.MobFamily_MobFamilyUnknown, 75}, {proto.MobFamily_MobFamilyPlant, 150}} {
		sim, m := newForeverMageTank(t, common.BootFlask)
		m.CurrentTarget.MobFamily = c.family
		breath := m.GetSpell(core.ActionID{SpellID: 12278})
		use := m.GetMajorCooldown(core.ActionID{ItemID: common.BootFlask}).Spell
		for range 40 {
			use.CD.Reset()
			use.Cast(sim, &m.Unit)
			runFor(sim, 6*time.Second)
		}
		metrics := breath.SpellMetrics()[m.CurrentTarget.UnitIndex]
		if metrics.Casts != 40*5 {
			t.Errorf("the flask breathed %d times in 40 uses, want 200", metrics.Casts)
		}
		// Uncrit hits, of which some are partly resisted.
		hits := metrics.Hits
		if most := (metrics.TotalDamage - metrics.TotalCritDamage) / float64(hits); hits == 0 || most > c.damage+1e-6 || most < 0.8*c.damage {
			t.Errorf("a breath deals %.1f, want %.0f less resists", most, c.damage)
		}
	}
}
