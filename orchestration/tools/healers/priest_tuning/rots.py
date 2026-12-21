"""The priest's three healing rotations, with knobs. python3 rots.py NAME OUT [knob=value ...]"""
import os, sys, json
from apl import *
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
import racials  # noqa: E402

def k(knobs, name, default):
    v = knobs.get(name, default)
    if isinstance(default, bool):
        return v in (True, 'true', '1', 'yes') if isinstance(v, str) else v
    if isinstance(default, (int, float)) and isinstance(v, str):
        return type(default)(float(v))
    if isinstance(default, list) and isinstance(v, str):
        return [int(x) for x in v.split(',') if x]
    return v

def emergency(knobs, target):
    line = k(knobs, 'emergency', 0.35)
    return cast(FH[7], LOWEST, cmp('OpLt', health_pct(LOWEST), const(line)),
                f'Someone in my assignment is under {line:.0%} health: the fast heal.')

def inner_focus(knobs, spell, unit, share=1.0):
    # innerfocus=none (HS4): no Inner Focus before the big heal.
    if k(knobs, 'innerfocus', 'gh') == 'none':
        return []
    return [cast(INNER_FOCUS, None, covers(spell, unit, share), 'Inner Focus right before a big heal: free, and 25% more crit.')]

# The racial lines' defaults (R-RACIAL, racials.py; measured on the Hyjal bosses, docs/healing_priest.md "Racials"):
# the cooldowns on cooldown, Dark Sacrifice under 30% mana while health is at least 50%, no Stoneform.
RACIALS = 'cd'
DARKSAC = 0.3
DARKSAC_HP = 0.5
STONEFORM = 0.0

def racial_lines(knobs, window, when):
    """The racial cooldowns when a big heal is due (racials.py), and the lines after the emergency heal: the Dwarf's
    Stoneform and the Undead's Dark Sacrifice."""
    return (racials.cooldown_lines('priest', knobs, window, when, RACIALS),
            racials.stoneform(knobs, STONEFORM) + racials.dark_sacrifice(knobs, DARKSAC, DARKSAC_HP))

def power_infusion(knobs):
    return cast(PI, SELF, cmp('OpGe', mana_pct(), const(0)) if False else None, 'Power Infusion on myself: 20% more healing for 15 sec.')

NAMES = {id(GH): 'Greater Heal', id(FH): 'Flash Heal', id(POH): 'Prayer of Healing'}
UNITS = {'Tank': 'the tank', 'MostHurt': 'the most hurt', 'LowestHealth': 'the lowest'}

def heal_target(knobs):
    # target=mosthurt: the tank healers' heals that wait on what the tank misses go to the most hurt of the
    # assignment instead, which is either tank once they trade the boss (re-tuned on the Hyjal bosses,
    # docs/healing_sim.md, 2026-12-14). Renew and Prayer of Mending stay on the first tank.
    if k(knobs, 'target', 'tank') == 'mosthurt':
        return MOSTHURT, 'the most hurt of my assignment'
    return TANK, None

def flash_first(knobs, fh, unit, share, rich, gate):
    # Flash Heal first while mana is over the gate; pace=1 also needs mana % at least the fight's remaining %
    # (docs/healing_priest.md, Mana on Chromaggus).
    pace = cmp('OpGe', mana_pct(), {'remainingTimePercent': {}}) if k(knobs, 'pace', False) else None
    when = f'mana is over {gate:.0%}' + (" and keeps pace with the fight (mana % at least the fight's remaining %)" if pace else '')
    items = []
    for r in fh:
        conds = [c for c in (rich, pace, covers(FH[r], unit, share)) if c]
        items.append(cast(FH[r], unit, AND(*conds) if len(conds) > 1 else conds[0],
                          f'Flash Heal first while {when}: more healing a second, if less a mana.' if r == fh[0] else ''))
    return items


