//go:build with_db

package common_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
	"github.com/wowsims/classic/sim/mage"
)

// A level 60 talentless warrior on ruleset holding weapon in the main hand, against a target of family.
func newWarriorWith(t *testing.T, ruleset proto.Ruleset, weapon int32, family proto.MobFamily) (*core.Simulation, *core.Character) {
	t.Helper()
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[proto.ItemSlot_ItemSlotMainHand].Id = weapon
	return newWarriorWearing(t, ruleset, specs, family)
}

// A level 60 talentless warrior on ruleset wearing specs (one per slot), against a target of family.
func newWarriorWearing(t *testing.T, ruleset proto.Ruleset, specs []*proto.ItemSpec, family proto.MobFamily) (*core.Simulation, *core.Character) {
	t.Helper()
	player := &proto.Player{
		Race:      proto.Race_RaceHuman,
		Class:     proto.Class_ClassWarrior,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Spec:      &proto.Player_Warrior{Warrior: &proto.Warrior{Options: &proto.Warrior_Options{}}},
		Rotation:  &proto.APLRotation{},
	}
	target := core.NewDefaultTarget()
	target.MobFamily = family
	s := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  &proto.Encounter{Duration: 600, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: ruleset, RandomSeed: 1},
	}, simsignals.CreateSignals())
	s.Reset()
	s.PrePull()
	return s, s.Raid.Parties[0].Players[0].GetCharacter()
}

// The share of n landed main hand white swings, each dealing damage, that cast a spell, other than
// those ignored, or put up an aura.
func procShare(s *core.Simulation, c *core.Character, n int, ignore ...int32) float64 {
	mhAuto := c.AutoAttacks.MHAuto()
	casts := func() (total int32) {
		for _, spell := range c.Spellbook {
			if spell == mhAuto || slices.Contains(ignore, spell.ActionID.SpellID) {
				continue
			}
			for _, m := range spell.SpellMetrics() {
				total += m.Casts
			}
		}
		return total
	}
	procs := 0
	for range n {
		for _, aura := range c.GetAuras() {
			if aura.IsActive() && !aura.IsPermanent() {
				aura.Deactivate(s)
			}
		}
		before := casts()
		c.OnSpellHitDealt(s, mhAuto, &core.SpellResult{Target: s.GetTargetUnit(0), Outcome: core.OutcomeHit, Damage: 1})
		proc := casts() > before
		for _, aura := range c.GetAuras() {
			if aura.IsActive() && !aura.IsPermanent() {
				proc = true
			}
		}
		if proc {
			procs++
		}
	}
	return float64(procs) / float64(n)
}

