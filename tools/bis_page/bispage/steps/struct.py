"""The BiS set's character sheet: rotopt -print-stats on the list's picks.

We put the picks (entries with "bis": true, in the sim's equipment slot order) and their enchants
into the spec's Level 60 request, with the spec's race and professions, and read the player's final
stats back. The BiS tab shows them in its character sheet, and the hit stat sets which side of the
hit cap the set is on. The result has every stat rotopt prints, by its sim name (MeleeHit,
AttackPower...), rounded to 2 decimals as the old bis_struct.py did.
"""
import json
import os
import subprocess

from bispage import bislist


def inputs(ctx):
    return [ctx.list_path, ctx.path(ctx.spec['request']), ctx.binary('rotopt'), ctx.spec.get('race'),
            ctx.spec.get('professions'), ctx.dur]


def run(ctx, work):
    req = json.load(open(ctx.path(ctx.spec['request'])))
    pl = req['raid']['parties'][0]['players'][0]
    items = []
    for c in bislist.doll_cells(ctx.list):
        it = {'id': c['id']} if c.get('id') else {}
        if c.get('suffix'):
            it['randomSuffix'] = c['suffix']
        if c.get('enchant'):
            it['enchant'] = c['enchant']
        items.append(it)
    pl['equipment']['items'] = items
    if ctx.spec.get('race'):
        pl['race'] = ctx.spec['race']
    for i, p in enumerate(ctx.spec.get('professions') or [], 1):
        pl[f'profession{i}'] = p
    settings = os.path.join(work, 'req.json')
    apl = os.path.join(work, 'apl.json')
    json.dump(req, open(settings, 'w'))
    json.dump(pl['rotation'], open(apl, 'w'))
    o = subprocess.run([ctx.binary('rotopt'), '-apl', apl, '-settings', settings, '-durs', str(ctx.dur), '-print-stats'],
                       cwd=ctx.repo, capture_output=True, text=True)
    open(os.path.join(work, 'print-stats.txt'), 'w').write(o.stdout + o.stderr)
    stats = {}
    for line in o.stdout.splitlines():
        w = line.split()
        if len(w) == 2:
            try:
                stats[w[0]] = round(float(w[1]), 2)
            except ValueError:
                pass
    if not any(stats.values()):
        raise SystemExit(f'struct: rotopt -print-stats gave no stats, see {work}/print-stats.txt')
    return {'stats': stats}
