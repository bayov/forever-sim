#!/bin/sh
# Stage the game's combat logs that ~/wow-combat-logs doesn't hold in full yet, and copy
# BayovCore's character history out of the SavedVariables.
#
# ~/wow-combat-logs is the only archive of our combat logs. The wow repo's /sync adds the new
# logs to it (its archive.py), and then deletes the game's raw logs that it holds and that are a
# week old. But a /sync can be a week after we played, and the log audit runs every day. So we
# copy each WoWCombatLog-*.txt that the archive lacks, or holds shorter (its index.json has each
# log's raw_bytes), into ~/.cache/forever-sim/live-logs/<client>/. We drop a copy once the
# archive holds that log in full. A copy whose game log is gone stays until then.
#
# logcheck reads the archive and these copies, and a copy wins (tools/logcheck/logs.go). We
# keep the copy on our own disk because each audit window reloads its whole log, and reading
# it over the D: mount is slow.
#
# Only logcheck runs this, before it reads a log, so the newest lines are there when we look at
# them.
#
# It also copies BayovCore's character history out of the SavedVariables (history.py, which
# reads BayovExportHistory.lua and, for older history, BayovCore.lua) into
# ~/forever-logs/history/. logcheck uses it to know the gear, talents and skills at each moment
# of a log. The game keeps only 7 days of it, so this is the only full copy (the wow repo's
# /sync backs it up into ~/wow-combat-logs/history/ once a month).
#
# FLAVORS lists the game folders we copy from. The archive's client folder is the game folder's
# name without the underscores (_forever_ is forever/).

set -eu

GAME="${WOW_DIR:-/mnt/d/Gaming/World of Warcraft}"
WCL="${WOW_COMBAT_LOGS:-$HOME/wow-combat-logs}"
STAGED="${STAGED_LOGS:-$HOME/.cache/forever-sim/live-logs}"
ARCHIVE="${FOREVER_LOGS:-$HOME/forever-logs}"
FLAVORS="${FLAVORS:-_forever_}"

python3 -I - "$GAME" "$WCL" "$STAGED" "$FLAVORS" <<'EOF'
import json, os, shutil, sys

game, wcl, staged, flavors = sys.argv[1:]
try:
    with open(os.path.join(wcl, 'index.json')) as f:
        index = json.load(f)
except FileNotFoundError:
    index = {}

def logs(folder):
    if not os.path.isdir(folder):
        return set()
    return {n for n in os.listdir(folder) if n.startswith('WoWCombatLog-') and n.endswith('.txt')}

for flavor in flavors.split():
    client = flavor.strip('_')
    src, dst = os.path.join(game, flavor, 'Logs'), os.path.join(staged, client)
    for name in sorted(logs(src) | logs(dst)):
        game_log, copy = os.path.join(src, name), os.path.join(dst, name)
        size = os.path.getsize(game_log if os.path.exists(game_log) else copy)
        if index.get(f'{client}/{name}.xz', {}).get('raw_bytes', -1) >= size:
            if os.path.exists(copy):
                os.remove(copy)
            continue
        if not os.path.exists(game_log):
            continue
        st = os.stat(game_log)
        if os.path.exists(copy):
            have = os.stat(copy)
            if have.st_size == st.st_size and int(have.st_mtime) == int(st.st_mtime):
                continue
        # A temporary name and a rename, so logcheck never reads half a copy. copy2 keeps the
        # game's write time, which tells the next run whether the log changed.
        os.makedirs(dst, exist_ok=True)
        tmp = copy + '.tmp'
        shutil.copy2(game_log, tmp)
        os.replace(tmp, copy)
EOF

FLAVORS="$FLAVORS" WOW_DIR="$GAME" FOREVER_LOGS="$ARCHIVE" \
    python3 -I "$(dirname "$0")/history.py"
