"""The Holy paladin's healbench requests and UI rotations (docs/healing_paladin.md).

    python3 -I orchestration/tools/healers/paladin_holy_requests.py            # writes the presets
    python3 -I orchestration/tools/healers/paladin_holy_requests.py --out DIR --role tank --set key=value ...

The presets: tools/healbench/req/paladin_holy.json (tank healer) and paladin_holy_raid.json (raid
healer), ui/holy_paladin/apls/tank_healer.apl.json and raid_healer.apl.json. The requests keep the committed presets'
equipment (the Phase 0 gear); the synthetic set (ui/holy_paladin/gear_sets/level60_phase1_synthetic.gear.json)
is only the fallback when a preset file is missing. Each request is the
Restoration shaman's (tools/healbench/req/shaman_restoration*.json: the same raid buffs, debuffs,
consumables and encounter) with the paladin, its synthetic set and its rotation. --out writes one request
with the knobs below changed, for tuning on tools/healbench.
Run from the repo root.
"""
import argparse, copy, json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import racials  # noqa: E402

TANK = {'type': 'Tank', 'index': 0}
MOST = {'type': 'MostHurt'}
LOW = {'type': 'LowestHealth'}
SELF = {'type': 'Self'}

# Holy Light 9 (25292) is an Ahn'Qiraj book rank no Forever paladin knows (core.aqBookRanks): rank 8 is the top.
HL = {8: 10329, 7: 10328, 6: 3472, 5: 1042}
FOL = {6: 19943, 5: 19942, 4: 19941, 3: 19940}
HOLY_SHOCK = 20930
DIVINE_FAVOR = 20216
OATH = 1328548
VIGIL, VIGIL_MARK = 1311595, 1311597
LAY_ON_HANDS = 10310

# The knobs, the presets' values (tuned on tools/healbench, docs/healing_paladin.md).
DEFAULTS = {
    'talents': '53320015002101251-5-052330002',
    'race': 'RaceHuman',
    'libram': 279248,      # Libram of Infusion; 272436 Libram of Economy
    'mh_enchant': 2568,    # the main hand's enchant: 2568 Mighty Intellect, 1248757 Insight (the sim knows it by spell ID; the client enchant 8216 is ignored)
    'hl': '8',             # the Holy Light ranks bound, biggest first
    'fol': '6',            # the Flash of Light ranks bound
    'emergency': 0.35,     # Flash of Light (or Holy Shock) at the lowest health under this
    'shock_emergency': 0.5,  # Holy Shock at the lowest health under this (0 never)
    'shock_tank': 0,       # Holy Shock at the tank when it misses its heal (1) or never (0)
    'oath': 1,             # keep Oath of Light on the tank
    'oath_raid': '',       # the raid healer's Oath: '' none, 'self' on ourselves before the pull
    'favor': 1,            # Divine Favor before a Holy Light that what's missing covers
    'favor_low': 0.0,      # Divine Favor once the lowest health is under this (0 never), for the heal that follows
    'vigil': 0,            # Light's Vigil on ourselves and Holy Shock at it, for our party
    'vigil_missing': 1500,  # cast the Vigil once the most hurt misses this much
    'loh': 0.1,            # Lay on Hands at the lowest health under this (0 never)
    'fol_fill': 1,         # Flash of Light at the most hurt when it misses what it heals
    'hl_target': 'tank',   # where Holy Light goes: the tank, or the most hurt
    'shock_fill': 0,       # Holy Shock at the most hurt when it misses what Holy Shock heals
    'fit': 1.0,            # a rank goes out once what's missing is this share of what it heals
    'mana_hl': 0.5,        # Holy Light only above this mana share (Flash of Light below it)
    'aura': 'NoPaladinAura',  # our own aura (ConcentrationAura: the party resists 35% of the pushback)
    'oil': 'WizardOil',    # the main hand's oil (docs/healing_sim.md, consumables)
    'flask': 'FlaskOfDistilledWisdom',  # FlaskOfSupremePower (damage only since the flask fix: no healing)
    'food': 'FoodRunnTumTuberSurprise',
    'stopcast': 0.0,       # the player's StopCastOverheal (0: none, the bench's 0.5; negative: never cancel)
    # The logs' habits (HS3, orchestration/tankheal_logs_plan/heal_score.md), off by default:
    'fol_fit': 0.0,        # Flash of Light's own gate, in place of `fit` (0 the same as `fit`): the logs' FoL is 53%
    'stoneform': 0.0,      # the Dwarf's Stoneform under this own health (0 never; racials.py)
    'vigil_target': 'self',  # Light's Vigil on ourselves (our party), 'mosthurt' (theirs) or 'tank' (the tank role's
                             # tank), with the Holy Shock after it
}

