package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/simsignals"
	"github.com/wowsims/classic/tools/tankscore"
	"google.golang.org/protobuf/encoding/protojson"
	goproto "google.golang.org/protobuf/proto"
)

// The tank specs whose rotations have the defensive lines: the bench's requests, the UI's copies
// of their rotations (%s is the preset), the template and when it presses them.
var defensiveUseSpecs = []struct {
	req, apl string
	template Template
	timing   defensiveUseTiming
}{
	{"../tankbench/req/druid_bear_%s.json", "../../ui/feral_tank_druid/apls/%s.apl.json", druidTank{}, bearDefensiveUses},
	{"../tankbench/req/paladin_protection_%s.json", "../../ui/protection_paladin/apls/level60_%s.apl.json", paladinTank{}, paladinDefensiveUses},
	{"../tankbench/req/shaman_warden_%s.json", "../../ui/warden_shaman/apls/level60_%s.apl.json", shamanTank{}, wardenDefensiveUses},
	{"../tankbench/req/warrior_protection_%s.json", "../../ui/tank_warrior/apls/level60_%s.apl.json", warriorTank{}, warriorDefensiveUseAt},
}

func readProto(t *testing.T, path string, m goproto.Message) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, m); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// wearing is the request with only the item in its slot and no other trinket.
func wearing(base *proto.RaidSimRequest, slot proto.ItemSlot, item *proto.UIItem) *proto.RaidSimRequest {
	r := goproto.Clone(base).(*proto.RaidSimRequest)
	p := r.Raid.Parties[0].Players[0]
	slots := equipmentSlots(p.Equipment)
	slots[proto.ItemSlot_ItemSlotTrinket1], slots[proto.ItemSlot_ItemSlotTrinket2] = nil, nil
	slots[slot] = &proto.ItemSpec{Id: item.Id}
	if item.HandType == proto.HandType_HandTypeTwoHand {
		slots[proto.ItemSlot_ItemSlotOffHand] = nil
	}
	for i, s := range slots {
		if s == nil {
			slots[i] = &proto.ItemSpec{}
		}
	}
	p.Equipment = &proto.EquipmentSpec{Items: slots}
	return r
}

// Every open item of the pool whose use is a survival cooldown, which the autocast never presses in
// a tank score, has its line in tankDefensiveUses, and the twelve shipped rotations and the templates
// have those lines above their autocast. The items are found by building a character that wears them.
func TestTankDefensiveUses(t *testing.T) {
	sim.RegisterAll()
	const openPhase = 1
	db := &proto.UIDatabase{}
	readProto(t, "../../assets/database/db.json", db)
	data, err := os.ReadFile("item_pool.json")
	if err != nil {
		t.Fatal(err)
	}
	var pool itemPoolFile
	if err := json.Unmarshal(data, &pool); err != nil {
		t.Fatal(err)
	}
	open := map[int32]bool{}
	for _, row := range pool.Items {
		open[row.ID] = row.Phase <= openPhase
	}

	found, listed := map[int32]bool{}, map[int32]bool{}
	for _, use := range tankDefensiveUses {
		listed[use.id] = true
	}
	for _, spec := range defensiveUseSpecs {
		base := &proto.RaidSimRequest{}
		readProto(t, fmt.Sprintf(spec.req, "balanced"), base)
		class := base.Raid.Parties[0].Players[0].Class
		// A cooldown with a cast line of its own is no longer one of the autocast's.
		base.Raid.Parties[0].Players[0].Rotation = rotation(autocastOtherCooldowns(nil, ""))
		for _, item := range db.Items {
			if !open[item.Id] || !core.HasItemEffect(item.Id) || len(item.ClassAllowlist) > 0 && !contains(item.ClassAllowlist, class) {
				continue
			}
			slots, why := gearSlotsFor(class, armorTypesFor(class, 60), item)
			if why != "" {
				continue
			}
			s := core.NewSim(wearing(base, slots[0], item), simsignals.CreateSignals())
			use, ok := core.ItemUseActionID(item.Id)
			if !ok {
				continue
			}
			mcd := s.Raid.Parties[0].Players[0].GetCharacter().GetInitialMajorCooldown(use)
			if mcd.Type.Matches(core.CooldownTypeSurvival) {
				found[item.Id] = true
				if !listed[item.Id] {
					t.Errorf("%s (%d): a %s can wear it and the autocast never presses its use in a tank score: add it to tankDefensiveUses and its line to the rotations", item.Name, item.Id, class)
				}
			}
		}
	}
	for _, use := range tankDefensiveUses {
		if !found[use.id] {
			t.Errorf("%s (%d) is in tankDefensiveUses, but it's no open item with a survival use", use.name, use.id)
		}
	}

	check := func(name string, rot *proto.APLRotation, timing defensiveUseTiming) {
		list := rot.GetPriorityList()
		autocast := slices.IndexFunc(list, func(l *proto.APLListItem) bool { return l.GetAction().GetAutocastOtherCooldowns() != nil })
		for _, want := range tankDefensiveUseLines(timing) {
			line := slices.IndexFunc(list, func(l *proto.APLListItem) bool { return goproto.Equal(l, want) })
			if line < 0 || line > autocast {
				t.Errorf("%s: above its autocast line it needs\n%s", name, compactJSON(want))
			}
		}
	}
	for _, spec := range defensiveUseSpecs {
		check(fmt.Sprintf("%T", spec.template), spec.template.Build(defaultKnobs(spec.template)), spec.timing)
		for _, preset := range []string{"balanced", "max_survival", "max_threat"} {
			req, apl := &proto.RaidSimRequest{}, &proto.APLRotation{}
			readProto(t, fmt.Sprintf(spec.req, preset), req)
			check(fmt.Sprintf(spec.req, preset), req.Raid.Parties[0].Players[0].Rotation, spec.timing)
			readProto(t, fmt.Sprintf(spec.apl, preset), apl)
			check(fmt.Sprintf(spec.apl, preset), apl, spec.timing)
		}
	}
}

// A shipped rotation presses each worn defensive use once in a tank score, or more often when it goes
// off as soon as it's ready and comes back in time.
func TestTankDefensiveUsesPressed(t *testing.T) {
	sim.RegisterAll()
	for _, spec := range defensiveUseSpecs {
		base := &proto.RaidSimRequest{}
		readProto(t, fmt.Sprintf(spec.req, "balanced"), base)
		for _, use := range tankDefensiveUses {
			if !spec.timing.has(use.id) {
				continue
			}
			r := wearing(base, proto.ItemSlot_ItemSlotTrinket1, &proto.UIItem{Id: use.id})
			r.SimOptions.Iterations = 10
			tankscore.MakeTank(r, &proto.HealingModel{Hps: 2000, CadenceSeconds: 2, CadenceVariation: 1}, r.Raid.Parties[0].Players[0].TankScoring)
			res := core.RunRaidSim(r)
			if res.Error != nil {
				t.Fatal(res.Error.Message)
			}
			id, _ := core.ItemUseActionID(use.id)
			casts := int32(0)
			for _, a := range res.RaidMetrics.Parties[0].Players[0].Actions {
				if core.ProtoToActionID(a.Id).SameAction(id) {
					for _, target := range a.Targets {
						casts += target.Casts
					}
				}
			}
			timed := spec.timing.at > 0 && !slices.Contains(spec.timing.atPull, use.id)
			if casts < r.SimOptions.Iterations || timed && casts > r.SimOptions.Iterations {
				t.Errorf("%s: %s pressed %d times in %d fights, want once a fight", fmt.Sprintf(spec.req, "balanced"), use.name, casts, r.SimOptions.Iterations)
			}
		}
	}
}
