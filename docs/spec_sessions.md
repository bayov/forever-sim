# Spec sessions

The user plays a few specs and wants their BiS work fast after a patch, in the order they pick. So each of
those specs has a named Claude session of its own that runs the `spec-bis` skill. The DPS Report session
(`forever-sim`) still sims every report build, but it hands a routed spec's BiS work to its session instead of
doing it (user, 2026-12-30).

| Spec | Session | What the session holds |
|---|---|---|
| Enhancement Shaman | `enha-sim` | `ui/enhancement_shaman/bis/level60_phase1.*` (list, dungeon list, near sets, effects, usables) and its gear set, BayovCore's Enhancement data (BiS, Auto Swap, stat weights, Rotation HUD, consumes seeds), the BiS page artifact, consumables |
| Holy and Discipline Priest | `priest-heal-sim` | `ui/healing_priest/bis/level60_phase1_priest_*` (lists, `.weights.json` stat weights) and their gear sets, BayovCore's priest data (BiS, level 60 stat weights, consumes seeds), the priest BiS page artifact, consumables |
| Protection Warrior (Balanced, Max threat, Max survival, Max DPS) | `warr-tank-sim` | `ui/tank_warrior/bis/level60_phase1_warrior_protection_*` and their gear sets, BayovCore's warrior data |

The spec sessions and `forever-sim` are cloud sessions, so sims don't load the user's PC (user, 2026-12-30). One
local session, `local-sim` on the user's PC, does only what needs that PC:

| Session | What it does |
|---|---|
| `local-sim` | Refreshes the game snapshot (below), reads what else is only in the game folder (combat logs, screenshots), runs `uv run bayovui/build/deploy.py forever` after a wow push, and anything else that needs the PC |

A cloud session that needs one of those sends `local-sim` a `SendMessage` (for a deploy: the wow commit, for
anything else: what it needs).

Everything else stays with the report session, including Enhancement's report build list
(`level60_phase1_report.*`). The priest and warrior lists are also what the report's healer and tank builds
wear, so the report re-sims those builds on whatever list their session pushed.

The user's rulings on lists, gear, enchants, consumables and the pages are in
[user_rulings.md](user_rulings.md). Every spec session and the report session follow them.

## The game snapshot

The cloud sessions can't see the game folder, and forever-sim is a public repo, so the user's game data
is in the private wow repo (bayov/wow, add it to the session if it lacks it) as a snapshot:

| File in `bayovui/data/game_snapshot/` | What it holds |
|---|---|
| `<guid>.json`, one per character on the accounts the user plays | The sim player (worn gear and enchants, talents, race, level, professions, weapon skill) as `logcheck -player-out` builds it from the newest history record, the bags and bank item IDs with when each was seen, and `made` (when the snapshot was taken) and `date` (the gear's record) |
| `ah_prices.json` | The newest auction price of each item over both accounts' scans, as `[copper, unix time]` by item ID |

Characters are known by GUID: `key` and `char` are for display. A character with no history record has
only its bags and bank.

How a cloud session uses it, from its wow clone:

- BiS page: `python3 tools/bis_page/build.py --spec <spec> --gear-from-snapshot --wow <wow clone> ...`
  takes the gear, bags and bank of the spec's `player.json` GUID, and the note prices from `ah_prices.json`.
- Stat weights: `uv run bayovui/build/statweights.py --snapshot "<name or GUID>"` (in the wow clone, with
  `FOREVER_SIM=<our checkout>`) for the own-gear run, and with `--bis <list>` for the BiS run.
- Anything else reads the JSON directly.

Never copy the snapshot's contents into forever-sim. Name items by ID in commits and docs, not the user's
gear lists or prices.

Refreshing: `local-sim` runs `FOREVER_SIM=<checkout> uv run bayovui/build/gamesnapshot.py` in a wow clone
and pushes `main`, when the user asks or when a session asks with `SendMessage`. WoW writes its saved data
only on /reload, logout or exit, so the snapshot is as new as the last of those. A session that needs the
current gear checks `made` and `date` first, and asks `local-sim` to refresh it when the user played since
then. The user's word is the only way to know that, so when in doubt, ask for a refresh in the status line
and go on with the old snapshot.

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