# What one role's preset sets over DEFAULTS (a --set still wins).
ROLE_DEFAULTS = {
    # The tank healer: the main heals' gates at 0.8x since Holy Shock's +20% and the Oath's +50% (Blizzard
    # 2026-12-04 class tuning, t/2438971, live Dec 7; docs/healing_paladin.md), and Holy Shock and Flash of Light
    # at whoever is under 43.8% (35% before the re-tune on the Hyjal bosses, docs/healing_sim.md, 2026-12-14).
    # Since the Dec 15 class tuning (Holy Shock's base heal x2, the Oath's Holy Shock bonus 600; t/2447984) Holy Shock
    # also goes at the tank whenever it misses the heal (+0.027 score, 5 paired errors, docs/healing_paladin.md).
    # Under the split teams (one tank healer, HS1; 2026-12-21, docs/healing_paladin.md) Holy Shock goes back to an
    # emergency heal at whoever is under 60% (no longer at the tank whenever it misses the heal), heals cancel at
    # 75% overheal, and Holy Light waits for 80% mana (more Flash of Light): +3.1% ± 0.7 (800 fights, seed 202).
    'tank': {'fit': 0.8, 'shock_emergency': 0.6, 'emergency': 0.438, 'shock_tank': 0, 'stopcast': 0.75, 'mana_hl': 0.8},
    # The raid healer: Flash of Light 6 and 4 at the most hurt at 0.7x, no Holy Light or Divine Favor
    # (healer_fairness-20261104-5, docs/healing_paladin.md "Raid healer").
    # Since the Dec 15 class tuning (Infusion of Light on every Holy Light for 15 sec, Illumination 70%, Holy Shock x2):
    # Holy Light 8 (the top rank) at the most hurt above half mana with Divine Favor before it, and Holy Shock at whoever is under 90%
    # (+0.005 score, 2.3 paired errors, docs/healing_paladin.md).
    # Under the split teams (three raid healers, HS1; 2026-12-21) nothing in its rotation beat it; StopCast stays at the
    # bench's 0.5, written out.
    'raid': {'oil': 'LesserManaOil', 'hl': '8', 'favor': 1, 'shock_emergency': 0.9, 'fit': 0.7, 'fol': '6,4', 'stopcast': 0.5},
}


def knobs(role, sets):
    k = dict(DEFAULTS, **ROLE_DEFAULTS[role])
    for kv in sets:
        key, v = kv.split('=', 1)
        t = type(DEFAULTS[key])
        k[key] = t(v) if t is not str else v
    return k


def const(v):
    return {'const': {'val': str(v)}}


def cast(spell, target=None, cond=None, notes=None):
    c = {'spellId': {'spellId': spell}}
    if target:
        c['target'] = target
    a = {'action': {'castSpell': c}}
    if cond:
        a['action']['condition'] = cond
    if notes:
        a['notes'] = notes
    return a


def cmp(op, lhs, rhs):
    return {'cmp': {'op': op, 'lhs': lhs, 'rhs': rhs}}


def missing(t):
    return {'healthMissing': {'sourceUnit': t}}


def expected(spell, t):
    return {'spellExpectedHealing': {'spellId': {'spellId': spell}, 'targetUnit': t}}


def health_pct(t):
    return {'currentHealthPercent': {'sourceUnit': t}}


def aura_active(aura, t=None):
    v = {'auraIsActive': {'auraId': {'spellId': aura}}}
    if t:
        v['auraIsActive']['sourceUnit'] = t
    return v


def NOT(v):
    return {'not': {'val': v}}


def AND(*vs):
    return {'and': {'vals': list(vs)}}


FIT = [1.0]


def fits(spell, t, fit=None):
    fit = FIT[0] if fit is None else fit
    e = expected(spell, t)
    if fit != 1:
        e = {'math': {'op': 'OpMul', 'lhs': e, 'rhs': const(fit)}}
    return cmp('OpGe', missing(t), e)


