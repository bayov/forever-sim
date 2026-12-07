package main

import (
	"math"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

func TestParseCaps(t *testing.T) {
	caps, err := parseCaps("melee:8, spell:16,defense:440", 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(caps) != 3 {
		t.Fatalf("got %d caps, want 3", len(caps))
	}
	if c := caps[0]; c.stat != proto.Stat_StatMeleeHit || c.cap != 8 || c.label != "8% hit" {
		t.Errorf("melee:8 is %+v", c)
	}
	if c := caps[1]; c.stat != proto.Stat_StatSpellHit || c.cap != 16 {
		t.Errorf("spell:16 is %+v", c)
	}
	// Defense is in points over the level's 300 in the sim's stats.
	if c := caps[2]; c.stat != proto.Stat_StatDefense || c.cap != 140 || c.label != "440 Defense" {
		t.Errorf("defense:440 is %+v", c)
	}
	// Uncrushable is the sheet's total; its regimes move block chance.
	if caps, err := parseCaps("uncrushable:102.4", 60); err != nil || len(caps) != 1 || !caps[0].uncrush ||
		caps[0].stat != proto.Stat_StatBlock || caps[0].cap != 102.4 || caps[0].label != "uncrushable" {
		t.Errorf("uncrushable:102.4 is %+v (%v)", caps, err)
	}
	if caps, err := parseCaps("", 60); err != nil || len(caps) != 0 {
		t.Errorf("no caps: %v %v", caps, err)
	}
	for _, bad := range []string{"melee", "haste:5", "spell:x"} {
		if _, err := parseCaps(bad, 60); err == nil {
			t.Errorf("parseCaps(%q) took it", bad)
		}
	}
}

// The anchors keep a whole weight step on their side of the cap.
func TestCapAnchors(t *testing.T) {
	caps, _ := parseCaps("melee:8,defense:440,uncrushable:102.4", 60)
	for _, c := range caps {
		below, above := c.anchor(-1), c.anchor(1)
		if below+c.delta >= c.cap || below >= c.cap {
			t.Errorf("%s: below anchor %g + step %g reaches the cap", c.label, below, c.delta)
		}
		if above <= c.cap {
			t.Errorf("%s: above anchor %g isn't above the cap", c.label, above)
		}
	}
}

// Forever sums melee and spell hit and pays the sum to both, so a weight run adds hit to the
// melee index alone; adding it to both doubled it.
func TestAddBonusStat(t *testing.T) {
	stats := make([]float64, len(proto.Stat_name))
	addBonusStat(stats, int(proto.Stat_StatMeleeHit), 2, true)
	addBonusStat(stats, int(proto.Stat_StatMeleeCrit), 1, true)
	if stats[proto.Stat_StatMeleeHit] != 2 || stats[proto.Stat_StatSpellHit] != 0 || stats[proto.Stat_StatSpellCrit] != 0 {
		t.Errorf("Forever: %v", stats[:12])
	}
	stats = make([]float64, len(proto.Stat_name))
	addBonusStat(stats, int(proto.Stat_StatMeleeHit), 2, false)
	if stats[proto.Stat_StatMeleeHit] != 2 || stats[proto.Stat_StatSpellHit] != 2 {
		t.Errorf("other ruleset: melee %g spell %g, want 2 and 2", stats[proto.Stat_StatMeleeHit], stats[proto.Stat_StatSpellHit])
	}
	c := statCap{stat: proto.Stat_StatSpellHit, cap: 16}
	stats = make([]float64, len(proto.Stat_name))
	capShift(stats, &c, -3, true)
	if stats[proto.Stat_StatMeleeHit] != -3 || stats[proto.Stat_StatSpellHit] != 0 {
		t.Errorf("a spell hit cap's shift under Forever goes to the melee index: %v", stats[:12])
	}
}

func TestSetCredit(t *testing.T) {
	tiers := map[int32]float64{2: 10, 4: 30, 8: 8}
	for _, c := range []struct {
		pieces int
		want   float64
	}{{1, 0}, {2, 5}, {3, 5}, {4, 10}, {8, 10}, {7, 10}} {
		if got := setCredit(tiers, c.pieces); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%d pieces: credit %g, want %g", c.pieces, got, c.want)
		}
	}
	// A bonus that costs (a negative value) never makes the credit negative.
	if got := setCredit(map[int32]float64{2: -4}, 5); got != 0 {
		t.Errorf("a losing bonus gives %g", got)
	}
}

func row(id, suffix int32, class string, totals ...float64) *slRow {
	return &slRow{ID: id, Suffix: suffix, class: class, Total: totals, Stats: totals}
}

// The shortlist is the top n items under each regime, an item counted once whatever its rolls,
// plus the must rows.
func TestSelectShortlist(t *testing.T) {
	var rows []*slRow
	// Items 1 to 10, better in the first regime the lower the id; in the second regime item 10
	// is the best.
	for i := int32(1); i <= 10; i++ {
		second := float64(i)
		rows = append(rows, row(i, 0, "", float64(100-i), second))
	}
	// Item 1 has a second, worse roll.
	worse := row(1, 7, "", 50, 0)
	rows = append(rows, worse)
	must := func(r *slRow) string {
		if r.ID == 6 {
			return "guide"
		}
		return ""
	}
	kept := selectShortlist(rows, 2, 2, must)
	var ids []int32
	for _, r := range kept {
		ids = append(ids, r.ID)
	}
	// Top 2 in the first regime: 1 and 2; in the second: 10 and 9; must: 6.
	if want := []int32{1, 2, 6, 9, 10}; !slices.Equal(ids, want) {
		t.Errorf("kept %v, want %v", ids, want)
	}
	if slices.Contains(kept, worse) {
		t.Error("kept item 1's worse roll")
	}
	if r := kept[2]; !slices.Equal(r.Reasons, []string{"guide"}) {
		t.Errorf("item 6's reasons %v", r.Reasons)
	}
	// The n each item needs: its best place under either regime.
	for _, c := range [][2]int{{1, 1}, {5, 5}, {6, 5}, {10, 1}} {
		if got := rows[c[0]-1].NeedN; got != c[1] {
			t.Errorf("item %d needs n %d, want %d", c[0], got, c[1])
		}
	}

	// In a hand each weapon class keeps its own best, at least 5 of each.
	rows = nil
	for i := int32(1); i <= 10; i++ {
		rows = append(rows, row(100+i, 0, "one-hand", float64(200-i)))
		rows = append(rows, row(200+i, 0, "two-hand", float64(10-i)))
	}
	kept = selectShortlist(rows, 1, 2, func(*slRow) string { return "" })
	twoHands := 0
	for _, r := range kept {
		if r.class == "two-hand" {
			twoHands++
		}
	}
	if twoHands != 5 || len(kept) != 10 {
		t.Errorf("kept %d rows, %d two handers; want 10 and 5", len(kept), twoHands)
	}
}

func TestRankRows(t *testing.T) {
	rows := []*slRow{row(1, 0, "", 5, 1), row(2, 0, "", 3, 9), row(1, 3, "", 7, 0), row(3, 0, "", 1, 1)}
	rankRows(rows)
	// Best totals over the regimes: item 2 has 9, item 1 7, item 3 1.
	for i, want := range []int{2, 1, 2, 3} {
		if rows[i].Rank != want {
			t.Errorf("row %d (item %d) rank %d, want %d", i, rows[i].ID, rows[i].Rank, want)
		}
	}
}

// The recall check counts the list's picks, entries above a pick, every entry and the
// required items, and names what the pool or the shortlist lacks.
func TestRecall(t *testing.T) {
	head, f1, f2 := int(proto.ItemSlot_ItemSlotHead), int(proto.ItemSlot_ItemSlotFinger1), int(proto.ItemSlot_ItemSlotFinger2)
	st := &shortlistState{rows: make([][]*slRow, len(gearSlotNames)), kept: make([][]*slRow, len(gearSlotNames))}
	a, b, c := row(1, 0, "", 10), row(2, 0, "", 9), row(3, 0, "", 1)
	a.Slot, b.Slot, c.Slot = "head", "head", "head"
	st.rows[head] = []*slRow{a, b, c}
	st.kept[head] = []*slRow{a, b}
	r1, r2 := row(10, 0, "", 5), row(11, 0, "", 4)
	r1.Slot, r2.Slot = "finger2", "finger2"
	st.rows[f1], st.rows[f2] = []*slRow{r1, r2}, []*slRow{r1, r2}
	st.kept[f2] = []*slRow{r1}
	e := func(id int32, bis bool, loss float64, avail string) listEntry {
		return listEntry{bisEntry: bisEntry{ID: id, BiS: bis, Loss: loss}, Avail: avail}
	}
	// Item 3 beats its pick only by noise and item 4 is out of reach: neither counts above a pick.
	*gearShortlistNoise = 0.5
	defer func() { *gearShortlistNoise = 0 }()
	entries := []listEntry{
		e(1, true, 0, ""), e(2, false, -1, ""), e(3, false, -0.3, ""), e(99, false, 5, ""),
		e(10, true, 0, ""), e(11, true, 0, ""), e(4, false, -3, "infeasible"),
	}
	slots := []string{"head", "head", "head", "head", "finger", "finger", "head"}
	got := st.recall(entries, slots, []int32{3, 12345})
	want := map[string][2]int{"picks": {3, 2}, "above a pick": {1, 1}, "listed": {5, 3}, "required": {1, 0}}
	for _, k := range got {
		if w := want[k.Kind]; k.InPool != w[0] || k.Kept != w[1] {
			t.Errorf("%s: %d of %d, want %d of %d", k.Kind, k.Kept, k.InPool, w[1], w[0])
		}
	}
	if got[0].Missed == nil || got[2].NotPool == nil || got[3].NotPool == nil {
		t.Errorf("missing names: %+v", got)
	}
}

func TestCapLine(t *testing.T) {
	caps, _ := parseCaps("melee:8,defense:440,uncrushable:102.4", 60)
	got := capLine(caps, []float64{7, 141, 98.3}, 60)
	want := []string{"hit 7.0% (below 8% hit)", "Defense 441.0 (above 440 Defense)", "miss+dodge+parry+block 98.3% (below uncrushable)"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A ring goes in the first ring slot unless the other ring is of its unique category, and an
// off hand can't be measured next to a two hander.
func TestShortlistPlace(t *testing.T) {
	itemsByID[9601] = &proto.UIItem{Id: 9601, UniqueCategory: 5}
	itemsByID[9602] = &proto.UIItem{Id: 9602, UniqueCategory: 5}
	itemsByID[9603] = &proto.UIItem{Id: 9603}
	twoHandItems[9700] = true
	f1, f2 := int(proto.ItemSlot_ItemSlotFinger1), int(proto.ItemSlot_ItemSlotFinger2)
	mh, oh := int(proto.ItemSlot_ItemSlotMainHand), int(proto.ItemSlot_ItemSlotOffHand)
	ref := make([]*proto.ItemSpec, len(gearSlotNames))
	ref[f1], ref[f2] = &proto.ItemSpec{Id: 9603}, &proto.ItemSpec{Id: 9601}
	ref[mh] = &proto.ItemSpec{Id: 9700}
	keep := func(_ int, spec, _ *proto.ItemSpec) *proto.ItemSpec { return spec }
	gear, at := shortlistPlace(ref, f2, gearOption{spec: &proto.ItemSpec{Id: 9602}}, keep)
	if at != f2 || gear[f2].Id != 9602 || gear[f1].Id != 9603 {
		t.Errorf("a ring of the other ring's category went to %s", gearSlotNames[at])
	}
	if _, at := shortlistPlace(ref, f2, gearOption{spec: &proto.ItemSpec{Id: 9604}}, keep); at != f1 {
		t.Errorf("a plain ring went to %s, want finger1", gearSlotNames[at])
	}
	if gear, _ := shortlistPlace(ref, oh, gearOption{spec: &proto.ItemSpec{Id: 9605}}, keep); gear != nil {
		t.Error("placed an off hand next to a two hander")
	}
	gear, _ = shortlistPlace(ref, mh, gearOption{spec: &proto.ItemSpec{Id: 9701}, twoHand: true}, keep)
	if gear[oh] != nil || gear[mh].Id != 9701 {
		t.Error("a two hander didn't empty the off hand")
	}
}
