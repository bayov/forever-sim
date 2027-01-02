---
name: spec-bis
description: Refresh the BiS list, near sets, stat weights, consumables, BayovCore data and BiS page of one of the specs the user plays, in that spec's own session (docs/spec_sessions.md). Spec sessions only, never the forever-sim session. Use on /spec-bis, when the DPS Report session or the user asks this session to update its spec after a patch, hotfix or sim change, or asks for its BiS, weights or consumables.
---

# Spec BiS refresh

```
/spec-bis <spec>[,<spec>...] [quick|full]
```

`<spec>` is `enh`, `priest` or `warrior`. Several specs run in the order given. `quick` is the default.

Run it only in a spec session (`enha-sim`, `priest-heal-sim`, `warr-tank-sim`). The DPS Report session
(`forever-sim`) never runs it: it routes the work here (`docs/spec_sessions.md`). How a list is made and its knobs are in `docs/bis_lists.md`. The page
build is in `tools/bis_page/README.md`.

## Rules

- Work in your own git worktree from `origin/master`, never in `~/projects/forever-sim`. Use the
  commit the request names when it names one.
- Never touch the DPS Report's files (`ui/dps_report/`, `ui/scss/dps_report/`, `tools/dps_report/`,
  the report's `*_report.*` lists) and never run `make dps-report-deploy`. When our change makes report builds
  stale, say so once in the status.
- Horde only. Read `docs/user_rulings.md` first: the user's rulings there win over defaults (Phase 1
  BiS, near sets, conditional ranks, raid vs dungeon uses, situational BiS, source lines).
- The user's gear, bags, bank, race, level, talents, professions and AH prices come from the wow
  repo's game snapshot (`bayovui/data/game_snapshot/`, docs/spec_sessions.md). Check its `made` and
  `date` fields first. When the user has played since then, `SendMessage` `local-sim` to refresh it
  and go on with the old one meanwhile, unless the run needs the new gear.
- Sims run in the background with their output in a file. Read only the summary lines.

## Spec settings

