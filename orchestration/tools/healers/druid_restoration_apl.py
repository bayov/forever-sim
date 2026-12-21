"""The Restoration druid's healer rotations, with knobs, as APL JSON.

    python3 genapl.py tank|raid OUT.json [key=value ...]
"""
import json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import racials  # noqa: E402

# Forever's top ranks: Healing Touch 11 and Rejuvenation 11 are the Ahn'Qiraj books, out under Forever (HR2).
HT = {10: 9889, 9: 9888, 8: 9758, 7: 8903, 6: 6778, 5: 5189, 4: 5188}
RG = {9: 9858, 8: 9857, 7: 9856, 6: 9750, 5: 8941, 4: 8940}
RJ = {10: 9841, 9: 9840, 8: 9839, 7: 8910, 6: 3627, 5: 2091}
TRANQ = 9863
WG = {3: 1238215, 2: 1238214, 1: 408120}
SWIFTMEND, NS, INNERVATE = 18562, 17116, 29166
READ_LEYLINE = 1259705  # the High Order Skyborne's racial
RACIALS = 'cd'  # the racial cooldowns' mode (racials.py): Elune's Light on cooldown (R-RACIAL, docs/healing_druid.md)


def unit(t):
    if t == 'Tank':
        return {'type': 'Tank', 'index': 0}
    return {'type': t}


def cast(spell, target=None):
    c = {'spellId': {'spellId': spell}}
    if target:
        c['target'] = unit(target)
    return {'castSpell': c}


def const(v):
    return {'const': {'val': str(v)}}


def cmp(op, lhs, rhs):
    return {'cmp': {'op': op, 'lhs': lhs, 'rhs': rhs}}


def AND(*vals):
    vals = [v for v in vals if v]
    return vals[0] if len(vals) == 1 else {'and': {'vals': vals}}


def NOT(v):
    return {'not': {'val': v}}


def missing(t):
    return {'healthMissing': {'sourceUnit': unit(t)}}


def hp(t):
    return {'currentHealthPercent': {'sourceUnit': unit(t)}}


def expected(spell, t, scale=1.0):
    e = {'spellExpectedHealing': {'spellId': {'spellId': spell}, 'targetUnit': unit(t)}}
    if scale != 1.0:
        e = {'math': {'op': 'OpMul', 'lhs': e, 'rhs': const(scale)}}
    return e


def hot_active(spell, t):
    return {'dotIsActive': {'spellId': {'spellId': spell}, 'targetUnit': unit(t)}}


def hot_remaining(spell, t):
    return {'dotRemainingTime': {'spellId': {'spellId': spell}, 'targetUnit': unit(t)}}


def mana():
    return {'currentManaPercent': {}}


def pct(v):
    return f'{round(100 * float(v))}%'


def line(action, cond=None, notes=''):
    a = {'action': dict(action)}
    if cond:
        a['action']['condition'] = cond
    if notes:
        a['notes'] = notes
    return a


def bound(spell, t, scale, notes):
    return line(cast(spell, t), cmp('OpGe', missing(t), expected(spell, t, scale)), notes)


