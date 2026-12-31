#!/usr/bin/env python3
"""The stats of revealed gear our database lacks, from foreverchanges.pro's item pages.

    python3 tools/sources/revealed.py            # first, for forever_revealed.json
    python3 tools/database/foreverchanges/items.py [--limit N] [--ids 278411,...] [--dry-run]
    go run ./tools/database/gen_db -outDir=assets -gen=db

revealed.py lists every Forever item that was revealed, with the row the server
sent (assets/db_inputs/forever_revealed.json). The row names the item's stats,
but not how much of each: Forever's rows give each stat a share of the item's
budget (StatPercentEditor), and dbcache.py found that shares don't turn into
the tooltip's numbers reliably. So we take the numbers from the item's page on
https://foreverchanges.pro, which shows the tooltip the server sent to players.

We look at every revealed weapon and armor piece of uncommon quality or better
(Season of Discovery's left out, since nothing says Forever will have them).
An item needs a page when db.json doesn't have it, or when its row names a stat
that db.json's item lacks (the database has Classic's stats, or only part of
Forever's). A stat Forever added that the sim has no stat for (weapon skill,
attack power against a creature type) doesn't count. On 2026-12-11 that was 6
items missing (Legplates of Predatory Instinct, Cloak of Wild Majesty) and 5
missing a stat (Justice Pauldrons' block value, Helm of Glory's haste), out of
about 5,300. Before writing this we read 58 of the pages the earlier manual
entries came from, and the script gave the same entries for all 58.

Each page we read goes into assets/db_inputs/forever_seen_in_game.json as an
entry with "by": "foreverchanges.pro", the way the daily routine's manual step
types them in (tools/forever_update/ROUTINE.md). gen_db then takes its stats
over Wowhead's and Classic's. An entry a player recorded in game is never
replaced, and bayovui's seen_items.py keeps ours until a newer recording
comes. We take a page only when the site says the item is "Confirmed in game"
(sent by the server), and only its Forever tooltip when the page compares it
with Classic's.

The tooltip lines become stats the way bayovui's seen_items.py reads the
game's: hit and crit chance become hitRating and critRating (10 and 14 rating
for 1%), expertise, dodge, parry and block stay a percent, and spell power
splits into the sim's three stats as spell_stats() says. A line we can't read
is printed, so a new kind of stat doesn't get lost without a word.

Pages are cached in ~/.cache/wow-data/foreverchanges/item (WOW_DATA_CACHE moves
it), and we wait 2 seconds between fetches, so a stopped run picks up where it
left off.
"""
import argparse
import datetime
import json
import os
import re
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '..', 'sources'))
import foreverchanges  # noqa: E402
import wago  # noqa: E402

ROOT = os.path.abspath(os.path.join(HERE, '..', '..', '..'))
INPUTS = os.path.join(ROOT, 'assets', 'db_inputs')
SEEN = os.path.join(INPUTS, 'forever_seen_in_game.json')
REVEALED = os.path.join(INPUTS, 'forever_revealed.json')
DB = os.path.join(ROOT, 'assets', 'database', 'db.json')
CACHE = os.path.join(wago.ROOT, 'foreverchanges', 'item')
BY = 'foreverchanges.pro'
DELAY = 2

SOD_FIRST_ID, FOREVER_FIRST_ID = wago.SOD_FIRST_ID, wago.FOREVER_FIRST_ID
WEAPON, ARMOR = '2', '4'
# Shirts, bags, tabards and ammo, as hidden.py's reveals leave out.
NOT_GEAR = (0, 4, 18, 19, 24)
TEST_NAME = re.compile(r'\bTest(ing)?\b|^\d+ (Green|Blue|Epic) ')

