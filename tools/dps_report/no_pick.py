#!/usr/bin/env python3
"""no_pick.py: no DPS Report build may wear an item marked "noPick" in tools/rotopt/phase0_content.json.

Such an item is a swap for when a condition holds, never one of the picks: first Chained Essence of Eranikus (user,
2027-01-01). Every list still ranks it (bis_phase0.sh swap_only), but it stays off every DPS, tank and healer build of
both factions. This looks at what each report request and race request wears (and could swap in), and at the gear sets
of the raid phases, which phase_gear.py, race_gear.py and bench_races.py copy onto them. The user's own character sets
follow the same rule. A rotation may still name the item. It also looks at the lists: one ranked before its item was
marked still shows it as a pick, and its set and losses are measured against it.

parallel.py plan and publish_guard.py stop on it. By hand: python3 tools/dps_report/no_pick.py. Exits 1 and lists
what wears or picks one.
"""
import glob, json, os, sys

R = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
FILES = ('tools/dps_report/req/*.json', 'tools/dps_report/req/races/*.json', 'tools/tankbench/req/*.json',
         'tools/healbench/req/*.json', 'ui/*/gear_sets/level60_phase[1-9]*.gear.json')
LISTS = 'ui/*/bis/level60_phase[1-9]*.bis.json'


def load(tree, path):
    with open(os.path.join(tree, path)) as f:
        return json.load(f)


def gear_ids(doc):
    """The ids of every item in a gear list ({"items": [...]}, an equipment or a swap set) anywhere in doc."""
    if isinstance(doc, list):
        return set().union(*map(gear_ids, doc)) if doc else set()
    if not isinstance(doc, dict):
        return set()
    out = set()
    for k, v in doc.items():
        if k == 'items' and isinstance(v, list):
            out |= {i['id'] for i in v if isinstance(i, dict) and i.get('id')}
        out |= gear_ids(v)
    return out


def no_pick_items(tree):
    """{item id: name} of the noPick items."""
    return {int(k): v.get('name', k) for k, v in load(tree, 'tools/rotopt/phase0_content.json').items() if v.get('noPick')}


def worn(tree=R):
    """[(file, item id, item name)] of every report build or set that wears a noPick item."""
    banned = no_pick_items(tree)
    out = []
    for pattern in FILES:
        for path in sorted(glob.glob(os.path.join(tree, pattern))):
            rel = os.path.relpath(path, tree)
            out += [(rel, i, banned[i]) for i in sorted(gear_ids(load(tree, rel)) & set(banned))]
    return out


def picked(tree=R):
    """[(list, item id, item name)] of every list with a noPick item as a pick. Winning under a condition is fine."""
    banned = no_pick_items(tree)
    out = []
    for path in sorted(glob.glob(os.path.join(tree, LISTS))):
        rel = os.path.relpath(path, tree)
        ids = {e['id'] for entries in load(tree, rel)['slots'].values() for e in entries if e.get('bis')}
        out += [(rel, i, banned[i]) for i in sorted(ids & set(banned))]
    return out


def check(tree=R):
    """Stops the program when a report build wears a noPick item, or a list picks one."""
    bad = worn(tree)
    if bad:
        sys.exit('no_pick: these report builds wear an item that no report build may wear ("noPick" in '
                 'tools/rotopt/phase0_content.json):\n' + '\n'.join(f'  {f}: {name} ({i})' for f, i, name in bad)
                 + '\nWrite the sets again with the next best item (GEAR_ONLY=1 tools/rotopt/bis_phase0.sh), then '
                 'phase_gear.py and race_gear.py --write.')
    bad = picked(tree)
    if bad:
        sys.exit('no_pick: no report build wears a noPick item, but these lists still pick one. They were ranked before '
                 'it was marked:\n' + '\n'.join(f'  {f}: {name} ({i})' for f, i, name in bad)
                 + "\nRank the item's slot again (RANK_ONLY=1 SLOTS=... tools/rotopt/bis_phase0.sh), then write the sets.")


if __name__ == '__main__':
    check()
    print('no_pick: no report build wears a noPick item, and no list picks one')
