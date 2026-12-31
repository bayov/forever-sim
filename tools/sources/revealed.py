#!/usr/bin/env python3
"""Every Forever item revealed so far, from every source we have: assets/db_inputs/forever_revealed.json.

    python3 tools/sources/revealed.py [--build 71346] [--client <_forever_ folder>] [--no-fetch] [--dry-run]

Blizzard took the stats of thousands of Forever items out of the client's
files (tools/sources/hidden.py). The client ships an Item row for each, but
no ItemSparse row (name, item level, stats). When the server first sends an
item to any player, that player's client gets the row as a hotfix and keeps
it in its cache. So an item is revealed for everyone once someone, anywhere,
has met it. Our own client and BayovCore's item sweeps only know what we met,
so we gather what other players' clients were sent too.

The sources:

- Raidbots' Forever data (https://www.raidbots.com/static/data/forever/),
  which pools the hotfix caches of many players' clients. item-names.json
  names every item it has a row of, and equippable-items-full.json gives the
  gear's quality, item level, slot, set and stat shares. A partial row, read
  fresh on each run (it's about 11 MB).
- Our client's hotfix cache (--client, Cache/ADB/enUS/DBCache.bin): whole rows
  of the items we met. Read only when the game folder is given, so the cloud
  routine runs without it.
- wago.tools' hotfix log (tools/sources/hotfixes.py): whole rows its users'
  clients uploaded. We read every search in its cache, and we ask it about
  each gap (below) by item ID: "<item> 7" finds that item's rows at every
  7xxxx build, in a page or two. Reading a whole build's ItemSparse that way
  ("71346 itemsparse") is about 100,000 rows, one per locale and region, and
  would take most of a day, so we don't.
- forever_client_cache.json, dbcache.py's older reads (2026-10 to
  2026-11-15): name, quality, levels, slot and set of each item.
- forever_revealed_in_game.json, BayovCore's sweeps: name and day only.

The file holds only items the client build ships no ItemSparse row of: the
hidden items, and the few the server knows that the client's Item table
doesn't. Each run adds to the file rather than starting over, so a row we read once
stays after its source forgets it (a client's cache starts over on each new
build). A whole row beats a partial one, then a newer build's row wins. Two
partial rows keep the columns either knows.

Then we check the file against https://foreverchanges.pro, which reads
Raidbots' pool and the caches its own players send. Its A to Z list
(/items/list/1 to 25, 500 items a page) names every item new to Forever or
changed from Classic. An item it names that Forever hid (an Item row and no
shipped ItemSparse row) and that no source of ours knows is a gap. We ask
wago.tools for each gap (unless --no-fetch), and whatever is left goes in the
report, assets/database/reveal_coverage.json, which stale.py and bayovui's
stale.py read. The site's counts ("6,641 of 12,608 revealed so far", and per
group: Forever's new items, Classic's, Season of Discovery's) go there too,
next to ours. On 2026-12-11 our Classic count was 4,136 to their 4,137.

Season of Discovery's items (Classic Era rows from ID 200000 up) are still in
Forever's files, and the site counts their reveals, but nothing says Forever
will have them. We count them apart, and they're never a gap.

Paging can't lose items here. hotfixes.py keeps a search only when it found
as many distinct rows as wago.tools counts, and a search by item ID is a page
or two. Every A to Z page but the last must hold 500 items, and all of them
must add up to within 1% of the site's stated total ("6,822 items new to WoW
Forever and 5,436 changed from Classic"), or the run stops and writes nothing.

An item's entry:

    row      ItemSparse columns that aren't 0 or empty, as wago.tools' CSV
             writes them (strings). A partial row has only what its sources
             knew (Display_lang, OverallQualityID, ItemLevel, ...).
    partial  true for a partial row
    from     every source that knows the item: raidbots, cache (our client's
             cache), wago, oldcache (forever_client_cache.json), sweep
             (BayovCore), foreverchanges
    build    the build number of the row (0 when its source names none)
    locale   the locale of a wago row that had no enUS copy (its name is then
             foreverchanges', Raidbots' or Wowhead's English one,
             when one of them has it)
    first    the first day a source saw it revealed, when one says so
             (wago.tools' log time, the sweep's day)
    added    the day this file first had the item
"""
import argparse
import collections
import datetime
import json
import os
import re
import sys
import time
import urllib.request

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import foreverchanges  # noqa: E402
import hotfixes  # noqa: E402
import meta  # noqa: E402
import wago  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
INPUTS = os.path.join(ROOT, 'assets', 'db_inputs')
OUT = os.path.join(INPUTS, 'forever_revealed.json')
REPORT = os.path.join(ROOT, 'assets', 'database', 'reveal_coverage.json')
OLD_CACHE = os.path.join(INPUTS, 'forever_client_cache.json')
IN_GAME = os.path.join(INPUTS, 'forever_revealed_in_game.json')
WOWHEAD_ITEMS = os.path.join(INPUTS, 'forever_wowhead_items.json')