# The sim's stats, in the order of db.json's stats arrays (proto/common.proto).
STAT_ORDER = [
    'Strength', 'Agility', 'Stamina', 'Intellect', 'Spirit', 'SpellPower', 'ArcanePower', 'FirePower',
    'FrostPower', 'HolyPower', 'NaturePower', 'ShadowPower', 'MP5', 'SpellHit', 'SpellCrit', 'SpellHaste',
    'SpellPenetration', 'AttackPower', 'MeleeHit', 'MeleeCrit', 'MeleeHaste', 'ArmorPenetration', 'Expertise',
    'Mana', 'Energy', 'Rage', 'Armor', 'RangedAttackPower', 'Defense', 'Block', 'BlockValue', 'Dodge', 'Parry',
    'Resilience', 'Health', 'ArcaneResistance', 'FireResistance', 'FrostResistance', 'NatureResistance',
    'ShadowResistance', 'BonusArmor', 'HealingPower', 'SpellDamage', 'FeralAttackPower',
]
# ItemSparse's stat types (StatModifier_bonusStat_N) and the database fields any
# of which has it. The game's spell power stats may all end up on SpellPower
# (spell_stats below). Types missing here are ones the sim has no stat for.
ROW_STATS = {
    0: ['Mana'], 1: ['Health'], 3: ['Agility'], 4: ['Strength'], 5: ['Intellect'], 6: ['Spirit'],
    7: ['Stamina'], 12: ['Defense'], 13: ['Dodge'], 14: ['Parry'], 15: ['Block'],
    31: ['hitRating', 'MeleeHit', 'SpellHit'], 32: ['critRating', 'MeleeCrit', 'SpellCrit'],
    36: ['MeleeHaste', 'SpellHaste'], 37: ['Expertise'], 38: ['AttackPower'], 39: ['RangedAttackPower'],
    41: ['HealingPower', 'SpellPower'], 42: ['SpellDamage', 'SpellPower'], 43: ['MP5'], 45: ['SpellPower'],
    47: ['SpellPenetration'], 48: ['BlockValue'], 50: ['BonusArmor'], 51: ['FireResistance'],
    52: ['FrostResistance'], 54: ['ShadowResistance'], 55: ['NatureResistance'], 56: ['ArcaneResistance'],
}

# Rating for 1% chance, as gen_db and seen_items.py keep hitRating and critRating.
HIT_PER_PERCENT, CRIT_PER_PERCENT = 10, 14
SCHOOLS = {'Arcane': 'ArcanePower', 'Fire': 'FirePower', 'Frost': 'FrostPower',
           'Holy': 'HolyPower', 'Nature': 'NaturePower', 'Shadow': 'ShadowPower'}
PRIMARY = ('Strength', 'Agility', 'Stamina', 'Intellect', 'Spirit')

# A tooltip line, the stats it gives and how: 'n' takes the number, 'pct' a
# percent, and the rating fields multiply it.
EQUIP = [
    (r'Increases damage and healing done by magical spells and effects by up to (\d+)', ['SpellPower'], 'n'),
    (r'Increases healing done by (?:magical )?spells and effects by up to (\d+)', ['HealingPower'], 'n'),
    (r'Increases damage done by magical spells and effects by up to (\d+)', ['SpellDamage'], 'n'),
    (r'Restores (\d+) mana per 5 sec', ['MP5'], 'n'),
    (r'\+(\d+) Attack Power in Cat, Bear, and Dire Bear forms only', ['FeralAttackPower'], 'n'),
    (r'\+(\d+) Attack Power', ['AttackPower', 'RangedAttackPower'], 'n'),
    (r'\+(\d+) ranged Attack Power', ['RangedAttackPower'], 'n'),
    (r'Increases ranged attack power by (\d+)', ['RangedAttackPower'], 'n'),
    (r'Increased Defense \+(\d+)', ['Defense'], 'n'),
    (r'Increases the block value of your shield by (\d+)', ['BlockValue'], 'n'),
    (r'Decreases the magical resistances of your spell targets by (\d+)', ['SpellPenetration'], 'n'),
    (r'Your spells pierce (\d+) Magical Resistance', ['SpellPenetration'], 'n'),
    (r'Improves your chance to hit with spells by ([\d.]+)%', ['SpellHit'], 'pct'),
    (r'Improves your chance to get a critical strike with spells by ([\d.]+)%', ['SpellCrit'], 'pct'),
    (r'Improves your chance to hit by ([\d.]+)%', ['hitRating'], HIT_PER_PERCENT),
    (r'Improves your chance to get a critical strike by ([\d.]+)%', ['critRating'], CRIT_PER_PERCENT),
    (r'Reduces chance to be Dodged or Parried by ([\d.]+)%', ['Expertise'], 'pct'),
    (r'Increases your chance to dodge an attack by ([\d.]+)%', ['Dodge'], 'pct'),
    (r'Increases your chance to parry an attack by ([\d.]+)%', ['Parry'], 'pct'),
    (r'Increases your chance to block attacks with a shield by ([\d.]+)%', ['Block'], 'pct'),
    (r'Increases your attack (?:speed )?and casting speed by ([\d.]+)%', ['MeleeHaste', 'SpellHaste'], 'pct'),
    (r'\+(\d+) Weapon Damage', ['bonusPhysicalDamage'], 'n'),
]
# Each pattern matches the whole line, since a line that goes on ("... while in
# Mountainous areas") gives the stat only some of the time. A stat that's
# "doubled at Night" or "in Mountainous areas" is there all the time, so the
# item has its base value (Moonwoven Leggings, Talusguard Legplates).
# A conditional bonus after the line's stat, which the sim doesn't model: doubled at night (Spirit of
# Eskhandar), or more in one kind of zone ("+38 Attack Power. In Haunted areas, gain an additional 12
# Attack Power.", Loop of Lingering Echoes since the Dec 14 hotfix). The line's own number is taken.
DOUBLED = r'(?: (?:This effect is doubled [^.]*|In [\w ]+ areas, gain an additional \d+ [\w ]+)\.)?$'
EQUIP = [(re.compile(r'^Equip: ' + p.rstrip('$') + r'\.?' + DOUBLED, re.I), names, how) for p, names, how in EQUIP]
HEALING_DAMAGE = re.compile(r'^Equip: Increases healing done by up to (\d+) and damage done by up to (\d+)'
                            r' for all magical spells and effects\.?' + DOUBLED, re.I)
