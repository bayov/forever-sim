# Data sources

This is the registry of where forever-sim's game data comes from. Each source has one entry:
what we take, the URLs, the fetcher, its cache, the committed input, what generates the
outputs, who reads them, how often to refresh, and how we tell it's behind.

`python3 tools/sources/stale.py` checks freshness. `python3 tools/sources/stale.py --registry`
fails when a file in `assets/db_inputs/`, or a script under `tools/` or `orchestration/` that
downloads something, isn't named in this file. `make test` runs it, so add a new input or
fetcher here in the same commit.

The `update-sources` skill (`.agents/skills/update-sources/`) is the procedure that runs the
fetchers below in order, regenerates the database and tests.

bayovui (the WoW folder's addons) keeps its own registry in `bayovui/docs/data_sources.md`.
It reads these from us: `assets/database/db.json`, `ui/*/bis/*.bis.json`, the leveling plans
(`ui/<spec>/presets.ts` and their `apls/leveling_plan_*.json`),
`assets/db_inputs/forever_wowhead_items.json`, `forever_wowhead_recipes.json`,
`forever_wowhead_class_spells.json` and `forever_wowhead_new_quests.json`.

## Which source wins

When two sources disagree, the one higher in this list wins:

1. The Forever client and beta itself: its DB2 tables (wago.tools), its tooltips, and what we
   see in game and in combat logs.
   - **Server hotfixes are server data and outrank the client tables for the rows they change.**
     The realms push them into every client's hotfix cache with no new build: the rows on
     https://wago.tools/hotfixes (product `wowf`, by push and table), and foreverchanges.pro's
     "A hotfix to the <date> build" entries on https://foreverchanges.pro/patch-notes, which it
     reads from the launch realms' cache (it marks them "Not in Blizzard's notes"). They often
     reach neither Blizzard's notes, the next client build nor Wowhead for days (the 2026-10-28
     Trueshot Aura and Aspect of the Hawk hotfix sat in a finding for a day because of that).
     Apply them like client data, citing the push or the entry. One that contradicts a user
     ruling still goes to the user, the same day, as a "needs your call" item.
2. Season of Discovery.
3. Anniversary, then 2019 Classic.

**Boss encounters** (what bosses hit for, how often and whom, for the tank and healing sims) come from
Warcraft Logs, which shows what Blizzard's servers did (the user, 2026-11-02): WoW Forever's own logs first
(its raids have them since the 2026-12-09 Phase 1 opening; the benches' bosses are Hyjal Summit's since
2026-12-13), then for a Classic boss Season of Discovery, then Anniversary (its Vanilla raids, then TBC), then
Era. vmangos is the last resort, only where no log shows a value, and says so where it's used.

Otherwise never cite vmangos, and never change the sim on a tooltip alone. Wowhead and foreverchanges.pro
report what the client says, so they rank with it when they show client data. The daily routine
(`tools/forever_update/ROUTINE.md`) and the audit passes rank sources by this list.

## Provenance

- **Scraped inputs carry a `meta` block** as their first key: source, tool, fetch date (UTC),
  and Wowhead's dataEnv where it applies. `tools/sources/meta.py` writes and reads it, and
  `stale.py` reads a scrape's age from it rather than from the file's modification time.
  Today that's the scrapes we wrote ourselves: `forever_wowhead_items.json`,
  `forever_wowhead_recipes.json`, `forever_wowhead_class_spells.json`, `forever_wowhead_new_quests.json`,
  `foreverchanges_loot.json`, `foreverchanges_suffixes.json` and `wowtbc_raid_loot.json`. Their first blocks (2026-10-17) took the date of the commit
  that last changed each file.
- **The 2024 Classic snapshots and the gametables carry nothing.** Their build is only in
  this file and in the fetching code. They stay for now: the Forever client's ItemSparse on
  wago.tools lacks most Classic items (see "Item facts" below).
- **Hand-typed data names its source in a comment**, like `// source: wago
  SpellItemEnchantment 1.60.1.70425`, as bayovui does.
- **Inputs read out of the client's tables name the build** in a meta block:
  `forever_enchants.json`, `forever_use_items.json`, `forever_client_items.meta.json`, `ui/core/forever/racials.meta.json`
  and `forever-wiki/data/abilities.meta.json`. The talent files have a `source` string and a
  `build` per talent.

## The game client's tables

### wago.tools DB2, the Forever client (1.60.1.x)

- **What:** every table of each Forever beta build: spells, talents, items, enchants and the
  rest. We use them for the client diffs, the audit loop's checks, talent trees, racials,
  logcheck's spell and enchant names, and the regen gametables.
- **URLs:** `https://wago.tools/db2/<Table>/csv?build=<version>` and `https://wago.tools/api/builds`.
- **Fetcher:** `tools/sources/wago.py`, for every reader in this repo. `latest [--probe N]` for
  the newest build, `fetch <build> --set <reader>` for a reader's tables (the sets are in its
  `SETS`), `diff <old> <new>` to compare two builds, and `tools/sources/db2diff.py` for the
  report grouped by class. logcheck has the same fetcher in Go, `tools/logcheck/wago.go`.
- **Cache (not committed):** `~/.cache/wow-data/wago/<version>/<Table>.csv`, shared with
  bayovui's build scripts and logcheck. `WOW_DATA_CACHE` moves it, and `tools/audit/setup.sh`
  points it into `$AUDIT_WORK` for a cloud pass. A reader that names no build takes each table
  from the current Forever build (state.json), else the newest 1.60 one with it (`tools/wagocache`,
  `wago.table_path`), never Classic 1.15 or `hotfixes`.
- **Committed results:** the diffs `orchestration/audit/ref/client_update/diffs/<a>-<b>.md`
  (from `tools/sources/db2diff.py`), `orchestration/audit/ref/consumables/builddiff_*.txt`, the talent
  files in `tools/forever_talents/client/`, and `assets/db_inputs/basestats/octregenhp.txt`
  and `regenhpperspt.txt` (below).