TABLE = 'ItemSparse'

RAIDBOTS = 'https://www.raidbots.com/static/data/forever/%s'
RAIDBOTS_CACHE = os.path.join(wago.ROOT, 'raidbots', 'forever')

# One item's link on an A to Z page. The site streams the page in pieces, so a
# row's link and its description line may sit in different pieces: we read
# the links only.
LIST_ROW = re.compile(r'\["\$","a",null,\{"className":"q(\d)","href":"/item/(\d+)/[^"]*",'
                      r'"children":("(?:[^"\\]|\\.)*")\}\]')
LIST_TOTAL = re.compile(r'([\d,]+) items new to WoW Forever and ([\d,]+) changed from Classic')
LIST_PAGES = 25
PAGE_SIZE = 500
# The list holds a few items fewer than its sentence says (12,239 where it
# said 12,258 on 2026-12-11, with every page full and every link read). A
# bigger difference means we read it wrong.
LIST_SLACK = 0.01
REVEALED_TOTAL = re.compile(r'([\d,]+) of ([\d,]+) revealed so far')
# The hidden-items page's counts per group, in its "How many are revealed"
# part: Forever's new items, then Classic's, then Season of Discovery's.
GROUPS_HEAD = 'How many are revealed'
GROUP_COUNT = re.compile(r'^([\d,]+)(?: of ([\d,]+))?$')
PAUSE = 2.0

# A gap we asked wago.tools about isn't asked again for this many days.
ASK_AGAIN_DAYS = 3

# Classic Era's last client, to tell Classic's items and Season of Discovery's
# from Forever's own (wago.py in bayovui has the same two).
ERA = '1.15.7.61582'
ERA_MAX = 200000

# dbcache.py's older read's fields, as ItemSparse columns.
OLD_FIELDS = {'name': 'Display_lang', 'quality': 'OverallQualityID', 'ilvl': 'ItemLevel',
              'requiredLevel': 'RequiredLevel', 'inventoryType': 'InventoryType', 'set': 'ItemSet'}
# Raidbots' gear fields, as ItemSparse columns.
RAIDBOTS_FIELDS = {'name': 'Display_lang', 'quality': 'OverallQualityID', 'itemLevel': 'ItemLevel',
                   'inventoryType': 'InventoryType', 'itemSetId': 'ItemSet'}


def today():
    return datetime.date.today().isoformat()


def number(build):
    """70707 from 1.60.1.70707 or 70707."""
    return int(str(build).split('+', 1)[0].rsplit('.', 1)[-1])


def compact(row):
    """A row's columns that aren't 0 or empty."""
    return {k: v for k, v in row.items() if k != 'ID' and v not in ('', '0', None)}


def load_json(path):
    if not os.path.exists(path):
        return None
    with open(path, encoding='utf-8') as f:
        return json.load(f)


