package core

import "testing"

// TestNoProcsReachesNoDealtListener checks that a SpellFlagNoProcs spell's hits and ticks reach
// none of its caster's raw OnSpellHitDealt and OnPeriodicDamageDealt auras (Warblade of Caer
// Darrow's Frost hit rolled Weaponmaster and Unbridled Wrath; EV-0165), while other spells' do.
func TestNoProcsReachesNoDealtListener(t *testing.T) {
	for _, flags := range []SpellFlag{SpellFlagNone, SpellFlagNoProcs} {
		heard := 0
		listen := func(*Aura, *Simulation, *Spell, *SpellResult) { heard++ }
		at := &auraTracker{}
		aura := &Aura{active: true, OnSpellHitDealt: listen, OnPeriodicDamageDealt: listen}
		at.onSpellHitDealtAuras = append(at.onSpellHitDealtAuras, aura)
		at.onPeriodicDamageDealtAuras = append(at.onPeriodicDamageDealtAuras, aura)
		spell := &Spell{Flags: flags}
		at.OnSpellHitDealt(nil, spell, &SpellResult{})
		at.OnPeriodicDamageDealt(nil, spell, &SpellResult{})
		if want := map[SpellFlag]int{SpellFlagNone: 2, SpellFlagNoProcs: 0}[flags]; heard != want {
			t.Errorf("flags %v: the listener heard %d events, want %d", flags, heard, want)
		}
	}
}
