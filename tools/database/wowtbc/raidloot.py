#!/usr/bin/env python3
# Fetch Forever's phase 1 raid loot tables from https://wowtbc.gg into
# assets/db_inputs/wowtbc_raid_loot.json: for each item, its raid and the boss that drops it
# ("Trash" for trash loot).
#
# AtlasLoot Forever 1.6.5 has only part of Hyjal Summit's and the Barrow Deeps' loot, so many
# raid items had no boss in our data and their BiS notes said "boss not known yet". wowtbc.gg
# lists each boss of Hyjal Summit, the Barrow Deeps and Onyxia's Lair with its loot. The item
# pool (rotopt -item-pool-write, tools/rotopt/item_pool.go) takes the boss from here for an item
# the hand check (tools/rotopt/phase0_content.json) doesn't place. BayovCore reads the same pages
# (bayovui/build/raidloot.py in the wow repo).
#
# The pages are Gatsby sites, so each one has its data as a page-data JSON next to it. We take
# the boss names as wowtbc writes them.
#
#   python3 tools/database/wowtbc/raidloot.py
#   go run --tags=with_db ./tools/rotopt -item-pool-write tools/rotopt/item_pool.json
import json
import os
import sys
import time
import urllib.request

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../sources'))
from meta import line, meta  # noqa: E402

OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../../assets/db_inputs/wowtbc_raid_loot.json')
URL = 'https://wowtbc.gg/page-data/warcraftforever/loot-tables/raids/%s/page-data.json'
AGENT = 'forever-sim tools/database/wowtbc/raidloot.py'

# wowtbc's page of each raid, and the raid's name as our item pool writes it.
RAIDS = {'hyjal-summit': 'Hyjal Summit', 'barrow-deeps': 'Barrow Deeps', 'onyxia-s-lair': "Onyxia's Lair"}


def fetch(slug):
    req = urllib.request.Request(URL % slug, headers={'User-Agent': AGENT})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.load(r)['result']['pageContext']


def main():
    rows, problems = [], []
    for n, (slug, raid) in enumerate(RAIDS.items()):
        if n:
            time.sleep(1)
        ctx = fetch(slug)
        names = {g['id']: g['name'] for g in ctx['gearData']}
        listed = set()
        for table in ctx['loot']:
            for boss in table['bosses']:
                who = boss['name']
                for i in boss.get('items') or []:
                    listed.add(i)
                    rows.append({'id': i, 'name': names.get(i, ''), 'raid': raid, 'boss': who})
        for i, name in names.items():
            if i not in listed:
                problems.append('%s: item %d (%s) is under no boss' % (raid, i, name))
        print('%s: %d rows' % (raid, sum(1 for r in rows if r['raid'] == raid)))
    for p in problems:
        print('  ' + p)
    with open(OUT, 'w', encoding='utf-8', newline='\n') as f:
        f.write('{' + line(meta('wowtbc.gg/warcraftforever/loot-tables/raids', 'tools/database/wowtbc/raidloot.py')))
        f.write('"items": [\n' + ',\n'.join(json.dumps(r, ensure_ascii=False) for r in rows) + '\n]}\n')
    print('wrote %s (%d rows)' % (os.path.relpath(OUT), len(rows)))


if __name__ == '__main__':
    main()
