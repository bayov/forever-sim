"""Swap sims of the Raids tab's candidates against the user's gear (the old g/raids_sim.py).

A candidate the bulk step already simmed takes its best bulk row. Every other candidate the sim's db has
goes into the user's gear in place of its slot's worn item, keeping that slot's enchant. Trinkets are
tried in both slots and keep the better one. A ring goes in for the weaker worn ring: the ring slot
whose bulk swaps gain most. A weapon goes in the main hand with the rest of the gear as worn.

Unlike the old script, nothing is reused from an earlier run: the step's cache key (the candidates,
the bulk result, the request and the binary) decides when it reruns.

Result: {'cands': [...], 'sims': {id: [dps, se, slot index] or "worn" (already in the gear we compare with) or None}}.
"""
from bispage import raidcands, swapsim


def inputs(ctx):
    cands, _ = raidcands.candidates(ctx)
    return [*swapsim.inputs(ctx), swapsim.base(ctx), cands, ctx.step('bulk')]


def slot_indexes(slot, bulk_rows):
    """Where to try a candidate of a list slot."""
    idxs = swapsim.INDEXES[slot]
    if slot == 'trinket':
        return idxs
    if len(idxs) > 1:
        return [swapsim.weaker_index([r for r in bulk_rows if r['slot'] == slot], idxs)]
    return idxs


def from_bulk(rows):
    """{id: [dps, se, slot index]}: each item's best bulk row."""
    res = {}
    for r in rows:
        if r['dps'] is not None and (r['id'] not in res or r['dps'] > res[r['id']][0]):
            res[r['id']] = [r['dps'], r['se'], r['idx']]
    return res


def run(ctx, work):
    cands, _ = raidcands.candidates(ctx)
    bulk = ctx.step('bulk')
    res = from_bulk(bulk['rows'])
    worn = swapsim.base(ctx)
    worn_ids = {x.get('id') for x in worn}
    jobs, tried = [], {}
    for c in cands:
        iid = c['id']
        if not c['insim'] or iid in res or iid in tried:
            continue
        if iid in worn_ids:
            res[iid] = 'worn'
            continue
        tried[iid] = []
        for i in slot_indexes(c['slot'], bulk['rows']):
            items = swapsim.padded(worn)
            it = {'id': iid}
            if items[i].get('enchant'):
                it['enchant'] = items[i]['enchant']
            items[i] = it
            name = f'rd_{i}_{iid}'
            jobs.append((name, items))
            tried[iid].append((name, i))
    out = swapsim.Sims(ctx, work).many(jobs)
    for iid, names in tried.items():
        best = None
        for name, i in names:
            d = out[name]
            if d and (not best or d[0] > best[0]):
                best = [d[0], d[1], i]
        res[iid] = best
    ctx.log(f'raids_sim: {len(cands)} candidates, {len(jobs)} new sims')
    return {'cands': cands, 'sims': {str(k): v for k, v in res.items()}}
