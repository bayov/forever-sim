package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestUseCount(t *testing.T) {
	for _, c := range []struct {
		T, r, cd float64
		want     int
	}{
		{300, 0, 300, 1}, // ready again just as the fight ends
		{301, 0, 300, 2},
		{420, 0, 300, 2}, // a 7 min boss (the user's example)
		{420, 0, 180, 3},
		{30, 0, 300, 1},
		{300, 30, 300, 1},
		{331, 30, 300, 2},
		{30, 30, 300, 0}, // a 30 sec equip cooldown on a 30 sec pull
		{20, 30, 300, 0},
	} {
		if got := useCount(c.T, c.r, c.cd); got != c.want {
			t.Errorf("a %gs use ready at %gs in a %gs fight: %d uses, want %d", c.cd, c.r, c.T, got, c.want)
		}
	}
}

func TestUsablesScore(t *testing.T) {
	first := 1500.0
	sapper := usablesItem{Use: &usablesUse{CD: 300, Damage: 714, Hits: hitsAll, Cap: 10}}
	mine := usablesItem{Use: &usablesUse{CD: 60, Damage: 505, Cost: 95, Hits: hitsAll}}
	buff := usablesItem{Use: &usablesUse{CD: 120, Secs: 20, Damage: 1000, First: &first}}
	fuse := usablesItem{Use: &usablesUse{CD: 60, Delay: 13.4, Damage: 505, Hits: hitsAll}}
	proc := usablesItem{Passive: 13}
	breath := usablesItem{Passive: 5, PassiveHits: hitsAll, PassiveCap: 10}
	both := usablesItem{Passive: 5, Use: &usablesUse{CD: 180, Damage: 900}}
	for _, c := range []struct {
		name  string
		it    usablesItem
		T     float64
		n     int
		r     float64
		total float64
	}{
		{"two sappers in 7 min", sapper, 420, 1, 0, 1428},
		{"four enemies", sapper, 300, 4, 0, 714 * 4},
		{"the cap", sapper, 300, 14, 0, 7140},
		{"the first use at the pull", buff, 300, 1, 5, 1500 + 2*1000},
		{"a first use that comes later is like the others", buff, 300, 1, 60, 2 * 1000},
		{"cost counts once a use", mine, 60, 4, 0, 505*4 - 95},
		{"cost of each use", mine, 61, 1, 0, 2 * (505 - 95)},
		{"a cost can outweigh the use", usablesItem{Use: &usablesUse{CD: 60, Damage: 50, Cost: 95}}, 60, 1, 0, -45},
		{"first use", buff, 100, 1, 0, 1500},
		{"one enemy's worth against four", buff, 100, 4, 0, 1500},
		{"the second use cut to 5 of 20 sec", buff, 125, 1, 0, 1500 + 250},
		{"the first use cut to half", buff, 10, 1, 0, 750},
		{"ready too late", buff, 30, 1, 30, 0},
		{"ready 30 sec in", buff, 130, 1, 30, 1000},
		{"a fuse that ends in time", fuse, 30, 4, 0, 505 * 4},
		{"a fuse longer than the fight", fuse, 13, 4, 0, 0},
		{"a second use too late to go off", fuse, 73, 4, 0, 505 * 4},
		{"a second use that goes off", fuse, 74, 4, 0, 2 * 505 * 4},
		{"passive only", proc, 170, 4, 0, 13 * 170},
		{"a passive on every enemy", breath, 100, 4, 0, 5 * 4 * 100},
		{"its cap", breath, 100, 14, 0, 5 * 10 * 100},
		{"passive and uses", both, 200, 1, 0, 1000 + 1800},
	} {
		if got := c.it.score(c.T, c.n, c.r) * c.T; math.Abs(got-c.total) > 1e-6 {
			t.Errorf("%s: %g damage, want %g", c.name, got, c.total)
		}
	}
}

// The fit gets the numbers back from fights the formula made.
func TestFitUse(t *testing.T) {
	facts := useFacts{cd: 90, secs: 15}
	truth := [3]float64{2000, 1500, 300}
	var samples []useSample
	for _, w := range useWindows(facts) {
		for _, n := range []int{1, 4} {
			weights := useWeights(facts, w, float64(n))
			gain := 0.0
			for i := range truth {
				gain += weights[i] * truth[i]
			}
			samples = append(samples, useSample{w: w, n: n, gain: gain, se: 0.1})
		}
	}
	fit := fitUse(facts, samples, hitsAll, nil)
	if !fit.hasFirst || math.Abs(fit.first-2000) > 1 || math.Abs(fit.later-1500) > 1 || math.Abs(fit.cost-300) > 1 {
		t.Errorf("fitted %+v, want first 2000, later 1500, cost 300", fit)
	}
}

