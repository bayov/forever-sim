#!/usr/bin/env python3
"""The stat weights of a healer list in points of its own healing score, per preset.

    python3 tools/bis_page/heal_weights.py --spec healing_priest [--preset holy ...] [--iters 10000]

Each preset's set (its list's picks on its requests, like the page's Consumables sims) is scored again with each
stat of STEPS added as a bonus stat, all in one paired run (bispage/bench.py, heal_scores). A stat's weight is
the score one point of it adds (one percent for haste and crit).

The steps are far bigger than an item's stats. A healer's score moves only when someone dies, so a small step
drowns in the noise: +40 healing is worth about 2 points, with an error of 1 at 10,000 iterations. The list's own
.shortlist.json has weights too, from small steps, which is right for finding items and too noisy as a price.

It writes <list>.weights.json next to the list. The page's Score sort reads it ("weights_run": "weights"), and
so do BayovCore's level 60 priest weights (bayovui/build/weights.py).
"""
import argparse
import datetime
import json
import os
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

from bispage import bench, core  # noqa: E402
from bispage.steps import cons_sims  # noqa: E402
from tank_weights import indices, with_bonus  # noqa: E402

STEPS = {'HealingPower': 300, 'SpellCrit': 10, 'SpellHaste': 10, 'MP5': 60, 'Intellect': 150, 'Spirit': 150}
# Spell power heals like healing power, so it gets the same weight without a sim of its own.
SAME = {'SpellPower': 'HealingPower'}


def weigh(res):
    """(weights, standard errors) from heal_scores' {stat: {'dps', 'se'}}, where se is the paired error."""
    w = {s: round((res[s]['dps'] - res['base']['dps']) / n, 4) for s, n in STEPS.items()}
    se = {s: round(res[s]['se'] / n, 4) for s, n in STEPS.items()}
    for s, like in SAME.items():
        w[s], se[s] = w[like], se[like]
    return w, se


def measure(ctx, iters, work):
    if not bench.healer(ctx):
        raise SystemExit(f'{ctx.list_path} is not a healer list')
    at, base, raid = indices(), cons_sims.bis_request(ctx), None
    # The bonus goes on the base request only: rotopt adds it to the raid preset's player with the gear.
    res = bench.heal_scores(ctx, base, {s: (with_bonus(base, at[s], n), raid) for s, n in STEPS.items()}, iters, work)
    weights, se = weigh(res)
    return {'list': os.path.relpath(ctx.list_path, core.REPO), 'spec': ctx.list['spec'], 'unit': 'healing score',
            'made': datetime.date.today().isoformat(), 'sim': subprocess.run(
                ['git', 'rev-parse', '--short=10', 'HEAD'], cwd=core.REPO, capture_output=True, text=True).stdout.strip(),
            'iters': iters, 'score': round(res['base']['dps'], 2), 'steps': STEPS, 'weights': weights, 'se': se}


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--spec', required=True)
    ap.add_argument('--preset', action='append', help='only this preset (default: all)')
    ap.add_argument('--iters', type=int, default=10000)
    ap.add_argument('--cache', default=os.path.join(core.REPO, 'tmp', 'bis_page'))
    a = ap.parse_args()
    top = core.Ctx(core.load_spec(a.spec), a.cache)
    for p, c in top.presets() or [({'key': a.spec}, top)]:
        if a.preset and p['key'] not in a.preset:
            continue
        with tempfile.TemporaryDirectory() as work:
            doc = measure(c, a.iters, work)
        path = c.list_path.replace('.bis.json', '.weights.json')
        open(path, 'w').write(json.dumps(doc, indent=1) + '\n')
        print(p['key'], doc['score'], os.path.relpath(path, core.REPO))
        for k, v in sorted(doc['weights'].items(), key=lambda kv: -abs(kv[1])):
            print(f'  {k:12} {v:9.4f} ±{doc["se"][k]:.4f}')


if __name__ == '__main__':
    main()
