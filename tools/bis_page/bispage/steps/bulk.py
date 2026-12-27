"""Swap sims of the user's gear for the BiS list: the upgrades the Plan tab ranks (the old g/bulk.py).

We sim the user's gear as it is, the list's BiS picks, and then the user's gear with one list entry
swapped in, for every entry of the top ranks (plan.bulk_ranks) and every entry the user owns. A ring or
trinket goes into each of its two slots in turn. The swapped piece keeps the worn enchant of its slot,
or else the list's enchant for it. Entries the user already wears are skipped.

Result: {'current': [dps, se], 'bis': [dps, se], 'rows': [{slot, idx, rank, id, name, dps, se, unsourced,
avail, owned}]}, rank counted from 0 and dps None when a sim failed.
"""
from bispage import bislist, swapsim


def owned(ctx):
    return swapsim.owned_ids(swapsim.worn(ctx), ctx.spec['plan'].get('owned') or [])


def inputs(ctx):
    cfg = ctx.spec['plan']
    return [ctx.list_path, *swapsim.inputs(ctx), sorted(owned(ctx)), cfg.get('bulk_ranks', 8)]


def bis_items(lst):
    out = []
    for c in bislist.doll_cells(lst):
        it = {'id': c['id']} if c.get('id') else {}
        if c.get('enchant'):
            it['enchant'] = c['enchant']
        out.append(it)
    return out


def swaps(lst, worn, own, max_rank):
    """[(name, items, row)] for every swap to sim."""
    out = []
    worn_ids = {x.get('id') for x in worn}
    for s, v in lst['slots'].items():
        for r, e in enumerate(v):
            if r >= max_rank and e['id'] not in own:
                continue
            if e['id'] in worn_ids:
                continue
            for i in swapsim.INDEXES.get(s, []):
                c = swapsim.padded(worn)
                it = {'id': e['id']}
                ench = c[i].get('enchant') or e.get('enchant')
                if ench:
                    it['enchant'] = ench
                if e.get('suffix'):
                    it['randomSuffix'] = e['suffix']
                c[i] = it
                row = dict(slot=s, idx=i, rank=r, id=e['id'], name=e['name'], unsourced=e.get('unsourced'),
                           avail=e.get('avail'), owned=e['id'] in own)
                out.append((f'{s}_{i}_{r}_{e["id"]}', c, row))
    return out


def run(ctx, work):
    sims = swapsim.Sims(ctx, work)
    worn = swapsim.worn(ctx)
    jobs = swaps(ctx.list, worn, owned(ctx), ctx.spec['plan'].get('bulk_ranks', 8))
    res = sims.many([('current', swapsim.padded(worn)), ('bis', bis_items(ctx.list))] + [(n, c) for n, c, _ in jobs])
    rows = []
    for n, _, row in jobs:
        d = res[n]
        rows.append(dict(row, dps=d[0] if d else None, se=d[1] if d else None))
    ctx.log(f'bulk: {len(rows)} swaps, current {res["current"]}, bis {res["bis"]}')
    return {'current': res['current'], 'bis': res['bis'], 'rows': rows}
