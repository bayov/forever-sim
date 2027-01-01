package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	goproto "google.golang.org/protobuf/proto"
)

// Use ready openers (docs/bis_lists.md). A weapon with a use can be worth wearing for the pull
// only: we put Manual Crowd Pummeler on before the pull, press its haste at the pull and swap to
// the pick once the haste ends. The list ranks it as a weapon worn the whole fight, where it is
// far behind, so the user's addon can't see that it beats the pick as an opener.
//
// So with -gear-rank-use-ready each main hand entry that has a use gets one more conditional
// rank, "use ready". We sim the opener on a -use-dur fight: the set with the item in the main hand
// (with the pick's enchant, and the consumables' oil or stone and the class's imbue, which the
// sim puts on both weapons), its use pressed at the pull, and a swap to the pick at the first
// free global cooldown after its buff ends. The pick's own run on the same fight is what it
// beats or loses to. Both runs have every use of the set on, like a use value's runs.
//
// The swap rules are the sim's (core/item_swaps.go): the haste ends when the weapon comes off,
// the swap in combat takes a global cooldown, and the weapon we wear from the start has its use
// ready at the pull.
//
// The loss is on the -use-dur fight, not the list's own score, but the rank puts it among the
// list's losses all the same (bisRank), like the "vs N mobs" line.

var (
	gearRankUseReady  = flag.Bool("gear-rank-use-ready", false, "gear search: with -gear-rank-out and -use-dur, also rank each main hand item that has a use as a pull opener, \"use ready\" (bis_use_ready.go)")
	gearUseReadyOut   = flag.String("gear-use-ready-out", "", "with -gear-rank-only and -gear-rank-from: only rank the -gear-rank-from list's main hand items as pull openers, and write their \"use ready\" lines to this file, for bis_phase0.sh USE_READY_ONLY=1 to merge")
	gearUseReadyIters = flag.Int("gear-use-ready-iters", 50000, "the iterations of each -gear-rank-use-ready run")
)

const useReadyLabel = "use ready"

// useReadyLosses sims each main hand entry with a use as the opener, and returns what each loses
// to the pick on the -use-dur fight (negative when the opener beats it), by entry index.
func (s *searcher) useReadyLosses(entries []bisEntry, best []*proto.ItemSpec, knobs Knobs) (map[int]float64, error) {
	if !s.useScores {
		return nil, fmt.Errorf("-gear-rank-use-ready needs -use-dur")
	}
	pick := best[proto.ItemSlot_ItemSlotMainHand]
	if pick == nil {
		return nil, nil
	}
	rot := s.template.Build(knobs)
	defer s.setGear(best)

	// The base run, and the opener runs of the entries whose item has a use.
	newRun := func(gear []*proto.ItemSpec) *useRun {
		s.setGear(gear)
		request := s.setup.runRequest(rot, *useDur, int32(*gearUseReadyIters))
		player := request.Raid.Parties[0].Players[0]
		player.ItemUsesOff, player.ItemEffectsOff = nil, nil
		request.SimOptions.SaveAllValues = true
		request.SimOptions.UseLabeledRands = true
		r := &useRun{request: request}
		s.useRuns = append(s.useRuns, r)
		return r
	}
	base := newRun(best)
	openers := map[int]*useRun{}
	for i, e := range entries {
		if e.ID == pick.Id || !s.hasUse(best, e) {
			continue
		}
		use, ok := core.ItemUseActionID(e.ID)
		if !ok {
			continue
		}
		r := newRun(openerGear(best, e))
		player := r.request.Raid.Parties[0].Players[0]
		player.EnableItemSwap = true
		player.ItemSwap = &proto.ItemSwap{MhItem: pick, OhItem: best[proto.ItemSlot_ItemSlotOffHand]}
		player.Rotation = openerRotation(player.Rotation, use)
		openers[i] = r
	}
	if len(openers) == 0 {
		s.useRuns = nil
		return nil, nil
	}
	fmt.Printf("use ready: %d openers on a %gs fight at %d iterations\n", len(openers), *useDur, *gearUseReadyIters)
	s.scoreAll(nil)

	losses := map[int]float64{}
	for i, r := range openers {
		losses[i] = round2(base.result.dps - r.result.dps)
		fmt.Printf("  %s as the opener: %+.2f ± %.2f on the pick %s\n", entries[i].Name, 0-losses[i],
			gainNoise(base.result, r.result), itemName(pick.Id))
	}
	return losses, nil
}

// hasUse says whether the entry's item has a use. The sim only knows after it built a character
// that wears it, so we probe the item once in the main hand.
func (s *searcher) hasUse(best []*proto.ItemSpec, e bisEntry) bool {
	if !s.probed[e.ID] {
		s.setGear(openerGear(best, e))
		s.gearUses()
	}
	return core.ItemHasUse(e.ID)
}

