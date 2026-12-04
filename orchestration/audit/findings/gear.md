# Findings: Synthetic gear

Format and rules: `orchestration/audit/PASS.md`. Newest first.

## Open

## Resolved

### gear-20261204-1: six items picked or top 5 in a slot were missing from phase0_content.json, so their ranks exited 1
- severity: medium (the ranks that met them stopped; no list moved)
- affects: Ring of Demonic Guile 18314, Magni's Will 12548, Calm Air Band 286597, Wand of Eternal Light 22254, Earthenweave Leggings 254125, Grovekeeper Handguards 273893
- found: 2026-12-04, ring re-rank (f430903bd)
- evidence: bis_phase0.sh fails a run when a pick or a slot's top 5 isn't in the content check (standards 43). Sources: db.json and Wowhead Forever (dataEnv 16, tier 3): Alzzin the Wildshaper (Dire Maul East); quest The Princess's Surprise, factionRestriction 1 (Alliance); Watchman Doomgrip and the Secret Safe (Blackrock Depths); Tailoring recipe 1257488 (Bolt of Runecloth 6, Essence of Earth 2, Rune Thread; pattern source unknown); Calm Air Band has no source (BoE green, ilvl 60); Grovekeeper Handguards' recipe 1292930 needs 3 Malleable Essence of Nature, a raid disenchant.
- resolved: 2026-12-04, 984ba9d81. Added with notes; Earthenweave Leggings in with "unsure, standards 42", Calm Air Band doubtful, Magni's Will Alliance only, Grovekeeper Handguards out. Its set-mates Grovekeeper Trousers 273884 and Legguards 273892 (recipes 1292920 / 1292929, 5 essence each) were doubtful and are now out too.

### gear-20261202-2: the "already owned" pick rule (2026-12-02) isn't in standards.md and phase0_check.py flags its picks
- severity: low
- affects: Enhancement list (Bloodmail Boots 203.8g/DPS over the 30g line; Don Julio's Band, Frostwolf Exalted, infeasible)
- found: 2026-12-02, master 1a6cd9c6e
- evidence: the rule is only in the `bis_phase0.sh` header comment ("user, 2026-12-02", `owned` field in `phase0_content.json`). `grep -in owned orchestration/standards.md` finds nothing. phase0_check.py prints both picks as gold-line and infeasible breaks. Items are within the ruling, and the list's note says "owned Dec 2".
- proposed fix: add the ruling to standards 43, and teach phase0_check.py to skip picks whose content entry has `owned` for the build's class.
- needs: orchestrator fix
- resolved in part: 2026-12-04, 81efb0692. phase0_check.py skips the infeasible and gold-line flags on a pick whose content entry is `owned` by the list's class (the Enhancement Bloodmail Boots and Don Julio's Band flags are gone). The ruling itself is still only in the bis_phase0.sh header: the orchestrator records it in standards 43 with the user's words.

### gear-20261202-1: 4 Enhancement requests wear the pre-Dec 2 gear set
- severity: low (two slots, feet and one ring; size not measured)
- affects: shaman__enhancement-level60, -imp-gw, -mana-tide, -water-shield
- found: 2026-12-02, master 1a6cd9c6e
- evidence: `python3 tools/audit/gear/phase0_check.py` prints "its equipment is not level60_phase0" for all four. The gear set now has Bloodmail Boots 14616 and Don Julio's Band 19325; the requests have 22240 and 275977.
- proposed fix: regenerate the four requests from the new gear set.
- still open at master a80418a23 (pass 91): same 4 requests flagged.
- needs: orchestrator fix
- resolved: 2026-12-04, bd534ba0b (the four Enhancement requests wear the Phase 0 set's Bloodmail Boots and Don Julio's Band); phase0_check.py no longer flags them.

### gear-20261127-1: 29 DPS requests still wear pre-6bd2d60a2 gear, with Armaments of Battle items now marked out
- severity: medium (the report sims gear the lists no longer pick; size not measured, items are trinkets, wrists, rings and heads)
- affects: Balance (4 builds), Feral cat (2), Elemental (2), Enhancement (4), Smite, Affliction/Demonology/Destruction warlock (12), Fury 2H (3)
- found: 2026-11-27, master 34994816e7
- still open at master 5ab589d858 (pass 85): same 29 requests flagged.
- evidence: `python3 tools/audit/gear/phase0_check.py` prints 29 "its equipment is not level60_phase0_<spec>" lines. Commit 6bd2d60a2 (Nov 26) re-ran the lists without the Armaments of Battle rewards (Talisman of Ascendance 22678, Verimonde's Last Resort 22688, Bracers of Subterfuge 22668) and rewrote the gear sets (`grep -c 22678 ui/warlock/gear_sets/level60_phase0_affliction*.json` is 0), but tools/dps_report/req/*.json were not regenerated; the race overrides (Gnome, Human, Tauren, Dwarf, Skyborne) flag the same items as out. Shared run builds sim the old gear. List dps vs shared run is ~1% lower for every spec incl. unchanged ones (fight difference, not flagged).
- proposed fix: regenerate the report requests and race overrides from the new gear sets (regenerate-dps-report).
- needs: orchestrator fix
- resolved: 2026-11-27, 313069ce (branch phase0-regear; requests and race rows regenerated in 48cc3aed and 313069ce). Evidence: `python3 tools/audit/gear/phase0_check.py` now prints no 'equipment is not level60_phase0_*' line and no `_hit` or non-Phase 0 gearSet line for any DPS request or race row (31 findings, all tank/healer builds or the three known DPS close calls). Re-sim at 5000 iterations: Smite 678.9 vs list 687.3, Destruction 866.4 vs list 874.8 (both about 1% low, the known fight difference).
