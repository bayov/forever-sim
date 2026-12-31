#!/usr/bin/env python3
"""The Forever client's own item facts, for gen_db and rotopt.

    python3 tools/sources/itemsparse.py <build>

It writes assets/db_inputs/forever_client_items.csv from the client build's
ItemSparse and ItemSet tables on wago.tools, and forever_client_items.meta.json
next to it with the build (a CSV has no room for a meta block, so it goes
beside it, the way atlasloot_db.json does it). tools/sources/stale.py compares
that build with the client's.

Why it doesn't simply replace wago_db2_items.csv, Classic 1.15.3.55646's
ItemSparse: the Forever client's ItemSparse on wago.tools has only about
19,000 rows, and 6,662 of the 11,356 items in db.json aren't among them
(Destiny, Bloodrazor and most other Classic items). So gen_db reads the
Classic file first and lays this one over it. An item in this file takes its
faction and set from here, and every other item keeps Classic's.

The columns:

    ID, Name, ItemLevel, Flags_1, RequiredPVPRank, ItemSet, DamageType, AllowableClass, LimitCategory, MaxCount,
    Flags_0

Name, ItemLevel, Flags_1, RequiredPVPRank, DamageType, AllowableClass, LimitCategory, MaxCount
and Flags_0 are blank for an item that is only in the ItemSet table. gen_db makes an item
unique from MaxCount 1 ("Unique") or the Flags_0 bit 0x80000 ("Unique-Equipped").
LimitCategory is the item's unique-equip category (ItemLimitCategory), which
gen_db takes over Classic's, so a Forever item made Unique-Equipped reaches the
gear picker (Draconic Infused Emblem, server hotfix push 114864).

Server hotfix rows reach this file when it reads the `+hf` version of a build
(`hotfixes.py fetch <build> ItemSparse ItemSet` first, then
`itemsparse.py <build>+hf`): the realms change item rows between client builds. DamageType is a weapon's
damage school in the game files' order (0 physical, 1 holy, 2 fire, 3 nature,
4 frost, 5 shadow, 6 arcane), which gen_db gives wands. AllowableClass is the
mask of classes that can wear the item (-1 for all), which gen_db gives an
item no other source limits, like Benediction's Forever copy. ItemSet comes
from the ItemSet table's member lists first, because that table also lists
Classic items ItemSparse doesn't have (Defias Leather's five pieces), and from
ItemSparse's own column after that. Forever's ItemSet table and ItemSparse agree on every item both have.
"""
import csv
import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import meta  # noqa: E402
import wago  # noqa: E402

ROOT = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..'))
OUT = os.path.join(ROOT, 'assets', 'db_inputs', 'forever_client_items.csv')
META = os.path.join(ROOT, 'assets', 'db_inputs', 'forever_client_items.meta.json')
REVEALED = os.path.join(ROOT, 'assets', 'db_inputs', 'forever_revealed.json')
COLUMNS = ['ID', 'Name', 'ItemLevel', 'Flags_1', 'RequiredPVPRank', 'ItemSet', 'DamageType', 'AllowableClass',
           'LimitCategory', 'MaxCount', 'Flags_0']


def read(build):
    items = {}
    for r in wago.rows('ItemSparse', build):
        items[int(r['ID'])] = {'ID': r['ID'], 'Name': r['Display_lang'], 'ItemLevel': r['ItemLevel'],
                               'Flags_1': r['Flags_1'], 'RequiredPVPRank': r['RequiredPVPRank'],
                               'ItemSet': r['ItemSet'], 'DamageType': r['DamageType'],
                               'AllowableClass': r['AllowableClass'], 'LimitCategory': r['LimitCategory'],
                               'MaxCount': r['MaxCount'], 'Flags_0': r['Flags_0']}
    # The items Forever hides have no row in the build's ItemSparse. Each reveal reaches the
    # clients as a hotfix row, which a `+hf` build has only when hotfixes.py fetched the whole
    # "<build> itemsparse" search: on 71427 that was 118,766 rows and about 10,000 requests to
    # wago.tools. revealed.py already keeps the same rows (Raidbots, our client's cache, wago's
    # log), so we take them from there. Its rows leave out the fields that are 0.
    for item_id, e in revealed().items():
        r = e.get('row')
        if item_id in items or not r or e.get('partial') or not r.get('Display_lang'):
            continue
        items[item_id] = {'ID': str(item_id), 'Name': r['Display_lang'], **{
            c: r.get(c, '0') for c in COLUMNS if c not in ('ID', 'Name')}}
    for s in wago.rows('ItemSet', build):
        for k, v in s.items():
            if k.startswith('ItemID_') and v not in ('', '0'):
                row = items.setdefault(int(v), {'ID': v})
                row['ItemSet'] = s['ID']
    return [items[i] for i in sorted(items)]


def revealed():
    """forever_revealed.json's items by ID, or none when the file isn't there."""
    if not os.path.exists(REVEALED):
        return {}
    with open(REVEALED, encoding='utf-8') as f:
        return {int(k): v for k, v in json.load(f)['items'].items()}


def main(argv):
    if len(argv) != 2:
        print(__doc__.split('\n\n')[1].strip(), file=sys.stderr)
        return 2
    build = wago.version(argv[1])
    rows = read(build)
    with open(OUT, 'w', encoding='utf-8', newline='') as f:
        w = csv.DictWriter(f, COLUMNS, lineterminator='\n')
        w.writeheader()
        w.writerows(rows)
    m = meta.meta('client beta %s (wago.tools ItemSparse and ItemSet, hidden items from forever_revealed.json)' % build, 'tools/sources/itemsparse.py',
                  build=build)
    with open(META, 'w', encoding='utf-8') as f:
        json.dump({'meta': m}, f, indent=2, sort_keys=True)
        f.write('\n')
    print('%d items from build %s into %s' % (len(rows), build, os.path.relpath(OUT, ROOT)))
    return 0


if __name__ == '__main__':
    raise SystemExit(main(sys.argv))
