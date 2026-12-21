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

The re-tune's knobs (HS7, 2026-12-21):

- tank=mh|low: the tank healer's lines at the first tank (Tank 0) aim at the most hurt (mh) or the lowest (low) of
  its assignment instead, both tanks in the bench's tank role, where the tanks trade the boss; a Riptide line left
  the same as the one after it is dropped.
- lhw_mana=X: the tank healer's Lesser Healing Wave line's mana floor (shipped 0.5; 0 casts it at any mana, off drops it);
  lhw_gate=X also waits until its target misses X of its heal.
- hw_gate=X: the tank healer's Healing Wave lines' share of the heal the target must miss (shipped 0.6);
  hw_ranks=9,8,6 those lines' ranks, in order; rhw_ranks=9,8 the raid healer's.
- mt=X: Mana Tide Totem at X mana (shipped 0.35); ns=X: Nature's Swiftness when its unit is under X health;
  fast=X: the fast heal's (Lesser Healing Wave 6 at the lowest) health line (shipped 0.35); ws=X: Water Shield only
  below X mana (1 always).
- ch_before_hw=1: the tank healer's Chain Heal lines before its Healing Wave lines (Chain Heal at a tank under the
  healer's Riptide heals it 50% more and jumps to the other).
- mh_enchant=ID: the main hand's enchant (Insight is 1248757), a player knob (`player`).

The racial lines (R-RACIAL, racials.py): racials=auto|window|off, or berserking= and bloodfury= one at a time, replace
the shipped lines of the racial cooldowns (Troll Berserking, Orc Blood Fury) right after the autocast; `window` casts
them when the most hurt misses a Healing Wave 9 (tank) or a Chain Heal 3 (raid). stoneform=X: the Dwarf's Stoneform
under X own health (0 none), right after the fast heal.
"""
import copy, json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import racials  # noqa: E402

HW = {9: 10396, 8: 10395, 7: 8005, 6: 959, 5: 913}  # rank 10 (25357) is an Ahn'Qiraj book's, out under Forever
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


def player(p, knobs):
    """The knobs that change the player rather than the rotation; the rest are returned."""
    rest = dict(knobs)
    if 'mh_enchant' in rest:
        p['equipment']['items'][14]['enchant'] = int(rest.pop('mh_enchant'))
    return rest


def walk(node, fn):
    """Calls fn on every dict in an APL node, depth first."""
    if isinstance(node, dict):
        fn(node)
        for v in node.values():
            walk(v, fn)
    elif isinstance(node, list):
        for v in node:
            walk(v, fn)


def cond_and(item, extra):
    c = item['action'].get('condition')
    item['action']['condition'] = {'and': {'vals': [c, extra]}} if c else extra


def mana_line(item):
    """The const of a line's `currentManaPercent` comparison, or None."""
    found = []
    walk(item['action'].get('condition', {}),
         lambda d: found.append(d) if 'cmp' in d and 'currentManaPercent' in d['cmp'].get('lhs', {}) else None)
    return found[0]['cmp']['rhs']['const'] if found else None


def health_line(item):
    found = []
    walk(item['action'].get('condition', {}),
         lambda d: found.append(d) if 'cmp' in d and 'currentHealthPercent' in d['cmp'].get('lhs', {}) else None)
    return found[0]['cmp']['rhs']['const'] if found else None


def scale_of(item, x):
    """Sets the share of the heal a missing-health gate waits for (adds the multiply if the gate has none)."""
    cmp = item['action']['condition']['cmp']
    if 'math' in cmp['rhs']:
        cmp['rhs']['math']['rhs'] = const(x)
    else:
        cmp['rhs'] = {'math': {'op': 'OpMul', 'lhs': cmp['rhs'], 'rhs': const(x)}}


