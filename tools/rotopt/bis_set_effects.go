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

// Set bonus values (docs/bis_lists.md, Effect values). BayovCore shows each set bonus beside
// the set's pieces. A bonus of plain stats it prices with stat weights. A proc, a change to one
// spell or an energize has no stats, so we measure what it adds on the BiS set here.
//
// The sets are the ones with a piece listed on the list. For each bonus the sim models with
// more than stats, its value is the BiS set with that bonus forced on (Player.set_bonuses_on),
// less the BiS set with it forced off (Player.set_bonuses_off). The set's other bonuses go by
// what the BiS set wears, the same in both runs. So the value is the bonus alone, whatever
// pieces we wear. The runs are the items' runs (same fight, iterations and seed), so the noise
// is the same paired one.
//
// A bonus can clash with one the BiS set wears: The Elements' 5-piece and Forever's Five
// Thunders' 4-piece are the same proc (The Furious Storm), and the sim can't register it twice.
// A set can't wear both in game (they share slots). So we measure such a bonus with the procs of
// the BiS set's other sets off in both runs (alsoOff), which is the bonus alone again.

var gearEffectsList = flag.String("gear-effects-list", "", "the BiS list whose listed items choose the sets -gear-effects-out values (the list -gear-rank-out writes in the same run by default)")

// One set bonus we measure, and its two runs.
type effectsSetTier struct {
	set, pieces int32
	name        string
	// alsoOff is the bonuses of other sets forced off in both runs, for a bonus that clashes
	// with them.
	alsoOff []*proto.SetBonusTier
	on, off result
}

// listedItems returns the IDs of the items on the list: the one this run wrote, or
// -gear-effects-list.
func (s *searcher) listedItems() ([]int32, error) {
	var ids []int32
	if w := s.lastBis; w != nil {
		for _, slot := range w.slots {
			for _, e := range slot.entries {
				ids = append(ids, e.ID)
			}
		}
		return ids, nil
	}
	if *gearEffectsList == "" {
		return nil, nil
	}
	data, err := os.ReadFile(*gearEffectsList)
	if err != nil {
		return nil, err
	}
	var list struct {
		Slots map[string][]struct {
			ID int32 `json:"id"`
		} `json:"slots"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", *gearEffectsList, err)
	}
	for _, entries := range list.Slots {
		for _, e := range entries {
			ids = append(ids, e.ID)
		}
	}
	return ids, nil
}

// effectSetTiers returns the bonuses to measure: every bonus of the listed items' sets that the
// sim models with more than plain stats on the current gear. We tell them apart by forcing each
// one on in a fresh environment and asking what it did (core.Character.SetBonusKindOf).
func (s *searcher) effectSetTiers(listed []int32, best []*proto.ItemSpec, knobs Knobs) []*effectsSetTier {
	var setIDs []int32
	for _, id := range listed {
		item, ok := core.ItemsByID[id]
		if !ok || item.SetID <= 0 || slices.Contains(setIDs, item.SetID) {
			continue
		}
		if core.ItemSetByID(item.SetID) == nil {
			fmt.Printf("effects: set %d (%s) isn't in the sim, left out\n", item.SetID, item.Name)
			continue
		}
		setIDs = append(setIDs, item.SetID)
	}
	slices.Sort(setIDs)

	// The pieces the BiS set wears of each set.
	worn := map[int32]int32{}
	for _, spec := range best {
		if spec != nil {
			if item, ok := core.ItemsByID[spec.Id]; ok && item.SetID > 0 {
				worn[item.SetID]++
			}
		}
	}
	request := s.setup.runRequest(s.template.Build(knobs), s.durations[0], 1)
	type clash struct {
		set, pieces int32
		name        string
	}
	var tiers []*effectsSetTier
	var clashes []clash
	// The bonuses with more than stats that the BiS set wears.
	var wornEffects []*proto.SetBonusTier
	for _, id := range setIDs {
		set := core.ItemSetByID(id)
		var pieces []int32
		for n := range set.Bonuses {
			pieces = append(pieces, n)
		}
		slices.Sort(pieces)
		var skipped []string
		for _, n := range pieces {
			kind, err := setBonusKind(request, id, n, nil)
			if err != nil {
				clashes = append(clashes, clash{id, n, set.Name})
				skipped = append(skipped, fmt.Sprintf("%d clashes", n))
				continue
			}
			switch kind {
			case core.SetBonusKindEffect:
				tiers = append(tiers, &effectsSetTier{set: id, pieces: n, name: set.Name})
				if n <= worn[id] {
					wornEffects = append(wornEffects, &proto.SetBonusTier{SetId: id, Pieces: n})
				}
			case core.SetBonusKindStats:
				skipped = append(skipped, fmt.Sprintf("%d stats", n))
			case core.SetBonusKindEmpty:
				skipped = append(skipped, fmt.Sprintf("%d not modeled", n))
			default:
				skipped = append(skipped, fmt.Sprintf("%d missing", n))
			}
		}
		fmt.Printf("effects: set %d %s, left out: %v\n", id, set.Name, skipped)
	}

	for _, c := range clashes {
		var off []*proto.SetBonusTier
		for _, t := range wornEffects {
			if t.SetId != c.set {
				off = append(off, t)
			}
		}
		kind, err := setBonusKind(request, c.set, c.pieces, off)
		if err != nil || kind != core.SetBonusKindEffect {
			fmt.Printf("effects: set %d %s's %d piece bonus, left out with the other sets' procs off too: kind %d, %v\n", c.set, c.name, c.pieces, kind, err)
			continue
		}
		fmt.Printf("effects: set %d %s's %d piece bonus measured with %v off\n", c.set, c.name, c.pieces, off)
		tiers = append(tiers, &effectsSetTier{set: c.set, pieces: c.pieces, name: c.name, alsoOff: off})
	}
	return tiers
}

// setBonusKind forces one bonus on in a fresh environment of the request, with the bonuses off
// forced off, and tells what it did. The error is a bonus that can't go with the rest (the sim
// panics).
func setBonusKind(request *proto.RaidSimRequest, setID, pieces int32, off []*proto.SetBonusTier) (kind core.SetBonusKind, err error) {
	defer func() {
		if r := recover(); r != nil {
			kind, err = core.SetBonusKindMissing, fmt.Errorf("%v", r)
		}
	}()
	request = goproto.Clone(request).(*proto.RaidSimRequest)
	player := request.Raid.Parties[0].Players[0]
	player.SetBonusesOn = []*proto.SetBonusTier{{SetId: setID, Pieces: pieces}}
	player.SetBonusesOff = off
	env, _, _ := core.NewEnvironment(request.Raid, request.Encounter, request.SimOptions.Ruleset, false)
	return env.Raid.Parties[0].Players[0].GetCharacter().SetBonusKindOf(setID, pieces), nil
}

// setBonusSwitches sets the set bonus switches of the runs we prepare next, see
// Player.set_bonuses_on and Player.set_bonuses_off. nil clears them.
func (s *searcher) setBonusSwitches(on, off []*proto.SetBonusTier) {
	player := s.setup.player()
	player.SetBonusesOn, player.SetBonusesOff = on, off
}