// The weapons our level 60 presets wear proc under Forever at the procs per minute wowsims/forever
// measured on Warcraft Logs, priced on the weapon's speed, and at their Classic rate otherwise.
func TestForeverWeaponProcRates(t *testing.T) {
	const n = 40000
	for _, c := range []struct {
		name             string
		item             int32
		forever, classic float64 // procs per minute
		ignore           []int32 // the item's spells that are not its proc
	}{
		{"Felstriker (EV-0136)", common.Felstriker, 0.5, 1, nil},
		{"Brain Hacker (EV-0132)", common.BrainHacker, 0.95, 0, nil},
		{"Destiny (user ruling 2026-12-27)", common.Destiny, 1, 1, nil},
		{"Deathbringer (EV-0292, user ruling 2026-12-27)", common.Deathbringer, 2, 1, nil},
		{"Teebu's Blazing Longsword (user ruling 2026-12-27)", common.TeebusBlazingLongsword, 1.95, 1, nil},
		{"Doombringer (EV-0318, user ruling 2026-12-27)", common.Doombringer, 0.95, 0, nil},
		{"Yjn'raathma (user ruling 2026-12-27)", common.Yjnraathma, 2, 0, nil},
		{"Amalgamation Splitter (user ruling 2026-12-27)", common.AmalgamationSplitter, 2.25, 0, nil},
		{"Sword of Zeal (EV-0175)", common.SwordOfZeal, 2, 1, nil},
		{"Alcor's Sunrazor (EV-0221)", common.AlcorsSunrazor, 1.95, 1, nil},
		{"Ebon Hilt of Marduk (EV-0234)", common.EbonHiltOfMarduk, 1.95, 1, nil},
		{"Hand of Edward the Odd (EV-0234)", common.HandOfEdwardTheOdd, 1.15, 1, nil},
		{"Seeping Willow (EV-0003)", common.SeepingWillow, 2.1, 0.5, nil},
		{"Electrified Dagger (EV-0183)", common.ElectrifiedDagger, 1.35, 1.4, nil},
		{"Witchfury (EV-0136)", common.Witchfury, 1, 0, nil},
		{"Soul Breaker (EV-0234)", common.SoulBreaker, 1.85, 0, nil},
		{"Shimmering Platinum Warhammer (EV-0177)", common.ShimmeringPlatinumWarhammer, 2.05, 0, nil},
		{"Iceblade Hacker (EV-0136)", common.IcebladeHacker, 2, 0, []int32{1298414}},
		{"Heart of Wyrmthalak (EV-0133)", common.HeartOfWyrmthalak, 1.95, 0.4, nil},
		{"The Chief's Enforcer (EV-0136, user ruling 2026-12-01)", common.TheChiefsEnforcer, 1, 0, nil},
		{"Secare'alas (EV-0293, user ruling 2026-12-23)", common.SecarealasEdgeOfShattering, 2.9, 0, nil},
		{"Malown's Slam (EV-0150, user ruling 2026-12-23)", common.MalownsSlam, 2, 0, nil},
		// Weapons the sim had no effect for (forever_item_procs_ev.go).
		{"Ripsaw (EV-0022)", 9478, 2, 0, nil},
		{"Sword of Dismemberment (EV-0024)", 287005, 0.6, 0, nil},
		{"Winter's Bite (EV-0186)", 10623, 2.95, 0, nil},
		{"Night Reaver (EV-0136)", 1318, 1.7, 0, nil},
	} {
		for _, r := range []struct {
			ruleset proto.Ruleset
			ppm     float64
		}{{proto.Ruleset_RulesetForever, c.forever}, {proto.Ruleset_RulesetClassic, c.classic}} {
			s, ch := newWarriorWith(t, r.ruleset, c.item, proto.MobFamily_MobFamilyUnknown)
			want := r.ppm * ch.AutoAttacks.MH().SwingSpeed / 60
			got := procShare(s, ch, n, c.ignore...)
			if math.Abs(got-want)*n > 4*math.Sqrt(want*n)+1 {
				t.Errorf("%s on %v: procs on %.4f of hits, want %.4f (%.2f PPM)", c.name, r.ruleset, got, want, r.ppm)
			}
		}
	}
}

