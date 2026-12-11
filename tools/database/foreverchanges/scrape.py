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
# own. gen_db then needs its zone in foreverChangesDungeonZones, or it stops and says
# so. The raid pages hold the same boss objects as the dungeon pages, and the bosses
# go by the game's names (Anara Chillwind, Sylvestris Dusksong, Elder Minderel).
# A raid row's "dungeon" is the raid's slug.
#
# The pages are Next.js server rendered, and the loot sits in the React payload
# (`self.__next_f.push`) as one JSON object per boss:
# {"name": "Witherfang", "kind": "boss", "level": 17, "items": [{"i": 271201, "n": ..., "r": 15, "x": [tooltip lines]}]}.
#
#   python3 tools/database/foreverchanges/scrape.py
#   go run ./tools/database/gen_db -outDir=assets -gen=db
import json, os, re, sys, time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../sources'))
from foreverchanges import fetch, payload
from meta import line, meta

OUT = os.path.join(os.path.dirname(__file__), '../../../assets/db_inputs/foreverchanges_loot.json')
BOSS = re.compile(r'\{"name":"[^"]*","kind":"[^"]*"')


def listed(folder):
    """The slugs the /dungeons or /raids page links to, in its order. The art-... pages are the pictures."""
    slugs = list(dict.fromkeys(re.findall(r'/%s/((?!art-)[a-z0-9-]+)' % folder, fetch('/' + folder))))
    if not slugs:
        sys.exit('found no %s on https://foreverchanges.pro/%s, did the page change?' % (folder, folder))
    return slugs


def main():
    rows = []
    dec = json.JSONDecoder()
    pages = [('/%s/' % folder, slug) for folder in ('dungeons', 'raids') for slug in listed(folder)]
    for folder, slug in pages:
        text = payload(fetch(folder + slug))
        n = 0
        for m in BOSS.finditer(text):
            try:
                boss, _ = dec.raw_decode(text[m.start():])
            except ValueError:
                continue
            for item in boss.get('items') or []:
                rows.append({
                    'dungeon': slug, 'boss': boss['name'], 'kind': boss['kind'],
                    'id': item['i'], 'name': item['n'], 'reqlevel': item.get('r', 0),
                    # new, changed or same as Classic.
                    'status': item.get('t', ''), 'tooltip': item.get('x', []),
                })
                n += 1
        print(f'{slug}: {n} drops', file=sys.stderr)
        time.sleep(2)
    with open(OUT, 'w') as f:
        f.write('{' + line(meta('foreverchanges.pro', 'tools/database/foreverchanges/scrape.py')))
        f.write('"items": [\n')
        f.write(',\n'.join(json.dumps(r, ensure_ascii=False, separators=(',', ':')) for r in rows))
        f.write('\n]}\n')
    print(f'{len(rows)} drops written to {OUT}', file=sys.stderr)


if __name__ == '__main__':
    main()
