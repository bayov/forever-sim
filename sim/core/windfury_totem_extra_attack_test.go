package core

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/sim/core/stats"
)

func init() {
	RegisterAgentFactory(
		proto.Player_Warrior{},
		proto.Spec_SpecWarrior,
		NewFakeWindfuryUser,
		func(player *proto.Player, spec interface{}) {
			playerSpec, ok := spec.(*proto.Player_Warrior)
			if !ok {
				panic("Invalid spec value for Warrior!")
			}
			player.Spec = playerSpec
		},
	)
}

// FakeWindfuryUser carries Windfury Totem (rank 3) and records each main hand white hit's extra
// attack source as it lands.
type FakeWindfuryUser struct {
	Character

	Windfury *Aura
	hits     []windfuryProbeHit
}

type windfuryProbeHit struct {
	at       time.Duration
	source   ActionID
	totem    bool // IsWindfuryTotemAttack when the hit landed
	extraHit bool // IsExtraAttack when the hit landed
}

func (fw *FakeWindfuryUser) GetCharacter() *Character { return &fw.Character }
func (fw *FakeWindfuryUser) ApplyTalents()            {}
func (fw *FakeWindfuryUser) Reset(_ *Simulation)      { fw.hits = nil }
func (fw *FakeWindfuryUser) OnGCDReady(_ *Simulation) {}

func (fw *FakeWindfuryUser) Initialize() {
	fw.Windfury = WindfuryTotemBuffAura(&fw.Character, 3, "Windfury Totem Raid", ActionID{SpellID: WindfuryTotemSpellId[3]})
	fw.RegisterAura(Aura{
		Label:    "Windfury probe",
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.ProcMask != ProcMaskMeleeMHAuto { // the white hit lands as a copy of the swing spell
				return
			}
			aa := &fw.AutoAttacks
			fw.hits = append(fw.hits, windfuryProbeHit{sim.CurrentTime, aa.ExtraAttackSource(), aa.IsWindfuryTotemAttack(), aa.IsExtraAttack()})
		},
	})
}

func NewFakeWindfuryUser(char *Character, _ *proto.Player) Agent {
	fw := &FakeWindfuryUser{Character: *char}
	fw.EnableAutoAttacks(fw, AutoAttackOptions{
		MainHand:       Weapon{SwingSpeed: 3.6, BaseDamageMin: 100, BaseDamageMax: 100},
		AutoSwingMelee: true,
	})
	return fw
}

func setupWindfurySim(t *testing.T) (*Simulation, *FakeWindfuryUser) {
	t.Helper()
	sim := NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 7, Ruleset: proto.Ruleset_RulesetForever},
		Raid: &proto.Raid{
			Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Name:      "Warrior",
					Class:     proto.Class_ClassWarrior,
					Level:     60,
					Consumes:  &proto.Consumes{},
					Buffs:     &proto.IndividualBuffs{},
					Spec:      &proto.Player_Warrior{},
					Equipment: &proto.EquipmentSpec{},
					Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
				}},
				Buffs: &proto.PartyBuffs{},
			}},
		},
		Encounter: &proto.Encounter{
			Targets:  []*proto.Target{{Name: "target", Level: 60, MobType: proto.MobType_MobTypeHumanoid}},
			Duration: 600,
		},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()
	fw := sim.Raid.Parties[0].Players[0].(*FakeWindfuryUser)
	stepSwingSim(t, sim, time.Second)
	return sim, fw
}

// rollWindfury hands the totem landed hits of spell, a fifth of a second apart (past its 100 ms
// cooldown), until it procs; it returns false if 200 hits don't proc it. Each hit lands as an
// extra attack from source, unless source is zero.
func rollWindfury(t *testing.T, sim *Simulation, fw *FakeWindfuryUser, spell *Spell, source ActionID) bool {
	t.Helper()
	aa := &fw.AutoAttacks
	for range 200 {
		stepSwingSim(t, sim, sim.CurrentTime+200*time.Millisecond)
		pending, stored := len(aa.mh.extraSourcesPending), len(aa.mh.extraSourcesStored)
		result := spell.NewResult(fw.CurrentTarget)
		result.Outcome = OutcomeHit
		outer := aa.mh.extraSource
		aa.mh.extraSource = source
		fw.Windfury.OnSpellHitDealt(fw.Windfury, sim, spell, result)
		aa.mh.extraSource = outer
		if len(aa.mh.extraSourcesPending) > pending || len(aa.mh.extraSourcesStored) > stored {
			return true
		}
	}
	return false
}

