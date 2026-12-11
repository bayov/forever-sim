#!/usr/bin/env python3
# Scrape the dungeon and raid loot tables of https://foreverchanges.pro into
# assets/db_inputs/foreverchanges_loot.json.
#
# wowhead's Forever database knows the items Forever added, but not where most of them
# drop, so the gear search used to leave out every new dungeon drop as unconfirmed
# (First Mate Band, Lookie's Spyglass, the whole Ruins of Lordaeron). ForeverChanges
# lists every boss of each dungeon with its loot, from the beta client and from what
# players loot in the beta, so gen_db takes the drop sources from here.
#
# We scrape every dungeon and raid the site has, taking their slugs from its /dungeons
# and /raids pages (35 dungeons and 3 raids on 2026-12-11), so a new one comes in on its
# own. The raid pages hold the same boss objects as the dungeon pages, and the bosses
# go by the game's names (Anara Chillwind, Sylvestris Dusksong, Elder Minderel).
#
# Each page's zone comes from the client. The page's <title> starts with the
# instance's name ("Krol'dok Stronghold WoW Forever: loot table..."), and we look that
# name up in the AreaTable of the newest Forever build in the wago.tools cache
# (tools/sources/wago.py). See zone() for how we pick a row, and ZONES for the pages
# whose zone we name by hand. When a page's name finds no zone, or more than one, we
# stop and print the candidates, so a new instance never comes in without its zone.
#
# One row per drop, one row per line:
# {"dungeon": page slug, "raid": true for a /raids page, "zone": area ID,
#  "zoneName": the zone's name in the client, "boss", "kind": boss, trash, rare or
#  object, "id", "name", "reqlevel", "status": new, changed or same as Classic,
#  "tooltip": [lines]}.
# A raid row's "dungeon" is the raid's slug.
#
# The pages are Next.js server rendered, and the loot sits in the React payload
# (`self.__next_f.push`) as one JSON object per boss:
# {"name": "Witherfang", "kind": "boss", "level": 17, "items": [{"i": 271201, "n": ..., "r": 15, "x": [tooltip lines]}]}.
#
#   python3 tools/database/foreverchanges/scrape.py
#   go run ./tools/database/gen_db -outDir=assets -gen=db
import html, json, os, re, sys, time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../sources'))
import wago
from foreverchanges import fetch, payload
from meta import line, meta

OUT = os.path.join(os.path.dirname(__file__), '../../../assets/db_inputs/foreverchanges_loot.json')
BOSS = re.compile(r'\{"name":"[^"]*","kind":"[^"]*"')
TITLE = re.compile(r'<title>(.*?) WoW Forever', re.S)

# The pages whose zone we name by hand, because the client's AreaTable doesn't give
# the zone the rest of our data uses.
#
# Blackrock Depths and Blackrock Spire have a Classic zone row with ContinentID 0, and
# Forever added a second row for each instance map (17803, 17804). The Classic drop
# data and wowhead use the Classic zones, so we keep them. Lower and Upper Blackrock
# Spire share Blackrock Spire's zone. Sunken Temple's Classic zone is "The Temple of
# Atal'Hakkar" (1477), while the "Sunken Temple" row (1417) is a different area.
#
# The raids Forever added aren't in the client's AreaTable yet. Their IDs are the
# raids' area IDs from AllTheThings, the same ones atlasLootForeverRaids in
# tools/database/atlasloot.go gives them.
ZONES = {
    'blackrock-depths': 1584,
    'lower-blackrock-spire': 1583,
    'upper-blackrock-spire': 1583,
    'sunken-temple': 1477,
    'barrow-deeps': 16871,
    'hyjal-summit': 16597,
}


def listed(folder):
    """The slugs the /dungeons or /raids page links to, in its order. The art-... pages are the pictures."""
    slugs = list(dict.fromkeys(re.findall(r'/%s/((?!art-)[a-z0-9-]+)' % folder, fetch('/' + folder))))
    if not slugs:
        sys.exit('found no %s on https://foreverchanges.pro/%s, did the page change?' % (folder, folder))
    return slugs


