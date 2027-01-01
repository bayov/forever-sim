"""Single-swap sims of the user's own gear, shared by the Plan and Raids tabs (steps bulk and raids_sim).

Each sim is the user's gear (base(): the spec's "player" export with their two best trinkets) with one slot changed, in the spec's Level 60
request with the user's race and professions. It runs rotopt -eval at the list's fight length, with uses
valued the list's way (core.run_rotopt), so a row's DPS is comparable with the list's own numbers.

The pure helpers (owned_ids, group_gain, weaker_index, gain_of) take plain values so tests can call them
without a build context.
"""
import json
import os
from concurrent.futures import ThreadPoolExecutor

from bispage import bislist, core

EQUIP_SLOTS = bislist.EQUIP_SLOTS
# The list slot's indexes in a request's equipment.items: both rings and both trinkets have two.
INDEXES = {}
for _i, _c in enumerate(EQUIP_SLOTS):
    INDEXES.setdefault(bislist.list_slot(_c), []).append(_i)

# For the status tooltips of the tabs that show gains over the user's gear.
TRINKET_NOTE = 'For trinkets, your gear has the two best you own, worn or not.'


# ---------------------------------------------------------------- pure helpers
def owned_ids(worn_items, extra=()):
    """What the user has: the worn gear of the export plus the config's bag and bank items."""
    return {x['id'] for x in worn_items if x.get('id')} | {int(i) for i in extra}


def padded(items):
    """A copy of the worn items with one entry per equipment slot."""
    out = [dict(x) for x in items]
    return out + [{} for _ in range(len(EQUIP_SLOTS) - len(out))]


def with_trinkets(items, pair):
    """The gear with these trinkets on. One that is worn already keeps its slot, and a slot the pair doesn't
    fill keeps its worn trinket."""
    out, idxs = padded(items), INDEXES['trinket']
    new = [t for t in pair if t not in {out[i].get('id') for i in idxs}]
    for i in idxs:
        if new and out[i].get('id') not in pair:
            out[i] = {'id': new.pop(0)}
    return out


def group_gain(pieces):
    """What a group of pieces adds: the best piece of each slot (two for rings and trinkets), since we
    wear only one belt. Each piece is a dict with 'slot', 'id' and 'gain'."""
    by = {}
    for p in pieces:
        d = by.setdefault(p['slot'], {})
        d[p['id']] = max(p['gain'], d.get(p['id'], p['gain']))
    return sum(sum(sorted(v.values(), reverse=True)[:bislist.slot_count(s)]) for s, v in by.items())


def weaker_index(rows, idxs):
    """Of a two-slot list slot's indexes (rings), the one whose swaps gain most in the bulk rows: the
    weaker worn item. rows are bulk rows ({'idx', 'dps'}). The first index when no row decides."""
    best = {i: [] for i in idxs}
    for r in rows:
        if r['idx'] in best and r.get('dps') is not None:
            best[r['idx']].append(r['dps'])
    scored = [(sum(v) / len(v), i) for i, v in best.items() if v]
    return max(scored)[1] if scored else idxs[0]


def gain_of(dps, base):
    return None if dps is None else dps - base


# ---------------------------------------------------------------- sims
def character(ctx):
    """The user's character for the request: the plan config's, or else the spec's race and professions."""
    c = ctx.spec['plan'].get('character') or {}
    return {'race': c.get('race') or ctx.spec.get('race'),
            'professions': c.get('professions') or ctx.spec.get('professions') or []}


def player(ctx):
    return json.load(open(ctx.path(ctx.spec['player'])))


def worn(ctx):
    """The gear the export has on."""
    return player(ctx)['player']['equipment']['items']


def owned(ctx):
    return owned_ids(worn(ctx), ctx.spec['plan'].get('owned') or [])


def base(ctx):
    """The gear every gain is over: the worn gear, with the user's two best trinkets (step trinkets) instead
    of the worn ones (user, 2027-01-01)."""
    return with_trinkets(worn(ctx), ctx.step('trinkets')['pair'])


def inputs(ctx):
    """What every swap sim depends on (for a step's cache key)."""
    cfg = ctx.spec['plan']
    return [ctx.path(ctx.spec['request']), ctx.path(ctx.spec['player']), ctx.binary('rotopt'), character(ctx),
            cfg.get('iters', 15000), ctx.dur, ctx.use_dur]


class Sims:
    """Writes one request per swap into a work folder and runs them ctx.jobs at a time."""

    def __init__(self, ctx, work):
        self.ctx, self.work = ctx, work
        self.req = json.load(open(ctx.path(ctx.spec['request'])))
        pl = self.req['raid']['parties'][0]['players'][0]
        ch = character(ctx)
        if ch['race']:
            pl['race'] = ch['race']
        for i, p in enumerate(ch['professions'], 1):
            pl[f'profession{i}'] = p
        self.apl = os.path.join(work, 'apl.json')
        json.dump(pl['rotation'], open(self.apl, 'w'))
        self.iters = ctx.spec['plan'].get('iters', 15000)

    def write(self, name, items):
        r = json.loads(json.dumps(self.req))
        r['raid']['parties'][0]['players'][0]['equipment']['items'] = items
        p = os.path.join(self.work, name + '.json')
        json.dump(r, open(p, 'w'))
        return p

    def one(self, name, items):
        """[dps, stderr of the mean] of one gear set, or None (the output stays in <name>.out)."""
        res, out = core.run_rotopt(self.ctx, self.write(name, items), self.apl, self.iters)
        open(os.path.join(self.work, name + '.out'), 'w').write(out)
        if not res:
            self.ctx.log(f'sim {name} failed: {out[-300:]}')
        return list(res) if res else None

    def many(self, jobs):
        """jobs: [(name, items)]. Returns {name: [dps, se] or None}."""
        with ThreadPoolExecutor(max_workers=self.ctx.jobs) as ex:
            res = list(ex.map(lambda j: self.one(*j), jobs))
        return {j[0]: r for j, r in zip(jobs, res)}
