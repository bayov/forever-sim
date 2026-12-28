package core

import (
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
)

// setupConsumeSwingSim is setupSwingResetSim's dual-wielding fake with consumes, one second into
// the fight: the MH swung at 0 and is next due at 2.6s, the OH at 1.8s.
func setupConsumeSwingSim(t *testing.T, ruleset proto.Ruleset, consumes *proto.Consumes, rotation *proto.APLRotation) (*Simulation, *FakeSwingCaster) {
	t.Helper()
	if rotation == nil {
		rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	}
	sim := NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: ruleset},
		Raid: &proto.Raid{
			Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Name:      "Paladin",
					Class:     proto.Class_ClassPaladin,
					Level:     60,
					Consumes:  consumes,
					Buffs:     &proto.IndividualBuffs{},
					Spec:      &proto.Player_RetributionPaladin{},
					Equipment: &proto.EquipmentSpec{},
					Rotation:  rotation,
				}},
				Buffs: &proto.PartyBuffs{},
			}},
		},
		Encounter: &proto.Encounter{
			Targets:  []*proto.Target{{Name: "target", Level: 63, MobType: proto.MobType_MobTypeHumanoid}},
			Duration: 180,
		},
	}, simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()

	fc := sim.Raid.Parties[0].Players[0].(*FakeSwingCaster)
	stepSwingSim(t, sim, time.Second)
	return sim, fc
}

// Under Forever Oil of Immolation and the healing potions restart the melee swing timer on use: the
// main hand waits a full swing and the off hand half of one (user ruling 2026-12-27; Forever's
// Warcraft Logs, healing potions about 130 of 131 uses and the Oil 13 of 13; wowsims/forever
// EV-0334). Mana potions, Healthstones and explosives keep it, and Classic keeps it for all.
func TestForeverConsumesRestartSwingTimer(t *testing.T) {
	oil := &proto.MiscConsumes{OilOfImmolation: true}
	cases := []struct {
		name     string
		consumes *proto.Consumes
		item     ActionID
		restarts bool
	}{
		{"Major Healing Potion", &proto.Consumes{DefaultPotion: proto.Potions_MajorHealingPotion}, ActionID{ItemID: 13446}, true},
		{"Lesser Healing Potion", &proto.Consumes{DefaultPotion: proto.Potions_LesserHealingPotion}, ActionID{ItemID: 858}, true},
		{"Oil of Immolation", &proto.Consumes{MiscConsumes: oil}, OilOfImmolationActionID, true},
		{"Major Mana Potion", &proto.Consumes{DefaultPotion: proto.Potions_MajorManaPotion}, ActionID{ItemID: 13444}, false},
		{"Major Healthstone", &proto.Consumes{DefaultConjured: proto.Conjured_ConjuredMajorHealthstone}, ActionID{ItemID: 9421}, false},
		{"EZ-Thro Dark Bomb", &proto.Consumes{FillerExplosive: proto.Explosive_ExplosiveEZThroDarkBomb}, EZThroDarkBombActionID, false},
	}
	for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
		for _, c := range cases {
			sim, fc := setupConsumeSwingSim(t, ruleset, c.consumes, nil)
			aa := &fc.AutoAttacks
			spell := fc.GetSpell(c.item)
			if spell == nil {
				t.Fatalf("%v %s: not registered", ruleset, c.name)
			}
			mhBefore, ohBefore := aa.mh.swingAt, aa.oh.swingAt
			if !spell.Cast(sim, fc.CurrentTarget) {
				t.Fatalf("%v %s: could not be used", ruleset, c.name)
			}
			wantMH, wantOH := mhBefore, ohBefore
			if c.restarts && ruleset == proto.Ruleset_RulesetForever {
				wantMH, wantOH = sim.CurrentTime+aa.mh.curSwingDuration, sim.CurrentTime+aa.oh.curSwingDuration/2
			}
			if aa.mh.swingAt != wantMH || aa.oh.swingAt != wantOH {
				t.Errorf("%v %s at %v: MH next at %v and OH at %v, want %v and %v", ruleset, c.name, sim.CurrentTime, aa.mh.swingAt, aa.oh.swingAt, wantMH, wantOH)
			}
		}
	}
}