- **Readers:** `orchestration/update_ledger.md`, the audit findings, hand edits to the sim,
  `ui/core/talents/trees/*.json` through `tools/forever_talents/import_client.py` and
  `import_talents.py`.
- **Refresh:** each new build. The audit loop runs every 6 hours and its `wago_build`
  external wakes the auditors that read these tables. The daily routine logs "Pull
  wago.tools DB2 data for build N" in `TASKS.md`. Then the `dps-report` skill's full pass.
- **Behind when:** `stale.py` compares the newest build we know (the installed beta, and
  `TASKS.md`) with `foreverClientBuild` in `.agents/skills/dps-report/state.json`.
  `tools/audit/gate.py` compares `wago.py latest --probe 300` with each auditor's state.
- **Note:** the passes say not to reach wago.tools any other way when it refuses.

### wago.tools hotfixes, the realms' rows over a client build

- **What:** the table rows the Forever realms send every client as server hotfixes, which
  outrank the build's own tables for the rows they change (above). The 2026-10-30 hotfix
  that reworked the paladin and druid trees (push 113283 and its neighbours, region 91,
  build 70707) reached us this way, with no new client build.
- **URLs:** `https://wago.tools/hotfixes?product=wowf&search=<text>&page=<n>`, an HTML page
  whose `data-page` attribute holds 25 rows as JSON (push, record, status, build, table,
  region, the row's fields).
- **Fetcher:** `python3 tools/sources/hotfixes.py fetch <build> --set <reader>` asks once per
  table family ("70707 trait", "70707 spell"), which finds every row wago.tools has of those
  tables at that build. `apply <build> --set <reader>` writes the build's tables with the
  rows of one region applied (91, the launch realms, by default; newest push wins, status 2
  removes the record) as the pseudo-version `<version>+hf`, which `wago.py` and everything on
  it reads like a build: `import_db2.py 1.60.1.70707+hf paladin`. `check` compares hotfixed
  rows with the build's rows field by field, which is how the field order was verified.
- **Cache (not committed):** `~/.cache/wow-data/wago/hotfixes/<product>/search/*.json` (one
  file per search, every row it found) and the tables in `~/.cache/wow-data/wago/<version>+hf/`.
- **Committed results:** the talent files in `tools/forever_talents/client/` whose `source`
  names a `+hf` version.
- **Readers:** `tools/forever_talents/import_db2.py` (talent trees), and any script on
  `wago.py` given a `+hf` version.
- **Refresh:** when foreverchanges.pro or the daily routine reports a hotfix the client build
  lacks. `fetch --refresh` and `apply`. **Behind when:** a newer push
  shows on wago.tools than the newest in `hotfixes.py pushes <build>`, or a new client build
  ships, whose own tables then replace the overlay.
- **Note:** wago.tools only has what its users' clients were sent. Its page order is unstable
  among rows logged in the same second, so paging a big search loses rows (5,292 of 6,134 for
  "70707 spell"). `fetch` splits a search of more than 4 pages by the record id's last digits
  ("3 70707 spell", "13 70707 spell") and keeps a part only when it has as many distinct rows as
  the site counts; it prints and exits 1 when a search still comes up short.
- **Locales:** a push sends every locale the same rows, but an enUS client the realm keeps an item
  or spell from gets status 3 or 4 and no data, while other clients get the row. Push 114864's Tier
  1 item stats reached wago.tools only as esES and koKR rows. So within a push a row with data
  beats an enUS row without (`_rank`), text fields in its own language.

### Item facts: the Forever client's ItemSparse over Classic 1.15.3.55646's

- **What:** item set IDs and factions (`gen_db`), which items need a PvP rank (rotopt), and a
  cross-check of item levels and stats.
- **Why two files:** the Forever client's ItemSparse on wago.tools has about 19,000 rows, and
  6,662 of db.json's 11,356 items aren't among them (most Classic items). So the Classic file
  stays, pinned, and the Forever one is laid over it: an item the Forever file has takes its
  set, faction and class mask from there. Whether an item is unique (worn once) comes from these
  too: MaxCount 1 or the "Unique-Equipped" Flags_0 bit (`AttachUniqueFlags`), Classic's for an item
  Forever's file lacks, over anything Wowhead or a hand entry says.
- **Forever:** `python3 tools/sources/itemsparse.py <build>+hf` writes
  `assets/db_inputs/forever_client_items.csv` (ID, name, item level, Flags_1, PvP rank,
  set, damage type, class mask, unique-equip category, MaxCount and Flags_0, from the build's ItemSparse and ItemSet
  tables with the realms' hotfix rows laid over them, through `wago.py`; `hotfixes.py fetch <build>
  ItemSparse ItemSet` first) and `forever_client_items.meta.json` with the build. Set IDs come from
  the ItemSet table's member lists first, because it also lists Classic items ItemSparse lacks.
  The items Forever hides have no row in the build's ItemSparse, and their reveals reach a `+hf`
  build only through the whole "<build> itemsparse" hotfix search (118,766 rows and about 10,000
  wago.tools requests on 71427). So since 71542 itemsparse.py takes those items' rows from
  `forever_revealed.json` instead (run `revealed.py` first), and `hotfixes.py fetch` asks only for
  ItemSet. Item stats don't come from here: ItemSparse gives them as shares of a budget, so they come from
  Wowhead's Forever tooltips, which read the same hotfix rows.
- **Gap:** a set Forever rebuilt keeps Classic members its own ItemSet table no longer lists
  (Shard of the Flame, 17082, in set 241, which Forever's client calls Scale of the Gods with Shard of
  the Scale and Bark of the Scale), because the overlay only sets the set of items the Forever file
  has. Clearing them for every Forever set would also clear 148 Season of Discovery pieces and Champion's Chain Headguard in
  db.json, so it waits for a ruling.
- **Classic:** `assets/db_inputs/wago_db2_items.csv` (2024), the whole ItemSparse of
  `https://wago.tools/db2/ItemSparse/csv?build=1.15.3.55646`. Pinned, no fetcher.
- **Generator:** `go run ./tools/database/gen_db -outDir=assets -gen=db`
  (`OverlayForeverClientItems` in `tools/database/wago_db.go`).
- **Readers:** `assets/database/db.*`, `tools/rotopt` (`-item-levels`, both files),
  `tools/dps_report/wagocheck.py` and `orchestration/tools/b30_era.py` (the Classic file, on
  purpose: they compare Forever with Era).
- **Refresh:** each new client build. **Behind when:** `stale.py` compares the meta build with
  the newest client build.

### Enchant values: SpellItemEnchantment

- **What:** what each enchant and armor kit in `tools/database/forever_enchants.go` and
  `enchant_overrides.go` gives. The Go lists say which enchants we offer, their slots and
  level rules. The numbers come from the client. The lists type by hand only the percent
  chances and speeds the file can't express (`HandKeptEnchantStats`: Dodge +1%, Haste +1%),
  and `TestEnchantStatsMatchClient` (sim/core) fails when an enchant in the database differs
  from the file.
- **Fetcher:** `python3 tools/sources/enchants.py <build>` reads SpellEffect,
  SpellItemEnchantment, SkillLineAbility, ItemEffect and ItemXItemEffect through `wago.py`,
  the same join as bayovui's `build/enchants.py`, into
  `assets/db_inputs/forever_enchants.json` (one entry per enchanting spell, kit item use and
  kit recipe, with a meta block naming the build).
- **Generator:** `gen_db -gen=db` (`ApplyClientEnchantStats`, over both lists). It stops when
  a listed enchant is missing from the file or gives a stat the sim has no name for.
- **Refresh:** each new client build. **Behind when:** `stale.py` compares the meta build with
  the newest client build.

### Items with a use: ItemEffect

- **What:** what each item's use does: its cooldown, the cooldown it shares, its cast time and how
  far it reaches. The usables file (docs/usables.md) takes the reach from it and checks the sim's
  cooldowns and cast times against the rest.
- **Fetcher:** `python3 -I tools/sources/use_items.py <build>` reads ItemEffect, ItemXItemEffect,
  SpellEffect, SpellRadius, SpellMisc, SpellCastTimes, SpellCooldowns and SpellName through
  `wago.py` into `assets/db_inputs/forever_use_items.json`: every item of `db.json` with a use, and
  the consumables `tools/rotopt/usables_consumes.go` measures.
- **Refresh:** each new client build. **Behind when:** `stale.py` compares the meta build with
  the newest client build.

### Spell attributes the sim reads: SpellMisc

- **What:** the spells whose client row has Suppress Caster Procs (Attributes[3] 0x10000, on a
  row with an effect that acts itself) or the ability attribute (Attributes[0] 0x10). Under
  Forever, RegisterSpell gives a spell of such an ID `SpellFlagNoProcs` or `SpellFlagAbility`
  (`sim/core/client_spell_attributes.go`; user rulings 2026-12-01, standard 44).
- **Generator:** `python3 -I tools/gen_client_spell_attributes.py [build]` reads SpellMisc and
  SpellEffect through `wago.py` into `sim/core/client_spell_attributes_auto_gen.go`, which names
  the build (default 1.60.1.71139+hf).
- **Refresh:** each new client build or hotfix push that touches spell attributes.

### Client gametables and cmangos

- **What:** crit per agility and intellect, base mana, the regen ratios, player base stats
  and HP by level, and open-world normal mobs.
- **Inputs:**
  - `assets/db_inputs/basestats/chancetomeleecrit.txt`,
    `assets/db_inputs/basestats/chancetospellcrit.txt`,
    `assets/db_inputs/basestats/octbasempbyclass.txt`: client gametables from upstream (2023).
    No fetcher.
  - `assets/db_inputs/basestats/octregenhp.txt`, `assets/db_inputs/basestats/regenhpperspt.txt`:
    the gametables of
    wago.tools' Titan client 3.80.2.70315, downloaded by hand (2026-10-15).
  - `assets/db_inputs/basestats/player_classlevelstats.csv`,
    `assets/db_inputs/basestats/player_levelstats.csv`:
    exported by hand from the cmangos classic-db dump (`github.com/cmangos/classic-db`,
    `Full_DB/ClassicDB_1_12_1_z2815.sql.gz`).
  - `assets/db_inputs/mobs/normal_mobs.csv`: `python3 tools/export_normal_mobs.py
    <ClassicDB_1_12_1_z2815.sql.gz> <FactionTemplate.csv>`, the FactionTemplate of wago
    build 1.15.7.61582.
- **Generators:** `tools/gen_level_base_stats.py` → `sim/core/base_stats_levels_auto_gen.go`,
  `tools/gen_regen_tables.py` → `sim/core/regen_tables_auto_gen.go`,
  `tools/gen_mob_stats.py` → `sim/core/mob_stats_auto_gen.go`. `sim/core/base_stats_auto_gen.go`
  has no generator since `base_stats_parser.py` went (phase 0), so edit it by hand.
- **Refresh:** by hand, when the game changes base stats. `logcheck -mobs` checks the mob
  health model against our logs.

## Wowhead

### www.wowhead.com Forever pages

- **What:** `scrape.py` takes every wearable item up to `maxReqLevel` (its stats and icon)
  and every quest's class and side restriction. `recipes.py` takes the recipe items of each
  profession: vendors (stock, cost, map pins), drops with chances, objects, containers,
  fishing, pickpocket and quests. From each profession's spell listing it also takes what a
  trainer asks for each recipe and rank (`trainers`), the specialization each recipe asks
  for (`specializations`), and who sells each reagent, in what stock and for what
  (`reagents`). Its meta block's `oldestPage` is when the oldest page it used was fetched.
  `class_spells.py` takes each class's ability listing: every rank's level, what a trainer
  asks for it (`cost`) and where it comes from (`source`: 6 a trainer, 4 a quest, 2 a drop).
  `new_quests.py` takes the quests new in Forever that QuestieDB doesn't know (bayovui's list):
  each one's level, side and starters, with every starter's spawns (zone as an area ID, x and y
  in 0-100) and, for an NPC, how it reacts to each faction (null when Wowhead doesn't say).
  A quest whose own page says nothing takes its name, levels and side from Wowhead's Forever
  quest list (`fromList`, no starters). `--list` asks only for what that list has new: the
  quests Wowhead hasn't compared with Season of Discovery (a new phase's) and the ones missing
  before, plus an ID file's quests when given one, and keeps the rest.
- **URLs:** `https://www.wowhead.com/forever/items/slot:<s>/min-req-level:<lo>/max-req-level:<hi>`,
  `/forever/quests/...`, `/forever/items/recipes/<prof>`, `/forever/spells/professions/<prof>` (`secondary-skills/` for cooking and first aid), `/forever/item=<id>`, `/forever/npc=<id>`, `/forever/spells/abilities/<class>`.
- **Fetchers:** `uv run tools/database/forever_wowhead/scrape.py [max required level]` and
  `uv run tools/database/forever_wowhead/recipes.py` and
  `uv run tools/database/forever_wowhead/class_spells.py` (nine pages) and
  `uv run tools/database/forever_wowhead/new_quests.py [--list] [file of quest IDs]` and
  `uv run tools/database/forever_wowhead/fishing.py` (each zone's fishing catches) and
  `uv run tools/database/forever_wowhead/mailboxes.py` (where each mailbox stands), through
  `tools/database/forever_wowhead/wowhead.py`, which earns the bot check's token in headless
  Chrome and fetches with curl_cffi. `scrape.py` also asks the tooltips below whether a
  crafted item binds on pickup. The `scrape-wowhead` skill has the procedure and the rate limit.
- **Cache:** `~/.cache/wow-data/wowhead/pages` (gzipped pages, `WOWHEAD_CACHE_DAYS`, default 7).
- **Inputs:** `assets/db_inputs/forever_wowhead_items.json`,
  `assets/db_inputs/forever_wowhead_recipes.json`,
  `assets/db_inputs/forever_wowhead_class_spells.json`,
  `assets/db_inputs/forever_wowhead_new_quests.json`,
  `assets/db_inputs/forever_wowhead_fishing.json` and
  `assets/db_inputs/forever_wowhead_mailboxes.json`, all with a `meta` block (dataEnv 16).
- **Generator:** `gen_db -gen=db` (`tools/database/forever_wowhead.go`) for the items.
  Nothing here reads the recipes: bayovui's `recipesources.py` does. Nor the class spells:
  bayovui's `classspells.py` does, for BayovCore's Training prices. Nor the new quests:
  bayovui's `newquests.py` does, for BayovCore's starred quest givers. Nor the fishing catches
  (bayovui's `fishing.py`, for the Level Fishing goal) or the mailboxes (bayovui's
  `pathing.py`, for `/go mail`).
- **Spell stats:** `splpwr` is damage and healing, `spldmg` is damage only and `splheal` is
  healing only, so an item heals with `splpwr + splheal`. gen_db puts what damage and healing
  share on SpellPower and the rest on SpellDamage or HealingPower (`spellStats`). Until
  2026-10-18 `spldmg` went on SpellPower, so the sim healed with both numbers added together.
- **Readers:** `assets/database/db.*`, `tools/rotopt` (`-forever-items`),
  `tools/database/foreverchanges/suffixes.py` (required levels), `orchestration/tools/`
  (`b30_data.py`, `bis_data.py`, `fit.py`, `primary.py`, `single.py`), bayovui's `bis.py`
  and `recipesources.py`.
- **Delisted items:** `scrape.py` keeps an item wowhead stops listing, with the day in
  `delisted`. On 2026-11-04 that was 320 items still in the client, 300 of them hidden, so
  this file is our only copy of their stats.
- **Refresh:** weekly, locally (never in the cloud routine). `stale.py` says when a scrape
  is older than 7 days.
- **Note:** plain curl gets a 403 from www.wowhead.com. `tools/audit/consumables/src.py` and
  `tools/audit/consumables/srcid.py` fetch through `wowhead.py` too (run them with `uv run`).
- **Leveling route:** `uv run tools/leveling_route/route.py` walks our RestedXP route and reads
  each quest's rewards and XP from these pages (through `wowhead.py`'s cache), into
  `ui/enhancement_shaman/leveling_route.json`. The leveling gear plan reads that file.

### nether.wowhead.com Forever tooltips (dataEnv 16)

- **What:** each item's and spell's tooltip in Forever's database (name, quality, icon,
  tooltip HTML).