def build(role, k):
    ns_on = k.get('ns_on', 'auto')
    if k.get('ns', '0') != '0':  # the older knob: an instant Healing Touch 10 under `ns`
        ns_on, k['ns_at'] = 'ht', k['ns']
    # The racial cooldowns have lines of their own unless their mode is the autocast (racials.py).
    lead = 'Racials, trinkets, ' if racials.mode(k, 'elune', RACIALS) == 'auto' else 'Trinkets, '
    if ns_on == 'auto':
        pl = [line({'autocastOtherCooldowns': {}}, notes=f'{lead}potions, Demonic Rune and Nature\'s Swiftness.')]
    else:
        pl = [line({'autocastOtherCooldowns': {}}, notes=f'{lead}potions and Demonic Rune (Nature\'s Swiftness has its own line).')]
    who = 'Tank' if role == 'tank' else 'MostHurt'
    big = HT[10] if role == 'tank' else RG[9]
    pl += racials.cooldown_lines('druid', k, cmp('OpGe', missing(who), expected(big, who)),
                                 'a Healing Touch is due' if role == 'tank' else 'the most hurt misses a Regrowth', RACIALS)
    pl.append(line(cast(INNERVATE), cmp('OpLe', mana(), const(k['innervate'])),
                   f'Innervate on ourselves at {int(100 * float(k["innervate"]))}% mana.'))
    if k.get('leyline', '0') != '0':
        # Read Leyline can't go up under Innervate, and an Innervate ends it (racials_forever.go), so it
        # waits for Innervate to be on cooldown.
        pl.append(line(cast(READ_LEYLINE), AND(cmp('OpLe', mana(), const(k['leyline'])),
                                               NOT({'spellIsReady': {'spellId': {'spellId': INNERVATE}}})),
                       f'Read Leyline at {int(100 * float(k["leyline"]))}% mana while Innervate is on cooldown (High Order Skyborne).'))
    # Emergency: someone in the assignment low.
    low = float(k['low'])
    if ns_on != 'auto':
        # Nature's Swiftness when someone is under `ns_at` (default the emergency line), spent on the heal
        # `ns_on` names: rg the emergency Regrowth, ht Healing Touch 10, wg Wild Growth on their party.
        ns_at = float(k.get('ns_at', low))
        ns_spell, ns_name = {'rg': (RG[9], 'Regrowth'), 'ht': (HT[10], 'Healing Touch rank 10'),
                             'wg': (WG[3], 'Wild Growth')}[ns_on]
        pl.append(line(cast(NS), cmp('OpLt', hp('LowestHealth'), const(ns_at)),
                       f'Nature\'s Swiftness when someone in my assignment is under {int(100 * ns_at)}% health...'))
        pl.append(line(cast(ns_spell, 'LowestHealth'), {'auraIsActive': {'auraId': {'spellId': NS}}},
                       f'...and an instant {ns_name} at them.'))
    if k.get('swiftmend_low', '1') == '1':
        pl.append(line(cast(SWIFTMEND, 'LowestHealth'), cmp('OpLt', hp('LowestHealth'), const(low)),
                       f'Swiftmend whoever in my assignment is under {int(100 * low)}% health and has my HoT.'))
    # rg_low: the Regrowth line's own threshold (the raid healer's 95%, re-tuned on the Hyjal bosses,
    # docs/healing_sim.md, 2026-12-14); Swiftmend and Nature's Swiftness keep `low`.
    rg_low = float(k.get('rg_low', low))
    fast = line(cast(RG[9], 'LowestHealth'), cmp('OpLt', hp('LowestHealth'), const(k.get('rg_low', k['low']))),
                f'Regrowth at whoever is under {int(round(100 * rg_low))}%: the fast heal.')
    if role == 'raid':
        return raid(pl, fast, k)
    pl.append(fast)
    if role == 'tank':
        if k.get('tranq', '0') != '0':
            pass
        if k.get('tank_wg', '0') != '0':
            # tank_wg=RANK (a logs' habit, HS3: Wild Growth is 15% of the logs' druid healing): Wild Growth at the
            # most hurt of the assignment once what it misses covers `wg_scale` of the HoT.
            wg = WG[int(k['tank_wg'])]
            pl.append(line(cast(wg, 'MostHurt'), cmp('OpGe', missing('MostHurt'), expected(wg, 'MostHurt', float(k.get('wg_scale', '1')))),
                           'Wild Growth at the most hurt of my assignment: a HoT on its whole party.'))
        rj = RJ[int(k['rejuv'])]
        pl.append(line(cast(rj, 'Tank'), NOT(hot_active(rj, 'Tank')), 'Rejuvenation on the tank whenever it\'s off.'))
        if k.get('regrowth_hot', '1') == '1':
            rg = RG[int(k['regrowth'])]
            pl.append(line(cast(rg, 'Tank'), AND(NOT(hot_active(rg, 'Tank')), cmp('OpGe', missing('Tank'), expected(rg, 'Tank', float(k['rg_scale'])))),
                           'Regrowth on the tank when its HoT is off and what it misses covers the heal.'))
        if k.get('swiftmend', '1') == '1':
            pl.append(line(cast(SWIFTMEND, 'Tank'), cmp('OpGe', missing('Tank'), expected(SWIFTMEND, 'Tank', float(k['sm_scale']))),
                           'Swiftmend at the tank when what it misses covers it.'))
        for r in [int(x) for x in k['ht'].split(',')]:
            pl.append(bound(HT[r], 'Tank', float(k['ht_scale']), f'Healing Touch rank {r} at the tank, the biggest that what it misses covers ({pct(k["ht_scale"])} of the heal).'))
        if k.get('filler', '1') == '1':
            # The tank topped: HoTs on the most hurt of the rest.
            pl.append(line(cast(rj, 'MostHurt'), AND(NOT(hot_active(rj, 'MostHurt')), cmp('OpGe', missing('MostHurt'), expected(rj, 'MostHurt'))),
                           'Rejuvenation at the most hurt of the rest when it fits.'))
    return {'type': 'TypeAPL', 'priorityList': pl}