// Under Forever a rotation that autocasts its cooldowns uses Oil of Immolation right after a
// main-hand swing, so its swing restart costs the main hand nothing, and in Classic the moment
// Fire Shield ends (user ruling 2026-12-27).
func TestForeverOilOfImmolationAfterMainHandSwing(t *testing.T) {
	rotation := &proto.APLRotation{
		Type:         proto.APLRotation_TypeAPL,
		PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{Action: &proto.APLAction_AutocastOtherCooldowns{AutocastOtherCooldowns: &proto.APLActionAutocastOtherCooldowns{}}}}},
	}
	consumes := &proto.Consumes{MiscConsumes: &proto.MiscConsumes{OilOfImmolation: true}}
	for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
		sim, fc := setupConsumeSwingSim(t, ruleset, consumes, rotation)
		fc.DistanceFromTarget = oilOfImmolationRadius
		oil := fc.GetSpell(OilOfImmolationActionID)
		var uses []time.Duration
		var mhSwings []time.Duration
		for steps := 0; sim.CurrentTime < 60*time.Second; steps++ {
			if steps > 100000 {
				t.Fatalf("the sim did not reach 60s")
			}
			before := oil.SpellMetrics()[0].Casts
			sim.Step()
			if oil.SpellMetrics()[0].Casts > before {
				uses = append(uses, sim.CurrentTime)
				mhSwings = append(mhSwings, fc.AutoAttacks.mh.lastSwingAt)
			}
		}
		if len(uses) < 3 {
			t.Fatalf("%v: the oil was used %d times in 60s, want at least 3", ruleset, len(uses))
		}
		for i, at := range uses {
			if ruleset == proto.Ruleset_RulesetForever && mhSwings[i] != at {
				t.Errorf("Forever: use %d at %v, the main hand last swung at %v", i, at, mhSwings[i])
			}
			if i > 0 && ruleset == proto.Ruleset_RulesetClassic && at-uses[i-1] != 15*time.Second {
				t.Errorf("Classic: use %d %v after the one before, want 15s", i, at-uses[i-1])
			}
		}
	}
}

// Under Forever a restarting instant used before the pull delays each hand's first swing as it
// would mid-fight, the main hand a full swing from the use and the off hand half of one, never
// bringing one forward; a completed hard cast before the pull does the same, and Classic leaves
// the pull's swings alone (user ruling 2026-12-28; casts flagged to restart with no swing in the
// 10 sec before swung within 0.6 of a swing about 0.2% of the time).
func TestForeverPrePullCastRestartsSwingTimer(t *testing.T) {
	setup := func(ruleset proto.Ruleset) (*Simulation, *FakeSwingCaster) {
		sim := NewSim(&proto.RaidSimRequest{
			SimOptions: &proto.SimOptions{RandomSeed: 100, Ruleset: ruleset},
			Raid: &proto.Raid{
				Parties: []*proto.Party{{
					Players: []*proto.Player{{
						Name:      "Paladin",
						Class:     proto.Class_ClassPaladin,
						Level:     60,
						Consumes:  &proto.Consumes{DefaultPotion: proto.Potions_MajorHealingPotion},
						Buffs:     &proto.IndividualBuffs{},
						Spec:      &proto.Player_RetributionPaladin{},
						Equipment: &proto.EquipmentSpec{},
						Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
					}},
					Buffs: &proto.PartyBuffs{},
				}},
			},
			Encounter: &proto.Encounter{
				Targets:  []*proto.Target{{Name: "target", Level: 63, MobType: proto.MobType_MobTypeHumanoid}},
				Duration: 180,
			},
		}, simsignals.CreateSignals())
		sim.Reset()
		fc := sim.Raid.Parties[0].Players[0].(*FakeSwingCaster)
		return sim, fc
	}

	for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
		forever := ruleset == proto.Ruleset_RulesetForever
		for _, c := range []struct {
			name string
			at   time.Duration
			cast func(sim *Simulation, fc *FakeSwingCaster)
		}{
			{"Major Healing Potion", -time.Second, func(sim *Simulation, fc *FakeSwingCaster) {
				fc.GetSpell(ActionID{ItemID: 13446}).Cast(sim, fc.CurrentTarget)
			}},
			{"a completed hard cast", -time.Second, func(sim *Simulation, fc *FakeSwingCaster) {
				fc.Resetting.Cast(sim, fc.CurrentTarget)
				fc.Hardcast.OnComplete(sim, fc.CurrentTarget)
			}},
			// Long enough before the pull that the restart has run out by then.
			{"Major Healing Potion 10s out", -10 * time.Second, func(sim *Simulation, fc *FakeSwingCaster) {
				fc.GetSpell(ActionID{ItemID: 13446}).Cast(sim, fc.CurrentTarget)
			}},
		} {
			sim, fc := setup(ruleset)
			aa := &fc.AutoAttacks
			mhPull, ohPull := aa.mh.swingAt, aa.oh.swingAt
			sim.CurrentTime = c.at
			c.cast(sim, fc)

			wantMH, wantOH := mhPull, ohPull
			if forever {
				wantMH = max(mhPull, c.at+aa.mh.curSwingDuration)
				wantOH = max(ohPull, c.at+aa.oh.curSwingDuration/2)
			}
			if aa.mh.swingAt != wantMH || aa.oh.swingAt != wantOH {
				t.Errorf("%v %s at %v: MH first at %v and OH at %v, want %v and %v (at the pull %v and %v)",
					ruleset, c.name, c.at, aa.mh.swingAt, aa.oh.swingAt, wantMH, wantOH, mhPull, ohPull)
			}
			if forever && c.at == -time.Second && wantMH == mhPull {
				t.Errorf("%v %s: expected the restart to delay the first main-hand swing", ruleset, c.name)
			}
		}
	}
}