// Eskhandar's Left Claw procs 2 times a minute under Forever (EV-0293, user ruling 2026-12-26) and 1
// on Classic, on the off hand's own hits; the main hand's never proc it.
func TestForeverEskhandarsLeftClawRate(t *testing.T) {
	const n = 40000
	for _, c := range []struct {
		ruleset proto.Ruleset
		ppm     float64
	}{{proto.Ruleset_RulesetForever, 2}, {proto.Ruleset_RulesetClassic, 1}} {
		specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
		for i := range specs {
			specs[i] = &proto.ItemSpec{}
		}
		specs[proto.ItemSlot_ItemSlotMainHand].Id = 19352 // Chromatically Tempered Sword, no effect
		specs[proto.ItemSlot_ItemSlotOffHand].Id = common.EskhandarsLeftClaw
		s, ch := newWarriorWearing(t, c.ruleset, specs, proto.MobFamily_MobFamilyUnknown)
		rake := ch.GetSpell(core.ActionID{SpellID: 22639})
		if rake == nil || ch.AutoAttacks.OH().SwingSpeed == 0 {
			t.Fatalf("%v: no Eskhandar's Rake or no off hand", c.ruleset)
		}
		target := s.GetTargetUnit(0)
		casts := func() int32 { return rake.SpellMetrics()[target.UnitIndex].Casts }
		for range n {
			ch.OnSpellHitDealt(s, ch.AutoAttacks.MHAuto(), &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
		}
		if got := casts(); got != 0 {
			t.Errorf("%v: %d procs from main hand hits, want none", c.ruleset, got)
		}
		for range n {
			ch.OnSpellHitDealt(s, ch.AutoAttacks.OHAuto(), &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
		}
		want := c.ppm * ch.AutoAttacks.OH().SwingSpeed / 60 * n
		if got := float64(casts()); math.Abs(got-want) > 4*math.Sqrt(want) {
			t.Errorf("%v: %.0f procs from %d off hand hits, want about %.0f (%.0f PPM)", c.ruleset, got, n, want, c.ppm)
		}
	}
}

// Eskhandar's Rake bleeds for 21 every 1 sec for 5 sec under Forever (user ruling 2026-12-26), its
// ticks crit, and a new rake restarts it; on Classic it bleeds for 15 every 3 sec for 30 sec.
func TestForeverEskhandarsRake(t *testing.T) {
	for _, c := range []struct {
		ruleset    proto.Ruleset
		tick       float64
		ticks      int32
		tickLength time.Duration
	}{
		{proto.Ruleset_RulesetForever, 21, 5, time.Second},
		{proto.Ruleset_RulesetClassic, 15, 10, 3 * time.Second},
	} {
		s, ch := newWarriorWith(t, c.ruleset, common.EskhandarsLeftClaw, proto.MobFamily_MobFamilyUnknown)
		rake := ch.GetSpell(core.ActionID{SpellID: 22639})
		if rake == nil {
			t.Fatalf("%v: no Eskhandar's Rake", c.ruleset)
		}
		target := s.GetTargetUnit(0)
		dot := rake.Dot(target)
		if dot.NumberOfTicks != c.ticks || dot.TickLength != c.tickLength {
			t.Errorf("%v: %d ticks every %v, want %d every %v", c.ruleset, dot.NumberOfTicks, dot.TickLength, c.ticks, c.tickLength)
		}
		dot.Apply(s)
		if dot.SnapshotBaseDamage != c.tick {
			t.Errorf("%v: ticks for %v, want %v", c.ruleset, dot.SnapshotBaseDamage, c.tick)
		}
		s.CurrentTime += 2 * c.tickLength
		dot.Apply(s)
		if got, want := dot.RemainingDuration(s), time.Duration(c.ticks)*c.tickLength; got != want {
			t.Errorf("%v: a new rake leaves %v, want %v", c.ruleset, got, want)
		}
		dot.Deactivate(s)

		// Ticks crit under Forever only: tick 4,000 times at 50% crit.
		ch.AddStatDynamic(s, stats.MeleeCrit, 50*core.CritRatingPerCritChance)
		dot.Apply(s)
		const n = 4000
		for range n {
			dot.TickOnce(s)
		}
		m := rake.SpellMetrics()[target.UnitIndex]
		crits := float64(m.CritTicks) / n
		if c.ruleset == proto.Ruleset_RulesetForever && math.Abs(crits-0.5) > 0.05 {
			t.Errorf("Forever: %.3f of ticks crit, want about 0.5", crits)
		}
		if c.ruleset == proto.Ruleset_RulesetClassic && m.CritTicks != 0 {
			t.Errorf("Classic: %d ticks crit, want none", m.CritTicks)
		}
	}
}

// Destiny's Strength lasts 12 sec under Forever (SpellMisc 17152, DurationIndex 29, clients 70938
// and 71091; the Forever tooltip) and 10 sec on Classic.
func TestForeverDestinyDuration(t *testing.T) {
	for _, c := range []struct {
		ruleset proto.Ruleset
		want    time.Duration
	}{{proto.Ruleset_RulesetForever, 12 * time.Second}, {proto.Ruleset_RulesetClassic, 10 * time.Second}} {
		_, ch := newWarriorWith(t, c.ruleset, common.Destiny, proto.MobFamily_MobFamilyUnknown)
		aura := ch.GetAura("Destiny")
		if aura == nil {
			t.Fatalf("%v: no Destiny aura", c.ruleset)
		}
		if aura.Duration != c.want {
			t.Errorf("%v: Destiny lasts %v, want %v", c.ruleset, aura.Duration, c.want)
		}
	}
}

// EV-0119: Ironfoe procs on 3% of landed hits under Forever, 6% against an Orc, and at 0.8 PPM on
// Classic.
func TestForeverIronfoeChance(t *testing.T) {
	const n = 40000
	for _, c := range []struct {
		name    string
		ruleset proto.Ruleset
		family  proto.MobFamily
		want    float64
	}{
		{"Forever", proto.Ruleset_RulesetForever, proto.MobFamily_MobFamilyUnknown, 0.03},
		{"Forever vs an Orc", proto.Ruleset_RulesetForever, proto.MobFamily_MobFamilyOrc, 0.06},
		{"Classic", proto.Ruleset_RulesetClassic, proto.MobFamily_MobFamilyUnknown, 0.8 * 2.4 / 60},
	} {
		s, ch := newWarriorWith(t, c.ruleset, common.Ironfoe, c.family)
		got := procShare(s, ch, n)
		if math.Abs(got-c.want)*n > 4*math.Sqrt(c.want*n) {
			t.Errorf("Ironfoe on %s: procs on %.4f of hits, want %.4f", c.name, got, c.want)
		}
	}
}

// EV-0021: under Forever Dragon's Call procs 4.5 times a minute behind a 45 s cooldown, and its whelp
// is its owner's level.
func TestForeverDragonsCall(t *testing.T) {
	if common.DragonsCallForeverPPM != 4.5 || common.DragonsCallForeverICD != 45*time.Second {
		t.Errorf("Dragon's Call: %v PPM, %v cooldown, want 4.5 and 45s", common.DragonsCallForeverPPM, common.DragonsCallForeverICD)
	}
	for _, c := range []struct {
		ruleset proto.Ruleset
		level   int32
	}{{proto.Ruleset_RulesetForever, 60}, {proto.Ruleset_RulesetClassic, 55}} {
		_, ch := newWarriorWith(t, c.ruleset, common.DragonsCall, proto.MobFamily_MobFamilyUnknown)
		found := false
		for _, pet := range ch.PetAgents {
			if whelp, ok := pet.(*guardians.EmeraldDragonWhelp); ok {
				found = true
				if whelp.Level != c.level {
					t.Errorf("whelp on %v is level %d, want %d", c.ruleset, whelp.Level, c.level)
				}
			}
		}
		if !found {
			t.Errorf("no whelp on %v", c.ruleset)
		}
	}
}

// EV-0025: Blade of Eternal Darkness procs 1.8 times a minute on the cast time, at least 1.5 s.
func TestForeverBladeOfEternalDarknessChance(t *testing.T) {
	for _, c := range []struct {
		cast time.Duration
		want float64
	}{{0, 0.045}, {time.Second, 0.045}, {3 * time.Second, 0.09}} {
		if got := common.BladeOfEternalDarknessChance(c.cast); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v cast: %v, want %v", c.cast, got, c.want)
		}
	}
}

// The Forever item details wowsims/forever read off Warcraft Logs: Flame Wrath's ring (EV-0151),
// Masterwork Stormhammer's jumps (EV-0184), Barovian Family Sword's heal (EV-0179) and Shahram's
// spell weights (EV-0125).
func TestForeverItemDetails(t *testing.T) {
	if math.Abs(common.FlameWrathForeverMin-133.47) > 0.01 || math.Abs(common.FlameWrathForeverMax-174.53) > 0.01 {
		t.Errorf("Flame Wrath: %v to %v, want 133.47 to 174.53", common.FlameWrathForeverMin, common.FlameWrathForeverMax)
	}
	if common.MasterworkStormhammerForeverJump != 0.7 {
		t.Errorf("Masterwork Stormhammer jump: %v, want 0.7", common.MasterworkStormhammerForeverJump)
	}
	if common.BarovianFamilySwordForeverTickHeal != 49 {
		t.Errorf("Barovian Family Sword heal: %v, want 49", common.BarovianFamilySwordForeverTickHeal)
	}
	// Curse, Might, Fist, Blessing, Will, Flames.
	want := []float64{2, 2, 2, 2, 5, 7}
	got := make([]float64, 6)
	const n = 2000
	for i := range n {
		got[common.ShahramForeverSpell((float64(i)+0.5)/n)]++
	}
	for i := range want {
		if math.Abs(got[i]/n-want[i]/20) > 1e-9 {
			t.Errorf("Shahram spell %d: %v, want %v", i, got[i]/n, want[i]/20)
		}
	}
}

// Soulrip Staff procs 2 times a minute on the cast time of the harmful spell that lands, at least
// 1.5 sec (wowsims/forever EV-0297, user ruling 2026-12-23). So an instant Fire Blast that lands
// procs it 5% of the time.
func TestForeverSoulripStaffRate(t *testing.T) {
	s, m := newForeverMageWearing(t, proto.ItemSlot_ItemSlotMainHand, common.SoulripStaff)
	proc := m.GetSpell(core.ActionID{SpellID: 1307288})
	if proc == nil {
		t.Fatal("no Soulrip Staff proc spell")
	}
	var fireBlast *core.Spell
	for _, rank := range m.FireBlast {
		if rank != nil {
			fireBlast = rank
		}
	}
	refill := &core.ResourceMetrics{Type: proto.ResourceType_ResourceTypeMana}
	for range 4000 {
		s.CurrentTime += 10 * time.Second
		m.AddMana(s, m.MaxMana(), refill)
		if !fireBlast.Cast(s, m.CurrentTarget) {
			t.Fatal("Fire Blast didn't cast")
		}
	}
	fb := fireBlast.SpellMetrics()[m.CurrentTarget.UnitIndex]
	want := float64(fb.Hits+fb.Crits) * 0.05
	if got := float64(proc.SpellMetrics()[m.CurrentTarget.UnitIndex].Casts); math.Abs(got-want) > 4*math.Sqrt(want) {
		t.Errorf("%.0f Soulrip Staff procs from %d landed Fire Blasts, want about %.0f", got, fb.Hits+fb.Crits, want)
	}
}

// Highborne Research Tablet (EV-0131, user ruling 2027-01-01): 2.95 procs a minute, a weapon hit on its
// weapon's speed and a spell on its cast time, 1.5 sec at least. A hit without damage and Thunder Clap
// roll nothing. Each proc deals 69 to 81 before crits.
func TestForeverHighborneResearchTablet(t *testing.T) {
	const n, ppm, procID = 40000, 2.95, 1265634
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[proto.ItemSlot_ItemSlotMainHand].Id = common.LightcrestHammer
	specs[proto.ItemSlot_ItemSlotTrinket1].Id = common.HighborneResearchTablet
	s, c := newWarriorWearing(t, proto.Ruleset_RulesetForever, specs, proto.MobFamily_MobFamilyUnknown)
	var proc *core.Spell
	for _, spell := range c.Spellbook {
		if spell.ActionID.SpellID == procID {
			proc = spell
		}
	}
	if proc == nil {
		t.Fatal("the tablet registers no proc")
	}
	target := s.GetTargetUnit(0)
	share := func(hit *core.Spell, damage float64) float64 {
		casts := func() int32 { return proc.SpellMetrics()[target.UnitIndex].Casts }
		before := casts()
		for range n {
			c.OnSpellHitDealt(s, hit, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: damage})
		}
		return float64(casts()-before) / n
	}
	spell := func(school core.SpellSchool, castTime time.Duration) *core.Spell {
		return &core.Spell{ProcMask: core.ProcMaskSpellDamage, SpellSchool: school, Unit: &c.Unit, CurCast: core.Cast{CastTime: castTime}}
	}
	for _, hit := range []struct {
		name   string
		spell  *core.Spell
		damage float64
		want   float64
	}{
		{"a white swing", c.AutoAttacks.MHAuto(), 1, ppm * c.AutoAttacks.MH().SwingSpeed / 60},
		{"a white swing for no damage", c.AutoAttacks.MHAuto(), 0, 0},
		{"an instant spell", spell(core.SpellSchoolFire, 0), 1, ppm * 1.5 / 60},
		{"a 3 sec spell", spell(core.SpellSchoolFire, 3*time.Second), 1, ppm * 3 / 60},
		{"a spell for no damage", spell(core.SpellSchoolFire, 0), 0, 0},
		{"Thunder Clap", spell(core.SpellSchoolPhysical, 0), 1, 0},
	} {
		if got := share(hit.spell, hit.damage); math.Abs(got-hit.want) > 4*math.Sqrt(hit.want*(1-hit.want)/n) {
			t.Errorf("%s procs it %.4f of the time, want %.4f", hit.name, got, hit.want)
		}
	}
}

