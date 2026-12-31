---
name: update-sources
description: Pull forever-sim's game data inputs from their sources (wago.tools, foreverchanges.pro, Wowhead, AtlasLoot) and regenerate the item database. Use when stale.py says an input is behind, a new Forever build is out, AtlasLoot updated, the dps-report full pass or /update-data needs it, or on /update-sources. The AtlasLoot step is local-sim only.
---

# Update forever-sim's sources

This is the one procedure for pulling game data into forever-sim. `docs/data_sources.md`
is the registry: every source, its URL, fetcher, cache, the input it writes and who reads
it. This skill gives the order to run them in. When the two disagree, the registry is
right, so fix this file.

Any session can run it except the AtlasLoot step (section 5), which reads the game folder and runs
only on `local-sim` (`docs/spec_sessions.md`). A cloud session runs the rest and asks `local-sim`
for the AtlasLoot step with `SendMessage`. The daily cloud routine
(`tools/forever_update/ROUTINE.md`) only detects new builds and reveals and prepares PRs.

## 1. What's behind

```bash
python3 tools/sources/stale.py --client-build <release version> --addons "<release client>/Interface/AddOns"
```

Read game data from the Forever release client, not the beta. Its version is in the WoW
folder's `.build.info` (product `wowf`). bayovui's `build/stale.py` runs this with both
filled in. Do only the steps it names, plus whatever the user asked for. Open PRs from the
daily routine come first: the user decides each merge.

## 2. A new client build

```bash
python3 tools/sources/wago.py latest --probe 300
python3 tools/sources/wago.py fetch <old> --set client_update   # usually cached already
python3 tools/sources/wago.py fetch <new> --set client_update
python3 -I tools/audit/client_update/table_summary.py <old> <new>
python3 -I tools/sources/db2diff.py <old> <new> /tmp/<old>-<new>.md
```

`<old>` is the build the sim was audited against (`foreverClientBuild` in
`.agents/skills/dps-report/state.json`). The table summary says which tables changed at
all. A build that only added rows (pets, mounts, ensembles) is cosmetic. Otherwise read
the diff, which groups every change by class.

A real balance build means the dps-report skill's full pass, hours of agents, so tell the
user what changed and ask before starting it. When it goes ahead, first start the report's
game update, so the report's next publish carries its changes:
`python3 tools/dps_report/changes.py new game <id> "<title>"` with the announcement as
`--source-label`/`--source-url` (standards 30). A cosmetic build gets none. The audit
loop's client_update auditor writes the ledger (`orchestration/update_ledger.md`) on its
own schedule.

## 3. foreverchanges.pro

```bash
python3 tools/database/foreverchanges/scrape.py
python3 tools/database/foreverchanges/suffixes.py <max level> <cache dir>
```

`scrape.py` writes the loot table (`foreverchanges_loot.json`) and `suffixes.py` the
random suffixes. Both write a `meta` block, which `stale.py` reads their age from.

## 4. Wowhead

Follow the `scrape-wowhead` skill. It knows the bot check and the rate limit, and the
scrapes take a while.

## 5. AtlasLoot

When `stale.py` says AtlasLoot Forever changed (CurseForge updated it). Only on `local-sim`, since
it reads the game's AddOns folder. A cloud session sends `local-sim` the master commit and asks it
to run this section and push.

```bash
go run ./tools/database/gen_db -outDir=assets -gen=atlasloot -atlasloot="<release client>/Interface/AddOns"
python3 -I tools/sources/crosscheck.py
```

The cross-check lists drops where AtlasLoot and Wowhead disagree, or only one knows it.
Tell the user about new conflicts and about Forever items only Wowhead knows: that's loot
AtlasLoot hasn't caught up with. Zul'Gurub's quest rewards show up every time, since
AtlasLoot lists them as drops.

## 6. What we read out of the client's tables

These follow a new client build (step 2). `stale.py` names the ones behind.

```bash
python3 tools/sources/dbcache.py "<release client>" --write    # our clients' hotfix caches,
python3 tools/sources/dbcache.py "<beta client>" --write       # each run adds to the last
python3 tools/sources/hotfixes.py fetch <new> ItemSet --refresh   # the realms' item set rows
python3 tools/sources/revealed.py --build <new> --client "<release client>"   # the hidden items' rows
python3 tools/sources/itemsparse.py <new>+hf                   # item sets, factions, PvP ranks, unique-equip
python3 tools/sources/enchants.py <new>                        # enchant values
python3 -I tools/sources/use_items.py <new>                    # items with a use, for docs/usables.md
python3 tools/sources/racials.py <new> --write                 # racial text for the UI
python3 tools/sources/abilities.py <new>                       # ability text for the DPS report
python3 tools/forever_talents/import_db2.py <new>              # talent trees, prints what changes
python3 tools/forever_talents/import_db2.py <new> --write
```

Don't fetch the whole "<new> itemsparse" hotfix search: it's about 10,000 requests to
wago.tools, and itemsparse.py takes the hidden items' rows from `forever_revealed.json`.

Read what each prints. The talent importer lists every talent whose structure, numbers or
wording changed. A renamed talent changes the sim's talent strings once its tree is
regenerated (`import_client.py` and `import_talents.py`), so that part waits for the
`dps-report` skill's full pass. The enchant and item inputs only change the database,
which step 7 regenerates. A racial whose numbers changed needs
`sim/core/racials_forever*.go` too.

## 7. Regenerate, test, commit

```bash
go run ./tools/database/gen_db -outDir=assets -gen=db
python3 tools/sources/hidden.py
make test
python3 tools/audit/gate.py
```

`hidden.py` lists the items Forever still hides and which were revealed since the last
run. Those are worth a Wowhead scrape for their stats. `dbcache.py` reads our own client,
so it runs whenever the user has played since the last run (`stale.py --addons` says when
it was sent hidden items), not only on a new build.

Before committing, compare the new `assets/database/db.json` with the old one by item:
how many items were added or removed, and which fields changed. A refreshed scrape should
mostly add sources. Explain anything that removes items or changes stats. `gate.py` shows
which auditors the commit wakes. Commit with the `cm` skill, one commit per source, saying
what changed in the data.

Then bayovui's `/update-data` picks the new data up (BiS lists, recipe sources, weights).
