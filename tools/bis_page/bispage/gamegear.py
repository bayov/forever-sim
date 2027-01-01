"""The user's gear and bags from the game folder (build.py --gear-from-game), read-only, or from the
wow repo's game snapshot of it (build.py --gear-from-snapshot), for a session with no game folder.

BayovCore keeps two things we need in the game's SavedVariables:

- BayovExportHistory.lua holds the character's history: a full snapshot at each login and each gear
  swap after it (tools/combat_log/history.py says more). logcheck already turns that history into a
  sim player (logcheck -player-out), the same way the committed player.json was made.
- BayovCore.lua holds what each character has in its bags and bank (BayovCoreDB.modules.inventory),
  with the time each was last seen. It is keyed by the name BayovCore registers for the character,
  so we look that name up by GUID in BayovLedgerData.lua.

We never write in the game folder. The history goes into a scratch archive in our cache, and logcheck
reads it from there. WoW writes these files only on /reload, logout or exit, so the snapshot is as old
as the last of those.
"""
import glob
import json
import os
import re
import shutil
import subprocess
import sys
import time

from bispage import core

sys.path.insert(0, os.path.join(core.REPO, 'tools', 'combat_log'))
import history  # noqa: E402

DEFAULT_GAME = '/mnt/d/Gaming/World of Warcraft'
# The game snapshot's folder in the wow repo, for load_snapshot.
SNAPSHOT = os.path.join('bayovui', 'data', 'game_snapshot')
# Bank bags count as the bank. Mail isn't something BayovCore marks, so we leave it out too.
WHERE = {'bags': 'bags', 'bank': 'bank', 'bankBags': 'bank'}


def lua(path):
    with open(path, encoding='utf-8', errors='replace') as f:
        return history.LuaParser(f.read()).globals()


def registered_name(ledger_path, guid):
    """BayovCore's key for a character ("Name-Realm"), from the ledger's register of our characters.

    The ledger is about 16 MB, so we read only its register entries instead of the whole file."""
    with open(ledger_path, encoding='utf-8', errors='replace') as f:
        text = f.read()
    for m in re.finditer(r'\{([^{}]*\["g"\]\s*=\s*"' + re.escape(guid) + r'"[^{}]*)\}', text):
        k = re.search(r'\["k"\]\s*=\s*"((?:[^"\\]|\\.)*)"', m.group(1))
        if k:
            return history.unescape(k.group(1))
    return None


def owned_items(inv_char):
    """{item id: 'bags' or 'bank'} for one character's inventory entry. Bags win over the bank."""
    out = {}
    for key in ('bank', 'bankBags', 'bags'):
        for iid in inv_char.get(key) or {}:
            out[int(iid)] = WHERE[key]
    return out


def stamp(t):
    return time.strftime('%Y-%m-%d %H:%M:%S', time.localtime(t)) if t else None


def find_history(game, guid):
    """[(path, chars entry)] of each BayovExportHistory.lua in the game folder that has the character."""
    out = []
    for p in sorted(glob.glob(os.path.join(game, '*', 'WTF', 'Account', '*', 'SavedVariables', 'BayovExportHistory.lua'))):
        try:
            chars = history.history_chars(p)
        except (ValueError, IndexError) as e:
            print(f'{p}: {e}', file=sys.stderr)
            continue
        if guid in chars:
            out.append((p, chars[guid]))
    return out