def rotation(k, role):
    hl = [int(x) for x in str(k['hl']).split(',') if x]
    fol = [int(x) for x in str(k['fol']).split(',') if x]
    hl_target = TANK if role == 'tank' and k['hl_target'] == 'tank' else MOST
    FIT[0] = k['fit']
    prepull = []
    items = [{'action': {'autocastOtherCooldowns': {}}, 'notes': 'Trinkets, potions and Demonic Rune.'}]
    if k['loh']:
        items.append(cast(LAY_ON_HANDS, LOW, cmp('OpLt', health_pct(LOW), const(k['loh'])),
                          f"Lay on Hands at whoever in my assignment is under {k['loh']:.0%} health: all my mana for a full heal."))
    if k['oath'] and role == 'tank':
        prepull.append({'action': cast(OATH, TANK)['action'], 'doAtValue': const('-1.5s')})
        items.append(cast(OATH, TANK, NOT(aura_active(OATH, TANK)), 'Oath of Light on the tank whenever it is off.'))
    if k['oath_raid'] == 'self' and role == 'raid':
        # Prepull only: it lasts 60 min, and auraIsActive by spell ID can read the other healer copies' Oath.
        prepull.append({'action': cast(OATH, SELF)['action'], 'doAtValue': const('-1.5s')})
    if k['favor_low']:
        items.append(cast(DIVINE_FAVOR, None, cmp('OpLt', health_pct(LOW), const(k['favor_low'])),
                          f"Divine Favor once someone is under {k['favor_low']:.0%} health: the heal that follows crits."))
    if k['shock_emergency']:
        items.append(cast(HOLY_SHOCK, LOW, cmp('OpLt', health_pct(LOW), const(k['shock_emergency'])),
                          f"Holy Shock at whoever is under {k['shock_emergency']:.0%} health: an instant heal."))
    if k['emergency'] and fol:
        items.append(cast(FOL[fol[0]], LOW, cmp('OpLt', health_pct(LOW), const(k['emergency'])),
                          f"Flash of Light at whoever is under {k['emergency']:.0%} health: the fast heal."))
    items += racials.stoneform(k, 0.0)
    if k['vigil'] and k['vigil_target'] == 'mosthurt':
        items.append(cast(VIGIL, MOST, AND(NOT(aura_active(VIGIL_MARK, MOST)), cmp('OpGe', missing(MOST), const(k['vigil_missing']))),
                          "Light's Vigil on the most hurt, for their party, once they miss enough."))
        items.append(cast(HOLY_SHOCK, MOST, aura_active(VIGIL_MARK, MOST), 'Holy Shock at my Vigil: no cooldown, and it heals their party.'))
    elif k['vigil'] and k['vigil_target'] == 'tank' and role == 'tank':
        items.append(cast(VIGIL, TANK, AND(NOT(aura_active(VIGIL_MARK, TANK)), cmp('OpGe', missing(TANK), const(k['vigil_missing']))),
                          "Light's Vigil on the tank, for its party, once it misses enough."))
        items.append(cast(HOLY_SHOCK, TANK, aura_active(VIGIL_MARK, TANK), 'Holy Shock at my Vigil on the tank: no cooldown, and it heals its party.'))
    elif k['vigil']:
        items.append(cast(VIGIL, SELF, AND(NOT(aura_active(VIGIL_MARK, SELF)), cmp('OpGe', missing(MOST), const(k['vigil_missing']))),
                          "Light's Vigil on myself, for my party, once someone misses enough."))
        items.append(cast(HOLY_SHOCK, SELF, aura_active(VIGIL_MARK, SELF), 'Holy Shock at my Vigil: no cooldown, and it heals my party.'))
    if k['favor'] and hl:
        items.append(cast(DIVINE_FAVOR, None, fits(HL[hl[0]], hl_target),
                          f'Divine Favor for the Holy Light rank {hl[0]} that comes next.'))
    if k['shock_tank'] and role == 'tank':
        items.append(cast(HOLY_SHOCK, TANK, fits(HOLY_SHOCK, TANK), 'Holy Shock at the tank when it misses its heal.'))
    if k['shock_fill']:
        items.append(cast(HOLY_SHOCK, MOST, fits(HOLY_SHOCK, MOST), 'Holy Shock at the most hurt when it misses what Holy Shock heals.'))
    for r in hl:
        c = fits(HL[r], hl_target)
        if k['mana_hl']:
            c = AND(c, cmp('OpGt', {'currentManaPercent': {}}, const(k['mana_hl'])))
        items.append(cast(HL[r], hl_target, c, f'Holy Light rank {r}, the biggest that what is missing covers.'))
    if k['fol_fill']:
        for r in fol:
            items.append(cast(FOL[r], MOST, fits(FOL[r], MOST, k['fol_fit'] or None), f'Flash of Light rank {r} at the most hurt.'))
    return {'type': 'TypeAPL', 'prepullActions': prepull, 'priorityList': items}