- **URL:** `https://nether.wowhead.com/forever/tooltip/{item|spell}/{id}?dataEnv=16&locale=0`,
  and Classic's `/classic/...?dataEnv=4` as the fallback.
- **Fetchers:** `python3 tools/dps_report/whcache.py [--retry] <ids.json>` (the id lists
  `tools/dps_report/fortt_ids.json` and `talent_ids.json` come from `whids.py` and
  `talent_links.py ids`), `forever_wowhead/scrape.py` (bind on pickup, no cache), and the
  daily routine's `tools/forever_update/build.py`.
- **Cache:** `tools/dps_report/forever_tt_cache/{forever,classic}/{item,spell}/<id>.json`,
  committed (`DASH_TT_CACHE` overrides it). The routine uses `~/.cache/forever_update`.
- **Readers:** the DPS report (`tools/dps_report/build_data.py`, `tooltips.py`). The browser
  UI also asks nether.wowhead.com live (`ui/core/constants/wowhead.ts`, dataEnv 16).
- **Refresh:** when the report is rebuilt. `whcache.py --retry` asks again for the ids
  Forever's Wowhead didn't know yet. The cache has no fetch dates.
- **Hand-typed from it:** `tools/database/forever_items.go` (items we enter by hand).

### nether.wowhead.com Classic snapshots (2024)

