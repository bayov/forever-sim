package dps

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// infernalLog is what the Infernal did over a sim's iterations.
type infernalLog struct {
	swings, misses, dodges, glances, crits, hits int
	hitDamage, glanceRatio, critRatio            float64
	firstSwings                                  []time.Duration
	immolations, immolationMisses                int
	immolationDamage                             []float64
	immolationGaps                               []time.Duration
	warlockPetIsInfernal                         bool
}

func simInfernal(t *testing.T, talents string, options *proto.WarlockOptions, raidBuffs *proto.RaidBuffs, buffs *proto.IndividualBuffs, debuffs *proto.Debuffs) *infernalLog {
	t.Helper()
	log := &infernalLog{}
	const weaponMid = (324 + 429) / 2.0
	core.EnvHooks = []func(env *core.Environment){func(env *core.Environment) {
		lock := env.Raid.Parties[0].Players[0].(*DpsWarlock)
		var infernal *core.Pet
		for _, pet := range lock.Pets {
			if pet.Name == "Infernal" {
				infernal = pet
			}
		}
		if infernal == nil {
			t.Fatalf("no Infernal")
		}
		if lock.ActivePet != nil && &lock.ActivePet.Pet == infernal {
			log.warlockPetIsInfernal = true
		}
		var lastImmolation time.Duration
		swung := false
		infernal.RegisterAura(core.Aura{
			Label:    "Infernal Test Log",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
				swung, lastImmolation = false, -1
			},
			OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				switch {
				case spell.ProcMask.Matches(core.ProcMaskMeleeMHAuto):
					if !swung {
						swung = true
						log.firstSwings = append(log.firstSwings, sim.CurrentTime)
					}
					log.swings++
					switch {
					case result.Outcome.Matches(core.OutcomeMiss):
						log.misses++
					case result.DidDodge():
						log.dodges++
					case result.DidGlance():
						log.glances++
						log.glanceRatio += result.Damage / weaponMid
					case result.DidCrit():
						log.crits++
						log.critRatio += result.Damage / weaponMid
					default:
						log.hits++
						log.hitDamage += result.Damage
					}
				case spell.ActionID.SpellID == 20153:
					log.immolations++
					if !result.Landed() {
						log.immolationMisses++
					} else {
						log.immolationDamage = append(log.immolationDamage, result.Damage)
					}
					if lastImmolation >= 0 {
						log.immolationGaps = append(log.immolationGaps, sim.CurrentTime-lastImmolation)
					}
					lastImmolation = sim.CurrentTime
				}
			},
		})
	}}
	defer func() { core.EnvHooks = nil }()

	options.Infernal = true
	player := &proto.Player{
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarlock,
		Level:         60,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: talents,
		Rotation:      &proto.APLRotation{},
		Buffs:         buffs,
		Spec:          &proto.Player_Warlock{Warlock: &proto.Warlock{Options: options}},
	}
	// No armor, so a hit is its damage before armor.
	target := &proto.Target{Level: 63, Stats: stats.Stats{}.ToFloatArray(), MobType: proto.MobType_MobTypeDemon}
	res := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, debuffs),
		Encounter:  &proto.Encounter{Duration: 120, Targets: []*proto.Target{target}},
		SimOptions: &proto.SimOptions{Ruleset: proto.Ruleset_RulesetForever, RandomSeed: 1, Iterations: 2000},
	})
	if res.Error != nil {
		t.Fatalf("sim: %s", res.Error.Message)
	}
	return log
}

func share(n, of int) float64 { return float64(n) / float64(of) }