// Every Windfury Totem extra swing reads as one when it lands, whichever hit launched it: a white
// swing, a main hand ability that rolls the totem (standards 17), or one cast with a stop attack
// macro, whose extra swing is stored for the next swing.
func TestWindfuryTotemAttackRecognized(t *testing.T) {
	for _, c := range []struct {
		name  string
		spell func(fw *FakeWindfuryUser) *Spell
	}{
		{"white swing", func(fw *FakeWindfuryUser) *Spell { return fw.AutoAttacks.MHAuto() }},
		{"Heroic Strike", func(fw *FakeWindfuryUser) *Spell {
			return &Spell{ActionID: ActionID{SpellID: 11567}, ProcMask: ProcMaskMeleeMHSpecial, Unit: &fw.Unit}
		}},
		{"Heroic Strike with a stop attack macro", func(fw *FakeWindfuryUser) *Spell {
			return &Spell{ActionID: ActionID{SpellID: 11567}, ProcMask: ProcMaskMeleeMHSpecial, Flags: SpellFlagBatchStopAttackMacro, Unit: &fw.Unit}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, fw := setupWindfurySim(t)
			for proc := 0; proc < 5; proc++ {
				if !rollWindfury(t, sim, fw, c.spell(fw), ActionID{}) {
					t.Fatalf("no Windfury Totem proc in 200 landed hits")
				}
				procAt := sim.CurrentTime
				fw.hits = fw.hits[:0]
				// A stored swing waits for the next swing; the others swing at once.
				stepSwingSim(t, sim, max(procAt, fw.AutoAttacks.MainhandSwingAt())+50*time.Millisecond)
				found := false
				for _, h := range fw.hits {
					if h.source == (ActionID{SpellID: WindfuryBuffSpellId[3]}) {
						found = true
						if !h.totem || !h.extraHit {
							t.Errorf("a Windfury Totem swing at %v reads totem=%v extra=%v, want both", h.at, h.totem, h.extraHit)
						}
					} else if h.totem {
						t.Errorf("a swing from %v at %v reads as a Windfury Totem swing", h.source, h.at)
					}
				}
				if !found {
					t.Fatalf("the Windfury Totem swing from the proc at %v never landed with its source", procAt)
				}
			}
		})
	}
}

// EV-0008: under Forever an extra attack rolls Windfury Totem like any main hand swing, whatever
// proc gave it (34 of 216 extra attack swings in wowsims/forever's logs after the 2026-11-13
// hotfix): Hand of Justice, Sword Specialization, Thrash and a stored attack. A normal swing too.
func TestWindfuryTotemExtraAttacksRoll(t *testing.T) {
	sim, fw := setupWindfurySim(t)
	mh := fw.AutoAttacks.MHAuto()
	for _, source := range []ActionID{
		{SpellID: 15601}, // Hand of Justice
		{SpellID: 13964}, // Sword Specialization
		{SpellID: 12815}, // Sword Specialization (warrior)
		{SpellID: 21919}, // Thrash, and the stored attacks' aura
		{},               // a normal swing
	} {
		if !rollWindfury(t, sim, fw, mh, source) {
			t.Errorf("a swing from %v never rolled Windfury Totem in 200 hits", source)
		}
	}
}

// The totem's own extra swing lands in the instant of its proc, inside the 100 ms cooldown that
// proc just started, so it never chains into another (wowsims/forever's drivers.go, EV-0008).
func TestWindfuryTotemSwingDoesNotChain(t *testing.T) {
	sim, fw := setupWindfurySim(t)
	fw.Windfury.Activate(sim)
	fw.hits = nil
	for at := 10 * time.Second; at <= 590*time.Second; at += 10 * time.Second {
		stepSwingSim(t, sim, at)
	}
	last, swings := -time.Hour, 0
	for _, h := range fw.hits {
		if !h.totem {
			continue
		}
		swings++
		if h.at-last < 100*time.Millisecond {
			t.Errorf("Windfury Totem swings at %v and %v: one chained into the other", last, h.at)
		}
		last = h.at
	}
	if swings < 20 {
		t.Fatalf("only %d Windfury Totem swings in 590 sec", swings)
	}
}