def raid(pl, fast, k):
    # The raid healer's lines, in order: the Regrowth at whoever is under `rg_low`, Wild Growth, Tranquility,
    # Rejuvenation, Swiftmend, the Regrowth and Healing Touch ranks. wg_first=1 and rj_first=1 (the logs' habits,
    # HS3: Rejuvenation is half of the logs' druid healing and Wild Growth 15%, where Regrowth is 92% of the
    # sim's) put Wild Growth and Rejuvenation ahead of that first Regrowth.
    wgl, rjl = [], []
    if 'wg' in k and k['wg'] != '0':
        wg = WG[int(k['wg'])]
        wgl.append(line(cast(wg, 'MostHurt'), cmp('OpGe', missing('MostHurt'), expected(wg, 'MostHurt', float(k['wg_scale']))),
                        'Wild Growth at the most hurt: a HoT on its whole party.'))
    tranq = []
    if k.get('tranq', '0') != '0':
        tranq.append(line(cast(TRANQ), cmp('OpLt', hp('LowestHealth'), const(k['tranq'])),
                          'Tranquility when the party is low.'))
    rj = RJ[int(k['rejuv'])]
    rj2 = RJ[int(k['rejuv2'])] if k.get('rejuv2') else None
    none_up = AND(NOT(hot_active(rj, 'MostHurt')), NOT(hot_active(rj2, 'MostHurt')) if rj2 else None)
    rjl.append(line(cast(rj, 'MostHurt'), AND(none_up, cmp('OpGe', missing('MostHurt'), expected(rj, 'MostHurt', float(k['rj_scale'])))),
                    f'Rejuvenation rank {k["rejuv"]} at the most hurt when it has none and misses {pct(k["rj_scale"])} of the HoT.'))
    if rj2:
        rjl.append(line(cast(rj2, 'MostHurt'), AND(none_up, cmp('OpGe', missing('MostHurt'), expected(rj2, 'MostHurt', float(k['rj_scale'])))),
                        f'Rejuvenation rank {k["rejuv2"]} for a smaller hole.'))
    wg_first, rj_first = k.get('wg_first', '0') == '1', k.get('rj_first', '0') == '1'
    pl += (wgl if wg_first else []) + (rjl if rj_first else []) + [fast]
    pl += ([] if wg_first else wgl) + tranq + ([] if rj_first else rjl)
    if k.get('swiftmend', '1') == '1':
        pl.append(line(cast(SWIFTMEND, 'MostHurt'), cmp('OpGe', missing('MostHurt'), expected(SWIFTMEND, 'MostHurt', float(k['sm_scale']))),
                       'Swiftmend at the most hurt when what it misses covers it.'))
    for r in [int(x) for x in k['rg'].split(',') if x]:
        rg = RG[r]
        pl.append(line(cast(rg, 'MostHurt'), AND(NOT(hot_active(rg, 'MostHurt')), cmp('OpGe', missing('MostHurt'), expected(rg, 'MostHurt', float(k['rg_scale'])))),
                       f'Regrowth rank {r} at the most hurt.'))
    for r in [int(x) for x in k['ht'].split(',') if x]:
        pl.append(bound(HT[r], 'MostHurt', float(k['ht_scale']), f'Healing Touch rank {r} at the most hurt when what it misses covers {pct(k["ht_scale"])} of the heal.'))
    return {'type': 'TypeAPL', 'priorityList': pl}


DEFAULTS = {
    'tank': dict(innervate='0.35', low='0.35', rejuv='10', regrowth='9', rg_scale='1', sm_scale='1', ht='10,9,8', ht_scale='1'),
    'raid': dict(innervate='0.35', low='0.35', rejuv='10', rj_scale='1', sm_scale='1', rg='9', rg_scale='1', ht='10,9', ht_scale='1', wg='3', wg_scale='1'),
}

if __name__ == '__main__':
    role, out = sys.argv[1], sys.argv[2]
    k = dict(DEFAULTS[role])
    for a in sys.argv[3:]:
        key, val = a.split('=', 1)
        k[key] = val
    json.dump(build(role, k), open(out, 'w'), indent=1)