def candidate(row, source, build=0, partial=True, first=None, locale=None):
    return {'row': row, 'partial': partial, 'build': build, 'from': {source}, 'first': first, 'locale': locale}


# The sources. Each answers {item: candidate}.

def raidbots_file(name):
    """One of Raidbots' Forever files, downloaded fresh, as JSON."""
    os.makedirs(RAIDBOTS_CACHE, exist_ok=True)
    req = urllib.request.Request(RAIDBOTS % name, headers={'User-Agent': wago.AGENT})
    with urllib.request.urlopen(req, timeout=300) as r:
        body = r.read()
    with open(os.path.join(RAIDBOTS_CACHE, name), 'wb') as f:
        f.write(body)
    return json.loads(body)


def from_raidbots():
    """Partial rows of every item Raidbots' pooled caches have, and its metadata."""
    m = raidbots_file('metadata.json')
    names = raidbots_file('item-names.json')['ItemSparse']
    gear = {e['id']: e for e in raidbots_file('equippable-items-full.json')}
    build = number(m['wowBuild'])
    out = {}
    for k, langs in names.items():
        rid = int(k)
        e = gear.get(rid, {})
        row = {col: hotfixes.cell(e[f]) for f, col in RAIDBOTS_FIELDS.items() if e.get(f) not in (None, '', 0)}
        if langs.get('en_US'):
            row['Display_lang'] = langs['en_US']
        for n, s in enumerate(e.get('stats') or []):
            row['StatModifier_bonusStat_%d' % n] = str(s['id'])
            row['StatPercentEditor_%d' % n] = str(s['alloc'])
        out[rid] = candidate(row, 'raidbots', build)
    return out, m


def from_wago():
    """Whole rows from every cached wago.tools search: each item's newest push at its newest build."""
    best, first, skipped, headers = {}, {}, collections.Counter(), {}
    for r in hotfixes.cached_rows():
        if r.get('table_name') != TABLE or int(r['status']) != hotfixes.STATUS_DATA or r.get('data') is None:
            continue
        rid = int(r['record_id'])
        when = (r.get('created_at') or '')[:10]
        if when:
            first[rid] = min(first.get(rid, when), when)
        push = int(r['push_id'])
        # a synthetic push's row is older than any real push's (hotfixes._rank)
        rank = (int(r['build']), push < hotfixes.SYNTHETIC_PUSH, r.get('locale') == 'enUS', push, int(r['id']))
        if rid not in best or best[rid][0] < rank:
            best[rid] = (rank, r)
    out = {}
    for rid, (_rank, r) in best.items():
        try:
            b = wago.version(r['build'])
            cols = headers.get(b) or headers.setdefault(b, hotfixes.header(TABLE, b))
            row = hotfixes.as_row(TABLE, cols, r)
        except (OSError, ValueError):
            skipped['layout'] += 1
            continue
        locale = None if r.get('locale') == 'enUS' else r.get('locale')
        out[rid] = candidate(compact(row), 'wago', int(r['build']), False, first.get(rid), locale)
    return out, skipped


def from_client(client):
    """Whole rows from our client's hotfix cache, read with dbcache.py's reader."""
    import dbcache
    path = os.path.join(client, dbcache.CACHE)
    if not os.path.exists(path):
        raise SystemExit('revealed.py: no hotfix cache at %s' % path)
    build, rows = dbcache.entries(path)
    sparse = {}
    for table, rid, status, data, _push in rows:
        if table != dbcache.ITEM_SPARSE_HASH:
            continue
        # A later entry for the same row wins, as in the client.
        if status == dbcache.VALID and data:
            sparse[rid] = dbcache.decode(data, dbcache.ITEM_SPARSE)
        else:
            sparse.pop(rid, None)
    out = {rid: candidate(compact({k: hotfixes.cell(v) for k, v in r.items()}), 'cache', build, False)
           for rid, r in sparse.items()}
    return build, out


