package main

import "testing"

// A pick's conditional loss is minus what its effects gain with the condition met, so it moves up
// the list against Orcs. An item that isn't a pick keeps its simmed loss, and a condition that
// gains nothing keeps 0.
func TestPickGains(t *testing.T) {
	slots := []bisSlot{{name: "trinket", entries: []bisEntry{
		{ID: 13965, Name: "Blackhand's Breadth", BiS: true, Conditional: []bisConditional{{Label: "vs Orcs or Ogres", Rank: 1, BiS: true}}},
		{ID: 1, Name: "Other pick", BiS: true, Conditional: []bisConditional{{Label: "vs Undead", Rank: 2, BiS: true}}},
		{ID: 22321, Name: "Heart of Wyrmthalak", Loss: 0.5, Conditional: []bisConditional{{Label: "vs Orcs", Rank: 1, Loss: -29.6}}},
	}}}
	items := map[int32]effectsItem{
		13965: {DPS: 10.2, Conditional: []effectsConditional{{Label: "vs Orcs or Ogres", DPS: 20.1}}},
		1:     {DPS: 5, Conditional: []effectsConditional{{Label: "vs Undead", DPS: 5}}},
		22321: {DPS: 14.2, Conditional: []effectsConditional{{Label: "vs Orcs", DPS: 42.4}}},
	}
	got := pickGains(slots, items)[0].entries
	if c := got[0].Conditional[0]; c.Loss != -9.9 || c.Rank != 1 || !c.BiS {
		t.Errorf("Breadth vs Orcs or Ogres: %+v, want loss -9.9 at rank 1", c)
	}
	if c := got[1].Conditional[0]; c.Loss != 0 || c.Rank != 2 {
		t.Errorf("a pick that gains nothing changed: %+v", c)
	}
	if c := got[2].Conditional[0]; c.Loss != -29.6 {
		t.Errorf("Heart, not a pick, changed: %+v", c)
	}
}