// TestWarlockInfernal checks Inferno's Infernal against what Forever's logs show of it (two audits
// of the Hyjal, Ancient of Decay top Affliction parses, inferno.go): a swing every 2.86 sec for
// about 377 before armor, glancing 36 to 40% at about 0.66, missing about 9.5% and dodged about
// 5.6%, crits 1.9% at double damage, the first swing 1.4 to 3.7 sec into the fight, Immolation
// for a flat 55 Fire every 2.0 sec that never crits, misses about 17.5% and is 60 to 61 under
// Curse of the Elements.
func TestWarlockInfernal(t *testing.T) {
	log := simInfernal(t, "", &proto.WarlockOptions{}, &proto.RaidBuffs{}, &proto.IndividualBuffs{}, &proto.Debuffs{})
	if log.warlockPetIsInfernal {
		t.Errorf("the Infernal is the warlock's demon")
	}

	// 120 sec, first swing at 1.4 to 3.7: about 42 swings a fight at 2.86 sec.
	perFight := float64(log.swings) / 2000
	if want := 1 + (120-2.55)/2.86; math.Abs(perFight-want) > 0.6 {
		t.Errorf("%.2f swings a fight, want about %.2f (every 2.86 sec)", perFight, want)
	}
	if mean := log.hitDamage / float64(log.hits); math.Abs(mean-376.5) > 2 {
		t.Errorf("a normal hit for %.1f before armor, want about 377", mean)
	}
	for _, c := range []struct {
		what      string
		got, want float64
		tolerance float64
	}{
		{"glancing share", share(log.glances, log.swings), 0.38, 0.025},
		{"glancing damage", log.glanceRatio / float64(log.glances), 0.66, 0.02},
		// The logs' 9.5% miss and 5.6% dodge; the sim gives a level 60 player's, 8% and 4.6%.
		{"miss share", share(log.misses, log.swings), 0.095, 0.017},
		{"dodge share", share(log.dodges, log.swings), 0.056, 0.012},
		{"crit share", share(log.crits, log.swings), 0.019, 0.004},
		{"crit damage", log.critRatio / float64(log.crits), 2, 0.05},
		{"Immolation miss share", share(log.immolationMisses, log.immolations), 0.175, 0.01},
	} {
		if math.Abs(c.got-c.want) > c.tolerance {
			t.Errorf("%s %.3f, want %.3f ± %.3f", c.what, c.got, c.want, c.tolerance)
		}
	}

	var sum time.Duration
	for _, first := range log.firstSwings {
		// A swing lands a batch window after it starts.
		if first < 1400*time.Millisecond || first > 3700*time.Millisecond+core.SpellBatchWindow {
			t.Fatalf("first swing at %s, want 1.4 to 3.7 sec", first)
		}
		sum += first
	}
	if mean := sum.Seconds() / float64(len(log.firstSwings)); math.Abs(mean-2.55) > 0.1 {
		t.Errorf("first swing at %.2f sec on average, want about 2.5", mean)
	}

	for _, gap := range log.immolationGaps {
		if gap != 2*time.Second {
			t.Fatalf("Immolation %s after the last, want every 2.0 sec", gap)
		}
	}
	for _, damage := range log.immolationDamage {
		if damage != 55 {
			t.Fatalf("Immolation for %.1f, want a flat 55 (no crit)", damage)
		}
	}
	if perFight := float64(log.immolations) / 2000; math.Abs(perFight-60) > 1 {
		t.Errorf("%.1f Immolations a fight, want about 60", perFight)
	}

	coe := simInfernal(t, "", &proto.WarlockOptions{}, &proto.RaidBuffs{}, &proto.IndividualBuffs{}, &proto.Debuffs{CurseOfElements: true})
	for _, damage := range coe.immolationDamage {
		if damage < 60 || damage > 61 {
			t.Fatalf("Immolation under Curse of the Elements for %.1f, want 60 to 61", damage)
		}
	}
}

// TestWarlockInfernalBuffs checks that the raid buffs the Infernal one target at a time: with
// paladins and Gift of the Wild, Blessing of Might (133), Mark of the Wild's 16 Strength and Kings
// give it 2.86/14 x (133 + 2 x 17.6) = 34.4 more a hit. Forever's logs show one Infernal hit about
// 43 harder with Might, Kings and Mark of the Wild on it.
func TestWarlockInfernalBuffs(t *testing.T) {
	log := simInfernal(t, "", &proto.WarlockOptions{},
		&proto.RaidBuffs{GiftOfTheWild: proto.TristateEffect_TristateEffectImproved},
		&proto.IndividualBuffs{BlessingOfKings: true, BlessingOfWisdom: proto.TristateEffect_TristateEffectImproved},
		&proto.Debuffs{})
	want := 376.5 + 2.86/14*(133+2*math.Floor(16*1.1*10)/10)
	if mean := log.hitDamage / float64(log.hits); math.Abs(mean-want) > 2.5 {
		t.Errorf("a buffed normal hit for %.1f before armor, want about %.1f", mean, want)
	}
}

// TestWarlockInfernalLeavesTheDemon checks that the Infernal is not the warlock's demon: the
// Succubus stays out beside it, and Demonic Sacrifice's buff stays.
func TestWarlockInfernalLeavesTheDemon(t *testing.T) {
	for _, options := range []*proto.WarlockOptions{
		{Summon: proto.WarlockOptions_Succubus},
		{SacrificedPet: proto.WarlockOptions_Imp},
	} {
		options.Infernal = true
		sim, lock := newWarlockSim(t, "-0050003201-052", options)
		_ = sim
		if options.Summon == proto.WarlockOptions_Succubus && (lock.ActivePet != lock.Succubus || !lock.Succubus.IsEnabled()) {
			t.Errorf("with the Infernal the Succubus isn't out")
		}
		if options.SacrificedPet == proto.WarlockOptions_Imp {
			if aura := lock.DemonicSacrificeAuras[lock.Imp]; aura == nil || !aura.IsActive() {
				t.Errorf("with the Infernal Demonic Sacrifice's Imp buff is down")
			}
		}
		found := false
		for _, pet := range lock.Pets {
			if pet.Name == "Infernal" {
				found = pet.IsEnabled()
			}
		}
		if !found {
			t.Errorf("the Infernal isn't out")
		}
	}
}
