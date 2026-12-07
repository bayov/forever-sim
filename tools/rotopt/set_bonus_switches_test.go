package main

import (
	"os"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// The DPS Report's level 60 Elemental fight with six pieces of Forever's Five Thunders (set 1679) put
// on, whose 4-piece bonus procs The Furious Storm (27775). The test puts them on itself, since the
// fight's own gear follows the BiS list (the 2026-12-06 re-rank kept one piece).
func setBonusRequest(t *testing.T, edit func(*proto.Player)) *proto.RaidSimRequest {
	t.Helper()
	data, err := os.ReadFile("../dps_report/req/shaman__elemental-level60.json")
	if err != nil {
		t.Fatal(err)
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		t.Fatal(err)
	}
	p := rsr.Raid.Parties[0].Players[0]
	for slot, id := range map[int]int32{2: 227003, 4: 227004, 5: 227001, 6: 227006, 7: 227018, 9: 227007} {
		p.Equipment.Items[slot] = &proto.ItemSpec{Id: id}
	}
	edit(p)
	rsr.Encounter.Duration = 600
	rsr.SimOptions.Iterations = 1
	rsr.SimOptions.Debug = true
	return rsr
}

// Player.set_bonuses_off leaves a bonus out though we wear its pieces, and Player.set_bonuses_on
// applies it though we wear none. A bonus forced on tells what it did, so rotopt can leave out
// the bonuses of plain stats and the ones the sim doesn't model.
func TestSetBonusSwitches(t *testing.T) {
	sim.RegisterAll()
	furiousStorm := func(edit func(*proto.Player)) bool {
		res := core.RunRaidSim(setBonusRequest(t, edit))
		if res.Error != nil {
			t.Fatal(res.Error.Message)
		}
		return strings.Contains(res.Logs, "{SpellID: 27775}")
	}
	fourPiece := []*proto.SetBonusTier{{SetId: 1679, Pieces: 4}}
	noPieces := func(p *proto.Player) {
		for i, item := range p.Equipment.Items {
			if core.ItemsByID[item.Id].SetID == 1679 {
				p.Equipment.Items[i] = &proto.ItemSpec{}
			}
		}
	}

	if !furiousStorm(func(*proto.Player) {}) {
		t.Fatal("the six pieces should proc The Furious Storm")
	}
	if furiousStorm(func(p *proto.Player) { p.SetBonusesOff = fourPiece }) {
		t.Error("the 4-piece bonus forced off still procs The Furious Storm")
	}
	if furiousStorm(noPieces) {
		t.Fatal("no pieces should not proc The Furious Storm")
	}
	if !furiousStorm(func(p *proto.Player) { noPieces(p); p.SetBonusesOn = fourPiece }) {
		t.Error("the 4-piece bonus forced on without pieces doesn't proc The Furious Storm")
	}

	// A Classic set registered by its name only is found by the client's set ID its pieces carry.
	if set := core.ItemSetByID(207); set == nil || set.Name != "The Earthfury" {
		t.Errorf("set 207 is %v, want The Earthfury", set)
	}

	request := setBonusRequest(t, func(*proto.Player) {})
	for _, tc := range []struct {
		set, pieces int32
		want        core.SetBonusKind
	}{
		{1679, 2, core.SetBonusKindStats},   // +8 all resistances
		{1679, 3, core.SetBonusKindStats},   // 8 mana per 5 sec
		{1679, 4, core.SetBonusKindEffect},  // The Furious Storm
		{1679, 5, core.SetBonusKindMissing}, // Electrocute, not in the sim
		{1679, 6, core.SetBonusKindStats},   // 23 spell power
		{207, 3, core.SetBonusKindEmpty},    // The Earthfury's totem radius, "Nothing to do"
	} {
		if got, err := setBonusKind(request, tc.set, tc.pieces, nil); got != tc.want || err != nil {
			t.Errorf("set %d's %d piece bonus: kind %d (%v), want %d", tc.set, tc.pieces, got, err, tc.want)
		}
	}
	// The Elements' 5-piece is the Five Thunders' 4-piece proc, so next to it the proc is already
	// there and the bonus adds nothing (foreverOnCast rolls a cast once, 2026-12-06; it used to
	// fail the sim, which killed Restoration's search), and with that one forced off it's the proc.
	if got, err := setBonusKind(request, 187, 5, nil); got != core.SetBonusKindEmpty || err != nil {
		t.Errorf("The Elements' 5-piece next to the Five Thunders' 4-piece: kind %d (%v), want %d", got, err, core.SetBonusKindEmpty)
	}
	if got, err := setBonusKind(request, 187, 5, fourPiece); got != core.SetBonusKindEffect || err != nil {
		t.Errorf("The Elements' 5-piece with the Five Thunders' 4-piece off: kind %d (%v), want %d", got, err, core.SetBonusKindEffect)
	}
}
