package core

// Two attributes of the Forever client's spell rows that the sim reads from the rows themselves
// rather than flagging spell by spell (client_spell_attributes_auto_gen.go, made by
// tools/gen_client_spell_attributes.py from SpellMisc and SpellEffect).
//
// RegisterSpell gives a spell registered under Forever with the ID of such a row:
//   - SpellFlagNoProcs for Suppress Caster Procs (Attributes[3] 0x10000), as wowsims/forever does
//     (sim/core/spelldata/resolve_spell.go, rowFlags). The user ruled on 2026-12-01 to honour the
//     bit on every spell we model, read from the client's rows.
//   - SpellFlagAbility for the ability attribute (Attributes[0] 0x10), which Crusader's Wrath and
//     The Furious Storm read (EV-0144, user ruling 2026-12-01).

var (
	clientSuppressCasterProcsSet = idSet(clientSuppressCasterProcs)
	clientAbilitiesSet           = idSet(clientAbilities)
)

// The flags the client's row for spellID states, under Forever.
func clientSpellFlags(spellID int32) SpellFlag {
	if spellID == 0 {
		return SpellFlagNone
	}
	var flags SpellFlag
	if clientSuppressCasterProcsSet[spellID] {
		flags |= SpellFlagNoProcs
	}
	if clientAbilitiesSet[spellID] {
		flags |= SpellFlagAbility
	}
	return flags
}
