#!/usr/bin/env python3
"""no_pick.py: no DPS Report build may wear an item marked "noPick" in tools/rotopt/phase0_content.json.

The lists still rank such an item (bis_phase0.sh no_pick_for), for the user's own character, but it stays off every DPS,
tank and healer build of both factions: first Chained Essence of Eranikus (user, 2027-01-01). This looks at what each
report request and race request wears (and could swap in), and at the gear sets of the raid phases, which
phase_gear.py, race_gear.py and bench_races.py copy onto them. The user's character lists ("character": true in
phase0_specs.json) may keep the item, so their sets aren't checked. A rotation may still name the item.

parallel.py plan and publish_guard.py stop on it. By hand: python3 tools/dps_report/no_pick.py. Exits 1 and lists
what wears one.
"""
import glob, json, os, sys

R = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
FILES = ('tools/dps_report/req/*.json', 'tools/dps_report/req/races/*.json', 'tools/tankbench/req/*.json',
         'tools/healbench/req/*.json', 'ui/*/gear_sets/level60_phase[1-9]*.gear.json')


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


def worn(tree=R):
    """[(file, item id, item name)] of every report build or set that wears a noPick item."""
    banned = {int(k): v.get('name', k) for k, v in load(tree, 'tools/rotopt/phase0_content.json').items() if v.get('noPick')}
    specs = load(tree, 'tools/rotopt/phase0_specs.json')['specs'].values()
    own = {os.path.basename(s['gearOut'])[len('level60_phase0'):] + '@' + s['dir'] for s in specs
           if isinstance(s, dict) and s.get('character') and s.get('gearOut')}
    out = []
    for pattern in FILES:
        for path in sorted(glob.glob(os.path.join(tree, pattern))):
            rel = os.path.relpath(path, tree)
            if rel.startswith('ui/') and os.path.basename(rel)[len('level60_phase1'):] + '@' + rel.split('/')[1] in own:
                continue
            out += [(rel, i, banned[i]) for i in sorted(gear_ids(load(tree, rel)) & set(banned))]
    return out


def check(tree=R):
    """Stops the program when a report build wears a noPick item."""
    bad = worn(tree)
    if bad:
        sys.exit('no_pick: these report builds wear an item that no report build may wear ("noPick" in '
                 'tools/rotopt/phase0_content.json):\n' + '\n'.join(f'  {f}: {name} ({i})' for f, i, name in bad)
                 + '\nWrite the sets again with the next best item (GEAR_ONLY=1 tools/rotopt/bis_phase0.sh), then '
                 'phase_gear.py and race_gear.py --write.')


if __name__ == '__main__':
    check()
    print('no_pick: no report build wears a noPick item')