SCHOOL_DAMAGE = re.compile(r'^Equip: Increases damage done by (\w+) spells and effects by up to (\d+)\.?' + DOUBLED, re.I)
# Equip lines the sim has no stat for: weapon skills, health regeneration,
# attack power against one kind of creature, and resistance to every school
# under its old name.
NO_STAT = re.compile(r'^Equip: (Increased [\w -]+ \+\d+\.$|Restores \d+ health per 5 sec'
                     r'|\+\d+ Attack Power (?:when fighting|against)|Increases damage done to \w+ by)', re.I)
ARMOR_LINE = re.compile(r'^([\d,]+) Armor$')
BONUS_ARMOR = re.compile(r'^\+([\d,]+) Armor$')
BLOCK = re.compile(r'^(\d+) Block$')
STAT = re.compile(r'^([+-]\d+) (%s)$' % '|'.join(PRIMARY))
RESIST = re.compile(r'^\+(\d+) (%s) Resistance$' % '|'.join(SCHOOLS))
ALL_RESIST = re.compile(r'^\+(\d+) (?:to )?All Resistances$')
# A wand's damage names its school: "96 - 180 Nature Damage".
DAMAGE = re.compile(r'^(\d+)(?: - (\d+))? (?:\w+ )?Damage$')
SPEED = re.compile(r'^Speed ([\d.]+)$')
REQUIRES = re.compile(r'^Requires Level (\d+)$')


def today():
    return datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%d')


def load(path):
    with open(path, encoding='utf-8') as f:
        return json.load(f)


def page(item_id, fetched):
    """The item's page, from the cache or the site (after a polite wait)."""
    path = os.path.join(CACHE, '%d.html' % item_id)
    if os.path.exists(path) and os.path.getsize(path) > 0:
        with open(path, encoding='utf-8') as f:
            return f.read()
    if fetched:
        time.sleep(DELAY)
    return foreverchanges.fetch('/item/%d' % item_id, cache=path, missing_ok=True)


def tooltip(text):
    """(the site's state for the item, its Forever tooltip as [(left, right)]).

    A page that compares the item with Classic's has two tooltips, Classic's
    with its removed lines marked it-del and Forever's with its new ones
    marked it-add. We take the first with no removed line.
    """
    state = re.search(r'"state":"(\w+)","at":\d+,"steps"', text)
    dec = json.JSONDecoder()
    for m in re.finditer(r'"className":"it-body"', text):
        node, _ = dec.raw_decode(text[text.rfind('["$","div"', 0, m.start()):])
        lines = [x for x in node[3]['children'] if isinstance(x, list)]
        lines = [x for x in (lines[0] if lines else []) if isinstance(x, list) and len(x) > 3 and isinstance(x[3], dict)]
        if any('it-del' in line[3].get('className', '') for line in lines):
            continue
        out = []
        for line in lines:
            kids = line[3].get('children')
            if isinstance(kids, str):
                out.append((kids, ''))
            elif isinstance(kids, list):
                parts = [k[3].get('children') for k in kids if isinstance(k, list) and len(k) > 3]
                parts = [p for p in parts if isinstance(p, str)]
                out.append((parts[0] if parts else '', parts[1] if len(parts) > 1 else ''))
        return (state.group(1) if state else None), out
    return (state.group(1) if state else None), []


def spell_stats(stats):
    """The game's spell stats as the sim's, as bayovui's seen_items.py splits them.

    What damage and healing share goes on SpellPower, and only the rest on
    SpellDamage or HealingPower.
    """
    power = stats.get('SpellPower', 0)
    damage = power + stats.get('SpellDamage', 0)
    healing = power + stats.get('HealingPower', 0)
    shared = min(damage, healing)
    stats['SpellPower'], stats['SpellDamage'], stats['HealingPower'] = shared, damage - shared, healing - shared


