"""The Restoration shaman's rotation variants: the shipped APL (tools/healbench/req/shaman_restoration*.json, the
same as ui/restoration_shaman/apls) with the logs' habits switched in (HS3, orchestration/tankheal_logs_plan/
heal_score.md). The shaman's rotations are kept by hand, so this edits the shipped APL instead of building it; with
no knobs it returns it unchanged.

    python3 -I orchestration/tools/healers/shaman_restoration_variants.py tank|raid OUT.json [key=value ...]

The knobs (all off by default):

- ch=2,3,1: the Chain Heal ranks in this order, each at the most hurt once what it misses covers its shipped share
  of its heal (or `ch_scale`, or `chR_scale` for rank R); the logs' shamans cast rank 2 (10622) for half their
  Chain Heals.
- ch_scale=X, chR_scale=X: the Chain Heal gates, also without `ch` (the shipped order kept).
- hw_low=X: a Healing Wave (rank `hw_rank`, default 8) at the lowest of the assignment under X health, after the
  Riptides: the logs' 11% of single-target waves. lhw_low=X the same with Lesser Healing Wave 6.
- rt_mh_low=X: the Riptide at the most hurt only once they are under X health (the logs' 16.5 Riptides a kill
  against the sim's 25.8); rt_mh=0 drops it (the tank healer keeps its Riptide on the tank).
"""
import copy, json, sys

HW = {10: 25357, 9: 10396, 8: 10395, 7: 8005, 6: 959}
LHW = {6: 10468, 5: 10467, 4: 10466}
CH = {3: 10623, 2: 10622, 1: 1064}
RIPTIDE = 1239243
REQ = {'tank': 'tools/healbench/req/shaman_restoration.json', 'raid': 'tools/healbench/req/shaman_restoration_raid.json'}
MOST = {'type': 'MostHurt'}
LOW = {'type': 'LowestHealth'}


def const(v):
    return {'const': {'val': str(v)}}


def spell_of(item):
    return item['action'].get('castSpell', {}).get('spellId', {}).get('spellId')


def target_of(item):
    return item['action'].get('castSpell', {}).get('target', {}).get('type')


def ch_line(rank, scale, note):
    e = {'spellExpectedHealing': {'spellId': {'spellId': CH[rank]}, 'targetUnit': MOST}}
    if scale != 1:
        e = {'math': {'op': 'OpMul', 'lhs': e, 'rhs': const(scale)}}
    item = {'action': {'castSpell': {'spellId': {'spellId': CH[rank]}, 'target': MOST},
                       'condition': {'cmp': {'op': 'OpGe', 'lhs': {'healthMissing': {'sourceUnit': MOST}}, 'rhs': e}}}}
    if note:
        item['notes'] = note
    return item


def gate_of(item):
    # The share of its heal a shipped Chain Heal line waits for: missing >= expected (x scale).
    rhs = item['action'].get('condition', {}).get('cmp', {}).get('rhs', {})
    if 'math' in rhs:
        return float(rhs['math']['rhs']['const']['val'])
    return 1.0


def below(unit, x):
    return {'cmp': {'op': 'OpLt', 'lhs': {'currentHealthPercent': {'sourceUnit': unit}}, 'rhs': const(x)}}


def rotation(role, knobs):
    req = json.load(open(REQ[role]))
    rot = copy.deepcopy(req['raid']['parties'][0]['players'][0]['rotation'])
    return apply(rot, knobs)


def apply(rot, knobs):
    pl = rot['priorityList']
    ch_ids = set(CH.values())
    if 'ch' in knobs or any(key == 'ch_scale' or (key.startswith('ch') and key.endswith('_scale')) for key in knobs):
        at = next(i for i, it in enumerate(pl) if spell_of(it) in ch_ids)
        old = [it for it in pl if spell_of(it) in ch_ids]
        ranks = [int(r) for r in knobs['ch'].split(',')] if 'ch' in knobs else \
            [next(r for r, s in CH.items() if s == spell_of(it)) for it in old]
        # Each rank keeps its shipped gate unless ch_scale or chR_scale says otherwise.
        shipped = {next(r for r, s in CH.items() if s == spell_of(it)): gate_of(it) for it in old}
        scales = [float(knobs.get('ch%d_scale' % r, knobs.get('ch_scale', shipped.get(r, 1)))) for r in ranks]
        note = 'Chain Heal ranks %s at the most hurt, each once what they miss covers %s of its heal.' % (
            ', '.join(map(str, ranks)), ', '.join('%.0f%%' % (100 * x) for x in scales))
        new = [ch_line(r, x, note if i == 0 else None) for i, (r, x) in enumerate(zip(ranks, scales))]
        pl[:] = [it for it in pl if spell_of(it) not in ch_ids]
        pl[at:at] = new
    if 'rt_mh' in knobs and knobs['rt_mh'] == '0':
        pl[:] = [it for it in pl if not (spell_of(it) == RIPTIDE and target_of(it) == 'MostHurt')]
    elif 'rt_mh_low' in knobs:
        x = float(knobs['rt_mh_low'])
        for it in pl:
            if spell_of(it) == RIPTIDE and target_of(it) == 'MostHurt':
                it['action']['condition'] = {'and': {'vals': [it['action']['condition'], below(MOST, x)]}}
                it['notes'] = f'Riptide at the most hurt when they have none and are under {x:.0%} health.'
    for key, ids, name in (('hw_low', HW, 'Healing Wave'), ('lhw_low', LHW, 'Lesser Healing Wave')):
        if key not in knobs:
            continue
        x = float(knobs[key])
        rank = int(knobs.get('hw_rank', 8)) if key == 'hw_low' else int(knobs.get('lhw_rank', 6))
        item = {'action': {'castSpell': {'spellId': {'spellId': ids[rank]}, 'target': LOW}, 'condition': below(LOW, x)},
                'notes': f'{name} rank {rank} at the lowest of my assignment under {x:.0%} health.'}
        last_rt = max((i for i, it in enumerate(pl) if spell_of(it) == RIPTIDE), default=None)
        at = last_rt + 1 if last_rt is not None else next(i for i, it in enumerate(pl) if spell_of(it) in ch_ids)
        pl.insert(at, item)
    return rot


if __name__ == '__main__':
    role, out = sys.argv[1], sys.argv[2]
    knobs = dict(a.split('=', 1) for a in sys.argv[3:])
    json.dump(rotation(role, knobs), open(out, 'w'), indent=2)