def bound(spells, ranks, unit, share=1.0, label=None):
    # The ranks bound for a heal (at most 4), biggest first: each when what's missing covers it.
    name = NAMES.get(id(spells), 'the heal')
    what = 'what is missing covers its Expected Healing' if share >= 1 else f'what is missing covers {share:.0%} of its Expected Healing'
    note = f"{name} {', '.join(map(str, ranks))} at {label or UNITS[unit['type']]}: each rank, biggest first, once {what}."
    return [cast(spells[r], unit, covers(spells[r], unit, share), note if i == 0 else None) for i, r in enumerate(ranks)]

def renew_most_hurt(knobs, rr):
    # renewmh=1 (a logs' habit, HS3: Renew is a quarter of the logs' priest healing): Renew at the most hurt
    # of the assignment when it has none of mine, once what is missing covers `renewmhshare` of its heal.
    if not k(knobs, 'renewmh', False):
        return []
    s = k(knobs, 'renewmhshare', 0.45)
    return [cast(RENEW[rr], MOSTHURT, AND(NOT(dot_active(RENEW[rr], MOSTHURT)), covers(RENEW[rr], MOSTHURT, s)),
                 f'Renew at the most hurt of my assignment when it has none of mine, once what is missing covers {s:.0%} of its Expected Healing.')]

def holy_tank(knobs):
    H, label = heal_target(knobs)
    cds, ds = racial_lines(knobs, cmp('OpGe', missing(H), expected(GH[4], H)), 'a Greater Heal is due')
    items = [autocast()] + cds + [emergency(knobs, TANK)] + ds
    if k(knobs, 'pi', True):
        items.append(cast(PI, SELF, cmp('OpGe', missing(H), expected(GH[4], H)), 'Power Infusion on myself when a big heal is due: 20% more healing for 15 sec.'))
    gate = k(knobs, 'gate', 0.0)
    rich = cmp('OpGe', mana_pct(), const(gate)) if gate > 0 else None
    if k(knobs, 'pws', False):
        # pwsmh=1 (a logs' habit, HS3): the shield at the most hurt of the assignment, either tank.
        if k(knobs, 'pwsmh', False):
            items.append(cast(PWS[10], MOSTHURT, rich, 'Power Word: Shield on the most hurt of my assignment whenever Weakened Soul is off them, while mana lasts.'))
        else:
            items.append(cast(PWS[10], TANK, rich, 'Power Word: Shield on the tank whenever Weakened Soul is off it, while mana lasts.'))
    if k(knobs, 'pom', True):
        items.append(cast(POM[3], TANK, None, 'Prayer of Mending on the tank whenever it is ready.'))
    rr = k(knobs, 'renewrank', 9)
    if k(knobs, 'renew', True):
        items.append(cast(RENEW[rr], TANK, NOT(dot_active(RENEW[rr], TANK)), 'Renew on the tank whenever it is off.'))
    items += renew_most_hurt(knobs, rr)
    gh = k(knobs, 'gh', [4, 2])
    fh = k(knobs, 'fh', [7])
    # share: the heal gate, the part of a heal's Expected Healing the tank must miss before it's cast
    # (healer_fairness-20261104-2).
    share = k(knobs, 'share', 1.0)
    if k(knobs, 'fhfirst', False):
        items += flash_first(knobs, fh, H, share, rich, gate)
    items += inner_focus(knobs, GH[gh[0]], H, k(knobs, 'ghshare', share))
    # The tank healer's first line at the most hurt says why (Discipline's is its shield).
    items += bound(GH, gh, H, k(knobs, 'ghshare', share), label and label + ' (either tank as they trade the boss)')
    items += bound(FH, fh, H, share, label)
    return rotation(items)