- **What:** Classic item and spell tooltips, our main source of Classic item stats and
  effects, and the Classic gear planner dump (items, item sets, random suffixes).
- **URLs:** `https://nether.wowhead.com/classic/tooltip/item/<id>?lvl=60`,
  `/classic/tooltip/spell/<id>`, `/classic/data/gear-planner?dv=100`.
- **Fetchers:** `go run ./tools/database/gen_db -outDir=assets -gen=wowhead-items [-id= |
  -minid= -maxid=]`, `-gen=wowhead-spells`, `-gen=wowhead-gearplannerdb`, through
  `tools/io_utils.go`. The tooltip fetchers only add missing ids. `tools/audit/gear/tt.py`
  asks for single Classic tooltips.
- **Inputs:** `assets/db_inputs/wowhead_item_tooltips.csv`, `wowhead_spell_tooltips.csv`,
  `wowhead_gearplannerdb.txt` (November 2024, the planner's items say up to 1.15.5).
- **Generator:** `gen_db -gen=db`.
- **Readers:** `assets/database/db.*`, `tools/database/foreverchanges/suffixes.py` (the
  planner), the DPS report, `orchestration/tools/b30_data.py` and `bis_data.py`.
- **Refresh:** never. Fetching again would mix in today's Classic data. Replacing them with the
  Forever listing plus the client's tables is still to evaluate, now that phase 3 showed the
  Forever ItemSparse alone lacks 6,662 of our items.

## foreverchanges.pro

- **What:** `scrape.py` takes the boss loot of every dungeon the `/dungeons` page links to and
  of every raid the `/raids` page links to (item, required level, new or changed, tooltip
  lines). gen_db gives an item with no other source its boss as a drop source. The raid
  bosses go by the game's names. Each row also carries its instance's zone (`zone`,
  `zoneName`) and whether it's a raid (`raid`). scrape.py finds the zone by the page's name
  (its `<title>`) in the AreaTable of the newest Forever build in the wago.tools cache, so a
  new dungeon or raid needs no hand edit. It keeps the instance zone: no parent area and a
  continent other than 0. A few pages whose zone the AreaTable doesn't give (Blackrock
  Depths and Spire, Sunken Temple, the raids not in the client yet) are named in its
  `ZONES`. When a page's name finds no zone, or more than one, it stops and prints the
  candidates. gen_db adds the zones it doesn't have yet from the rows. `suffixes.py` takes every random suffix an item can roll, with its stats, for the
  items that roll suffixes. `items.py` takes the tooltip of each revealed gear piece our
  database lacks, or whose row names a stat our database lacks, into
  `forever_seen_in_game.json` (below). `tools/sources/revealed.py` reads the A to Z item list
  and the hidden items page's counts to check our revealed items (below). Patch notes are
  read by the daily routine and the client_update audit pass.
