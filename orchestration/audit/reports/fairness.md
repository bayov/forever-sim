# Fairness pass 74 (2026-12-05, master fb177b9)

Previous: pass 73 at bebbff3ab; baseline sweep 39c0f8df0. Client 1.60.1.71139. Full pass (sim/core, class code, requests and gear sets changed).

## What changed on master (bebbff3ab..fb177b9, 17 commits)
- e3c3c5e45 Destiny on Arms and the Ret Warblade sets; Mighty Intellect on Affliction.
- 458994177 Blackhand's Breadth on Feral, Survival, four rogues, Ret Undead (fairness-20261203-2).
- f430903bd Fury / Fury 2H ring re-rank (Don Rodrigo's Band open to both factions); bd534ba0b Enhancement requests on their Phase 0 set.
- 9855e5fac mechanics fixes: mana gems share spell category 30 with Robe of the Archmage, Demonic Rune and Healthstones; Libram of Law x1.04; Might of Shahram skips stun-immune; item swaps; Weakening Disease; Riptide.
- fb177b9 DPS Report regenerated, all 68 DPS builds (metas' `published.dps` not refreshed: results-20261205-1, not duplicated here).

## What I checked
- 5k race sweep (tools/audit/fairness/sweep.py) on the fb177b9 CLI; table in orchestration/fairness_report.md §1 and ref/fairness/table_baseline.md. New baseline fb177b9.
- Published (builds.json) against the shared 20k run: all 68 within 1.1; against the 5k sweep at the report race: every base build within 1.7. The report is current and its order matches.
- Movement against baseline: every move traced to a commit (list in §1). Rows of classes with no change are bit-identical. No leak.
- phase0_check.py: every DPS list on sim 5f088bfe2 (Dec 1 rulings) or later; DPS `!` lines are open items 1.0 to 1.9 above a pick (Destruction main hand, Enhancement main hand, BM trinket / ranged, Ret trinket), within ranking noise.
- Robe of the Archmage after the shared cooldown, paired 20k, seeds 1 / 1000003 ($AUDIT_WORK/fairness/robe/run.py):

| Request | Robe (worn) | Robes of Dark Summons | Alanna's Embrace |
|---|---|---|---|
| mage__frostfire | 852.5 / 853.1 | -6.18 | -5.55 |
| mage__fire | 912.9 / 912.6 | -4.87 | -7.98 |

- Frostfire race, paired 20k: Human 852.8, Gnome +2.62, Undead -1.20 (fairness-20261205-1).
- Explosives: Fury, Fury 2H, Mutilate, Combat Swords / Daggers, Seal Fate Swords and the Ret requests still have none (fairness-20261125-2).

## Findings
- New: fairness-20261205-1 (low) Frostfire's best race is now Gnome (+2.6), after the gem / Robe cooldown cost it 9.5.
- Resolved: fairness-20261203-1 (lists re-ranked on post-batch sims).
- Still open, re-checked: 20261204-1, 20261203-3 (Undead +2.2 to +7.3 over eight report races), 20261125-1/-2/-3, 20261124-2, 20261118-1.
- results-20261205-1 (metas' published.dps stale): independently confirmed; /tmp/audit-work/runs/vs_published.txt reads those metas, so its 56 moves are not report staleness.

## Left for later
- Whether the Fire / Frostfire APLs should hold the Robe's use so gems aren't locked out (rotation pass's ground; the -9.5 may be partly recoverable).
