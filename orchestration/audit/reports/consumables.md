# Consumables pass 126 (master fb177b9cbe)

Moved since bebbff3ab (25 watched files): sim/core/consumes.go, buffs.go, sim/common/item_effects.go, forever_armor_uses.go, orchestration/standards.md and 19 Phase 0 gear sets. No presets.ts, mksettings, debuffs.go, forever_enchants.go or assumptions change. Client 1.60.1.71139 is still the latest build.

| Change | Verdict |
|---|---|
| consumes.go: Healthstone and Demonic Rune share the 60 s replenish category with mana gems and the Robe of the Archmage | matches client SpellCategories (cited in the diff); no consumable value moved |
| buffs.go: world buffs not in raid instances (Attributes_6 0x800, build 71139) | comment only |
| item_effects.go: Might of Shahram stun skips a stun-immune boss; Frightskull's disease lowers AP by 92 under Forever | matches client per comments; not a preset consumable |
| Affliction (and Alliance copy) weapon enchant 1248805 to 2568 Mighty Intellect (Intellect +22) | allowed, borderline source (Thorium Brotherhood Revered); ench.py checks the value |
| Phase 0 sets: trinket 10455 to 13965 (Blackhand's Breadth), 13982 to 647, others | gear pass owns legality; 13965 is in phase0_content.json with a Wowhead Forever quest source |

scan.sh: the "banned" section lists 2544 (Arcanum of Focus) and 1248805 in Phase 0 sets and "NONSYN" trinkets. All are the Phase 0 rule (standards 43, phase0_enchants.json and phase0_content.json), already on master at bebbff3ab, so not findings here. Revelation outside shamans, two +2% crit elixirs: empty. minor-armor count 3 is by design (see open finding).

New: consumables-20261205-1 (low, standards 7 on Revelation is stale). Open findings 20261202-1, 20261125-2, 20261125-1 and 20261110-1 are unchanged (no presets or enchant table moved). No sims run.