| Spec | List | Settings |
|---|---|---|
| `enh` | `ui/enhancement_shaman/bis/level60_phase1.bis.json` | `PHASE=1 DUR=170 USE_DUR=170 USE_BOSS_DUR=0`, page `--spec enhancement_shaman` |
| `priest` | `ui/healing_priest/bis/level60_phase1_priest_holy.bis.json` and `level60_phase1_priest_discipline.bis.json` | `PHASE=1 RACE=RaceUndead SPEC=priest_holy`, then `SPEC=priest_discipline` (the healbench requests are Human, the report's race, so `RACE` makes the list Undead and Horde). The gear sets keep Insight (1248757) on the main hand. Both are heal bench specs (`tools/rotopt/phase0_specs.json`): scored by damage carried on the report's bosses, Holy in the tank and raid roles, Discipline in the tank role. The bench sets `DUR=0 USE_DUR=0`. The lists open Enchanting and Tailoring items (`professions` in `phase0_specs.json`). Confirm a changed pick with `rotopt -heal-variants` at 10,000 iterations: a slot's ranking is noisy by about 1 point (Holy) and 3 (Discipline). Stat weights: `python3 tools/bis_page/heal_weights.py --spec healing_priest` in place of step 5 (about an hour for both). Page `--spec healing_priest`, presets Holy and Discipline. No dungeon list and no near sets yet |
| `warrior` | `ui/tank_warrior/bis/level60_phase1_warrior_protection_balanced.bis.json`, `_max_threat`, `_max_survival` and `_max_dps` | `PHASE=1 SPEC=warrior_protection_<preset>` for each of the four. Tank bench specs: scored by the preset's tank score on the report's bosses. The bench sets `DUR=0 USE_DUR=0`. No dungeon list and no near sets yet. Stat weights: `python3 tools/bis_page/tank_weights.py --spec protection_warrior` in place of step 5, then `tank_parts.py` for each item's survival, threat and DPS. Page `--spec protection_warrior` |

Add a row when a new spec session starts.

## Quick (about 1 hour)

1. **Re-rank.** `RANK_ONLY=1 <settings> tools/rotopt/bis_phase0.sh` ranks the picks again on the new
   sim, picks pinned. It also writes the effects, the gear set and the usables file.
2. **Challengers.** Any item that beats its pick by more than 1 DPS is confirmed with
   `rotopt -gear-eval-sets` on seeds 1, 1000001 and 2000001 at 50k iterations each. It becomes the
   pick only when it still wins there.
3. **Dungeon list.** The same re-rank with `USE_DUR=90` and
   `OUT=<list minus .bis.json>.dungeon.bis.json`.
4. **Near sets.** Score the sets already in `<list>.sets.json` again on the new sim (the way
   `tools/rotopt/bis_sets.py` confirms them) and keep those still within 0.5%.
   Drop any set whose trinkets aren't the picks (user, 2026-12-31). No new search.
5. **Stat weights.** The BiS run and the own-gear run, with the wow repo's `/update-stat-weights`
   (`statweights.py --bis level60_phase1`, then the plain run). A cloud session passes
   `--snapshot "<character>"` to both, so they read the character from the game snapshot.
6. **Consumables.** Update `tools/bis_page/data/<spec>/consumables/` for any consumable the change
   touched (its prices are by hand). The page's sims and BayovCore's seeds follow in steps 8 and 9.
7. **Ship the sim side.** Commit by topic with the session's `Claude-Session:` line, rebase on
   `origin/master`, push `HEAD:master`.
8. **BayovCore.** In a wow clone (`uv run bayovui/build/clone.py <name>`, its `CLAUDE.md`): `bis.py`,
   `weights.py`, `rotation.py` (Enhancement) and `consumes.py` on our master checkout, the builders'
   tests, commit, rebase, push `main`, then `uv run bayovui/build/deploy.py forever` on the user's PC (a cloud session sends
   `local-sim` the wow commit and asks it to deploy). Wow commits get no `Claude-Session:` line.
9. **Page.** `python3 tools/bis_page/build.py --spec <spec> --gear-from-snapshot --wow <wow clone> --out
   tmp/bis_page/out/<spec> --live-files <live list>`, check it with `compare.py` and `screenshot.sh`
   (`local-sim` may use `--gear-from-game` instead),
   then republish the spec's artifact yourself: "Enhancement Phase 1 BiS" (slug fd9cf68d-e946-4233-b14e-d5428c5ebf12,
   link claude.ai/artifact/YKQAefvoBM7S798ots39MT) or "Priest Healer Phase 1 BiS" (slug a4367e8a-046d-471b-88d0-8faaf0e1080c,
   link claude.ai/artifact/MH7CbBvQLjMJZv2vvoANXd, Holy and Discipline on one page, `--spec healing_priest`):
   `list_files` first, the manifest's files, and the listed files removed in the same publish.

## Full (about 3 hours)

Step 1 is a real gear search (`<settings> tools/rotopt/bis_phase0.sh`, no `RANK_ONLY`). Step 4 is a
new near-set search in two passes:

```
tools/rotopt/bis_sets.py <list> --keep 6 --beam 30 --depth-budget 3000 --confirm-within 1.5 --work <w1>
tools/rotopt/bis_sets.py <list> --keep 10 --beam 100 --margin 4 --wide 25 --max-swaps 5 --confirm-within 3 --cache <w1>
```

The other steps are the same as Quick.

After step 1, score the online lists against ours: `tools/rotopt/online_bis.py run --specs <key>` and
`merge` (`docs/bis_lists.md` "Against online lists"), and fix what loses before the near sets.

## Report back

When the request came from another session, answer it with `SendMessage` to the message's `from`, in one
line: the spec, quick or full, the list's DPS before and after, and the sim and wow commits. Add a second
line only for a failure or a call the user must make. When the user asked here, tell them the same.
