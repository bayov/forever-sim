#!/usr/bin/env python3
"""phase_gear.py [--phase N] [--dry-run] [names...]: points the report's requests at a phase's gear sets (standards 43).

A set at phase N is its Phase 0 set's name with level60_phase<N> for level60_phase0, as bis_phase0.sh's PHASE writes it.
Each DPS build (req/<id>.meta.json) whose gearSet is a level60_phase<M> set gets the phase N set as gearSet and its items
as the request's equipment, where that file is in ui/*/gear_sets (else it is left as it is, and said so). Each tank and
healer row of tools/rotopt/phase0_specs.json (bench) puts its gearOut at phase N on its reqFile and raidReqFile.
A set made of synthetic items (ID 990000 and up, the old made-up Phase 1 sets such as
level60_phase1_synthetic_smite) is not a phase's list: a build or row whose phase N set is one keeps its gear, and says so.
N is --phase, else $PHASE. A name picks a build id or row key, its variants (id-...), or a class (warrior picks warrior__*
and warrior_*); none picks all. Run from the repo root. The race rows follow the meta: run race_gear.py <ids> --write
after it. bench_races.py finds a bench set's faction copy from the set the request wears.
"""
import argparse, glob, json, os, re, sys

PHASE_RE = re.compile(r'level60_phase\d+')
SPECS = 'tools/rotopt/phase0_specs.json'
SYNTHETIC_FIRST_ID = 990000  # tools/rotopt/reprice.go syntheticFirstItemID


def at_phase(name, n):
    """name with its level60_phase<M> made level60_phase<n>."""
    return PHASE_RE.sub(f'level60_phase{n}', name, count=1)


def load(p):
    with open(p) as f:
        return json.load(f)


def dump(p, x):
    with open(p, 'w') as f:
        f.write(json.dumps(x, indent=2, ensure_ascii=False) + '\n')


def ids(eq):
    return [(it or {}).get('id', 0) for it in (eq or {}).get('items', [])]


def synthetic(eq):
    """Whether a gear set holds made-up items: an old synthetic set, not a list's."""
    return any(i >= SYNTHETIC_FIRST_ID for i in ids(eq))


def player(req):
    return req['raid']['parties'][0]['players'][0]


def picked(names, key, seps):
    return not names or any(key == n or any(key.startswith(n + s) for s in seps) for n in names)


def set_file(tree, old, new, eq):
    """The file of gear set `new`: beside the file of `old` that the request wears (or the only one), else the only one
    of that name in ui/*/gear_sets. None when there is none."""
    olds = sorted(glob.glob(os.path.join(tree, 'ui', '*', 'gear_sets', old + '.gear.json')))
    if len(olds) > 1:
        olds = [f for f in olds if ids(load(f)) == ids(eq)] or olds
    for f in olds[:1]:
        p = os.path.join(os.path.dirname(f), new + '.gear.json')
        if os.path.exists(p):
            return p
    news = sorted(glob.glob(os.path.join(tree, 'ui', '*', 'gear_sets', new + '.gear.json')))
    return news[0] if len(news) == 1 else None


def dps(tree, n, names, dry):
    """Moves the DPS builds' gearSet and equipment to phase n. Returns (moved, skipped) build ids."""
    moved, skipped = [], []
    for mp in sorted(glob.glob(os.path.join(tree, 'tools/dps_report/req/*.meta.json'))):
        bid = os.path.basename(mp)[:-len('.meta.json')]
        if not picked(names, bid, ('__', '-')):
            continue
        meta = load(mp)
        gs = meta.get('gearSet') or ''
        if not PHASE_RE.search(gs):
            continue
        rp = mp[:-len('.meta.json')] + '.json'
        req = load(rp)
        new = at_phase(gs, n)
        f = set_file(tree, gs, new, player(req).get('equipment'))
        if not f:
            skipped.append(bid)
            print(f'{bid}: no {new}.gear.json, keeps {gs}')
            continue
        eq = load(f)
        if synthetic(eq):
            skipped.append(bid)
            print(f'{bid}: {new} is a synthetic set, keeps {gs}')
            continue
        if new == gs and player(req).get('equipment') == eq:
            continue
        meta['gearSet'] = new
        player(req)['equipment'] = eq
        if not dry:
            dump(mp, meta)
            dump(rp, req)
        moved.append(bid)
        print(f'{bid}: {gs} to {new}')
    return moved, skipped


def bench(tree, n, names, dry):
    """Moves the tank and healer requests' equipment to their row's set at phase n. Returns (moved, skipped) row keys."""
    moved, skipped = [], []
    for key, row in sorted(load(os.path.join(tree, SPECS))['specs'].items()):
        if not isinstance(row, dict) or not row.get('bench') or not row.get('gearOut') or not picked(names, key, ('_',)):
            continue
        g = at_phase(row['gearOut'], n)
        if not os.path.exists(os.path.join(tree, g)):
            skipped.append(key)
            print(f'{key}: no {g}, keeps its gear')
            continue
        eq = load(os.path.join(tree, g))
        if synthetic(eq):
            skipped.append(key)
            print(f'{key}: {g} is a synthetic set, keeps its gear')
            continue
        for rf in (row.get('reqFile'), row.get('raidReqFile')):
            if not rf:
                continue
            req = load(os.path.join(tree, rf))
            if player(req).get('equipment') == eq:
                continue
            player(req)['equipment'] = eq
            if not dry:
                dump(os.path.join(tree, rf), req)
            moved.append(key)
            print(f'{key}: {rf} wears {g}')
    return moved, skipped


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split('\n')[0])
    ap.add_argument('--phase', type=int, default=os.environ.get('PHASE'))
    ap.add_argument('--dry-run', action='store_true', help='say what would move, write nothing')
    ap.add_argument('names', nargs='*')
    a = ap.parse_args(argv)
    if a.phase is None:
        ap.error('set --phase or PHASE')
    tree = os.getcwd()
    d, ds = dps(tree, int(a.phase), a.names, a.dry_run)
    b, bs = bench(tree, int(a.phase), a.names, a.dry_run)
    print(f'phase {a.phase}: {len(d)} builds and {len(set(b))} bench rows moved, {len(ds) + len(bs)} without the set')
    if d and not a.dry_run:
        print('then: race_gear.py ' + ' '.join(d) + ' --write')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