def entry_of(lines, unread):
    """The tooltip's stats as a forever_seen_in_game.json entry, without its slot and dates.

    Lines with stats we can't read go into unread.
    """
    stats, extra = {}, {}
    in_set = False
    for left, right in lines:
        if re.match(r'^.+ \(\d+/\d+\)$', left):
            in_set = True  # The set's name, then its pieces and bonuses, aren't the item's.
        if in_set:
            continue
        m = ARMOR_LINE.match(left)
        if m:
            stats['Armor'] = int(m.group(1).replace(',', ''))
            continue
        m = BONUS_ARMOR.match(left)
        if m:
            stats['BonusArmor'] = int(m.group(1).replace(',', ''))
            continue
        m = BLOCK.match(left)
        if m:
            stats['BlockValue'] = stats.get('BlockValue', 0) + int(m.group(1))
            continue
        m = STAT.match(left)
        if m:
            stats[m.group(2)] = int(m.group(1))
            continue
        m = RESIST.match(left)
        if m:
            stats[m.group(2) + 'Resistance'] = int(m.group(1))
            continue
        m = ALL_RESIST.match(left)
        if m:
            extra['allResistances'] = int(m.group(1))
            continue
        m = DAMAGE.match(left)
        if m and 'weaponDamageMin' not in extra:
            extra['weaponDamageMin'] = int(m.group(1))
            extra['weaponDamageMax'] = int(m.group(2) or m.group(1))
            s = SPEED.match(right)
            if s:
                extra['weaponSpeed'] = float(s.group(1))
            continue
        m = REQUIRES.match(left)
        if m:
            extra['requiredLevel'] = int(m.group(1))
            continue
        if not left.startswith('Equip:'):
            continue
        m = HEALING_DAMAGE.match(left)
        if m:
            stats['HealingPower'] = stats.get('HealingPower', 0) + int(m.group(1))
            stats['SpellDamage'] = stats.get('SpellDamage', 0) + int(m.group(2))
            continue
        m = SCHOOL_DAMAGE.match(left)
        if m and m.group(1).capitalize() in SCHOOLS:
            name = SCHOOLS[m.group(1).capitalize()]
            stats[name] = stats.get(name, 0) + int(m.group(2))
            continue
        for pattern, names, how in EQUIP:
            m = pattern.match(left)
            if not m:
                continue
            value = float(m.group(1)) if how != 'n' else int(m.group(1))
            if how not in ('n', 'pct'):
                value = round(value * how, 4)
            for name in names:
                target = extra if name in ('hitRating', 'critRating', 'bonusPhysicalDamage') else stats
                target[name] = target.get(name, 0) + value
            break
        else:
            if not NO_STAT.match(left):
                unread.append(left)
    spell_stats(stats)
    return {k: v for k, v in stats.items() if v}, extra


def row_stats(row):
    """The stat types the item's row gives it.

    A type with no share is no stat: Hood of Twisted Renewal's row names
    Stamina with a share of 0, and its tooltip has none. The row leaves zeros
    out.
    """
    out = set()
    for n in range(10):
        stat = int(row.get('StatModifier_bonusStat_%d' % n, '-1'))
        if stat >= 0 and (row.get('StatPercentEditor_%d' % n) or row.get('StatModifier_bonusAmount_%d' % n)):
            out.add(stat)
    return out


def db_fields(item):
    """The stat names and rating fields the database item has, as a set."""
    have = {STAT_ORDER[i] for i, v in enumerate(item.get('stats') or []) if v and i < len(STAT_ORDER)}
    return have | {f for f in ('hitRating', 'critRating') if item.get(f)}


def wanted(revealed, items, db, seen):
    """{item: why} for the revealed gear whose stats the database lacks."""
    out = {}
    for key, e in revealed.items():
        i, row = int(key), e.get('row', {})
        item = items.get(key)
        if not item or item['ClassID'] not in (WEAPON, ARMOR) or SOD_FIRST_ID <= i < FOREVER_FIRST_ID:
            continue
        slot = int(row.get('InventoryType') or item.get('InventoryType') or 0)
        quality = int(row.get('OverallQualityID', '0'))
        # gen_db leaves gear below item level 10 out of db.json (simmableItemFilter).
        level = int(row.get('ItemLevel', '0'))
        if slot in NOT_GEAR or quality < 2 or 0 < level < 10 or TEST_NAME.search(row.get('Display_lang', '')):
            continue
        prev = seen.get(key)
        if prev and prev.get('by') != BY:
            continue  # A player's recording wins.
        if i not in db:
            out[i] = 'not in db.json'
            continue
        have = db_fields(db[i])
        lacking = [s for s in row_stats(row) if s in ROW_STATS and not have & set(ROW_STATS[s])]
        if lacking:
            out[i] = 'db.json lacks stat type %s' % ', '.join(str(s) for s in sorted(lacking))
    return out