- **URLs:** `https://foreverchanges.pro/dungeons/<slug>`, `/raids` and `/raids/<slug>`,
  `https://foreverchanges.pro/item/<id>`, `/items/list/<1 to 25>`, `/hidden-items`,
  `/patch-notes`.
- **Fetchers:** `python3 tools/database/foreverchanges/scrape.py`,
  `python3 tools/database/foreverchanges/suffixes.py <max level> <cache dir>`,
  `python3 tools/database/foreverchanges/items.py [--limit N] [--ids ...] [--dry-run]`. All
  fetch pages and read their Next.js payload through `tools/sources/foreverchanges.py`, and so
  does `revealed.py`.
- **Cache:** suffixes keeps `<cache dir>/<id>.html` (404s too). items.py keeps
  `~/.cache/wow-data/foreverchanges/item/<id>.html` and waits 2 seconds between fetches, so a
  stopped run picks up where it left off. scrape.py has none.
- **Inputs:** `assets/db_inputs/foreverchanges_loot.json`,
  `assets/db_inputs/foreverchanges_suffixes.json`, both with a `meta` block. The loot's
  block names the client build whose AreaTable gave the zones (`areaTable`).
- **Generator:** `gen_db -gen=db` (`tools/database/foreverchanges.go`, and
  `tools/database/raid_tokens.go` for the raid set pieces we get for a token).