def disc_tank(knobs):
    H, label = heal_target(knobs)
    cds, ds = racial_lines(knobs, cmp('OpGe', missing(H), expected(GH[4], H)), 'a Greater Heal is due')
    items = [autocast()] + cds + [emergency(knobs, TANK)] + ds
    gate = k(knobs, 'gate', 0.0)
    rich = cmp('OpGe', mana_pct(), const(gate)) if gate > 0 else None
    if k(knobs, 'pi', True):
        items.append(cast(PI, SELF, cmp('OpGe', missing(H), expected(GH[4], H)), 'Power Infusion on myself when a big heal is due.'))
    pwsgate = k(knobs, 'pwsgate', 0.0)
    pwscond = None
    if pwsgate > 0:
        # Below the gate, a shield only when the tank is hurt enough to use it soon.
        pwscond = OR(cmp('OpGe', mana_pct(), const(pwsgate)), covers(GH[4], H, k(knobs, 'pwsneed', 0.5)))
    pwsnote = f"Power Word: Shield on {label + ' (either tank as they trade the boss)' if label else 'the tank'} whenever Weakened Soul is off it (Renewed Hope cuts it short)"
    if pwsgate > 0:
        pwsnote += f"; under {pwsgate:.0%} mana only once what is missing covers {k(knobs, 'pwsneed', 0.5):.0%} of a Greater Heal 4"
    items.append(cast(PWS[10], H, pwscond, pwsnote + '.'))
    if k(knobs, 'penance', True):
        items.append(cast(PEN[4], H, covers(PEN[4], H, k(knobs, 'penshare', 1.0)), 'Penance once what is missing covers its 3 bolts.'))
    if k(knobs, 'pom', False):
        items.append(cast(POM[3], TANK, None, 'Prayer of Mending on the tank whenever it is ready.'))
    rr = k(knobs, 'renewrank', 9)
    if k(knobs, 'renew', True):
        rg = k(knobs, 'renewgate', 0.0)
        rc = NOT(dot_active(RENEW[rr], TANK))
        items.append(cast(RENEW[rr], TANK, AND(rc, cmp('OpGe', mana_pct(), const(rg))) if rg > 0 else rc,
                          'Renew on the tank whenever it is off' + (f' and mana is over {rg:.0%}.' if rg > 0 else '.')))
    items += renew_most_hurt(knobs, rr)
    gh = k(knobs, 'gh', [4, 2])
    fh = k(knobs, 'fh', [7])
    # share: the heal gate, the part of a heal's Expected Healing the tank must miss before it's cast
    # (healer_fairness-20261104-2).
    share = k(knobs, 'share', 1.0)
    if k(knobs, 'fhfirst', False):
        items += flash_first(knobs, fh, H, share, rich, gate)
    items += inner_focus(knobs, GH[gh[0]], H, k(knobs, 'ghshare', share))
    items += bound(GH, gh, H, k(knobs, 'ghshare', share), label)
    fhlow = k(knobs, 'fhlow', [])
    if fhlow:
        # The Flash Heal ranks `fh` only while mana is at least `fhlowgate`; the cheaper ranks `fhlow` below it
        # (healer_rotations-20261104-2).
        lg = k(knobs, 'fhlowgate', 0.5)
        for i, r in enumerate(fh):
            items.append(cast(FH[r], H, AND(cmp('OpGe', mana_pct(), const(lg)), covers(FH[r], H, share)),
                              f'Flash Heal {r} at {label or 'the tank'} while mana is at least {lg:.0%}, once what is missing covers {share:.0%} of its Expected Healing.' if i == 0 else None))
        for i, r in enumerate(fhlow):
            items.append(cast(FH[r], H, covers(FH[r], H, share),
                              f'Flash Heal {r} below that: less healing, and less mana a heal.' if i == 0 else None))
    else:
        items += bound(FH, fh, H, share, label)
    return rotation(items)