def write_seen(seen):
    """forever_seen_in_game.json as bayovui's seen_items.py writes it."""
    with open(SEEN, encoding='utf-8') as f:
        meta = json.load(f)['meta']
    rows = ['"%d": %s' % (int(k), json.dumps(seen[k], ensure_ascii=False)) for k in sorted(seen, key=int)]
    with open(SEEN, 'w', encoding='utf-8') as f:
        f.write('{\n"meta": %s,\n"items": {\n' % json.dumps(meta) + ',\n'.join(rows) + '\n}\n}\n')


def main():
    ap = argparse.ArgumentParser(description=__doc__.split('\n\n')[0])
    ap.add_argument('--ids', help='these items only, comma separated, needed or not')
    ap.add_argument('--limit', type=int, help='read at most this many pages this run')
    ap.add_argument('--dry-run', action='store_true', help='print what we would add, change nothing')
    a = ap.parse_args()

    snapshot = load(REVEALED)
    revealed = snapshot['items']
    items = wago.by_id('Item', wago.version(snapshot['meta']['build']))
    db = {x['id']: x for x in load(DB)['items']}
    seen = load(SEEN)['items']
    if a.ids:
        todo = {int(i): 'asked for' for i in a.ids.split(',')}
    else:
        todo = wanted(revealed, items, db, seen)
    print('%d revealed gear pieces need stats from foreverchanges.pro' % len(todo))

    added, changed, skipped, fetched = [], [], [], 0
    for n, (i, why) in enumerate(sorted(todo.items())):
        if a.limit is not None and n >= a.limit:
            break
        cached = os.path.exists(os.path.join(CACHE, '%d.html' % i))
        text = foreverchanges.payload(page(i, fetched))
        fetched += not cached
        state, lines = tooltip(text)
        row = revealed.get(str(i), {}).get('row', {})
        name = row.get('Display_lang') or str(i)
        if state != 'checked' or not lines:
            skipped.append('%d %s (%s)' % (i, name, state or 'no page'))
            continue
        unread = []
        stats, extra = entry_of(lines, unread)
        item = items.get(str(i), {})
        e = {'name': name, 'ilvl': int(row.get('ItemLevel', 0)) or None}
        if extra.get('requiredLevel', 0) > 1:
            e['requiredLevel'] = extra['requiredLevel']
        e['quality'] = int(row.get('OverallQualityID', 0))
        e['stats'] = stats
        for f in ('weaponDamageMin', 'weaponDamageMax', 'weaponSpeed', 'hitRating', 'critRating',
                  'bonusPhysicalDamage', 'allResistances'):
            if extra.get(f):
                e[f] = extra[f]
        if item.get('ClassID') != WEAPON:
            e.pop('weaponSpeed', None)
        e['inventoryType'] = int(row.get('InventoryType') or item.get('InventoryType') or 0)
        e['classID'] = int(item.get('ClassID', 0))
        e['subclassID'] = int(item.get('SubclassID', 0))
        e['seen'] = today()
        e['by'] = BY
        e = {k: v for k, v in e.items() if v is not None}
        shown = dict(stats, **{k: v for k, v in extra.items() if k != 'requiredLevel'})
        line = '%d %s (%s): %s' % (i, name, why, ', '.join('%s %g' % kv for kv in sorted(shown.items())))
        if unread:
            line += ' | not read: ' + ' / '.join(unread)
        prev = seen.get(str(i))
        if prev is None:
            added.append(line)
        elif {k: v for k, v in prev.items() if k != 'seen'} != {k: v for k, v in e.items() if k != 'seen'}:
            changed.append(line)
        else:
            continue
        seen[str(i)] = e

    for title, rows in (('added', added), ('changed', changed), ('skipped, not confirmed in game', skipped)):
        if rows:
            print('%s (%d):' % (title, len(rows)))
            for r in rows:
                print('  ' + r)
    left = len(todo) - min(len(todo), a.limit if a.limit is not None else len(todo))
    print('%d pages fetched, %d left for the next run' % (fetched, left))
    if (added or changed) and not a.dry_run:
        write_seen(seen)
        print('wrote %s, now run gen_db' % os.path.relpath(SEEN, ROOT))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
