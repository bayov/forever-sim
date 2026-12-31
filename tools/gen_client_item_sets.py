#!/usr/bin/env python3
"""Generates sim/common/item_sets/testdata/client_item_sets.json: every item set of the Forever
client that has bonuses, with each bonus's piece count, spell and that spell's effects.

    python3 -I tools/gen_client_item_sets.py [build]

The build defaults to 1.60.1.71619+hf, client 71619 with the realms' hotfix rows laid over it
(tools/sources/wago.py reads the tables through its cache). The test client_item_sets_test.go
checks every set the sim registers against it: the piece counts, and the stats of the bonuses
that only add stats.

Tables: ItemSet (names and the profession a set requires), ItemSetSpell (the piece counts and
spells), SpellName and SpellEffect (the rows of DifficultyID 0 only).
"""
import json
import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), 'sources'))
import wago  # noqa: E402

OUT = 'sim/common/item_sets/testdata/client_item_sets.json'


def main():
    build = sys.argv[1] if len(sys.argv) > 1 else '1.60.1.71619+hf'
    version = wago.version(build)
    names = {r['ID']: r['Name_lang'] for r in wago.rows('SpellName', version)}
    effects = {}
    for r in wago.rows('SpellEffect', version):
        if r['DifficultyID'] != '0':
            continue
        base = float(r['EffectBasePointsF'])
        effects.setdefault(int(r['SpellID']), []).append((int(r['EffectIndex']), {
            'effect': int(r['Effect']),
            'aura': int(r['EffectAura']),
            'base': int(base) if base.is_integer() else base,
            'misc': int(r['EffectMiscValue_0']),
        }))
    sets = {int(r['ID']): {'id': int(r['ID']), 'name': r['Name_lang'], 'required_skill': int(r['RequiredSkill']),
                           'bonuses': []}
            for r in wago.rows('ItemSet', version)}
    for r in wago.rows('ItemSetSpell', version):
        s = sets.get(int(r['ItemSetID']))
        if s is None:
            continue
        spell = int(r['SpellID'])
        s['bonuses'].append({
            'pieces': int(r['Threshold']),
            'spell': spell,
            'name': names.get(str(spell), ''),
            'effects': [e for _, e in sorted(effects.get(spell, []), key=lambda e: e[0])],
        })
    out = []
    for i in sorted(sets):
        s = sets[i]
        if not s['bonuses']:
            continue
        s['bonuses'].sort(key=lambda b: (b['pieces'], b['spell']))
        out.append(s)
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    # One set a line, so a client update reads as a diff of the sets it changed.
    with open(OUT, 'w') as f:
        f.write('{"build": %s, "sets": [\n' % json.dumps(version))
        f.write(',\n'.join(json.dumps(s, separators=(',', ':')) for s in out))
        f.write('\n]}\n')
    print('%s: %d sets (%s)' % (OUT, len(out), version))


if __name__ == '__main__':
    main()