def from_old_cache():
    """Partial rows from dbcache.py's older reads (forever_client_cache.json)."""
    d = load_json(OLD_CACHE)
    if not d:
        return {}
    build = number(d['meta']['build'])
    out = {}
    for k, e in d['items'].items():
        if e.get('state') == 'valid' and e.get('name'):
            row = {col: hotfixes.cell(e[f]) for f, col in OLD_FIELDS.items() if e.get(f) not in (None, '', 0)}
            out[int(k)] = candidate(row, 'oldcache', build)
    return out


def from_sweeps():
    """Names and days from BayovCore's sweeps (forever_revealed_in_game.json)."""
    d = load_json(IN_GAME)
    if not d:
        return {}
    out = {}
    for k, e in d['items'].items():
        day = (e.get('revealed') or e.get('seen') or '')[:10] or None
        out[int(k)] = candidate({'Display_lang': e['name']} if e.get('name') else {}, 'sweep', first=day)
    return out


def better(a, b):
    """Whether candidate a's row should replace b's: whole beats partial, then the newer build,
    then an enUS row."""
    return (not a['partial'], a['build'], not a['locale']) > (not b['partial'], b['build'], not b['locale'])


def merge(old, sources):
    """The old file's items with every source's candidates added."""
    out = {}
    for rid, e in old.items():
        out[rid] = dict(e, row=dict(e['row']), partial=bool(e.get('partial')), locale=e.get('locale'),
                        first=e.get('first'), **{'from': set(e['from'])})
    for source in sources:
        for rid, c in source.items():
            have = out.get(rid)
            if have is None:
                out[rid] = dict(c, row=dict(c['row']), added=today(), **{'from': set(c['from'])})
                continue
            have['from'] |= c['from']
            if c['first'] and (not have.get('first') or c['first'] < have['first']):
                have['first'] = c['first']
            if better(c, have):
                have.update(row=dict(c['row']), partial=c['partial'], build=c['build'], locale=c['locale'])
            elif have['partial'] and c['partial']:
                have['row'] = dict(c['row'], **have['row'])
    return out


def from_wowhead_names():
    """Wowhead's English names (forever_wowhead_items.json), for english(): only names, no rows."""
    d = load_json(WOWHEAD_ITEMS)
    return {e['id']: {'row': {'Display_lang': e['name']}} for e in (d or {}).get('items', []) if e.get('name')}


def english(items, *named):
    """A wago row in another locale gets an English name, from the first of the named sources that has one."""
    for rid, e in items.items():
        if e.get('locale'):
            for n in named:
                if n.get(rid, {}).get('row', {}).get('Display_lang'):
                    e['row']['Display_lang'] = n[rid]['row']['Display_lang']
                    break


# foreverchanges.pro.

def fc_list():
    """{item: candidate} of the A to Z list, and the site's stated total.

    Stops the run when a page fails or the pages don't add up to the total.
    """
    named, total = {}, None
    m = LIST_TOTAL.search(foreverchanges.payload(foreverchanges.fetch('/items')))
    if m:
        total = sum(int(x.replace(',', '')) for x in m.groups())
    for n in range(1, LIST_PAGES + 1):
        time.sleep(PAUSE)
        rows = LIST_ROW.findall(foreverchanges.payload(foreverchanges.fetch('/items/list/%d' % n)))
        ids = {int(r[1]) for r in rows}
        if not ids or (n < LIST_PAGES and len(ids) != PAGE_SIZE):
            raise SystemExit('revealed.py: foreverchanges.pro /items/list/%d has %d items, not %d: the page '
                             'changed or came back cut short' % (n, len(ids), PAGE_SIZE))
        for q, iid, name in rows:
            named[int(iid)] = candidate({'Display_lang': json.loads(name), 'OverallQualityID': q}, 'foreverchanges')
    if total is None:
        raise SystemExit("revealed.py: foreverchanges.pro's /items states no total, the page changed")
    if abs(len(named) - total) > total * LIST_SLACK:
        raise SystemExit('revealed.py: foreverchanges.pro lists %d items in %d pages, it says %d'
                         % (len(named), LIST_PAGES, total))
    return named, total