// A cast's damage is its spells' own, but its first use keeps what the runs say: at the pull the
// cast costs more.
func TestFitUseWithACast(t *testing.T) {
	facts := useFacts{cd: 60, secs: 1, cast: 1, pure: true}
	truth := [3]float64{470, 555, 120}
	var samples []useSample
	for _, w := range useWindows(facts) {
		for _, n := range []int{1, 4} {
			weights := useWeights(facts, w, float64(n))
			gain := 0.0
			for i := range truth {
				gain += weights[i] * truth[i]
			}
			uses := w.mean(func(T float64) float64 {
				sum := 0.0
				for i := range useCount(T, 0, facts.cd) {
					sum += useClip(T, 0, facts.cd, facts.secs, i)
				}
				return sum
			})
			samples = append(samples, useSample{w: w, n: n, gain: gain, se: 0.1, direct: 555 * uses * float64(n)})
		}
	}
	fit := fitUse(facts, samples, hitsAll, nil)
	if !fit.direct || !fit.hasFirst || math.Abs(fit.first-470) > 1 || math.Abs(fit.later-555) > 1 || math.Abs(fit.cost-120) > 1 {
		t.Errorf("fitted %+v, want first 470, later 555, cost 120", fit)
	}
}

func TestUseWindows(t *testing.T) {
	for _, f := range []useFacts{{cd: 60, secs: 1, cast: 1}, {cd: 60, delay: 13.4}, {cd: 90, secs: 10}, {cd: 120, secs: 20}, {cd: 180, secs: 30}, {cd: 300}, {cd: 360, secs: 20}, {cd: 600, secs: 18}} {
		windows := useWindows(f)
		if len(windows) < 2 {
			t.Errorf("cd %g: %d windows, want a short and a long one", f.cd, len(windows))
		}
		for i, w := range windows {
			// The same whole uses in every fight of a window.
			if lo, hi := f.uses(w.lo), f.uses(w.hi); lo != hi || w.hi <= w.lo || (i == 0) != (lo == 1) {
				t.Errorf("cd %g: window %v has %d to %d uses", f.cd, w, lo, hi)
			}
			if clip := useClip(w.lo, 0, f.cd, f.secs, useCount(w.lo, 0, f.cd)-1); clip < 1 {
				t.Errorf("cd %g: window %v cuts the last use to %g", f.cd, w, clip)
			}
		}
	}
	if n := len(useWindows(useFacts{cd: 900, secs: 15})); n != 1 {
		t.Errorf("a 15 min use has %d windows, want only the one with one use", n)
	}
}

func TestUsablesKeepOld(t *testing.T) {
	item := func(passive, damage, cost, cd float64) *usablesItem {
		return &usablesItem{Passive: passive, Use: &usablesUse{CD: cd, Damage: damage, Cost: cost, Hits: hitsAll}, SE: usablesSE{Damage: 10, Cost: 20, Passive: 0.2}}
	}
	old := item(5, 1000, 100, 60)
	it := item(5.3, 1015, 120, 60)
	it.keepOld(old)
	if it.Passive != 5 || it.Use.Damage != 1000 || it.Use.Cost != 100 {
		t.Errorf("numbers within noise changed: %+v %+v", it, it.Use)
	}
	it = item(5.3, 1100, 120, 60)
	it.keepOld(old)
	if it.Passive != 5 || it.Use.Damage != 1100 || it.Use.Cost != 120 {
		t.Errorf("damage past noise: want the new damage and cost and the old passive, got %+v %+v", it, it.Use)
	}
	it = item(5.3, 1015, 120, 90)
	it.keepOld(old)
	if it.Use.CD != 90 || it.Use.Damage != 1015 {
		t.Errorf("another cooldown is another use: want its new damage, got %+v", it.Use)
	}
}

func TestUsablesFileRoundTrip(t *testing.T) {
	first := 900.0
	f := &usablesFile{Spec: "enh", List: "x", DPS: 1200.5, Inputs: json.RawMessage(`{"sim/core":"abc"}`), Items: map[string]*usablesItem{
		"20": {Name: "B", Kind: "trinket", Passive: 3.5},
		"3":  {Name: "A", Kind: "consumable", Use: &usablesUse{CD: 60, Hits: hitsAll, Damage: 500, First: &first}},
	}}
	path := filepath.Join(t.TempDir(), "x.usables.json")
	if err := f.write(path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if text := string(data); !strings.Contains(text, `"hits":"all"`) || strings.Index(text, `"3"`) > strings.Index(text, `"20"`) {
		t.Errorf("want hits \"all\" and the items in ID order:\n%s", text)
	}
	got, err := readUsables(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.DPS != f.DPS || len(got.Items) != 2 || got.Items["3"].Use.Hits != hitsAll || *got.Items["3"].Use.First != first || got.Items["20"].Use != nil {
		t.Errorf("read back %+v", got)
	}
}

// A line about the report's trinket names an item no one has, so it reads as if it weren't there,
// and the other lines stay.
func TestTrinketRotation(t *testing.T) {
	rot := &proto.APLRotation{PriorityList: []*proto.APLListItem{
		{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: itemID(10455)}}}},
		{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: spellID(425336)}}}},
		{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: itemID(10646)}}}},
	}}
	got := trinketRotation(rot)
	for i, want := range []core.ActionID{{ItemID: noItem}, {SpellID: 425336}, {ItemID: 10646}} {
		if id := core.ProtoToActionID(got.PriorityList[i].Action.GetCastSpell().SpellId); id != want {
			t.Errorf("line %d casts %s, want %s", i, id, want)
		}
	}
	if rot.PriorityList[0].Action.GetCastSpell().SpellId.GetItemId() != 10455 {
		t.Error("the rotation we were given changed")
	}
}

