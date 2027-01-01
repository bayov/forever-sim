#!/usr/bin/env python3
"""Stat weights of a tank list in score points: the BiS set simmed again with a little more of each stat.

    python3 tools/bis_page/tank_weights.py --spec protection_warrior [--preset balanced ...] [--iters 50000]

Each preset's set (its list's picks on its request, like the page's Consumables sims) is scored with
rotopt's tank flags (bispage/bench.py), then again with each stat of STEPS added as a bonus stat, on the same
random numbers. A stat's weight is the score one point of it adds. Hit is measured under its cap, from 1% below
to the cap (hitBelow), and past it (hitAbove), as BayovCore's statweights.py does.

It writes <list>.weights.json next to the list. BayovCore's level 60 Protection weights come from Balanced's
(bayovui/build/weights.py). The list's own .shortlist.json has weights too, but from 20 random gear sets, which
is right for finding items and noisy as a stat's price.
"""
import argparse
import datetime
import json
import os
import re
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

from bispage import bench, core  # noqa: E402
from bispage.steps import cons_sims, struct  # noqa: E402

# How much of each stat we add, big enough to stand out of the noise and small enough to stay near the set.
# Percent stats are in percent under Forever.
STEPS = {'Strength': 20, 'Agility': 20, 'Stamina': 20, 'AttackPower': 50, 'MeleeCrit': 1, 'Expertise': 1, 'MeleeHaste': 2,
         'Armor': 300, 'BonusArmor': 300, 'Defense': 8, 'Dodge': 1, 'Parry': 1, 'Block': 3, 'BlockValue': 25, 'Health': 200,
         'SpellDamage': 30, 'MainHandDps': 3}
HIT_CAP = 8.0


def indices():
    """{stat or pseudo stat: (list, index)} from the sim's proto."""
    text = open(os.path.join(core.REPO, 'proto', 'common.proto')).read()
    out = {}
    for enum, field in (('PseudoStat', 'pseudoStats'), ('Stat', 'stats')):
        body = re.search(r'^enum %s \{(.*?)^\}' % enum, text, re.M | re.S).group(1)
        rows = re.findall(r'^\s*%s(\w+) = (\d+)' % enum, body, re.M)
        size = max(int(n) for _, n in rows) + 1
        out.update({name: (field, int(n), size) for name, n in rows})
    return out


def with_bonus(req, at, amount):
    """The request with `amount` more of a stat, on top of the bonus stats it has."""
    req = json.loads(json.dumps(req))
    bonus = req['raid']['parties'][0]['players'][0].setdefault('bonusStats', {})
    field, i, size = at
    row = list(bonus.get(field) or [])
    row += [0.0] * (size - len(row))
    row[i] += amount
    bonus[field] = row
    return req


def runs(hit_now):
    """{run: (stat, bonus)} for every sim but the base."""
    out = {s: (s, n) for s, n in STEPS.items()}
    at = round(HIT_CAP - hit_now, 4)
    out.update({'hit_under': ('MeleeHit', at - 1), 'hit_at': ('MeleeHit', at), 'hit_over': ('MeleeHit', at + 1)})
    return out


def weigh(res):
    """The weights and their standard errors from {run: (score, se)}. Two runs share their random numbers, so
    the error of a difference is at most this."""
    def diff(a, b, n=1):
        return round((res[a][0] - res[b][0]) / n, 4), round((res[a][1] ** 2 + res[b][1] ** 2) ** .5 / n, 4)
    w = {s: diff(s, 'base', n) for s, n in STEPS.items()}
    below, above = diff('hit_at', 'hit_under'), diff('hit_over', 'hit_at')
    w['MeleeHit'] = below
    return ({k: v[0] for k, v in w.items()}, {k: v[1] for k, v in w.items()},
            {'hitBelow': below[0], 'hitAbove': above[0], 'hitCap': HIT_CAP})


def measure(ctx, iters, work):
    if not bench.flags(ctx):
        raise SystemExit(f'{ctx.list_path} is not a tank list')
    req = cons_sims.bis_request(ctx)
    apl = os.path.join(work, 'apl.json')
    json.dump(req['raid']['parties'][0]['players'][0]['rotation'], open(apl, 'w'))
    hit = struct.run(ctx, work)['stats'].get('MeleeHit', 0)
    at, todo = indices(), {'base': None, **runs(hit)}

    def one(name):
        p = os.path.join(work, name + '.json')
        json.dump(with_bonus(req, at[todo[name][0]], todo[name][1]) if todo[name] else req, open(p, 'w'))
        r, out = core.run_rotopt(ctx, p, apl, iters, env={'GOMAXPROCS': '1'})
        if not r:
            raise SystemExit(f'{name} failed:\n{out[-400:]}')
        return name, r
    with ThreadPoolExecutor(ctx.jobs) as ex:
        res = dict(ex.map(one, todo))
    weights, se, caps = weigh(res)
    return {'list': os.path.relpath(ctx.list_path, core.REPO), 'spec': ctx.list['spec'], 'unit': 'tank score',
            'made': datetime.date.today().isoformat(), 'sim': subprocess.run(
                ['git', 'rev-parse', '--short=10', 'HEAD'], cwd=core.REPO, capture_output=True, text=True).stdout.strip(),
            'iters': iters, 'score': res['base'][0], 'hitNow': hit, **caps, 'weights': weights, 'se': se}


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--spec', required=True)
    ap.add_argument('--preset', action='append', help='only this preset (default: all)')
    ap.add_argument('--iters', type=int, default=50000)
    ap.add_argument('--jobs', type=int, default=os.cpu_count())
    ap.add_argument('--cache', default=os.path.join(core.REPO, 'tmp', 'bis_page'))
    a = ap.parse_args()
    top = core.Ctx(core.load_spec(a.spec), a.cache, jobs=a.jobs)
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
        print(f'  past {HIT_CAP:g}% hit {doc["hitAbove"]:.4f}')


if __name__ == '__main__':
    main()
