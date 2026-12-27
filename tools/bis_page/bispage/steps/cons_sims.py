"""The Consumables tab's sims: the BiS set with one consumable slot changed, each on rotopt -eval.

Each job is the spec's request with the list's BiS picks, race and professions, and one change from the
consumables config's "jobs" (set a consume, remove one, turn on a debuff). We sim only the jobs that a
slot's item names in its "sim" or "zone_sim" pair, plus "base" (the request as it is). Each runs at the
list's fight length and use valuation, on one core, ctx.jobs at a time (at most 8, since other sims may
share the machine). The result is {job: {"dps", "se"}}.
"""
import copy
import json
import os
from concurrent.futures import ThreadPoolExecutor

from bispage import core

# The request's item slots in the sim's order (proto ItemSlot): the list has one entry for "finger" and
# "trinket", and we fill both of those slots from its picks in order.
ITEM_SLOTS = ['head', 'neck', 'shoulder', 'back', 'chest', 'wrist', 'hands', 'waist', 'legs', 'feet', 'finger',
              'finger', 'trinket', 'trinket', 'mainhand', 'offhand', 'ranged']
MAX_PARALLEL = 8


def cfg_of(ctx):
    return ctx.spec['consumables']


def slots_data(ctx):
    return json.load(open(ctx.path(cfg_of(ctx)['slots'])))


def bis_items(lst):
    """The request's equipment items from the list's picks ("bis": true) and their enchants."""
    out, taken = [], {}
    for s in ITEM_SLOTS:
        picks = [e for e in lst['slots'].get(s, []) if e.get('bis')]
        k = taken.get(s, 0)
        taken[s] = k + 1
        if k >= len(picks):
            out.append({})
            continue
        it = {'id': picks[k]['id']}
        if picks[k].get('enchant'):
            it['enchant'] = picks[k]['enchant']
        out.append(it)
    return out


def bis_request(ctx):
    """The spec's request with the list's BiS gear, race and professions."""
    req = json.load(open(ctx.path(ctx.spec['request'])))
    pl = req['raid']['parties'][0]['players'][0]
    pl['equipment']['items'] = bis_items(ctx.list)
    if ctx.spec.get('race'):
        pl['race'] = ctx.spec['race']
    for i, p in enumerate(ctx.spec.get('professions') or [], 1):
        pl[f'profession{i}'] = p
    return req


def apply_job(req, changes):
    """A copy of the request with a job's changes: {"player.consumes.flask": "X"} sets a value (making the
    objects on the way), a null value removes the key. Paths start at the request, and "player." is the
    first player."""
    req = copy.deepcopy(req)
    for path, val in changes.items():
        parts = path.split('.')
        node = req['raid']['parties'][0]['players'][0] if parts[0] == 'player' else req
        if parts[0] == 'player':
            parts = parts[1:]
        for p in parts[:-1]:
            node = node.setdefault(p, {})
        if val is None:
            node.pop(parts[-1], None)
        else:
            node[parts[-1]] = val
    return req


def sim_jobs(data):
    """The job names the slots refer to, base first."""
    names = ['base']
    for s in data['slots']:
        for it in s['items']:
            for k in ('sim', 'zone_sim'):
                for n in it.get(k) or []:
                    if n not in names:
                        names.append(n)
    return names


def inputs(ctx):
    cfg = cfg_of(ctx)
    return [ctx.list_path, ctx.path(ctx.spec['request']), ctx.path(cfg['slots']), ctx.binary('rotopt'),
            ctx.spec.get('race'), ctx.spec.get('professions'), ctx.dur, ctx.use_dur, cfg.get('iters', 100000)]


def run(ctx, work):
    data = slots_data(ctx)
    iters = cfg_of(ctx).get('iters', 100000)
    req = bis_request(ctx)
    apl = os.path.join(work, 'apl.json')
    json.dump(req['raid']['parties'][0]['players'][0]['rotation'], open(apl, 'w'))
    names = sim_jobs(data)
    missing = [n for n in names if n not in data['jobs']]
    if missing:
        raise SystemExit(f'consumables: no job for {", ".join(missing)} in {cfg_of(ctx)["slots"]}')

    def one(name):
        p = os.path.join(work, name + '.json')
        json.dump(apply_job(req, data['jobs'][name]), open(p, 'w'))
        r, out = core.run_rotopt(ctx, p, apl, iters, env={'GOMAXPROCS': '1'})
        open(os.path.join(work, name + '.out'), 'w').write(out)
        if not r:
            raise SystemExit(f'consumables sim {name} failed, see {p[:-5]}.out:\n{out[-400:]}')
        return name, {'dps': r[0], 'se': r[1]}

    with ThreadPoolExecutor(min(ctx.jobs, MAX_PARALLEL)) as ex:
        return dict(ex.map(one, names))