// usablesSetup is Enhancement's report request, the fight its usables file is measured on.
func usablesSetup(t *testing.T) *proto.RaidSimRequest {
	t.Helper()
	data, err := os.ReadFile("../dps_report/req/shaman__enhancement-level60.json")
	if err != nil {
		t.Fatal(err)
	}
	request := &proto.RaidSimRequest{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, request); err != nil {
		t.Fatal(err)
	}
	return request
}

// Every trinket of a usables file's lists has an entry, with a use when the sim has one, and so has
// every consumable we measure. When this fails, run tools/rotopt/bis_phase0.sh with USABLES_ONLY=1
// (docs/usables.md).
func TestUsablesFilesAreComplete(t *testing.T) {
	sim.RegisterAll()
	paths, _ := filepath.Glob("../../ui/*/bis/*.usables.json")
	if len(paths) == 0 {
		t.Fatal("no usables files")
	}
	client, err := readClientUses("../../" + *usablesClient)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range usablesConsumables {
		if c.passive {
			continue
		}
		if row, ok := client.Items[keyOf(c.id)]; !ok || row.CD+row.CategoryCD == 0 {
			t.Errorf("%s (%d) has no cooldown in %s: add it to CONSUMABLES in tools/sources/use_items.py", c.name, c.id, *usablesClient)
		}
	}
	for _, path := range paths {
		file, err := readUsables(path)
		if err != nil {
			t.Fatal(err)
		}
		base := strings.TrimSuffix(path, ".usables.json")
		lists := base + ".bis.json"
		if _, err := os.Stat(base + ".dungeon.bis.json"); err == nil {
			lists += "," + base + ".dungeon.bis.json"
		}
		trinkets, _, err := usablesListed(lists)
		if err != nil {
			t.Fatal(err)
		}
		if len(trinkets) == 0 {
			t.Errorf("%s: its lists have no trinkets", path)
		}
		// Wear them all once, two at a time, so the sim registers their uses.
		request := usablesSetup(t)
		for i := range trinkets {
			slots := equipmentSlots(request.Raid.Parties[0].Players[0].Equipment)
			slots[proto.ItemSlot_ItemSlotTrinket1], slots[proto.ItemSlot_ItemSlotTrinket2] = &proto.ItemSpec{Id: trinkets[i]}, nil
			e := &proto.EquipmentSpec{}
			for _, item := range slots {
				if item == nil {
					item = &proto.ItemSpec{}
				}
				e.Items = append(e.Items, item)
			}
			request.Raid.Parties[0].Players[0].Equipment = e
			buildCharacter(request)
		}
		uses := 0
		for _, id := range trinkets {
			it := file.Items[keyOf(id)]
			switch {
			case it == nil:
				t.Errorf("%s has no entry for %s (%d), a trinket of its lists", path, core.ItemsByID[id].Name, id)
			case core.ItemHasUse(id) != (it.Use != nil):
				t.Errorf("%s: %s (%d) has a use in the sim: %v, in the file: %v", path, it.Name, id, core.ItemHasUse(id), it.Use != nil)
			}
			if core.ItemHasUse(id) {
				uses++
			}
		}
		if uses == 0 {
			t.Errorf("%s: no trinket of its lists has a use, so this test sees nothing", path)
		}
		for _, c := range usablesConsumables {
			if it := file.Items[keyOf(c.id)]; it == nil || (it.Use == nil) != c.passive || (c.passive && it.Passive <= 0) || it.Kind != "consumable" {
				t.Errorf("%s has no consumable %s (%d)", path, c.name, c.id)
			}
		}
		for key, it := range file.Items {
			if use := it.Use; use != nil && (use.CD <= 0 || (use.Group != "" && use.GroupCD <= 0)) {
				t.Errorf("%s: %s (%s) has cd %g and group %q for %g", path, it.Name, key, use.CD, use.Group, use.GroupCD)
			}
		}
	}
}