// Under Forever Windfury Totem's +246 attack power reaches only the totem's own swing (user ruling
// 2026-12-23, Forever's Warcraft Logs: since the Nov 13-14 hotfixes the sheet attack power never
// rises with the strike, while its damage carries about +246). The extra swing is cast with it, and
// the character's attack power stays where it was, before and after: no ability, off-hand swing or
// next white swing gets it, whether a white swing or an ability procced the totem (until 2026-12-23
// an ability's proc kept a second charge for the next white swing within 1 sec).
func TestWindfuryTotemAttackPowerOwnHitOnly(t *testing.T) {
	for _, c := range []struct {
		name  string
		spell func(fw *FakeWindfuryUser) *Spell
	}{
		{"white swing", func(fw *FakeWindfuryUser) *Spell { return fw.AutoAttacks.MHAuto() }},
		{"Heroic Strike", func(fw *FakeWindfuryUser) *Spell {
			return &Spell{ActionID: ActionID{SpellID: 11567}, ProcMask: ProcMaskMeleeMHSpecial, Unit: &fw.Unit}
		}},
		{"Heroic Strike with a stop attack macro", func(fw *FakeWindfuryUser) *Spell {
			return &Spell{ActionID: ActionID{SpellID: 11567}, ProcMask: ProcMaskMeleeMHSpecial, Flags: SpellFlagBatchStopAttackMacro, Unit: &fw.Unit}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, fw := setupWindfurySim(t)
			base := fw.GetStat(stats.AttackPower)
			mh := fw.AutoAttacks.MHAuto()
			applyEffects := mh.ApplyEffects
			totemSwings, otherSwings := 0, 0
			mh.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
				bonus := fw.GetStat(stats.AttackPower) - base
				if fw.AutoAttacks.IsWindfuryTotemAttack() {
					totemSwings++
					if bonus != WindfuryBuffBonusAP[3] {
						t.Errorf("a Windfury Totem swing at %v is cast with %+.0f attack power, want %+.0f", sim.CurrentTime, bonus, WindfuryBuffBonusAP[3])
					}
				} else {
					otherSwings++
					if bonus != 0 {
						t.Errorf("a swing from %v at %v is cast with %+.0f attack power, want none", fw.AutoAttacks.ExtraAttackSource(), sim.CurrentTime, bonus)
					}
				}
				applyEffects(sim, target, spell)
			}
			for proc := 0; proc < 5; proc++ {
				if !rollWindfury(t, sim, fw, c.spell(fw), ActionID{}) {
					t.Fatalf("no Windfury Totem proc in 200 landed hits")
				}
				if got := fw.GetStat(stats.AttackPower) - base; got != 0 {
					t.Errorf("at the proc at %v the attack power is %+.0f, want none", sim.CurrentTime, got)
				}
				// Past the totem's swing (stored ones wait for the next swing) and its landing.
				stepSwingSim(t, sim, max(sim.CurrentTime, fw.AutoAttacks.MainhandSwingAt())+50*time.Millisecond)
				if got := fw.GetStat(stats.AttackPower) - base; got != 0 {
					t.Errorf("after the Windfury Totem swing at %v the attack power is %+.0f, want none", sim.CurrentTime, got)
				}
			}
			if totemSwings < 5 || otherSwings == 0 {
				t.Errorf("%d Windfury Totem swings and %d others, want 5 and some", totemSwings, otherSwings)
			}
		})
	}
}

// Under Forever Windfury Totem's extra attack is its own strike (10610 in the logs), so it never
// takes a queued Heroic Strike, Cleave or Raptor Strike: the main hand's swing replacement isn't
// asked for it (user ruling 2026-12-30, Forever's Warcraft Logs: 64 of 9,712 warrior specials
// followed by a lone Heroic Strike or Cleave, chance level). Other extra attacks, like Hand of
// Justice's, still are.
func TestWindfuryTotemAttackSkipsQueuedSwing(t *testing.T) {
	sim, fw := setupWindfurySim(t)
	aa := &fw.AutoAttacks
	var asked []ActionID // the extra attack's source each time the replacement was asked during one
	aa.SetReplaceMHSwing(func(sim *Simulation, mhSwingSpell *Spell) *Spell {
		if aa.mh.extraAttacks > 0 {
			asked = append(asked, extraSourceAt(aa.mh.extraSources, 0))
		}
		return mhSwingSpell
	})
	heroicStrike := &Spell{ActionID: ActionID{SpellID: 11567}, ProcMask: ProcMaskMeleeMHSpecial, Unit: &fw.Unit}
	totem := ActionID{SpellID: WindfuryBuffSpellId[3]}
	for proc := 0; proc < 5; proc++ {
		if !rollWindfury(t, sim, fw, heroicStrike, ActionID{}) {
			t.Fatalf("no Windfury Totem proc in 200 landed hits")
		}
		fw.hits = fw.hits[:0]
		stepSwingSim(t, sim, sim.CurrentTime+50*time.Millisecond)
		landed := false
		for _, h := range fw.hits {
			landed = landed || h.source == totem
		}
		if !landed {
			t.Fatalf("the Windfury Totem swing from proc %d never landed", proc)
		}
	}
	for _, source := range asked {
		if source == totem {
			t.Errorf("a Windfury Totem extra attack asked for the queued swing replacement")
		}
	}

	asked = nil
	handOfJustice := ActionID{SpellID: 15601}
	aa.ExtraMHAttackProc(sim, 1, handOfJustice, aa.MHAuto())
	stepSwingSim(t, sim, sim.CurrentTime+50*time.Millisecond)
	if len(asked) != 1 || asked[0] != handOfJustice {
		t.Errorf("Hand of Justice's extra attack asked for the swing replacement with sources %v, want [%v]", asked, handOfJustice)
	}
}
