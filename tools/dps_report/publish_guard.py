#!/usr/bin/env python3
"""publish_guard.py: after pipeline.sh publish, stop if a build outside the re-simmed ids changed.

  publish_guard.py [--base <rev>] [--bench "<tankheal.py fresh's words>"] [ids...]
  publish_guard.py --stale            after the records: stale.mjs must list no stale build and no stale Tanking or
                                      Healing preset (one tank mode once stayed stale behind a DPS publish);
                                      DASH_ALLOW_STALE=<reason> (the user scoped the pass to some classes) only warns

Every per-build row of ui/dps_report/data/*.json (a row whose `id` or `build` is a preset id, `<class>__<preset>`)
must equal the same build's rows at <rev> (default origin/master), unless the build is one of [ids] (pass the
expanded ids publish recorded: `rawstore.py variants` of what ran). The Tanking and Healing files (tank_*, heal_*) are
checked the same way, except for what --bench names (`tankheal.py fresh`'s words): <mode>, a mode simmed whole since
its last publish, isn't checked; <mode>:<stem,...>, a mode that re-simmed only those presets, leaves them out. Rows with no preset id
(names, icons, tooltips) and the rank fields (a build's place among the others) aren't checked.

Why: a stale local cache in $DASH_DIR once republished other builds' old numbers over master's. Hydrate first.
A publish that is meant to change other builds' rows (a build_data.py or text change) sets
DASH_GUARD_SKIP=<reason>, which is printed and skips the check.

Exits 1 and lists the changed builds per file when any changed.
"""
import json, os, subprocess, sys
from collections import defaultdict

R = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DATA = 'ui/dps_report/data'


def key(row):
    for k in ('id', 'build'):
        v = row.get(k)
        if isinstance(v, str) and '__' in v:
            return v
    return None


def rows_by_build(doc):
    out = defaultdict(list)
    if isinstance(doc, list):
        for row in doc:
            if isinstance(row, dict) and (k := key(row)):
                # rank and rankAll place a build among the others, so another build's re-sim moves them
                out[k].append(json.dumps({f: v for f, v in row.items() if not f.startswith('rank')}, sort_keys=True))
    return {k: sorted(v) for k, v in out.items()}


def stale():
    out = subprocess.run(['node', 'tools/dps_report/stale.mjs', '--json'], cwd=R, capture_output=True, text=True)
    if out.returncode:
        print(f'publish_guard: stale.mjs failed: {out.stderr.strip()[-400:]}', file=sys.stderr)
        return 1
    d = json.loads(out.stdout)
    left = [s['id'] for s in d['stale']] + [f'{b["id"]}:{",".join(b["presets"])}' for b in d['benches']]
    if not left:
        print(f'publish_guard: 0 of {d["total"]} builds and no Tanking or Healing preset stale at {d["rev"]}')
        return 0
    allow = os.environ.get('DASH_ALLOW_STALE')
    print(f'publish_guard: still stale at {d["rev"]}: {" ".join(left)}', file=sys.stderr)
    if allow:
        print(f'publish_guard: allowed ({allow})', file=sys.stderr)
        return 0
    print('Re-sim them (a stale Tanking or Healing mode: pipeline.sh tankheal <mode> --stale, then publish again), or '
          'set DASH_ALLOW_STALE=<reason> when the user scoped the pass. Don\'t commit or deploy until then.', file=sys.stderr)
    return 1


def main(argv):
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    import no_pick
    no_pick.check()
    if argv == ['--stale']:
        return stale()
    base, bench, ids = 'origin/master', set(), {'dps': set(), 'tank': set(), 'heal': set()}
    it = iter(argv)
    for a in it:
        if a == '--base':
            base = next(it)
        elif a == '--bench':
            for word in next(it).split():
                mode, _, stems = word.partition(':')
                if stems:  # a bench stem (priest_holy) is the datasets' build id priest__holy
                    ids.setdefault(mode, set()).update(x if '__' in x else x.replace('_', '__', 1) for x in stems.split(',') if x)
                else:
                    bench.add(mode)
        else:
            ids['dps'].add(a)
    if os.environ.get('DASH_GUARD_SKIP'):
        print(f'publish_guard: skipped ({os.environ["DASH_GUARD_SKIP"]})')
        return 0
    names = subprocess.run(['git', '-C', R, 'ls-tree', '--name-only', f'{base}:{DATA}'], capture_output=True, text=True)
    if names.returncode:
        print(f'publish_guard: no {DATA} at {base}: {names.stderr.strip()}', file=sys.stderr)
        return 1
    bad = []
    for name in sorted(n for n in names.stdout.split() if n.endswith('.json')):
        mode = name.split('_')[0] if name.startswith(('tank_', 'heal_')) else 'dps'
        if mode in bench:
            continue
        path = os.path.join(R, DATA, name)
        if not os.path.exists(path):
            continue  # a dataset publish dropped is the page's concern, not a number rewrite
        old = rows_by_build(json.loads(subprocess.check_output(['git', '-C', R, 'show', f'{base}:{DATA}/{name}'])))
        new = rows_by_build(json.load(open(path)))
        moved = sorted(b for b in set(old) | set(new) if b not in ids[mode] and old.get(b) != new.get(b))
        if moved:
            bad.append((name, moved))
    if bad:
        print(f'publish_guard: builds outside the re-simmed ids changed against {base}:', file=sys.stderr)
        for name, moved in bad:
            print(f'  {name}: {" ".join(moved[:12])}{" ..." if len(moved) > 12 else ""} ({len(moved)})', file=sys.stderr)
        print('Hydrate (pipeline.sh hydrate) and publish again, add the builds to the scope, or, when the change is '
              'meant (a text or build_data.py change), rerun with DASH_GUARD_SKIP=<reason>.', file=sys.stderr)
        return 1
    print(f'publish_guard: every build outside the {len(ids["dps"])} re-simmed ids matches {base}'
          + (f' (modes {",".join(sorted(bench))} simmed whole, not checked)' if bench else ''))
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
