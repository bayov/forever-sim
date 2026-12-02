# tank_rotations pass 38

master 1a6cd9c6e0, 2026-12-02. Previous pass on 3523065f4f. Result: quiet (no new findings).

## What changed

38 non-merge commits. No tank APL, tankbench request, rotopt tank template, encounter file, `tools/tankbench` or
`tools/tankscore` changed. Watched sim files that changed, and whether they reach a tank request:

- `sim/druid/*` (`8d1932fb5`, Balance rework of push 114344): Balance talents and Moonkin Form only; no bear row
  moved from it.
- `sim/paladin/soc.go` (`e59cadba3`): Seal of Command rolls Windfury Totem. The paladin tanks use Seal of Fury
  (20423); no effect.
- `sim/shaman/windfury_weapon.go` (`c52117249`), `fire_totems.go`/`lightning_overload.go` (`b8a4afd7e`
  Revelation: totem attacks out), `items.go`/`shaman.go` (rename): Warden rows moved from `b8a4afd7e` (below).

## Baseline

13 requests x 7 bosses, 1,000 iterations, default seed; new `ref/tank_bench/summary.tsv`. Every row moved (0 of
104 identical), all down. Scoring-mean change in score / SafeDPS / healing needed:

| request | score | SafeDPS | healing needed |
|---|---|---|---|
| druid_bear_max_threat | -22.5 | +2.0 | +28.8 |
| druid_bear_balanced | -67.2 | +2.0 | +26.3 |
| druid_bear_max_survival | -168.8 | 0.0 | +19.4 |
| paladin_protection_max_threat | -47.7 | -4.2 | +45.8 |
| paladin_protection_balanced | -93.3 | -4.8 | +36.6 |
| paladin_protection_max_survival | -154.4 | -1.8 | +18.5 |
| shaman_warden_max_threat | -205.0 | -71.5 | +62.5 |
| shaman_warden_balanced | -204.4 | -64.8 | +27.5 |
| shaman_warden_max_survival | -240.4 | -27.7 | +16.3 |
| warrior_protection (legacy) | -99.8 | 0.0 | +35.2 |
| warrior_protection_max_threat | -142.1 | -34.8 | +78.0 |
| warrior_protection_balanced | -139.5 | -31.2 | +27.0 |
| warrior_protection_max_survival | -219.5 | -35.8 | +15.1 |

Bisected with tankbench built at each commit (`tools/audit/tank_rotations/bisect_rows.sh`, rows Warrior legacy
Broodlord, Warden Max threat Onyxia, Warrior Balanced Golemagg, Paladin Balanced Magmadar). Four commits move them,
each a sourced rule or user ruling, so no regression finding:

| commit | rule | what moves |
|---|---|---|
| `4ded70d27` | Suppress Caster Procs: Warblade of Caer Darrow's / Iceblade Hacker's Frost hit reaches no caster listener (EV-0165) | Warrior (non-legacy) and Warden, which wield one of the two: Warden Max threat Onyxia SafeDPS 3490 -> 3371, Warrior Balanced Golemagg 4324 -> 4249 |
| `b8a4afd7e` | Revelation: Searing/Magma Totem attacks neither roll nor spend it | Warden: Onyxia 3371 -> 3304 |
| `98574786e` | user ruling 2026-12-01 (R-0054): two elixirs of one stat count the stronger only | every request: all drink Elixir of the Phalanx beside Elixir of Greater Fortitude, so the Fortitude's Health no longer counts; healing needed up everywhere, legacy warrior Broodlord 556 -> 439 |
| `e90ebb4b8` | user ruling 2026-12-01 (EV-0144): Templar's Bulwark (an ability) rolls no Crusader's Wrath | Paladin: Balanced Magmadar 3819 -> 3799 |

`179fa0c93` (haste), `c52117249` (Windfury Weapon off the totem) and `e59cadba3` moved none of the bisect rows.

Notes for other auditors (not rotation findings):
- The Greater Fortitude in each tank request now adds nothing, but no other elixir can take its place, so
  removing it gains nothing (tank_gear / consumables to confirm).
- Iceblade Hacker / Warblade lost value for the Warrior and Warden tanks after `4ded70d27`; whether they're still
  the best main hands is tank_gear's question.

## Rotation lines

No rotation, and no mechanic a rotation line times, changed (the paladin's Templar's Bulwark timer is still under
finding 20261104-3; losing its Crusader's Wrath roll shifts its value only slightly). No new one-line A/B was due.

## Open

- Findings 20261104-11 and 20261104-3 still wait on user rulings; the rest of `## Open` is unchanged.
- The Windfury main-hand ability timing item (pass doc, Open items) is still not done.
