"""The Consumables tab's sims: the BiS set with one consumable slot changed, each on rotopt -eval.

Each job is the spec's request with the list's BiS picks, race and professions, and one change from the
consumables config's "jobs" (set a consume, remove one, turn on a debuff). We sim only the jobs that a
slot's item names in its "sim" or "zone_sim" pair, plus "base" (the request as it is). Each runs at the
list's fight length and use valuation, on one core, ctx.jobs at a time (at most 8, since other sims may
share the machine). The result is {job: {"dps", "se"}}, in the list's score for a tank or healer list (bench.py).
Jobs that leave the same request (a preset that already has the consumable) run once.
"""
import copy
import json
import os
from concurrent.futures import ThreadPoolExecutor

from bispage import bench, core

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
    return bench.as_player(ctx, req)


def apply_job(req, changes):
    """A copy of the request with a job's changes: {"player.consumes.flask": "X"} sets a value (making the
    objects on the way), a null value removes the key. Paths start at the request, and "player." is the
    first player. "cast" has the rotation use something, see add_cast."""
    req = copy.deepcopy(req)
    for path, val in changes.items():
        if path == 'cast':
            add_cast(req['raid']['parties'][0]['players'][0]['rotation'], val)
            continue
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


def add_cast(rotation, cast):
    """Has the rotation cast {"spellId": ..., "condition": ...} (an APL castSpell, the condition optional). A rotation
    without autocastOtherCooldowns, like the tanks', only uses what it lists, so a consumable it doesn't list would
    sim as worth nothing. A rotation that casts it already gets the condition, and otherwise it goes after the last
    item the rotation uses, so its trinkets and potion still come first."""
    def spell(row):
        return row['action'].get('castSpell', {}).get('spellId', {})
    rows, at = rotation['priorityList'], 0
    for i, row in enumerate(rows):
        if spell(row) == cast['spellId']:
            if cast.get('condition'):
                row['action']['condition'] = copy.deepcopy(cast['condition'])
            return
        if 'itemId' in spell(row) or 'otherId' in spell(row):
            at = i + 1
    rows.insert(at, {'action': {**({'condition': copy.deepcopy(cast['condition'])} if cast.get('condition') else {}),
                                'castSpell': {'spellId': dict(cast['spellId'])}}})


def in_request(req, changes):
    """Whether the request has a job's changes already, so the item it stands for is the one the list uses."""
    return bool(changes) and apply_job(req, changes) == req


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
            ctx.spec.get('race'), ctx.spec.get('professions'), ctx.dur, ctx.use_dur, cfg.get('iters', 100000), *bench.inputs(ctx)]


def heal_run(ctx, data, req, names, iters, work):
    """A healer's jobs, each on its tank and its raid request, scored in one paired run (bench.heal_scores)."""
    raid = bench.raid_request(ctx)
    first, same, variants = {}, {}, {}
    for n in names:
        job = data['jobs'][n]
        v = apply_job(req, job), apply_job(raid, job) if raid else None
        same[n] = first.setdefault(json.dumps(v, sort_keys=True), n)
        if same[n] == n and n != 'base':
            variants[n] = v
    got = bench.heal_scores(ctx, req, variants, iters, work)
    return {n: got[same[n]] for n in names}


def run(ctx, work):
    data = slots_data(ctx)
    iters = cfg_of(ctx).get('iters', 100000)
    req = bis_request(ctx)
    names = sim_jobs(data)
    missing = [n for n in names if n not in data['jobs']]
    if missing:
        raise SystemExit(f'consumables: no job for {", ".join(missing)} in {cfg_of(ctx)["slots"]}')

    if bench.healer(ctx):
        return heal_run(ctx, data, req, names, iters, work)

    # Presets share one slots file, so a job can be what another job (often base) sims already.
    same, first = {}, {}
    for n in names:
        same[n] = first.setdefault(json.dumps(apply_job(req, data['jobs'][n]), sort_keys=True), n)

    def one(name):
        p = os.path.join(work, name + '.json')
        job = apply_job(req, data['jobs'][name])
        json.dump(job, open(p, 'w'))
        apl = os.path.join(work, name + '.apl.json')
        json.dump(job['raid']['parties'][0]['players'][0]['rotation'], open(apl, 'w'))
        r, out = core.run_rotopt(ctx, p, apl, iters, env={'GOMAXPROCS': '1'})
        open(os.path.join(work, name + '.out'), 'w').write(out)
        if not r:
            raise SystemExit(f'consumables sim {name} failed, see {p[:-5]}.out:\n{out[-400:]}')
        return name, {'dps': r[0], 'se': r[1]}

    with ThreadPoolExecutor(min(ctx.jobs, MAX_PARALLEL)) as ex:
        got = dict(ex.map(one, [n for n in names if same[n] == n]))
    return {n: got[same[n]] for n in names}
