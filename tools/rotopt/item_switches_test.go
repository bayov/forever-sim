package main

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// itemSwitchRun runs the DPS Report's level 60 Enhancement fight with Smokey's Lighter (a use)
// and Hand of Justice (a proc) in the trinket slots, with the item switches set by edit.
func itemSwitchRun(t *testing.T, iterations int32, edit func(*proto.Player)) *proto.RaidSimResult {
	t.Helper()
	data, err := os.ReadFile("../dps_report/req/shaman__enhancement-level60.json")
	if err != nil {
		t.Fatal(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		t.Fatal(err)
	}
	player := rsr.Raid.Parties[0].Players[0]
	player.Equipment.Items[12] = &proto.ItemSpec{Id: common.SmokeysLighter}
	player.Equipment.Items[13] = &proto.ItemSpec{Id: common.HandOfJustice}
	edit(player)
	// One iteration is a debug run, long enough that Hand of Justice surely procs.
	rsr.Encounter.Duration = 60
	if iterations == 1 {
		rsr.Encounter.Duration = 1200
	}
	rsr.SimOptions.Iterations = iterations
	rsr.SimOptions.Debug = iterations == 1
	res := core.RunRaidSim(rsr)
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	return res
}

// Player.item_uses_off keeps an item's use from being pressed, and Player.item_effects_off
// leaves out all of an item's effects. Neither changes anything for an item we don't wear.
func TestItemSwitches(t *testing.T) {
	sim.RegisterAll()
	none := func(*proto.Player) {}
	lighterUsed := func(res *proto.RaidSimResult) bool {
		return strings.Contains(res.Logs, "{ItemID: 13171}")
	}
	handProcced := func(res *proto.RaidSimResult) bool {
		return strings.Contains(res.Logs, "attack from {SpellID: 15600}")
	}

	base := itemSwitchRun(t, 1, none)
	if !lighterUsed(base) || !handProcced(base) {
		t.Fatalf("the plain run should use Smokey's Lighter (%t) and proc Hand of Justice (%t)", lighterUsed(base), handProcced(base))
	}
	if !core.ItemHasUse(common.SmokeysLighter) || core.ItemHasUse(common.HandOfJustice) {
		t.Errorf("ItemHasUse: Smokey's Lighter %t, Hand of Justice %t, want true and false",
			core.ItemHasUse(common.SmokeysLighter), core.ItemHasUse(common.HandOfJustice))
	}

	usesOff := itemSwitchRun(t, 1, func(p *proto.Player) { p.ItemUsesOff = []int32{common.SmokeysLighter, common.HandOfJustice} })
	if lighterUsed(usesOff) || !handProcced(usesOff) {
		t.Errorf("uses off: Smokey's Lighter used %t, Hand of Justice procced %t, want false and true", lighterUsed(usesOff), handProcced(usesOff))
	}
	effectsOff := itemSwitchRun(t, 1, func(p *proto.Player) { p.ItemEffectsOff = []int32{common.SmokeysLighter, common.HandOfJustice} })
	if lighterUsed(effectsOff) || handProcced(effectsOff) {
		t.Errorf("effects off: Smokey's Lighter used %t, Hand of Justice procced %t, want both false", lighterUsed(effectsOff), handProcced(effectsOff))
	}
	// The trinkets keep their stats with their effects off: Hand of Justice's 20 attack power.
	if a, b := base.RaidMetrics.Parties[0].Players[0].Dps.Avg, effectsOff.RaidMetrics.Parties[0].Players[0].Dps.Avg; a == b {
		t.Errorf("effects off scores the same as the plain run (%.2f)", a)
	}

	// An item we don't wear changes nothing, to the last digit.
	dps := func(res *proto.RaidSimResult) float64 { return res.RaidMetrics.Parties[0].Players[0].Dps.Avg }
	plain := dps(itemSwitchRun(t, 200, none))
	other := dps(itemSwitchRun(t, 200, func(p *proto.Player) {
		p.ItemUsesOff, p.ItemEffectsOff = []int32{common.BlackhandsBreadth}, []int32{common.BlackhandsBreadth}
	}))
	if plain != other {
		t.Errorf("switches on an item we don't wear: %.4f, want %.4f", other, plain)
	}
}

// A rotation that holds a cooldown for a trinket holds nothing with the trinket's use switched off:
// Enhancement's Rage of the Farseer goes off at the pull, and not at the end of the fight.
func TestItemUsesOffHoldNothing(t *testing.T) {
	sim.RegisterAll()
	rageAt := func(edit func(*proto.Player)) float64 {
		data, err := os.ReadFile("../dps_report/req/shaman__enhancement-level60.json")
		if err != nil {
			t.Fatal(err)
		}
		req := &proto.RaidSimRequest{}
		if err := protojson.Unmarshal(data, req); err != nil {
			t.Fatal(err)
		}
		player := req.Raid.Parties[0].Players[0]
		player.Equipment.Items[proto.ItemSlot_ItemSlotTrinket1] = &proto.ItemSpec{Id: 10455} // Chained Essence of Eranikus
		player.Equipment.Items[proto.ItemSlot_ItemSlotTrinket2] = &proto.ItemSpec{}
		edit(player)
		req.Encounter.Duration, req.Encounter.DurationVariation = 170, 0
		req.SimOptions.Iterations, req.SimOptions.Debug = 1, true
		res := core.RunRaidSim(req)
		if res.Error != nil {
			t.Fatal(res.Error.Message)
		}
		m := regexp.MustCompile(`\[(-?[0-9.]+)\].*Aura gained: \{SpellID: 425336\}`).FindStringSubmatch(res.Logs)
		if m == nil {
			t.Fatal("Rage of the Farseer was never used")
		}
		at, _ := strconv.ParseFloat(m[1], 64)
		return at
	}
	worn := rageAt(func(*proto.Player) {})
	off := rageAt(func(p *proto.Player) { p.ItemUsesOff = []int32{10455} })
	none := rageAt(func(p *proto.Player) { p.Equipment.Items[proto.ItemSlot_ItemSlotTrinket1] = &proto.ItemSpec{} })
	if worn > 5 || off > 5 || none > 5 {
		t.Errorf("Rage of the Farseer went off at %.1f with the trinket, %.1f with its use off and %.1f without it, want all at the pull", worn, off, none)
	}
}

// Oil of Immolation is used again after each Fire Shield, right after a main-hand swing, in a whole
// raid fight. White hits land a batch after their swing, and the oil once waited for the swing's own
// moment, so it was only used at the pull.
func TestOilOfImmolationKeptUp(t *testing.T) {
	sim.RegisterAll()
	run := func(oil bool) *proto.RaidSimResult {
		return itemSwitchRun(t, 1, func(p *proto.Player) {
			p.Consumes.MiscConsumes = &proto.MiscConsumes{OilOfImmolation: oil}
		})
	}
	times := func(res *proto.RaidSimResult, what string) (at []float64) {
		for _, m := range regexp.MustCompile(`\[(-?[0-9.]+)\].*`+what).FindAllStringSubmatch(res.Logs, -1) {
			v, _ := strconv.ParseFloat(m[1], 64)
			at = append(at, v)
		}
		return at
	}
	uses := times(run(true), `Aura gained: \{ItemID: 8956\}`)
	if len(uses) == 0 {
		uses = times(run(true), `Completed cast \{ItemID: 8956\}`)
	}
	// 1,200 seconds of 15 second shields, each a swing or less after the last.
	if len(uses) < 1200/19 || len(uses) > 1200/15 {
		t.Errorf("used %d times in 1,200 seconds, want %d to %d", len(uses), 1200/19, 1200/15)
	}
	swings := func(res *proto.RaidSimResult) (n int32) {
		for _, a := range res.RaidMetrics.Parties[0].Players[0].Actions {
			if a.Id.GetOtherId() == proto.OtherAction_OtherActionAttack && a.Id.Tag == 1 {
				for _, target := range a.Targets {
					n += target.Casts
				}
			}
		}
		return n
	}
	with, without := swings(run(true)), swings(run(false))
	if float64(with) < 0.97*float64(without) {
		t.Errorf("%d main-hand swings with the oil and %d without: its restart should cost next to none", with, without)
	}
}
