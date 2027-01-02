#!/usr/bin/env python3
"""What each item of a tank list does to survival, threat and the tank's own damage, next to its score.

    python3 tools/bis_page/tank_parts.py --spec protection_warrior [--preset balanced ...] [--iters 5000] [--top 12]

A tank score adds three things up, so a loss of 5 points can mean more healing, less threat or less damage.
This swaps the first --top items of each slot into the list's set, one at a time, and runs them with rotopt's
-tank-variants on the list's own scoring (bispage/bench.py). A ring or trinket is tried in both places and
keeps the better one. It writes <list>.parts.json next to the list:

    {"base": {"healing": 307, "safeDps": 1708, "dps": 576}, "slots": {"head": {"<id>[:<suffix>]": [1.2, -8, -3.1]}}}

base is the set's healing needed (HPS), SafeDPS and own DPS, each a mean over the bosses, and a slot's rows are
an item's change to each. The BiS page and BayovCore's tooltips read it.
"""
import argparse
import copy
import datetime
import json
import os
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

from bispage import bench, core, tankparts  # noqa: E402
from bispage.steps import cons_sims  # noqa: E402


def variants(lst, items, top):
    """[(slot, key, the changed items)]: each of a slot's first items that isn't a pick, in each of the slot's
    places, with the enchant the pick there has."""
    out = []
    for slot, entries in lst['slots'].items():
        at = [i for i, s in enumerate(cons_sims.ITEM_SLOTS) if s == slot]
        for e in sorted(entries, key=lambda e: e['loss'])[:top]:
            if e.get('bis'):
                continue
            for i in at:
                its = copy.deepcopy(items)
                its[i] = {'id': e['id'], **({'randomSuffix': e['suffix']} if e.get('suffix') else {}),
                          **({'enchant': items[i]['enchant']} if items[i].get('enchant') else {})}
                out.append((slot, tankparts.key(e), its))
    return out


def measure(ctx, iters, top, work):
    flags = bench.flags(ctx)
    if not flags or '-tank' not in flags:
        raise SystemExit(f'{ctx.list_path} is not a tank list')
    req = cons_sims.bis_request(ctx)
    pl = req['raid']['parties'][0]['players'][0]
    todo = variants(ctx.list, pl['equipment']['items'], top)
    rows = []
    for n, (_, _, its) in enumerate(todo):
        v = copy.deepcopy(req)
        v['raid']['parties'][0]['players'][0]['equipment']['items'] = its
        rows.append({'name': str(n), 'settings': bench.write(v, work, str(n))})
    out = os.path.join(work, 'scores.json')
    o = subprocess.run([ctx.binary('rotopt'), '-apl', bench.write(pl['rotation'], work, 'apl'), '-settings', bench.write(req, work, 'base'),
                        *flags, '-confirm-iters', str(iters), '-tank-variants', bench.write({'variants': rows}, work, 'variants'),
                        '-tank-variants-out', out], capture_output=True, text=True, cwd=core.REPO)
    if not os.path.exists(out):
        raise SystemExit(f'the sims failed:\n{(o.stdout + o.stderr)[-400:]}')
    res = json.load(open(out))
    base, best = res[0], {}
    for (slot, k, _), r in zip(todo, res[1:]):
        if (slot, k) not in best or r['score'] > best[slot, k]['score']:
            best[slot, k] = r
    slots = {}
    for (slot, k), r in best.items():
        slots.setdefault(slot, {})[k] = [round(r[p] - base[p], 1) for p in ('healing', 'safeDps', 'dps')]
    sim = subprocess.run(['git', 'rev-parse', '--short=10', 'HEAD'], cwd=core.REPO, capture_output=True, text=True).stdout.strip()
    return {'list': os.path.relpath(ctx.list_path, core.REPO), 'spec': ctx.list['spec'], 'made': datetime.date.today().isoformat(),
            'sim': sim, 'iters': iters, 'base': {p: round(base[p], 1) for p in ('healing', 'safeDps', 'dps')}, 'slots': slots}


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--spec', required=True)
    ap.add_argument('--preset', action='append', help='only this preset (default: all)')
    ap.add_argument('--iters', type=int, default=5000)
    ap.add_argument('--top', type=int, default=12)
    ap.add_argument('--cache', default=os.path.join(core.REPO, 'tmp', 'bis_page'))
    a = ap.parse_args()
    ctx = core.Ctx(core.load_spec(a.spec), a.cache)
    for p, c in ctx.presets() or [({'key': a.spec}, ctx)]:
        if a.preset and p['key'] not in a.preset:
            continue
        with tempfile.TemporaryDirectory() as work:
            doc = measure(c, a.iters, a.top, work)
        path = c.list_path.replace('.bis.json', '.parts.json')
        with open(path, 'w') as f:
            f.write(json.dumps(doc, indent=1) + '\n')
        print(p['key'], doc['base'], sum(map(len, doc['slots'].values())), 'items', os.path.relpath(path, core.REPO), flush=True)


if __name__ == '__main__':
    main()