def fc_counts():
    """The hidden-items page's counts: {'all': [revealed, of], 'forever': [...], 'classic': [...], 'sod': [...]}.

    A group the page no longer shows is left out.
    """
    text = foreverchanges.payload(foreverchanges.fetch('/hidden-items'))
    out = {}
    m = REVEALED_TOTAL.search(text)
    if m:
        out['all'] = [int(x.replace(',', '')) for x in m.groups()]
    strings = [json.loads('"%s"' % s) for s in re.findall(r'"children":"((?:[^"\\]|\\.)*)"', text)]
    if GROUPS_HEAD in strings:
        nums = []
        for s in strings[strings.index(GROUPS_HEAD) + 1:]:
            g = GROUP_COUNT.match(s.strip())
            if g:
                nums.append([int(x.replace(',', '')) if x else None for x in g.groups()])
            if len(nums) == 3:
                break
        for name, n in zip(('forever', 'classic', 'sod'), nums):
            out[name] = n
    return out


def ask_wago(gaps, build):
    """Ask wago.tools for each gap by its ID. Answers how many we asked."""
    lead = str(number(build))[0]
    asked = 0
    for rid in sorted(gaps):
        search = '%d %s' % (rid, lead)
        have = hotfixes.load_search(search)
        if have and have.get('complete'):
            when = datetime.date.fromisoformat(have['fetched'][:10])
            if (datetime.date.today() - when).days < ASK_AGAIN_DAYS:
                continue
        got, _total, missing = hotfixes.fetch_search(search, refresh=True)
        asked += 1
        print('  asked wago.tools for %d: %d rows%s' % (rid, got, ', %d missing' % missing if missing else ''),
              file=sys.stderr)
        time.sleep(hotfixes.PAUSE)
    return asked


def hidden_scope(build):
    """(items Forever hid at a build: an Item row and no shipped ItemSparse row, the shipped ItemSparse's IDs)."""
    items = wago.by_id('Item', build) or {}
    sparse = wago.by_id(TABLE, build) or {}
    return {int(i) for i in items if i not in sparse}, {int(i) for i in sparse}


def grouper():
    """A function naming an item's group: classic, sod (Season of Discovery) or forever."""
    era = wago.by_id(TABLE, ERA) or {}
    return lambda rid: ('sod' if rid >= ERA_MAX else 'classic') if str(rid) in era else 'forever'


def write(items, m):
    lines = []
    for rid, e in sorted(items.items()):
        out = {'row': e['row'], 'from': sorted(e['from']), 'build': e['build'], 'added': e['added']}
        for k in ('partial', 'locale', 'first'):
            if e.get(k):
                out[k] = e[k]
        lines.append('%s: %s' % (json.dumps(str(rid)), json.dumps(out, sort_keys=True, ensure_ascii=False)))
    with open(OUT + '.part', 'w', encoding='utf-8') as f:
        f.write('{\n' + meta.line(m) + '"items": {\n' + ',\n'.join(lines) + '\n}}\n')
    os.replace(OUT + '.part', OUT)


def read(path=OUT):
    """The file's items as {item: entry}, {} when there's none."""
    d = load_json(path)
    return {int(k): v for k, v in (d or {}).get('items', {}).items()}