- **Readers:** `assets/database/db.*`, `tools/sources/hidden.py` (an item's boss). Suffix IDs
  from 990000 stay the same from run to run, because `ui/*/bis/*.bis.json` and gear saved in
  the sim store them.
- **Refresh:** after reveals. `stale.py` says when one is older than 14 days.

## wowtbc.gg

- **What:** Forever's raid loot tables: each boss of Hyjal Summit, the Barrow Deeps and Onyxia's
  Lair with its items, and the trash loot. We keep only the item, its raid and its boss
  (`"Trash"` for trash). BayovCore reads the same pages (`bayovui/build/raidloot.py` in the wow
  repo).
- **URLs:** `https://wowtbc.gg/page-data/warcraftforever/loot-tables/raids/<slug>/page-data.json`
  (Gatsby's page data), for `hyjal-summit`, `barrow-deeps` and `onyxia-s-lair`.
- **Fetcher:** `python3 tools/database/wowtbc/raidloot.py`. No cache.
- **Input:** `assets/db_inputs/wowtbc_raid_loot.json`, with a `meta` block.
- **Readers:** the item pool (`rotopt -item-pool-write`, `tools/rotopt/raid_loot.go`): the boss of
  each raid item the hand check and AtlasLoot don't place, in its sources and its note
  (docs/bis_lists.md, The item pool).
- **Refresh:** when the raids' loot fills in. `stale.py` says when it is older than 14 days.

## AtlasLoot

- **What:** item sources (boss drops, crafts, PvP and faction rewards), zones, NPCs and
  factions, from the AtlasLoot Forever addon (CurseForge 1422985) installed in the beta
  client. Its loot tables already list Forever's new dungeons. Its Forever bosses have
  names but no NPC IDs yet, so their drops carry the boss's name only. Its Forever raids
  (1.6.5, 2026-12-10: part of Hyjal Summit's and Barrow Deeps' loot, Onyxia's new loot) have
  no MapID either, so `atlasloot.go` (`atlasLootForeverRaids`) gives their drops the raid's
  area ID: Hyjal Summit 16597, Barrow Deeps 16871, Onyxia's Lair 2159.
- **Read from:** the client's `Interface/AddOns`: `AtlasLootClassic_Data/source.lua`,
  `AtlasLootClassic_DungeonsAndRaids/data.lua`, `AtlasLootClassic_PvP/data.lua` and
  `AtlasLootClassic_Factions/data.lua`. Zone names come from
  `nether.wowhead.com/classic/tooltip/zone/<id>`, and faction names from
  `assets/db_inputs/factions.json`, a hand list from upstream.
- **Fetcher:** `go run ./tools/database/gen_db -outDir=assets -gen=atlasloot -atlasloot=<the
  beta's Interface/AddOns>` (`tools/database/atlasloot.go`). It only runs locally, since the
  addon is on our machine. The daily routine and the audit loop read the committed input.
- **Input:** `assets/db_inputs/atlasloot_db.json`, and `assets/db_inputs/atlasloot_db.meta.json`
  next to it with the addon's version and a hash of the four files. The input is read as a
  proto, which has no room for a meta block.
- **Generator:** `gen_db -gen=db`.
- **Cross-check:** `python3 -I tools/sources/crosscheck.py` lists the items where AtlasLoot and
  Wowhead's gear listing disagree on a drop, or only one of them knows it.
- **Refresh:** when CurseForge updates the addon. The `update-sources` skill's AtlasLoot step.
- **Behind when:** `stale.py --addons <AddOns>` hashes the installed files and compares the hash
  with the meta file. bayovui's `stale.py` passes the beta's folder.
- **History:** until 2026-10-17 we read a 2024 Season of Discovery fork from GitHub
  (HiKwonko/AtlasLootClassic_SoD). Switching dropped 1165 SoD-only items and added 116 of
  Forever's, and 914 items gained drop sources.

## Our client's hotfix cache, and the hidden items

Forever took the stats of thousands of items out of the client's files, so players find
them in game. The client still ships each one's Item row (class, subclass, slot) but no
ItemSparse row. When the server first sends an item to a player it's revealed: the row
arrives as a hotfix, and the client keeps it in `Cache/ADB/enUS/DBCache.bin`.

- **Fetcher:** `python3 tools/sources/dbcache.py "<client folder>" --write` reads the
  cache's ItemSparse and Item rows (layouts from WoWDBDefs, checked against wago.tools'
  copy of the same build on every run) into `assets/db_inputs/forever_client_cache.json`,
  with a meta block naming the newest build and each client's. We run it for the release
  (`_forever_`) and the beta (`_classic_beta_`). Each run adds to the rows of earlier runs,
  because each client knows only the items it was sent, and a row both have comes from the
  newer build. `--fresh` starts over. Local only: the cloud has no client.
- **Push IDs:** each entry in the cache names the hotfix push it came in, and real pushes
  count up over time. But a reveal doesn't come in a real push. Its push ID is 2^24 plus
  the item ID (17061803 for Ankle Slicers, 284587), so it says nothing about when the item
  was revealed. At 70450 all 4,778 reveals came that way, and the 94 rows with a real push
  (112618 to 112887) are later hotfixes: 87 of items the build ships, 7 reveals sent again
  unchanged. So an item's `"push"` is there only when its row came in a real push.
- **What it's good for:** which items exist and which the server still hides, and their
  name, quality, item level and slot. Stats are stored as the row has them, shares of a
  RandPropPoints budget, which gives Classic's items exactly but not Forever's newer ones,
  so nothing turns them into sim stats.
- **The hidden items:** `python3 tools/sources/hidden.py` writes
  `assets/database/hidden_items.json`: every hidden weapon and armor piece that matters to
  the sim, which sources know it (AtlasLoot, foreverchanges.pro, Wowhead, the sim), and
  counts. An item is hidden when the client build has its Item row, no shipped ItemSparse
  row, and `forever_revealed.json` (below) doesn't know it. At 71346 that's 6,826 hidden
  items, 5,243 of them Season of Discovery's. 1,410 hidden items are in the sim with
  Classic's stats and 8 with only part of theirs. 91 more are Forever items Wowhead lists
  with stats while no source calls them revealed, so we can't tell where Wowhead's numbers
  come from. bayovui's `bis.py` marks all of those in the BiS tab. gen_db marks them too
  (`UIItem.hidden_stats`, from the `hidden_items.json` of the last run,
  `tools/database/forever_hidden.go`), and the gear picker shows an orange question mark
  on them whose tooltip says where the stats came from.
- **The reveals:** `hidden_items.json` also has `reveals`, one line per weapon and armor
  piece Forever hid and has revealed (no shipped ItemSparse row, and an entry in
  `forever_revealed.json` or in the file below), for BayovCore's Reveals page: id, name,
  slot, inventoryType, ilvl, quality, requiredLevel and date, the newest last. Shirts,
  tabards, bags, ammo and items without a slot are left out. The date is the day BayovCore
  saw the reveal, or else the first day a source of `revealed.py` saw it, and entries with
  no date go first by ID: at 71346 that's 5,672 reveals, 2,334 of them without a date.
  `counts.revealedGear` is how many.
- **Reveals seen in game:** `assets/db_inputs/forever_revealed_in_game.json`, written by
  bayovui from what BayovCore saw: `{"meta": {...}, "items": {"<id>": {"name", "revealed"
  ("YYYY-MM-DD HH:MM", when it saw the reveal happen, optional), "seen" ("YYYY-MM-DD", when
  the game first showed us its stats), "by" (the character)}}}`. An item there isn't hidden
  any more, even before our cache snapshot has its row, and its date orders the reveals.
  It's optional: a missing file lists nothing.
- **Other players' finds reach us too.** A reveal is a hotfix the server sends every client
  at login, not only to the player who found the item. So our cache holds every item
  revealed server wide up to our last login (4,864 rows where foreverchanges.pro counts
  4,775 revealed), and Wowhead gets the stats from the same hotfixes.
- **Behind when:** `stale.py --addons` reads the client's cache and lists the items
  `hidden_items.json` calls hidden that our client has since been sent, and compares the
  cache file's build with the client's. `crosscheck.py` lists Classic items whose cached
  stats differ from the sim's.

## Revealed items: every source we have, and the coverage report

An item is revealed for everyone once the server sent it to any player, but our own client
and BayovCore's sweeps only know the items we met. `python3 tools/sources/revealed.py`
gathers every revealed item any source knows into `assets/db_inputs/forever_revealed.json`,
and checks it against foreverchanges.pro.

- **Sources:**
  - Raidbots' Forever data, https://www.raidbots.com/static/data/forever/ (`metadata.json`,
    `item-names.json`, `equippable-items-full.json`, about 11 MB). It pools the hotfix caches
    of many players' clients: every item's name, and the gear's quality, item level, slot,
    set and stat shares. Read fresh on each run, and kept in
    `~/.cache/wow-data/raidbots/forever/` for a look afterwards.
  - Our client's hotfix cache (`--client <_forever_ folder>`): whole rows of what we met.
    Local only.
  - wago.tools' hotfix log (`tools/sources/hotfixes.py`, above): its cached searches, and a
    search by item ID for each gap.
  - `forever_client_cache.json` (dbcache.py's older reads) and
    `forever_revealed_in_game.json` (BayovCore's sweeps).
- **Input:** `assets/db_inputs/forever_revealed.json`, with a `meta` block naming the build
  (the build of the newest client rows). It holds only items the build ships no ItemSparse
  row of. Each entry has the row (ItemSparse columns, strings, whole or `partial`), the
  sources that know it (`from`), the row's build, the first day a source saw it and the day
  the file first had it. Each run adds to the file, so a row stays after its source forgets
  it. On 2026-12-11 it held 5,782 items.
- **Coverage report:** `assets/database/reveal_coverage.json`. foreverchanges.pro's A to Z
  list (`/items/list/1` to `25`) names every item new to Forever or changed from Classic,
  and an item there that Forever hid and no source of ours knows is a gap. The report lists
  the gaps (after asking wago.tools about each) and the site's revealed counts per group
  (Forever's new items, Classic's, Season of Discovery's) next to ours. On 2026-12-11 it had
  no gaps, and our Classic count was 4,136 to the site's 4,137.
- **Readers:** `tools/sources/hidden.py` (what is still hidden, and the reveals' days),
  `tools/database/foreverchanges/items.py` (which revealed gear needs stats),
  `gen_db -gen=db` (the raid tokens no raid lists yet, `tools/database/raid_tokens.go`),
  `tools/sources/stale.py` and bayovui's `stale.py`.
- **Stats:** a row's stats are shares of the item's budget (`StatPercentEditor`), which
  don't turn into the tooltip's numbers reliably for Forever's items (dbcache.py). So the
  sim takes the numbers from Wowhead's Forever listing, from what BayovCore saw in game, or
  from foreverchanges.pro's item pages through `items.py`. A row's stat types still tell
  `items.py` when our database lacks a stat.
- **Refresh:** daily. The cloud routine runs `python3 tools/sources/revealed.py` (no
  `--client`), then `hidden.py`. Locally, add `--client` to read our cache too.
- **Behind when:** `stale.py` says when the snapshot or the report is older than 2 days, and
  names the gaps when the report has any.

## Items seen in game

- **What:** items whose stats in game differ from Wowhead's Forever listing, or that our
  database lacks. The beta server sends some items with stats the client's files and
  Wowhead don't have.
- **Fetcher:** BayovCore records every weapon and armor piece the user sees in game
  (`bayovui/addons/BayovCore/ItemsSeen.lua`), and bayovui's `build/seen_items.py <client>`,
  which the `sync` skill runs, writes the ones that differ into
  `assets/db_inputs/forever_seen_in_game.json`. Entries with `"by": "hand"` are the ones we
  typed in before (the old `ForeverSeenInGame` list), and the daily routine adds changed
  items it finds with `"by"` naming its source.
- **Generator:** `gen_db -gen=db` (`ReadForeverSeenInGame` in `tools/database/forever_seen.go`)
  merges them after the Wowhead listing, so they win.
- **Rulings:** Edgemaster's Handguards (14551) keep the in-game record, Armor only (b1291e6):
  Wowhead Forever's 10 expertise rating (1% expertise) is not used (user ruling 2026-11-12:
  "use my data, it's what forever changed it to be"). The file has no note field, so the
  ruling lives here.

## Talents, racials and abilities: the client's spell tables

All three are generated from the Forever client's tables through `wago.py`, and the
spell text in them (tooltip templates filled in, cost lines, icons) comes from one reader,
`tools/sources/spelltext.py`.

- **Talent trees:** `python3 tools/forever_talents/import_db2.py <build> [class...] --write`
  writes `tools/forever_talents/client/<class>.json` from the Trait tables (TraitNode,
  TraitNodeEntry, TraitDefinition, TraitEdge, TraitDefinitionEffectPoints and CurvePoint),
  TalentTab, SkillLine and the spell tables. Without `--write` it prints what would change.
  The `removed` lists and a few hand notes are carried over from the current files.
  Then `tools/forever_talents/import_client.py <class>` and `import_talents.py <class>
  --write` → `ui/core/talents/trees/*.json` and the protos, which is a sim change and part
  of the `dps-report` skill's full pass.
- **Racials:** `python3 tools/sources/racials.py <build> --write` writes
  `ui/core/forever/racials.json` (SkillLineAbility on the racial skill lines, CharBaseInfo
  for which classes each race can be) and `racials.meta.json` with the build. The sim's
  racials are in `sim/core/racials_forever*.go`, by hand.
- **Abilities:** `python3 tools/sources/abilities.py <build>` writes
  `forever-wiki/data/abilities.json`, every class ability with its text per rank, for the
  DPS report (`tools/dps_report/build_data.py`, `tooltips.py`), and `abilities.meta.json`.
- **BlizzCon transcription (Deradon/wow-forever-talent-calc, MIT, see
  `tools/forever_talents/LICENSE.upstream`):** the hand corrections in
  `tools/forever_talents/overrides/*.json`. Every class's `data/*.json` now says
  `dataSource: client`.
- **Refresh:** each new client build. **Behind when:** `stale.py` compares the racials' meta
  build with the newest client build, and shows the build each talent file names.

## wowforevertalents.com

- **What:** nothing anymore. Its pre-beta `abilities.json` and `talents.json` were replaced
  by the client's tables in phase 3 of the data sources plan (above). The quest names and
  levels it gave `tools/database/forever_items.go` were checked against QuestieDB and
  Wowhead on 2026-10-17. The prose in `forever-wiki/classes/*.md` still quotes it.

## Icons: wow.zamimg.com

- **URLs:** `https://wow.zamimg.com/images/wow/icons/{medium,large}/<icon>.jpg`, and the talent
  tree backgrounds named in `ui/core/talents/trees/*.json`.
- **Fetchers:** `tools/dps_report/build_data.py` (fetches any icon it lacks),
  `tools/dps_report/events.py`, the routine's `build.py`.
- **Cache:** `tools/dps_report/icons/` (not tracked). The report embeds them.

## Warcraft Logs API

- **What:** public reports, for proc and glancing statistics, and the boss encounters' damage for the
  tank and healing sims (see [Which source wins](#which-source-wins)): Forever's own, then SoD, then
  Anniversary, then Era.
- **URLs:** `https://www.warcraftlogs.com/oauth/token`, `https://<site>.warcraftlogs.com/api/v2/client`.
- **Fetcher:** `python3 tools/warcraftlogs/wclcli.py --site <s> ...` through
  `tools/warcraftlogs/wcl.py`. Credentials in `~/.config/forever-sim/wcl.json`.
- **Cache:** `~/.cache/forever-sim/wcl/`. 3600 API points an hour, but the key in the cloud environment
  allows only 1000 (2026-12-13).
- **Sites** (2026-11-02): `forever` for WoW Forever's own realms (2026-12-13: zones 3001 Onyxia, 3002
  Hyjal Summit, 3003 Barrow Deeps), `sod` for Season of Discovery, `vanilla` for Classic Era and the Anniversary
  Hardcore realms (told apart by realm, `sample --server`). The Anniversary Normal and PvP realms aren't
  reachable through the API: `fresh` serves the Classic progression realms' reports. Ranked reports from 2019
  to 2024 are archived. `tools/warcraftlogs/README.md`, Tank profiles.

## Our own game client

- **What:** combat logs, BayovCore's character history from the saved variables, `/bayov
  export` text.
- **Fetchers:** the wow repo's `/sync` archives the combat logs into `~/wow-combat-logs/`
  (the only archive, and it backs up `~/forever-logs/history/` there once a month).
  `tools/combat_log/archive.sh` stages the logs it doesn't hold yet in
  `~/.cache/forever-sim/live-logs/`, and runs `python3 tools/combat_log/history.py` into
  `~/forever-logs/history/`. logcheck's `-logs` and `-archive`.
- **Readers:** `tools/logcheck` (`-audit`, `-mobs`), `tools/combat_log/*.py`, bayovui's
  `statweights.py` (the history).

## News and official notes

- **The daily routine** (`tools/forever_update/ROUTINE.md`, whose instructions its trigger
  prompt points at) reads Blizzard's news and forums, Wowhead news, other news
  sites, foreverchanges.pro's reveals, Forever tooltips and wago.tools builds each day. It
  opens a `forever-update/<date>` PR and logs what it couldn't finish in `TASKS.md`, each item
  tagged with its source. `stale.py` lists its open PRs and the builds it logged.
- **The audit loop** reads Blizzard's dev notes thread
  (`https://us.forums.blizzard.com/en/wow/t/2360696.json?print=true`, parsed by
  `tools/audit/client_update/devnotes.py`) and foreverchanges.pro's patch notes. Snapshots go
  to `orchestration/audit/ref/client_update/sources/`.
- `forever-wiki/references.md` lists the reference sites we looked at.

## Scripts that talk to the network but fetch no data

The registry check names every script that makes a web request, so these are listed too,
though nothing they do is an input.

- `tools/dps_report/deploy_pages.py` publishes `dist/dps_report.html` to Cloudflare Pages
  (https://forever-dps.pages.dev), through the Cloudflare API, and then fetches the live
  site back to compare it with what it uploaded. `make dps-report-deploy` runs it.
- `tools/dps_report/tankheal.py` borrows `build_data.py`'s icon fetch for the Tanking and
  Healing modes. The icons go into the report, not into an input.
- `tools/bis_page/bispage/core.py` fetches the BiS page's icons and Wowhead's item tooltips
  into the page's own cache. They go into the page, not into an input.

## gen_db's modes

`go run ./tools/database/gen_db -outDir=assets -gen=<mode>`:

- `db` (also `make items`): reads every input above and writes `assets/database/db.{bin,json}`
  and `leftover_db.{bin,json}`.
- `atlasloot`, `wowhead-items`, `wowhead-spells`, `wowhead-gearplannerdb`: the fetchers above.

Overrides on top of the inputs live in `tools/database/overrides.go` (allow and deny lists),
`tools/database/enchant_overrides.go`, `forever_enchants.go`, `forever_items.go` and
`forever_synthetic_items*.go`. Never hand-merge `assets/database/db.*`: regenerate it.
