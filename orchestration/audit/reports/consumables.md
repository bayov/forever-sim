# Consumables pass 129, master d7ac19d25

Findings: consumables-20261206-1 (low): rogue poison hand order, presets.ts vs mksettings.

Verified (diff e0a496a4d..d7ac19d25, 9 watched files):
- assumptions_def.py hunter_tsa_hm_rank now says 90 (resolves consumables-20261205-2 for that file; standards 8a text not rechecked here, left open).
- elemental_shaman presets: talents string and comments only; no consumes change.
- mage, warrior presets: comment-only. rogue gear seal_fate_daggers: trinket order swap only (13965, 19289 both Phase 0 items).
- rogue Combat Daggers talent string change is rotation-side, not this audit's.
- feral_tank, protection_paladin: out of scope.
- scan.sh: only the known Phase 0 Revelation / Arcanum of Focus hits (open finding 20261205-1). No sim/core buff, debuff, consumes changes. Client build 71309 unchanged; no class branch relevant (all stale).

Open items: the existing findings 20261205-1, 20261205-2, 20261202-1, 20261125-1/-2.
