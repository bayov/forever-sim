"""The healers' racial lines (R-RACIAL, orchestration/tankheal_logs_plan/PLAN.md): one line a racial a healer of the class
can have, written for every race. A line for a spell the healer doesn't know is dropped when the rotation loads, with a
warning ("Other races can ignore the warning on this line"), so the lines gate on race by themselves, and bench_races.py's
race rows, which swap only the race, cast the racial of the race they sim.

The racial cooldowns (Berserking, Elune's Light, Eureka!, Blood Fury) are major cooldowns: with no line of their own the
rotation's Autocast Other Cooldowns casts them on cooldown, from the pull. A line that names one takes it out of the
autocast (apl.go), so each takes a mode knob, the racial's name below (or `racials` for all of them):
  auto     no line: the autocast, on cooldown from the pull
  cd       a line that casts it on cooldown from the pull, as the autocast does (the presets' mode)
  window   cast it when a big heal is due (the generator's `window` condition)
  off      a line that never casts: the racial unused, to measure what it's worth
Dark Sacrifice (Undead priest) is a spell, not a cooldown, so only its line casts it: `darksac=X` casts it under X mana
(0 drops the line) while the priest's own health is at least `darksachp` (it costs 1600 health over 15 sec) and at least
15 sec of the fight are left for its 5 ticks.

Stoneform (Dwarf) is a survival cooldown, which the autocast keeps for low health and the healers never set it, so only
its line casts it: `stoneform=X` when the healer's own health is under X (0 drops the line). It cuts only Physical damage
the healer itself takes, for 8 sec, on the global cooldown; the raid role's Gharalis and Dusksong deal some.
"""

BERSERKING = {'spellId': 26297, 'tag': 2}  # Forever's flat 10% (racials.go: the tag is 20 times the share)
ELUNES_LIGHT = {'spellId': 1259799}
EUREKA = {'spellId': 1259812}
BLOOD_FURY = {'spellId': 20572}
DARK_SACRIFICE = {'spellId': 1277328}  # rank 5, the rank at 60
STONEFORM = {'spellId': 20594}

# name: (spell, race, what it does)
COOLDOWNS = {
    'berserking': (BERSERKING, 'Troll', 'Berserking (10% cast speed for 15 sec)'),
    'elune': (ELUNES_LIGHT, 'Night Elf', "Elune's Light (10% crit for 15 sec)"),
    'eureka': (EUREKA, 'Gnome', 'Eureka! (heals 10% bigger and 10% cheaper for 8 sec)'),
    'bloodfury': (BLOOD_FURY, 'Orc', 'Blood Fury (10% healing power for 15 sec)'),
}
# The racial cooldowns each healer class can have (run_build.py CLASS_RACES).
CLASS_COOLDOWNS = {
    'priest': ['berserking', 'elune', 'eureka'],
    'shaman': ['berserking', 'bloodfury'],
    'druid': ['elune'],
    'paladin': [],
}
MODES = ('auto', 'cd', 'window', 'off')


def _cast(spell, cond, notes):
    item = {'action': {'castSpell': {'spellId': dict(spell)}}, 'notes': notes}
    if cond:
        item['action']['condition'] = cond
    return item


def mode(knobs, name, default):
    m = knobs.get(name, knobs.get('racials', default))
    if m not in MODES:
        raise SystemExit('%s=%s: one of %s' % (name, m, ', '.join(MODES)))
    return m


def cooldown_lines(cls, knobs, window, when, default='window'):
    """The class's racial cooldown lines: `window` is the APL condition for a big heal being due, `when` says it in
    words."""
    out = []
    for name in CLASS_COOLDOWNS[cls]:
        spell, race, what = COOLDOWNS[name]
        m = mode(knobs, name, default)
        if m == 'cd':
            out.append(_cast(spell, None, '%s. %s on cooldown. Other races can ignore the warning on this line.' % (race, what)))
        elif m == 'window':
            out.append(_cast(spell, window, '%s. %s when %s. Other races can ignore the warning on this line.' % (race, what, when)))
        elif m == 'off':
            out.append(_cast(spell, {'const': {'val': 'false'}}, '%s. %s left unused (a measurement). Other races can ignore the warning on this line.' % (race, what)))
    return out


def dark_sacrifice(knobs, default_mana, default_hp):
    """The Undead priest's Dark Sacrifice line, or none."""
    at = float(knobs.get('darksac', default_mana))
    if at <= 0:
        return []
    hp = float(knobs.get('darksachp', default_hp))
    conds = [{'cmp': {'op': 'OpLt', 'lhs': {'currentManaPercent': {}}, 'rhs': {'const': {'val': str(at)}}}},
             {'cmp': {'op': 'OpGe', 'lhs': {'remainingTime': {}}, 'rhs': {'const': {'val': '15s'}}}}]
    if hp > 0:
        conds.insert(1, {'cmp': {'op': 'OpGe', 'lhs': {'currentHealthPercent': {'sourceUnit': {'type': 'Self'}}}, 'rhs': {'const': {'val': str(hp)}}}})
    return [_cast(DARK_SACRIFICE, {'and': {'vals': conds}},
                  'Undead. Dark Sacrifice under %d%% mana%s, with its 15 sec left in the fight: 1600 health for 1600 mana plus Spirit. '
                  'Other races can ignore the warning on this line.' % (round(100 * at), ' while my health is at least %d%%' % round(100 * hp) if hp > 0 else ''))]


def stoneform(knobs, default):
    """The Dwarf's Stoneform line, or none."""
    at = float(knobs.get('stoneform', default))
    if at <= 0:
        return []
    return [_cast(STONEFORM, {'cmp': {'op': 'OpLt', 'lhs': {'currentHealthPercent': {'sourceUnit': {'type': 'Self'}}}, 'rhs': {'const': {'val': str(at)}}}},
                  'Dwarf. Stoneform when my own health is under %d%%: 10%% less Physical damage for 8 sec. '
                  'Other races can ignore the warning on this line.' % round(100 * at))]