def retune(pl, knobs):
    """The HS7 knobs (see the module's text)."""
    if 'tank' in knobs:
        to = {'mh': 'MostHurt', 'low': 'LowestHealth'}[knobs['tank']]

        def fix(d):
            if d.get('type') == 'Tank':
                d.clear()
                d['type'] = to
        for it in pl:
            walk(it['action'], fix)
            if 'notes' in it:
                it['notes'] = it['notes'].replace('the tank', 'the most hurt tank' if to == 'MostHurt' else 'the lowest tank')
        seen, keep = set(), []
        for it in pl:
            key = json.dumps(it['action'], sort_keys=True)
            if spell_of(it) == RIPTIDE and key in seen:
                continue
            seen.add(key)
            keep.append(it)
        pl[:] = keep
    lhw = [it for it in pl if spell_of(it) == LHW[6] and 'currentManaPercent' in json.dumps(it['action'].get('condition', {}))]
    if knobs.get('lhw_mana') == 'off':
        pl[:] = [it for it in pl if not any(it is x for x in lhw)]
        lhw = []
    elif 'lhw_mana' in knobs:
        for it in lhw:
            if float(knobs['lhw_mana']) <= 0:
                it['action'].pop('condition')
            else:
                mana_line(it)['val'] = knobs['lhw_mana']
    if 'lhw_gate' in knobs:
        for it in lhw:
            t = it['action']['castSpell']['target']
            cond_and(it, {'cmp': {'op': 'OpGe', 'lhs': {'healthMissing': {'sourceUnit': dict(t)}}, 'rhs': {'math': {
                'op': 'OpMul', 'lhs': {'spellExpectedHealing': {'spellId': {'spellId': LHW[6]}, 'targetUnit': dict(t)}},
                'rhs': const(knobs['lhw_gate'])}}}})
    hw_ids = set(HW.values())
    gated_hw = [i for i, it in enumerate(pl) if spell_of(it) in hw_ids and 'healthMissing' in json.dumps(it['action'].get('condition', {}))]
    if 'hw_gate' in knobs:
        for i in gated_hw:
            scale_of(pl[i], float(knobs['hw_gate']))
    for key in ('hw_ranks', 'rhw_ranks'):
        if key in knobs and gated_hw:
            tmpl = pl[gated_hw[0]]
            new = []
            for n, r in enumerate(int(x) for x in knobs[key].split(',')):
                it = json.loads(json.dumps(tmpl).replace('"spellId": %d' % spell_of(tmpl), '"spellId": %d' % HW[r]))
                it['notes'] = 'Healing Wave rank %d%s' % (r, tmpl['notes'][tmpl['notes'].find(' at'):] if n == 0 else '.')
                new.append(it)
            pl[gated_hw[0]:gated_hw[-1] + 1] = new
            gated_hw = list(range(gated_hw[0], gated_hw[0] + len(new)))
    if 'ch_before_hw' in knobs and gated_hw:
        ch = [it for it in pl if spell_of(it) in CH.values()]
        rest = [it for it in pl if spell_of(it) not in CH.values()]
        at = rest.index(pl[gated_hw[0]])
        pl[:] = rest[:at] + ch + rest[at:]
    for key, sid in (('mt', 1325256), ('ws', 408510)):
        if key not in knobs:
            continue
        for it in pl:
            if spell_of(it) != sid:
                continue
            c = mana_line(it)
            if c is not None and float(knobs[key]) >= 1 and 'and' in it['action']['condition']:
                vals = it['action']['condition']['and']['vals']
                it['action']['condition'] = vals[0]
            elif c is not None:
                c['val'] = knobs[key]
            elif float(knobs[key]) < 1:
                cond_and(it, {'cmp': {'op': 'OpLt', 'lhs': {'currentManaPercent': {}}, 'rhs': const(knobs[key])}})
    for key, test in (('ns', lambda it: spell_of(it) == 16188),
                      ('fast', lambda it: spell_of(it) == LHW[6] and target_of(it) == 'LowestHealth')):
        if key in knobs:
            for it in pl:
                if test(it) and health_line(it) is not None:
                    health_line(it)['val'] = knobs[key]


def rotation(role, knobs):
    req = json.load(open(REQ[role]))
    rot = copy.deepcopy(req['raid']['parties'][0]['players'][0]['rotation'])
    return apply(rot, knobs)


RACIAL_IDS = {racials.COOLDOWNS[n][0]['spellId'] for n in racials.CLASS_COOLDOWNS['shaman']} | {racials.STONEFORM['spellId']}


def racial_lines(pl, knobs):
    """racials / berserking / bloodfury: the racial cooldowns' lines anew, right after the autocast. The role is the
    APL's: the raid healer's has a Nature's Swiftness line before its fast heal."""
    if not any(key in knobs for key in ('racials', 'stoneform') + tuple(racials.CLASS_COOLDOWNS['shaman'])):
        return
    shipped = [it for it in pl if spell_of(it) in RACIAL_IDS]
    pl[:] = [it for it in pl if spell_of(it) not in RACIAL_IDS]
    raid = spell_of(pl[1]) == 16188
    big = CH[3] if raid else HW[9]
    window = {'cmp': {'op': 'OpGe', 'lhs': {'healthMissing': {'sourceUnit': MOST}},
                      'rhs': {'spellExpectedHealing': {'spellId': {'spellId': big}, 'targetUnit': MOST}}}}
    # A knob left out keeps its shipped line: the cooldowns' mode as shipped, Stoneform's gate as shipped.
    shipped_cds = {s for s in RACIAL_IDS if s != racials.STONEFORM['spellId'] and any(spell_of(it) == s for it in shipped)}
    shipped_sf = [it for it in shipped if spell_of(it) == racials.STONEFORM['spellId']]
    at = next(i for i, it in enumerate(pl) if 'autocastOtherCooldowns' in it['action']) + 1
    if any(key in knobs for key in ('racials',) + tuple(racials.CLASS_COOLDOWNS['shaman'])):
        pl[at:at] = racials.cooldown_lines('shaman', knobs, window, 'the most hurt misses a Chain Heal rank 3' if raid else
                                           'the most hurt of my assignment misses a Healing Wave rank 9', 'auto')
        auto = all(racials.mode(knobs, n, 'auto') == 'auto' for n in racials.CLASS_COOLDOWNS['shaman'])
        note = pl[at - 1].get('notes', '')
        pl[at - 1]['notes'] = note.replace('Trinkets, ', 'Racials, trinkets, ', 1) if auto and not note.startswith('Racials') else \
            (note.replace('Racials, trinkets, ', 'Trinkets, ', 1) if not auto else note)
    else:
        pl[at:at] = [it for it in shipped if spell_of(it) in shipped_cds]
    fast = next(i for i, it in enumerate(pl) if spell_of(it) == LHW[6] and target_of(it) == 'LowestHealth') + 1
    pl[fast:fast] = racials.stoneform(knobs, 0.0) if 'stoneform' in knobs else shipped_sf


def apply(rot, knobs):
    pl = rot['priorityList']
    racial_lines(pl, knobs)
    retune(pl, knobs)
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