// A Forever mage on three targets, wearing item in slot.
func newForeverMageOnThree(t *testing.T, slot proto.ItemSlot, item int32) (*core.Simulation, *mage.Mage) {
	t.Helper()
	specs := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range specs {
		specs[i] = &proto.ItemSpec{}
	}
	specs[slot].Id = item
	player := &proto.Player{
		Race:      proto.Race_RaceGnome,
		Class:     proto.Class_ClassMage,
		Level:     60,
		Equipment: &proto.EquipmentSpec{Items: specs},
		Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:  &proto.APLRotation{},
	}
	s := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter: &proto.Encounter{Duration: 100000,
			Targets: []*proto.Target{core.NewDefaultTarget(), core.NewDefaultTarget(), core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1},
	}, simsignals.CreateSignals())
	s.Reset()
	s.PrePull()
	return s, s.Raid.Parties[0].Players[0].(*mage.Mage)
}

// An area channel's waves roll no chance on harmful spellcast proc. Its cast rolls Soulrip Staff once
// for each enemy it lands on, priced on 1 sec, and the 1 sec cooldown keeps that to one proc a
// cast; it rolls no Prism of Duality (user ruling 2026-12-23).
func TestForeverSpellcastProcsOnAreaChannels(t *testing.T) {
	const n = 4000
	for _, c := range []struct {
		name   string
		slot   proto.ItemSlot
		item   int32
		procID int32
		chance float64 // a proc on each enemy the cast lands on
	}{
		{"Soulrip Staff", proto.ItemSlot_ItemSlotMainHand, common.SoulripStaff, 1307288, 2.0 / 60},
		{"Prism of Duality", proto.ItemSlot_ItemSlotTrinket1, common.PrismOfDuality, 1308128, 0},
	} {
		s, m := newForeverMageOnThree(t, c.slot, c.item)
		var blizzard *core.Spell
		for _, rank := range m.Blizzard {
			if rank != nil {
				blizzard = rank
			}
		}
		procs := func() (total int32) {
			for _, spell := range m.Spellbook {
				if spell.ActionID.SpellID == c.procID {
					for _, metric := range spell.SpellMetrics() {
						total += metric.Casts
					}
				}
			}
			return total
		}
		for range n {
			s.CurrentTime += 10 * time.Second
			for _, target := range s.Encounter.ActiveTargetUnits {
				m.OnSpellHitDealt(s, blizzard, &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
			}
		}
		if got := procs(); got != 0 {
			t.Errorf("%s: %d procs from %d waves on 3 enemies, want none", c.name, got, n)
		}
		manyProcCasts := 0
		for range n {
			s.CurrentTime += 10 * time.Second
			before := procs()
			core.AreaChannelCastHits(s, blizzard)
			if procs()-before > 1 {
				manyProcCasts++
			}
		}
		if manyProcCasts > 0 {
			t.Errorf("%s: %d casts procced more than once", c.name, manyProcCasts)
		}
		want := n * (1 - math.Pow(1-c.chance, 3))
		if got := float64(procs()); math.Abs(got-want) > 4*math.Sqrt(want)+0.5 {
			t.Errorf("%s: %.0f procs from %d casts on 3 enemies, want about %.0f", c.name, got, n, want)
		}
	}
}