def holy_raid(knobs):
    cds, ds = racial_lines(knobs, cmp('OpGe', missing(MOSTHURT), expected(POH[4], MOSTHURT)), 'the most hurt party misses a Prayer of Healing')
    items = [autocast()] + cds + [emergency(knobs, LOWEST)] + ds
    if k(knobs, 'pi', True):
        items.append(cast(PI, SELF, cmp('OpGe', missing(MOSTHURT), expected(POH[4], MOSTHURT)), 'Power Infusion on myself when the raid is hurt.'))
    pws = k(knobs, 'pws', 0.0)
    if pws > 0:
        items.append(cast(PWS[10], LOWEST, cmp('OpLt', health_pct(LOWEST), const(pws)), f'Power Word: Shield on whoever drops under {pws:.0%} health, for the next hit.'))
    if k(knobs, 'pwstanks', False):
        # pwstanks=1 (a logs' habit, HS3: PW:S is 15% of the logs' priest healing): a shield on each tank whenever
        # Weakened Soul is off them, while mana is at least `pwstanksgate`.
        g = k(knobs, 'pwstanksgate', 0.0)
        for i, t in enumerate(({'type': 'Tank', 'index': 0}, {'type': 'Tank', 'index': 1})):
            items.append(cast(PWS[10], t, cmp('OpGe', mana_pct(), const(g)) if g > 0 else None,
                              ('Power Word: Shield on each tank whenever Weakened Soul is off them' + (f', while mana is at least {g:.0%}.' if g > 0 else '.')) if i == 0 else None))
    if k(knobs, 'pom', True):
        items.append(cast(POM[3], MOSTHURT, None, 'Prayer of Mending at the most hurt whenever it is ready.'))
    first = k(knobs, 'first', 'poh')
    poh = k(knobs, 'poh', [4])
    fh = k(knobs, 'fh', [7, 5])
    gh = k(knobs, 'gh', [4, 2])
    rr = k(knobs, 'renewrank', 9)
    blocks = {
        'poh': bound(POH, poh, MOSTHURT, k(knobs, 'pohshare', 1.0)) if poh else [],
        'fh': bound(FH, fh, MOSTHURT, k(knobs, 'share', 1.0)),
        'gh': (inner_focus(knobs, GH[gh[0]], MOSTHURT) + bound(GH, gh, MOSTHURT)) if gh else [],
        'renew': [cast(RENEW[rr], MOSTHURT, AND(NOT(dot_active(RENEW[rr], MOSTHURT)), covers(RENEW[rr], MOSTHURT, k(knobs, 'renewshare', 1.0))), f"Renew at the most hurt when it has none of mine, once what is missing covers {k(knobs, 'renewshare', 1.0):.0%} of its Expected Healing.")] if k(knobs, 'renew', True) else [],
        # Renew on both tanks whenever it is off them.
        'tankrenew': [cast(RENEW[rr], t, NOT(dot_active(RENEW[rr], t)), 'Renew on each tank whenever it is off.' if i == 0 else None)
                      for i, t in enumerate(({'type': 'Tank', 'index': 0}, {'type': 'Tank', 'index': 1}))],
        # Inner Focus, then a Prayer of Healing under it (the logs' once a fight).
        'ifpoh': [cast(INNER_FOCUS, None, covers(POH[poh[0] if poh else 4], MOSTHURT, k(knobs, 'ifpohshare', 1.0)), 'Inner Focus once the most hurt party misses a Prayer of Healing...'),
                  cast(POH[poh[0] if poh else 4], MOSTHURT, aura_active(INNER_FOCUS), '...and the Prayer of Healing under it.')],
    }
    for name in k(knobs, 'order', 'poh,gh,renew,fh').split(','):
        items += blocks[name]
    return rotation(items)

ROTS = {'holy_tank': holy_tank, 'disc_tank': disc_tank, 'holy_raid': holy_raid}
if __name__ == '__main__':
    name, out = sys.argv[1], sys.argv[2]
    knobs = dict(a.split('=', 1) for a in sys.argv[3:])
    dump(ROTS[name](knobs), out)
