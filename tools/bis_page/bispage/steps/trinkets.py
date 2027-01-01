"""The user's two best trinkets: every pair of the ranked trinkets they own, simmed in their gear.

The user swaps trinkets all the time, so the ones worn at logout say little (a riding trinket, say). The
page compares with this pair instead of the worn one (user, 2027-01-01, docs/user_rulings.md), through
swapsim.base(). Only trinkets on the list count, without those it marks out or skipped.

Result: {'pair': [id, id], 'rows': [[dps, se, [id, id]]]}, best first. With fewer than two owned ranked
trinkets there is nothing to choose, so pair holds just those.
"""
import itertools

from bispage import swapsim

ITERS = 4  # times plan.iters: pairs differ by less than an item swap


def owned_ranked(lst, own):
    """The ids of the owned trinkets, in the list's order."""
    return [e['id'] for e in lst['slots'].get('trinket') or []
            if e['id'] in own and e.get('avail') not in ('out', 'skipped')]


def own(ctx):
    return owned_ranked(ctx.list, swapsim.owned(ctx))


def inputs(ctx):
    return [*swapsim.inputs(ctx), own(ctx), ITERS]


def run(ctx, work):
    ids = own(ctx)
    if len(ids) < 3:
        return {'pair': ids, 'rows': []}
    sims = swapsim.Sims(ctx, work)
    sims.iters *= ITERS
    pairs = list(itertools.combinations(ids, 2))
    res = sims.many([(f'{a}_{b}', swapsim.with_trinkets(swapsim.worn(ctx), [a, b])) for a, b in pairs])
    rows = sorted(([*res[f'{a}_{b}'], [a, b]] for a, b in pairs if res[f'{a}_{b}']), key=lambda r: -r[0])
    if not rows:
        raise SystemExit('trinkets: every pair failed to sim')
    ctx.log(f'trinkets: {len(pairs)} pairs of {len(ids)}, best {rows[0]}, then {rows[1:3]}')
    return {'pair': rows[0][2], 'rows': rows}