// openerGear is the set with the entry's item in the main hand, with the pick's enchant. A two
// hander leaves the off hand empty.
func openerGear(best []*proto.ItemSpec, e bisEntry) []*proto.ItemSpec {
	gear := slices.Clone(best)
	pick := best[proto.ItemSlot_ItemSlotMainHand]
	gear[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: e.ID, RandomSuffix: e.Suffix, Enchant: pick.GetEnchant()}
	if item := itemsByID[e.ID]; item != nil && item.HandType == proto.HandType_HandTypeTwoHand {
		gear[proto.ItemSlot_ItemSlotOffHand] = nil
	}
	return gear
}

// openerRotation is the rotation with the opener in front: press the use, then swap to the pick
// (the swap set) once its buff is down. The swap waits for a free global cooldown by itself.
func openerRotation(rot *proto.APLRotation, use core.ActionID) *proto.APLRotation {
	rot = goproto.Clone(rot).(*proto.APLRotation)
	id := use.ToProto()
	press := &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
		CastSpell: &proto.APLActionCastSpell{SpellId: id}}}}
	swap := &proto.APLListItem{Action: &proto.APLAction{
		Condition: &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{
			Val: &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: &proto.APLValueAuraIsActive{AuraId: id}}}}}},
		Action: &proto.APLAction_ItemSwap{ItemSwap: &proto.APLActionItemSwap{SwapSet: proto.APLActionItemSwap_Swap1}}}}
	rot.PriorityList = append([]*proto.APLListItem{press, swap}, rot.PriorityList...)
	return rot
}

func itemName(id int32) string {
	if item := itemsByID[id]; item != nil {
		return item.Name
	}
	return fmt.Sprint(id)
}

// useReadyConditional is the entry's "use ready" line for a loss on the list it's in.
func useReadyConditional(entries []bisEntry, self int, loss float64) bisConditional {
	return bisConditional{Label: useReadyLabel, Rank: bisRank(entries, self, loss), Loss: loss, BiS: bisWins(entries[self], loss)}
}

// withConditional is the entry's conditional lines with c in place of an older line of its label.
func withConditional(lines []bisConditional, c bisConditional) []bisConditional {
	lines = slices.DeleteFunc(slices.Clone(lines), func(l bisConditional) bool { return l.Label == c.Label })
	return append(lines, c)
}

// rankUseReady adds the "use ready" lines to the main hand list.
func (s *searcher) rankUseReady(slots []bisSlot, best []*proto.ItemSpec, knobs Knobs) ([]bisSlot, error) {
	at := slices.IndexFunc(slots, func(slot bisSlot) bool { return slot.name == "mainhand" })
	if at < 0 {
		return slots, nil
	}
	entries := slots[at].entries
	losses, err := s.useReadyLosses(entries, best, knobs)
	if err != nil {
		return nil, err
	}
	for i, loss := range losses {
		c := useReadyConditional(entries, i, loss)
		entries[i].Conditional = withConditional(entries[i].Conditional, c)
		fmt.Printf("  mainhand: %s %s: rank %d (%+.1f)\n", entries[i].Name, c.Label, c.Rank, 0-c.Loss)
	}
	return slots, nil
}

// A main hand entry's "use ready" line, as -gear-use-ready-out writes it.
type useReadyLine struct {
	ID          int32          `json:"id"`
	Suffix      int32          `json:"suffix,omitempty"`
	Conditional bisConditional `json:"conditional"`
}

// writeUseReady ranks the -gear-rank-from list's main hand entries as openers on the set best
// (its picks), and writes their lines to path. bis_phase0.sh merges them into the list.
func (s *searcher) writeUseReady(path string, pool [][]gearOption, best []*proto.ItemSpec, knobs Knobs) error {
	data, err := os.ReadFile(*gearRankFrom)
	if err != nil {
		return err
	}
	var list struct {
		Slots map[string][]bisEntry `json:"slots"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("%s: %w", *gearRankFrom, err)
	}
	entries := list.Slots["mainhand"]
	for i := range entries {
		for _, options := range pool {
			for _, o := range options {
				if o.spec.Id == entries[i].ID && conditionEntry(o).noPick {
					entries[i].noPick = true
				}
			}
		}
	}
	losses, err := s.useReadyLosses(entries, best, knobs)
	if err != nil {
		return err
	}
	lines := []useReadyLine{}
	for i := range entries {
		if loss, ok := losses[i]; ok {
			c := useReadyConditional(entries, i, loss)
			lines = append(lines, useReadyLine{ID: entries[i].ID, Suffix: entries[i].Suffix, Conditional: c})
			fmt.Printf("  mainhand: %s %s: rank %d (%+.1f)\n", entries[i].Name, c.Label, c.Rank, 0-c.Loss)
		}
	}
	out, err := json.MarshalIndent(lines, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}
