#!/usr/bin/env python3
"""The Forever client's facts about items with a use, for the usables file.

    python3 tools/sources/use_items.py <build>

It writes assets/db_inputs/forever_use_items.json: for every item of our database with a use,
and the consumables rotopt measures (CONSUMABLES), what the client's tables say about the use.
rotopt -usables-out (tools/rotopt/usables.go, docs/usables.md) takes the radius from here, since
the sim has none, and checks its own cooldowns and cast times against the rest. One item a line:

    spell   the spell the use casts
    cd      its own cooldown in seconds
    category, categoryCd   the shared cooldown's category, and how long the use locks it
    cast    cast time in seconds
    radius  yards around its center that it reaches, the largest of its effects, of the area
            triggers they create and of the spells they trigger. Absent when none has one.

A use whose spell drops an object or runs a script names no other spell, so SCRIPTED says by hand
which spell deals its damage, and the radius comes from that one.
"""
import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import meta  # noqa: E402
import wago  # noqa: E402

ROOT = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..'))
DB = os.path.join(ROOT, 'assets', 'database', 'db.json')
OUT = os.path.join(ROOT, 'assets', 'db_inputs', 'forever_use_items.json')

# The consumables of usablesConsumables in tools/rotopt/usables_consumes.go, whose test fails when
# one is missing here.
CONSUMABLES = [
    10646, 4395, 18641, 10507, 15993, 260817, 260816, 284868, 260814,  # explosives
    8956, 12450,  # Oil of Immolation, Juju Flurry
    250942, 250943, 250936, 250937, 250953, 250951,  # potions
]

# A use's spell and the spell its object or script deals damage with, as the sim models them.
SCRIPTED = {
    4100: 4043,  # Goblin Land Mine: its Detonation
    12766: 1300240,  # Chained Essence of Eranikus: its cloud's poison
    6251: 17501,  # Cannonball Runner: its cannon's fire
}


def num(v):
    v = float(v or 0)
    return int(v) if v == int(v) else v


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    build = sys.argv[1]
    with open(DB, encoding='utf-8') as f:
        wanted = {i['id'] for i in json.load(f)['items']} | set(CONSUMABLES)

    effects = {int(r['ID']): r for r in wago.rows('ItemEffect', build)}
    uses = {}
    for r in wago.rows('ItemXItemEffect', build):
        e = effects.get(int(r['ItemEffectID']))
        # Trigger type 0 is "on use". An item with two (rare) keeps the first in slot order.
        if e and int(r['ItemID']) in wanted and int(e['TriggerType']) == 0 and int(e['SpellID']) > 0:
            old = uses.get(int(r['ItemID']))
            if not old or int(e['LegacySlotIndex']) < int(old['LegacySlotIndex']):
                uses[int(r['ItemID'])] = e

    radii = {int(r['ID']): float(r['RadiusMax']) or float(r['Radius']) for r in wago.rows('SpellRadius', build)}
    casts = {int(r['ID']): float(r['Base']) / 1000 for r in wago.rows('SpellCastTimes', build)}
    names = {int(r['ID']): r['Name_lang'] for r in wago.rows('SpellName', build)}
    cast_of = {int(r['SpellID']): casts.get(int(r['CastingTimeIndex']), 0) for r in wago.rows('SpellMisc', build)}
    cooldowns = {int(r['SpellID']): r for r in wago.rows('SpellCooldowns', build)}
    # A cloud on the ground: effect 179 creates an area trigger, whose sphere (shape 0) has the radius.
    spheres = {int(r['ID']): float(r['MaxRadius']) for r in wago.rows('AreaTriggerSphere', build)}
    areas = {int(r['ID']): spheres.get(int(r['StartShapeID']), 0)
             for r in wago.rows('AreaTriggerCreateProperties', build) if int(r['ShapeType']) == 0}
    spells = {}
    for r in wago.rows('SpellEffect', build):
        spells.setdefault(int(r['SpellID']), []).append(r)

    def radius(spell, seen):
        """The largest radius of the spell's effects and of the ones they trigger."""
        if spell in seen:
            return 0
        seen.add(spell)
        best = 0
        for e in spells.get(spell, []):
            for k in ('EffectRadiusIndex_0', 'EffectRadiusIndex_1'):
                best = max(best, radii.get(int(e[k] or 0), 0))
            if int(e['Effect'] or 0) == 179:
                best = max(best, areas.get(int(e['EffectMiscValue_0'] or 0), 0))
            if int(e['EffectTriggerSpell'] or 0):
                best = max(best, radius(int(e['EffectTriggerSpell']), seen))
        return best

    items = {}
    for item, e in sorted(uses.items()):
        spell = int(e['SpellID'])
        cd = cooldowns.get(spell, {})
        own = max(int(e['CoolDownMSec']), 0) or int(cd.get('RecoveryTime') or 0)
        shared = max(int(e['CategoryCoolDownMSec']), 0) or int(cd.get('CategoryRecoveryTime') or 0)
        row = {'spell': spell, 'name': names.get(spell, '')}
        if own:
            row['cd'] = num(own / 1000)
        if shared:
            row['category'], row['categoryCd'] = int(e['SpellCategoryID']), num(shared / 1000)
        if cast_of.get(spell):
            row['cast'] = num(cast_of[spell])
        r = radius(spell, set()) or radius(SCRIPTED.get(spell, 0), set())
        if 0 < r < 100:  # 50,000 yd is "everywhere"
            row['radius'] = num(r)
        items[item] = row
    missing = sorted(set(CONSUMABLES) - set(items))
    with open(OUT, 'w', encoding='utf-8') as f:
        f.write('{\n' + meta.line(meta.meta('client %s (wago.tools ItemEffect, SpellEffect, SpellRadius, SpellMisc, AreaTriggerSphere)' % build,
                                            'tools/sources/use_items.py', build=build)))
        f.write('"items": {\n')
        f.write(',\n'.join('"%d": %s' % (i, json.dumps(r)) for i, r in items.items()))
        f.write('\n}\n}\n')
    print('%d items with a use, client %s%s' % (len(items), build, ', without %s' % missing if missing else ''))


if __name__ == '__main__':
    main()
