# Spec sessions

The user plays a few specs and wants their BiS work fast after a patch, in the order they pick. So each of
those specs has a named Claude session of its own that runs the `spec-bis` skill. The DPS Report session
(`forever-sim`) still sims every report build, but it hands a routed spec's BiS work to its session instead of
doing it (user, 2026-12-30).

| Spec | Session | What the session holds |
|---|---|---|
| Enhancement Shaman | `enha-sim` | `ui/enhancement_shaman/bis/level60_phase1.*` (list, dungeon list, near sets, effects, usables) and its gear set, BayovCore's Enhancement data (BiS, Auto Swap, stat weights, Rotation HUD, consumes seeds), the BiS page artifact, consumables |
| Holy and Discipline Priest | `priest-heal-sim` | `ui/healing_priest/bis/level60_phase1_priest_*` and their gear sets, BayovCore's priest data |
| Protection Warrior (Balanced, Max threat, Max survival) | `warr-tank-sim` | `ui/tank_warrior/bis/level60_phase1_warrior_protection_*` and their gear sets, BayovCore's warrior data |

The spec sessions and `forever-sim` are cloud sessions, so sims don't load the user's PC (user, 2026-12-30). One
local session, `local-sim` on the user's PC, does only what needs that PC:

| Session | What it does |
|---|---|
| `local-sim` | Reads the game folder (worn gear, bags and bank from BayovCore's saved data, AH scans, combat logs, screenshots), runs `uv run bayovui/build/deploy.py forever` after a wow push, and anything else that needs the PC |

A cloud session that needs one of those sends `local-sim` a `SendMessage` (for a deploy: the wow commit, for
game data: what it needs). It can't see the game folder itself, so `--gear-from-game` only works on `local-sim`.
How game data reaches the cloud sessions is not settled yet: forever-sim is a public repo, so the user's gear,
bags and AH prices don't get committed there.

Everything else stays with the report session, including Enhancement's report build list
(`level60_phase1_report.*`). The priest and warrior lists are also what the report's healer and tank builds
wear, so the report re-sims those builds on whatever list their session pushed.

## Routing a change

When the report session's work would re-rank, rebuild or deploy a routed spec's list, stat weights,
consumables, BayovCore data or page:

1. Push the change to master first, then `ListAgents`.
2. If the session is listed, `SendMessage` it by name, in three lines: the master commit to use, what changed
   for that spec (a hotfix to its items, a sim fix, a new client build), and `urgent` or `when free`. Then move
   on. Don't wait for it and don't poll it.
3. If the session isn't listed, tell the user once in the reply and leave that spec's BiS work undone, unless
   the user says otherwise.

The spec session answers with a one-line status (sim and wow commits, the list's DPS before and after). The
user may also ask a spec session directly and skip the report.
