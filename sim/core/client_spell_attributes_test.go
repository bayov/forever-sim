package core

import (
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// TestClientSpellFlags checks that RegisterSpell reads the client's Suppress Caster Procs
// (Attributes[3] 0x10000) and ability (Attributes[0] 0x10) attributes off the spell's row under
// Forever, and only there (user ruling 2026-12-01).
func TestClientSpellFlags(t *testing.T) {
	for _, c := range []struct {
		name    string
		spellID int32
		want    SpellFlag
	}{
		// EV-0165: none of 3,045 lone crits refreshed the wearer's Vengeance.
		{"Warblade of Caer Darrow's Frost hit", 1298499, SpellFlagNoProcs},
		{"Sword of Dismemberment's Dismember", 1324687, SpellFlagNoProcs},
		{"Barbaric Crossbow's Wound, an ability too", 1291551, SpellFlagNoProcs | SpellFlagAbility},
		// EV-0144: rolls no Crusader's Wrath though it costs mana (0 of 1,031).
		{"Templar's Bulwark", 1311015, SpellFlagAbility},
		{"Frostbolt", 116, SpellFlagNone},
		{"Flash of Light", 19750, SpellFlagNone},
	} {
		for _, ruleset := range []proto.Ruleset{proto.Ruleset_RulesetForever, proto.Ruleset_RulesetClassic} {
			unit := &Unit{Level: 60, Env: &Environment{Ruleset: ruleset}}
			spell := unit.RegisterSpell(SpellConfig{ActionID: ActionID{SpellID: c.spellID}, Flags: SpellFlagNoMetrics})
			want := c.want
			if ruleset != proto.Ruleset_RulesetForever {
				want = SpellFlagNone
			}
			if got := spell.Flags &^ SpellFlagNoMetrics; got != want {
				t.Errorf("%s (%d) on %v: flags %v, want %v", c.name, c.spellID, ruleset, got, want)
			}
		}
	}
	// A row whose effects only cast another spell hands its hit on, so the bit is not read
	// there, as wowsims/forever's actsItself; clientSuppressCasterProcs holds acting rows only.
	if len(clientSuppressCasterProcs) == 0 || len(clientAbilities) == 0 {
		t.Fatalf("empty client attribute lists (%s)", clientSpellAttributesBuild)
	}
}