# The consumables (docs/healing_paladin.md, consumables): the shaman's set once, the paladin's own since the split-team
# re-tune (HS6), so another healer's re-tune doesn't move them. The oil, flask and food are knobs.
CONSUMES = {
    'manaRegenElixir': 'GreaterMagebloodElixir',
    'healingPowerBuff': 'GreaterClericsElixir',
    'defaultPotion': 'MajorManaPotion',
    'defaultConjured': 'ConjuredDemonicRune',
    'zanzaBuff': 'CerebralCortexCompound',
    'intellectElixir': 'ElixirOfGreaterIntellect',
    'spiritElixir': 'ElixirOfSages',
}


def request(k, role):
    name = 'paladin_holy' if role == 'tank' else 'paladin_holy_raid'
    preset = 'tools/healbench/req/%s.json' % name
    # The committed preset is the base (its raid buffs, encounter and Phase 0 gear, f430903b and before); with no
    # preset, the Restoration shaman's request and the synthetic set.
    have = os.path.exists(preset)
    base = json.load(open(preset if have else 'tools/healbench/req/shaman_restoration%s.json' % ('' if role == 'tank' else '_raid')))
    req = copy.deepcopy(base)
    old = base['raid']['parties'][0]['players'][0]
    if have:
        equipment = copy.deepcopy(old['equipment'])
    else:
        ench = {i: it.get('enchant') for i, it in enumerate(old['equipment']['items'])}
        items = [{'id': 990300 + n} for n in range(1, 13)] + [{'id': 992014}, {'id': 992015}, {'id': 990313}, {'id': 990314}, {'id': k['libram']}]
        # The shaman's enchants slot for slot (head, neck, back, chest, wrist, legs, feet), and the caster
        # one-hand's and off-hand's: Mighty Intellect (Thorium Brotherhood) and Off-Hand - Wisdom.
        for i in range(12):
            if ench.get(i):
                items[i]['enchant'] = ench[i]
        items[15]['enchant'] = 1219579
        equipment = {'items': items}
    equipment['items'][14]['enchant'] = k['mh_enchant']
    equipment['items'][16] = {'id': k['libram']}
    consumes = dict(CONSUMES, flask=k['flask'], food=k['food'], mainHandImbue=k['oil'])
    p = {
        'race': k['race'],
        'class': 'ClassPaladin',
        'equipment': equipment,
        'consumes': {key: consumes[key] for key in ('flask', 'food', 'manaRegenElixir', 'healingPowerBuff', 'mainHandImbue',
                                                     'defaultPotion', 'defaultConjured', 'zanzaBuff', 'intellectElixir',
                                                     'spiritElixir')},
        'buffs': old['buffs'],
        'talentsString': k['talents'],
        'level': 60,
        'profession1': 'Engineering',
        'profession2': 'Alchemy',
        'rotation': rotation(k, role),
        'reactionTimeMs': old.get('reactionTimeMs', 200),
        'distanceFromTarget': 20,
        'holyPaladin': {'options': {'aura': k['aura']} if k['aura'] != 'NoPaladinAura' else {}},
    }
    if k['stopcast']:
        p['stopCastOverheal'] = k['stopcast']
    req['raid']['parties'][0]['players'][0] = p
    return req


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--out')
    ap.add_argument('--role', default='tank')
    ap.add_argument('--set', action='append', default=[])
    a = ap.parse_args()
    if a.out:
        json.dump(request(knobs(a.role, a.set), a.role), open(a.out, 'w'), indent=2)
        return
    for role, name in (('tank', 'paladin_holy'), ('raid', 'paladin_holy_raid')):
        k = knobs(role, a.set)
        text = json.dumps(request(k, role), indent=2) + '\n'  # before the open: request() reads the preset's gear
        open(f'tools/healbench/req/{name}.json', 'w').write(text)
        os.makedirs('ui/holy_paladin/apls', exist_ok=True)
        apl = {'tank': 'tank_healer', 'raid': 'raid_healer'}[role]
        json.dump(rotation(k, role), open(f'ui/holy_paladin/apls/{apl}.apl.json', 'w'), indent=2)


if __name__ == '__main__':
    main()