def main():
    ap = argparse.ArgumentParser(description=__doc__.split('\n', 1)[0])
    ap.add_argument('--build', help='the client build (default: the newest Forever build in our wago cache)')
    ap.add_argument('--client', help="the game's _forever_ folder, to read our client's hotfix cache")
    ap.add_argument('--no-fetch', action='store_true', help="don't ask wago.tools about the gaps")
    ap.add_argument('--dry-run', action='store_true', help='print, write nothing')
    a = ap.parse_args()
    build = wago.version(a.build) if a.build else [v for v in wago.cached() if v.startswith(wago.FOREVER + '.')][-1]
    scope, shipped = hidden_scope(build)
    group = grouper()
    print('build %s: %d items hidden in the client files' % (build, len(scope)))

    named, stated = fc_list()
    theirs = fc_counts()
    print('foreverchanges.pro: %d items in its A to Z list (it says %d), revealed: %s' % (len(named), stated, theirs))
    raidbots, rb_meta = from_raidbots()
    print('Raidbots (build %s, %s): %d items' % (rb_meta['wowBuild'], rb_meta['generatedAt'], len(raidbots)))
    sources = [from_old_cache(), from_sweeps(), raidbots]
    client_build = None
    if a.client:
        client_build, cached = from_client(a.client)
        sources.append(cached)
        print('our client cache (build %s): %d ItemSparse rows' % (client_build, len(cached)))
    old = read()

    def gather():
        got, skipped = from_wago()
        if skipped:
            print('wago.tools: %d rows left out (%s)' % (sum(skipped.values()), dict(skipped)))
        # The file keeps only items the build ships no row of. A hotfix that changes a
        # shipped item's row isn't a reveal.
        items = merge(old, [{rid: c for rid, c in s.items() if rid not in shipped} for s in sources + [got]])
        # An item only foreverchanges.pro gave us on an earlier run is still a gap.
        gaps = sorted(rid for rid in named if rid in scope and group(rid) != 'sod'
                      and not (items.get(rid, {}).get('from', set()) - {'foreverchanges'}))
        return got, items, gaps

    got, items, gaps = gather()
    print('wago.tools: %d ItemSparse rows; %d gaps (items foreverchanges.pro names that no source of ours has)'
          % (len(got), len(gaps)))
    if gaps and not a.no_fetch and not a.dry_run:
        if ask_wago(gaps, build):
            got, items, gaps = gather()
            print('after asking wago.tools: %d gaps' % len(gaps))
    items = merge(items, [{rid: c for rid, c in named.items() if rid in scope}])
    english(items, named, raidbots, from_wowhead_names())

    ours = collections.Counter(group(rid) for rid in items if rid in scope and items[rid]['from'] != {'foreverchanges'})
    hidden = collections.Counter(group(rid) for rid in scope)
    print('%d items in all; revealed of hidden, ours: %s' % (
        len(items), ', '.join('%s %d of %d' % (g, ours[g], hidden[g]) for g in ('forever', 'classic', 'sod'))))
    if a.dry_run:
        print('gaps: %s' % gaps)
        return 0

    m = meta.meta('Raidbots forever data (%s, build %s), wago.tools hotfix log, our client hotfix cache (%s), '
                  'forever_client_cache.json, forever_revealed_in_game.json, foreverchanges.pro'
                  % (rb_meta['generatedAt'], rb_meta['wowBuild'], client_build or 'not read'),
                  'tools/sources/revealed.py', build=build)
    write(items, m)
    print('wrote %s' % os.path.relpath(OUT, ROOT))
    report = {
        'meta': meta.meta('foreverchanges.pro /items/list and /hidden-items, against forever_revealed.json',
                          'tools/sources/revealed.py', build=build),
        'ours': {g: [ours[g], hidden[g]] for g in ('forever', 'classic', 'sod')},
        'theirs': theirs,
        'listed': len(named),
        'gaps': [{'id': rid, 'name': named[rid]['row']['Display_lang'],
                  'quality': int(named[rid]['row']['OverallQualityID'])} for rid in gaps],
    }
    with open(REPORT, 'w', encoding='utf-8') as f:
        json.dump(report, f, indent=1, ensure_ascii=False)
        f.write('\n')
    print('wrote %s: %d gaps' % (os.path.relpath(REPORT, ROOT), len(gaps)))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