def load(ctx, game=None, guid=None):
    """Builds the user's player and owned items from the game folder into the cache.

    Answers {'player': path of a player.json like the committed one, 'owned': {id: 'bags' | 'bank'},
    'gear_date', 'bags_seen', 'bank_seen', 'files'}."""
    game = game or DEFAULT_GAME
    guid = guid or json.load(open(ctx.path(ctx.spec['player'])))['guid']
    found = find_history(game, guid)
    if not found:
        raise SystemExit(f'--gear-from-game: no BayovExportHistory.lua under {game} has {guid}')
    work = os.path.join(ctx.cache, 'game')
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(os.path.join(work, 'exports'))
    for _, char in found:
        history.merge(os.path.join(work, 'history'), guid, char)
    out = os.path.join(work, 'player.json')
    # -logs '' reads no combat logs: the scratch history carries the GUID, so it needs none.
    subprocess.run(['go', 'run', '-tags', 'with_db', './tools/logcheck', '-archive', work, '-logs', '',
                    '-char', guid, '-player-out', out], cwd=core.REPO, check=True)
    res = {'player': out, 'owned': {}, 'gear_date': json.load(open(out))['date'], 'bags_seen': None,
           'bank_seen': None, 'files': [p for p, _ in found]}

    sv = os.path.dirname(found[-1][0])
    core_path, ledger_path = os.path.join(sv, 'BayovCore.lua'), os.path.join(sv, 'BayovLedgerData.lua')
    name = registered_name(ledger_path, guid) if os.path.exists(ledger_path) else None
    inv = None
    if name and os.path.exists(core_path):
        db = lua(core_path).get('BayovCoreDB') or {}
        inv = (((db.get('modules') or {}).get('inventory') or {}).get('chars') or {}).get(name)
    if not inv:
        ctx.log(f'WARNING: --gear-from-game found no bags or bank for {guid} in {sv}')
        return res
    worn = {x.get('id') for x in json.load(open(out))['player']['equipment']['items']}
    res['owned'] = {i: w for i, w in owned_items(inv).items() if i not in worn}
    seen = inv.get('seen') or {}
    res['bags_seen'], res['bank_seen'] = stamp(seen.get('bags')), stamp(seen.get('bank'))
    res['files'] += [core_path]
    return res


def snapshot_path(ctx, path=None):
    """The character's file in the wow repo's game snapshot (bayovui/build/gamesnapshot.py there):
    `path` itself when given, else <wow repo>/bayovui/data/game_snapshot/<guid>.json. A spec without a
    "player" has no character to read, so its path is the folder, for the auction prices in it."""
    if path:
        return path
    if 'player' not in ctx.spec:
        return os.path.join(ctx.wow, SNAPSHOT, '')
    guid = json.load(open(ctx.path(ctx.spec['player'])))['guid']
    return os.path.join(ctx.wow, SNAPSHOT, guid + '.json')


def load_snapshot(ctx, path=None):
    """load()'s answer from the game snapshot instead of the game folder, for a cloud session.

    local-sim writes the snapshot on the user's PC from the same SavedVariables load() reads: the
    player logcheck builds from the newest history record, and the bags and bank."""
    path = snapshot_path(ctx, path)
    if not os.path.exists(path):
        raise SystemExit(f'--gear-from-snapshot: no {path} (pass --wow <wow repo> or ask local-sim for a snapshot)')
    snap = json.load(open(path))
    if not snap.get('player'):
        raise SystemExit(f'--gear-from-snapshot: {path} has bags and bank but no gear (no history record)')
    work = os.path.join(ctx.cache, 'game')
    os.makedirs(work, exist_ok=True)
    out = os.path.join(work, 'player.json')
    with open(out, 'w') as f:
        json.dump({k: snap[k] for k in ('player', 'notes', 'date', 'char', 'guid', 'class', 'level') if k in snap},
                  f, indent=2)
    owned = {i: w for w in ('bags', 'bank') for i in (snap.get('owned') or {}).get(w, [])}
    ctx.log(f'gear from the game snapshot made {snap.get("made")}')
    return {'player': out, 'owned': owned, 'gear_date': snap.get('date'), 'bags_seen': snap.get('bags_seen'),
            'bank_seen': snap.get('bank_seen'), 'files': [path]}


def apply(ctx, got):
    """Points the spec at the game's gear: Plan, Raids and the BiS tab then read it, and the swap sims
    rerun because their inputs changed."""
    plan = ctx.spec.setdefault('plan', {})
    ctx.spec['player'] = got['player']
    plan['owned'] = sorted(got['owned'])
    plan['owned_where'] = {w: sorted(i for i, v in got['owned'].items() if v == w) for w in ('bags', 'bank')}
    when = ' · '.join(f'{k} {v[:16]}' for k, v in (('bags', got['bags_seen']), ('bank', got['bank_seen'])) if v)
    plan['owned_date'] = when or 'none found'
    ctx.log(f'gear from the game: {got["gear_date"]}, {len(got["owned"])} items in bags and bank ({when})')