def plain(name):
    """A name to compare by: "The Hall of Thanes" and the page's "Hall of Thanes" both become "hall of thanes"."""
    name = name.lower().strip()
    return name[4:] if name.startswith('the ') else name


def zone(slug, name, areas):
    """The AreaTable row of a page's instance, by the page's name.

    We look for the area of that name, or else the longest area name the page's name
    starts with, for the wing pages ("Scarlet Monastery Graveyard", "Dire Maul East",
    "Stratholme Main Gate"). A name also names subzones of the open world (Gnomeregan
    in Dun Morogh, Zul'Farrak in Tanaris), so we keep the instance zone: no parent area,
    and a continent other than 0 (the instance's own map). City of Dalaran has two such
    rows on the same map, and we take the lower ID, which is the zone.
    """
    if slug in ZONES:
        row = next((r for r in areas if int(r['ID']) == ZONES[slug]), None)
        return ZONES[slug], row['AreaName_lang'] if row else name
    want = plain(name)
    found = [r for r in areas if plain(r['AreaName_lang']) == want]
    if not found:
        starts = [r for r in areas if want.startswith(plain(r['AreaName_lang']) + ' ')]
        longest = max((len(r['AreaName_lang']) for r in starts), default=0)
        found = [r for r in starts if len(r['AreaName_lang']) == longest]
    instances = [r for r in found if r['ParentAreaID'] == '0' and r['ContinentID'] != '0']
    if len({r['ContinentID'] for r in instances}) == 1:
        row = min(instances, key=lambda r: int(r['ID']))
        return int(row['ID']), row['AreaName_lang']
    sys.exit('%s: found no single zone for "%s" in the AreaTable. Candidates (ID, name, ContinentID, '
             'ParentAreaID): %s. Add the page to ZONES in tools/database/foreverchanges/scrape.py.' % (
                 slug, name, [(r['ID'], r['AreaName_lang'], r['ContinentID'], r['ParentAreaID']) for r in found]
                 or 'none'))


def main():
    forever = [v for v in wago.cached() if v.startswith(wago.FOREVER + '.')]
    build = forever[-1] if forever else wago.latest()
    if not build:
        sys.exit('no Forever build in the wago.tools cache, and wago.tools did not answer')
    areas = wago.rows('AreaTable', build)
    rows = []
    dec = json.JSONDecoder()
    pages = [(folder, slug) for folder in ('dungeons', 'raids') for slug in listed(folder)]
    for folder, slug in pages:
        page = fetch('/%s/%s' % (folder, slug))
        title = TITLE.search(page)
        if not title:
            sys.exit('%s: no "<name> WoW Forever" title on https://foreverchanges.pro/%s/%s, did the page change?'
                     % (slug, folder, slug))
        zone_id, zone_name = zone(slug, html.unescape(title.group(1)).strip(), areas)
        text = payload(page)
        n = 0
        for m in BOSS.finditer(text):
            try:
                boss, _ = dec.raw_decode(text[m.start():])
            except ValueError:
                continue
            for item in boss.get('items') or []:
                rows.append({
                    'dungeon': slug, 'raid': folder == 'raids', 'zone': zone_id, 'zoneName': zone_name,
                    'boss': boss['name'], 'kind': boss['kind'],
                    'id': item['i'], 'name': item['n'], 'reqlevel': item.get('r', 0),
                    # new, changed or same as Classic.
                    'status': item.get('t', ''), 'tooltip': item.get('x', []),
                })
                n += 1
        print(f'{slug}: zone {zone_id} {zone_name}, {n} drops', file=sys.stderr)
        time.sleep(2)
    with open(OUT, 'w') as f:
        f.write('{' + line(meta('foreverchanges.pro', 'tools/database/foreverchanges/scrape.py',
                                areaTable=wago.version(build))))
        f.write('"items": [\n')
        f.write(',\n'.join(json.dumps(r, ensure_ascii=False, separators=(',', ':')) for r in rows))
        f.write('\n]}\n')
    print(f'{len(rows)} drops written to {OUT}', file=sys.stderr)


if __name__ == '__main__':
    main()
