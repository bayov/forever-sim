"""Pull extractor for the dungeon healing sim (docs/dungeon_healing_design.md, phase 0).

Reads every Forever combat log (~/wow-combat-logs/forever/*.txt.xz, read only) and turns each
dungeon visit into a pull file the replay engine reads (tools/dungeonreplay):

    OUT/visits/<visit id>.json   one visit: its party, its pulls with every hostile hit on each
                                 party member, the logged healer's heals and mana, and deaths
    OUT/index.json               one line a visit, for picking runs by level and dungeon
    tools/dungeon_logs/health_curve.json   the party's maximum health by level, tank or not
                                 (written with --curve, small enough to keep in the repo)

The visit files come to about 30 MB, so they stay out of the repo: run this again to make them.
OUT is ~/.cache/forever-sim/dungeon_pulls unless --out says otherwise.

usage: uv run tools/dungeon_logs/extract.py [--out DIR] [--curve] [--only LOGNAME ...]

What a visit is: the time the zone (from ZONE_CHANGE) is a dungeon, with stays in the same dungeon
merged when we were out of it under OUT_MERGE seconds (corpse runs, the entrance flickering
between the dungeon and the zone outside). A visit splits where nobody in the party took a hit for
SPLIT_GAP seconds, or where two or more of the party changed at once (a new group).

A pull is a run of hostile hits on the party with no gap over PULL_GAP seconds, as the probe
(pulls_probe.py) cut them.

Field offsets: the advanced block is 19 fields (info GUID, owner, current and max health, attack
power, spell power, armor, absorb, 2 unknown, power type, current and max power, power cost,
x, y, uiMapID, facing, level). Its unit is the source for SWING_DAMAGE and SPELL_DAMAGE, the target
for SWING_DAMAGE_LANDED, SPELL_PERIODIC_DAMAGE and the heals, and the caster for SPELL_CAST_SUCCESS.
After it come amount, amount before mitigation, overkill, school, resisted, blocked, absorbed,
critical (damage) or amount, before, overheal, absorbed, critical (heals). Levels are real levels
for players and mobs (0 for some players outside the group).
"""
import argparse
import bisect
import collections
import csv
import glob
import json
import lzma
import multiprocessing
import os
import statistics
from datetime import datetime

LOGS = os.path.expanduser('~/wow-combat-logs/forever')
DEFAULT_OUT = os.path.expanduser('~/.cache/forever-sim/dungeon_pulls')
HERE = os.path.dirname(os.path.abspath(__file__))

PULL_GAP = 10.0     # seconds without a hostile hit on the party that end a pull
SPLIT_GAP = 900.0   # seconds without one that end a visit
OUT_MERGE = 600.0   # seconds out of the dungeon that still count as the same visit
MIN_PULLS = 3       # a visit with fewer pulls is left out
FEIGN_CHECK = 8.0   # seconds a dead member must stay quiet for its death to count

# Dungeon zone names as ZONE_CHANGE gives them, to the name we report. Subzones of the
# Forever-new ones come under their dungeon. Raids (The Barrow Deeps, Onyxia's Lair), battlegrounds
# and scenarios are left out.
DUNGEONS = {
    'Ragefire Chasm': 'Ragefire Chasm',
    'Wailing Caverns': 'Wailing Caverns', 'The Wailing Caverns': 'Wailing Caverns',
    'The Deadmines': 'The Deadmines', 'Deadmines': 'The Deadmines',
    'Shadowfang Keep': 'Shadowfang Keep',
    'The Stockade': 'The Stockade', 'Stormwind Stockade': 'The Stockade',
    'Blackfathom Deeps': 'Blackfathom Deeps',
    'Gnomeregan': 'Gnomeregan',
    'Razorfen Kraul': 'Razorfen Kraul',
    'Scarlet Monastery': 'Scarlet Monastery',
    'Razorfen Downs': 'Razorfen Downs',
    'The Drowned City': 'The Drowned City', "Atal'Byzal": 'The Drowned City',
    'Uldaman': 'Uldaman',
    "Zul'Farrak": "Zul'Farrak",
    'Maraudon': 'Maraudon',
    'Alcaz Prison': 'Alcaz Prison',
    "The Temple of Atal'Hakkar": "Temple of Atal'Hakkar", "Temple of Atal'Hakkar": "Temple of Atal'Hakkar",
    'Sunken Temple': "Temple of Atal'Hakkar",
    'Blackrock Depths': 'Blackrock Depths',
    'Blackmaw Hold': 'Blackmaw Hold', 'The Cave': 'Blackmaw Hold',
    "The Shaper's Terrace": "Shaper's Terrace", 'Regrowth Vestibule': "Shaper's Terrace",
    'The Hidden Wash': "Shaper's Terrace", 'Prismatic Talus': "Shaper's Terrace",
    'Terrace Overlook': "Shaper's Terrace",
    'Dire Maul': 'Dire Maul',
    'Stratholme': 'Stratholme',
    'Scholomance': 'Scholomance',
    'Blackrock Spire': 'Blackrock Spire',
    # Forever's new 5-player instances, with their own boss encounters (instance 2999, 2998, 2959).
    'Ruins of Lordaeron': 'Ruins of Lordaeron', 'Excavation Site: Wetlands': 'Excavation Site: Wetlands',
    'City of Dalaran': 'City of Dalaran', 'Dalaran': 'City of Dalaran',
}
# Map ids of dungeons whose zone shows as UNKNOWN AREA now and then.
DUNGEON_IDS = {389: 'Ragefire Chasm', 43: 'Wailing Caverns', 36: 'The Deadmines', 33: 'Shadowfang Keep',
               34: 'The Stockade', 48: 'Blackfathom Deeps', 90: 'Gnomeregan', 47: 'Razorfen Kraul',
               189: 'Scarlet Monastery', 129: 'Razorfen Downs', 70: 'Uldaman', 209: "Zul'Farrak",
               349: 'Maraudon', 109: "Temple of Atal'Hakkar", 230: 'Blackrock Depths', 229: 'Blackrock Spire',
               429: 'Dire Maul', 329: 'Stratholme', 289: 'Scholomance', 2970: 'The Drowned City',
               2974: 'Blackmaw Hold', 2994: 'Alcaz Prison', 3001: "Shaper's Terrace",
               2999: 'Ruins of Lordaeron', 2998: 'Excavation Site: Wetlands', 2959: 'City of Dalaran'}

# Spells only one class casts, to guess a member's class (the log doesn't say).
CLASS_SPELLS = {
    'Priest': ['Flash Heal', 'Renew', 'Power Word: Shield', 'Greater Heal', 'Prayer of Healing',
               'Power Word: Fortitude', 'Mind Blast', 'Shadow Word: Pain', 'Smite', 'Inner Fire', 'Lesser Heal',
               'Prayer of Mending', 'Holy Fire', 'Mind Flay', 'Penance', 'Shadowform', 'Psychic Scream'],
    'Shaman': ['Healing Wave', 'Lesser Healing Wave', 'Chain Heal', 'Lightning Bolt', 'Earth Shock', 'Flame Shock',
               'Frost Shock', 'Stormstrike', 'Lightning Shield', 'Water Shield', 'Chain Lightning'],
    'Paladin': ['Holy Light', 'Flash of Light', 'Seal of Righteousness', 'Judgement', 'Consecration',
                'Holy Shield', 'Blessing of Might', 'Blessing of Kings', 'Seal of Command', 'Blessing of Wisdom',
                'Seal of Light', 'Seal of Wisdom', 'Devotion Aura', 'Retribution Aura', 'Righteous Fury'],
    'Druid': ['Rejuvenation', 'Regrowth', 'Healing Touch', 'Moonfire', 'Wrath', 'Starfire', 'Maul', 'Swipe',
              'Mark of the Wild', 'Bear Form', 'Dire Bear Form', 'Cat Form', 'Shred', 'Lacerate', 'Mangle'],
    'Warrior': ['Heroic Strike', 'Sunder Armor', 'Revenge', 'Shield Slam', 'Battle Shout', 'Thunder Clap',
                'Bloodthirst', 'Mortal Strike', 'Whirlwind', 'Cleave', 'Shield Block', 'Taunt', 'Execute',
                'Demoralizing Shout', 'Overpower', 'Rend', 'Bloodrage'],
    'Rogue': ['Sinister Strike', 'Eviscerate', 'Backstab', 'Slice and Dice', 'Stealth', 'Kick', 'Gouge',
              'Ambush', 'Rupture', 'Hemorrhage'],
    'Mage': ['Frostbolt', 'Fireball', 'Arcane Missiles', 'Arcane Explosion', 'Blizzard', 'Frost Nova',
             'Arcane Intellect', 'Fire Blast', 'Scorch', 'Cone of Cold', 'Polymorph', 'Pyroblast'],
    'Warlock': ['Shadow Bolt', 'Corruption', 'Curse of Agony', 'Immolate', 'Life Tap', 'Drain Life',
                'Searing Pain', 'Curse of the Elements', 'Curse of Recklessness', 'Soul Fire', 'Hellfire'],
    'Hunter': ['Auto Shot', 'Arcane Shot', 'Serpent Sting', 'Multi-Shot', "Hunter's Mark", 'Aimed Shot',
               'Steady Shot', 'Raptor Strike', 'Aspect of the Hawk'],
}
SPELL_CLASS = {s: c for c, ss in CLASS_SPELLS.items() for s in ss}

HIT_EVENTS = ('SWING_DAMAGE', 'SPELL_DAMAGE', 'SPELL_PERIODIC_DAMAGE', 'RANGE_DAMAGE')
MISS_EVENTS = ('SWING_MISSED', 'SPELL_MISSED', 'SPELL_PERIODIC_MISSED', 'RANGE_MISSED')
KIND = {'SWING': 0, 'SPELL': 1, 'SPELL_PERIODIC': 2, 'RANGE': 3}


def secs(ts):
    """Seconds since the epoch of a log timestamp like 11/13/2026 11:23:52.5032."""
    day, clock = ts.split(' ')
    m, d, y = day.split('/')
    hh, mm, ss = clock.split(':')
    return datetime(int(y), int(m), int(d), int(hh), int(mm)).timestamp() + float(ss)


def toi(x):
    try:
        return int(x)
    except ValueError:
        try:
            return int(float(x))
        except ValueError:
            return 0


def is_party(flags):
    # Affiliation mine (1) or party (2), and a player (0x400) not a pet.
    return flags & 7 in (1, 2) and flags & 0x400


def is_hostile_mob(guid, flags):
    # A mob that isn't friendly (some dungeon mobs are flagged neutral) and no player's pet.
    return guid.startswith(('Creature-', 'Vehicle-')) and not flags & 0x10 and not flags & 0x100


class Member:
    def __init__(self, guid, name):
        self.guid, self.name = guid, name
        self.levels = []
        self.health = []
        self.classes = collections.Counter()
        self.first = self.last = None

    def seen(self, t):
        if self.first is None or t < self.first:
            self.first = t
        if self.last is None or t > self.last:
            self.last = t


def read_log(path):
    """Every dungeon stay in one log: [(dungeon, events)], events in time order."""
    stays = []
    cur = None          # the stay we're in, or None outside dungeons
    last_out = {}       # dungeon -> (stay, time we left it)
    with lzma.open(path, 'rt', errors='replace') as fh:
        for line in fh:
            sp = line.find('  ')
            if sp < 0:
                continue
            body = line[sp + 2:]
            comma = body.find(',')
            ev = body[:comma]
            if ev == 'ZONE_CHANGE':
                p = next(csv.reader([body.rstrip('\n')]))
                t = secs(line[:sp])
                zone_id, name = toi(p[1]), p[2].strip()
                dungeon = DUNGEONS.get(name) or (DUNGEON_IDS.get(zone_id) if name == 'UNKNOWN AREA' else None)
                if cur is not None and dungeon != cur['dungeon']:
                    last_out[cur['dungeon']] = (cur, t)
                    cur = None
                if dungeon and cur is None:
                    prev = last_out.get(dungeon)
                    if prev and t - prev[1] < OUT_MERGE:
                        cur = prev[0]
                    else:
                        cur = {'dungeon': dungeon, 'events': [], 'log': os.path.basename(path)}
                        stays.append(cur)
                continue
            if cur is None:
                continue
            if not (ev.startswith(('SWING_DAMAGE', 'SPELL_', 'RANGE_', 'SWING_MISSED')) or ev in ('UNIT_DIED', 'ENVIRONMENTAL_DAMAGE')):
                continue
            if ev in ('SPELL_AURA_APPLIED', 'SPELL_AURA_REMOVED', 'SPELL_AURA_REFRESH', 'SPELL_AURA_APPLIED_DOSE',
                      'SPELL_AURA_REMOVED_DOSE', 'SPELL_CAST_START', 'SPELL_CAST_FAILED', 'SPELL_ENERGIZE',
                      'SPELL_PERIODIC_ENERGIZE', 'SPELL_SUMMON', 'SPELL_CREATE', 'SPELL_ABSORBED',
                      'SPELL_AURA_BROKEN', 'SPELL_AURA_BROKEN_SPELL', 'SPELL_INTERRUPT', 'SPELL_DISPEL',
                      'SPELL_EXTRA_ATTACKS', 'SPELL_DRAIN', 'SPELL_RESURRECT', 'SPELL_PERIODIC_DRAIN',
                      'SPELL_PERIODIC_LEECH', 'SPELL_LEECH', 'SPELL_INSTAKILL', 'SPELL_DURABILITY_DAMAGE',
                      'SPELL_DURABILITY_DAMAGE_ALL', 'SPELL_STOLEN', 'SPELL_DISPEL_FAILED'):
                continue
            cur['events'].append((secs(line[:sp]), ev, body.rstrip('\n')))
    return stays


def parse_stay(stay):
    """Hits, heals, mana, deaths and the party from a stay's raw events."""
    members = {}
    hits, heals, mana, deaths = [], [], [], []
    mobs = {}
    active = collections.defaultdict(list)

    def member(guid, name, t):
        m = members.get(guid)
        if m is None:
            m = members[guid] = Member(guid, name)
        m.seen(t)
        return m

    for t, ev, body in stay['events']:
        p = next(csv.reader([body]))
        if ev == 'UNIT_DIED':
            if len(p) > 7 and p[5].startswith('Player-') and is_party(int(p[7], 16)):
                deaths.append((t, p[5]))
            continue
        if len(p) < 9:
            continue
        sg, sname, dg, dname = p[1], p[2], p[5], p[6]
        try:
            sf, df = int(p[3], 16), int(p[7], 16)
        except ValueError:
            continue
        s_party = sg.startswith('Player-') and is_party(sf)
        d_party = dg.startswith('Player-') and is_party(df)
        if s_party:
            member(sg, sname, t)
            if not ev.endswith('_MISSED'):
                active[sg].append(t)
        if d_party:
            member(dg, dname, t)
            active[dg].append(t)

        if ev == 'ENVIRONMENTAL_DAMAGE':
            # Lava, falls and drowning: the healer heals them too. Type, then the damage fields.
            if d_party and len(p) > 36:
                amount, pre, overkill = toi(p[29]), toi(p[30]), max(toi(p[31]), 0)
                hits.append((t, dg, amount, pre, toi(p[32]), toi(p[35]), toi(p[34]), toi(p[33]), overkill, 0,
                             'env:' + p[28], 4))
                mobs.setdefault('env:' + p[28], [p[28], 0, 0])
            continue
        if ev in MISS_EVENTS:
            # A hit a shield took whole: amount missed under ABSORB.
            off = 9 if ev == 'SWING_MISSED' else 12
            if d_party and is_hostile_mob(sg, sf) and len(p) > off + 2 and p[off] == 'ABSORB':
                kind = KIND[ev.rsplit('_', 1)[0]]
                school = 1 if ev == 'SWING_MISSED' else int(p[11], 16)
                hits.append((t, dg, 0, toi(p[off + 2]), school, toi(p[off + 2]), 0, 0, 0, 0, sg, kind))
                mobs.setdefault(sg, [sname, 0, 0])
            continue

        base = 9 if ev.startswith('SWING') else 12
        if len(p) < base + 19:
            continue
        info = p[base]
        lvl, maxhp = toi(p[base + 18]), toi(p[base + 3])
        if info.startswith('Player-') and info in members:
            m = members[info]
            if lvl > 0:
                m.levels.append(lvl)
            if maxhp > 0:
                m.health.append(maxhp)
        elif info.startswith(('Creature-', 'Vehicle-')):
            name = sname if info == sg else dname
            mobs[info] = [name, lvl, maxhp]

        if ev == 'SPELL_CAST_SUCCESS':
            if s_party:
                cls = SPELL_CLASS.get(p[10])
                if cls:
                    members[sg].classes[cls] += 1
                if info == sg and toi(p[base + 10].split('|')[0]) == 0:
                    mana.append((t, sg, toi(p[base + 11]), toi(p[base + 12])))
            continue
        if ev in ('SPELL_HEAL', 'SPELL_PERIODIC_HEAL'):
            if s_party and d_party and len(p) > base + 21:
                heals.append((t, sg, dg, toi(p[9]), p[10], toi(p[base + 19]), toi(p[base + 21]),
                              1 if len(p) > base + 23 and p[base + 23] == '1' else 0))
                cls = SPELL_CLASS.get(p[10])
                if cls:
                    members[sg].classes[cls] += 1
            continue
        if ev == 'SWING_DAMAGE_LANDED':
            continue  # the same hit as SWING_DAMAGE, read above only for the target's health
        if ev in HIT_EVENTS and d_party and is_hostile_mob(sg, sf) and len(p) > base + 25:
            kind = KIND[ev.rsplit('_', 1)[0]]
            amount, pre, overkill = toi(p[base + 19]), toi(p[base + 20]), max(toi(p[base + 21]), 0)
            school = toi(p[base + 22])
            resisted, blocked, absorbed = toi(p[base + 23]), toi(p[base + 24]), toi(p[base + 25])
            crit = 1 if len(p) > base + 26 and p[base + 26] == '1' else 0
            hits.append((t, dg, amount, pre, school, absorbed, blocked, resisted, overkill, crit, sg, kind))
            mobs.setdefault(sg, [sname, 0, 0])
    hits.sort(key=lambda h: h[0])
    # Feign Death logs UNIT_DIED too: a death counts only when the member does nothing and nothing
    # touches it for FEIGN_CHECK seconds after.
    real = []
    for t, g in deaths:
        ts = active.get(g, [])
        i = bisect.bisect_right(ts, t + 0.5)
        if i == len(ts) or ts[i] - t >= FEIGN_CHECK:
            real.append((t, g))
    return members, hits, heals, mana, real, mobs


def cut_pulls(hits):
    pulls, cur = [], None
    for h in hits:
        if cur is None or h[0] - cur[-1][0] > PULL_GAP:
            cur = []
            pulls.append(cur)
        cur.append(h)
    return pulls


def split_visits(pulls):
    """Pulls into visits: a long quiet, or two of the party changing at once, starts a new one."""
    visits, cur, party = [], None, set()
    for pu in pulls:
        who = {h[1] for h in pu}
        if cur is not None and (pu[0][0] - cur[-1][-1][0] > SPLIT_GAP or
                                (len(who) >= 3 and len(who - party) >= 2 and len(who & party) <= len(who) - 2)):
            cur = None
        if cur is None:
            cur, party = [], set()
            visits.append(cur)
        cur.append(pu)
        party |= who
    return visits


def guess_class(m):
    return m.classes.most_common(1)[0][0] if m.classes else 'Unknown'


def build_visit(stay, vpulls, members, heals, mana, deaths, mobs, number):
    t0, t1 = vpulls[0][0][0], vpulls[-1][-1][0]
    span = (t0 - 1, t1 + 1)
    # Members in the visit: anyone hit in it, or healing in it.
    in_visit = collections.OrderedDict()
    for pu in vpulls:
        for h in pu:
            in_visit.setdefault(h[1], None)
    vheals = [h for h in heals if span[0] <= h[0] <= span[1] + PULL_GAP]
    for h in vheals:
        in_visit.setdefault(h[1], None)
        in_visit.setdefault(h[2], None)
    guids = [g for g in in_visit if g in members]

    # Activity span of each in this visit, for sharing a slot with someone who left.
    act = {g: [None, None] for g in guids}
    for pu in vpulls:
        for h in pu:
            a = act[h[1]]
            a[0] = h[0] if a[0] is None else a[0]
            a[1] = h[0]
    for h in vheals:
        for g in (h[1], h[2]):
            if g in act:
                a = act[g]
                a[0] = h[0] if a[0] is None or h[0] < a[0] else a[0]
                a[1] = h[0] if a[1] is None or h[0] > a[1] else a[1]

    melee = collections.Counter()
    for pu in vpulls:
        sw = collections.Counter()
        for h in pu:
            if h[11] == 0:
                sw[h[1]] += h[2] + h[5]
        if sw:
            melee[sw.most_common(1)[0][0]] += sum(sw.values())
    tank = melee.most_common(1)[0][0] if melee else None
    healed = collections.Counter()
    for h in vheals:
        if h[1] != h[2]:
            healed[h[1]] += h[5] - h[6]
    healer = next((g for g, _ in healed.most_common() if g != tank), None)

    # Slots: tank 0, healer 1, then the others by damage taken; a member who joined after one left
    # takes that one's slot.
    taken = collections.Counter()
    for pu in vpulls:
        for h in pu:
            taken[h[1]] += h[2] + h[5]
    order = [g for g in (tank, healer) if g] + sorted([g for g in guids if g not in (tank, healer)],
                                                       key=lambda g: -taken[g])
    slot_of, slots = {}, []
    for g in order:
        a = act[g]
        if a[0] is None:
            continue
        if g == tank:
            slot_of[g] = 0
            slots.append([g])
            continue
        if g == healer:
            slot_of[g] = len(slots)
            slots.append([g])
            continue
        placed = False
        if len(slots) >= 5:
            # Share with an earlier member whose time doesn't overlap.
            for si in range(2 if healer else 1, len(slots)):
                if all(act[o][1] < a[0] or act[o][0] > a[1] for o in slots[si]):
                    slot_of[g] = si
                    slots[si].append(g)
                    placed = True
                    break
        if not placed and len(slots) < 5:
            slot_of[g] = len(slots)
            slots.append([g])
            placed = True
        # Otherwise a sixth at once (a swap mid-pull): left out, and its hits with it.
    if len(slots) < 4:
        return None

    idx = {g: i for i, g in enumerate(g for g in order if g in slot_of)}
    mlist = []
    for g in (g for g in order if g in slot_of):
        m = members[g]
        mlist.append({
            'name': m.name, 'class': guess_class(m),
            'level': round(statistics.median(m.levels)) if m.levels else 0,
            'max_health': round(statistics.median(m.health)) if m.health else 0,
            'slot': slot_of[g],
            'role': 'tank' if g == tank else 'healer' if g == healer else 'other',
            'first': round(act[g][0] - t0, 1), 'last': round(act[g][1] - t0, 1),
        })
    levels = [m['level'] for m in mlist if m['level']]
    if not levels:
        return None
    level = round(statistics.median(levels))

    out_pulls = []
    rel = lambda t: round(t - t0, 3)
    vmana = [(t, c, mx) for t, g, c, mx in mana if g == healer and span[0] - 600 <= t <= span[1] + 600]
    for i, pu in enumerate(vpulls):
        start, end = pu[0][0], pu[-1][0]
        mob_ids = []
        mob_index = {}
        hits = []
        for h in pu:
            if h[1] not in idx:
                continue
            mi = mob_index.get(h[10])
            if mi is None:
                mi = mob_index[h[10]] = len(mob_ids)
                mob_ids.append(h[10])
            hits.append([round(h[0] - start, 3), idx[h[1]], h[2], h[3], h[4], h[5], h[6], h[7], h[8], h[9], mi, h[11]])
        tank_melee = collections.Counter()
        for h in pu:
            if h[11] == 0 and h[1] in idx:
                tank_melee[idx[h[1]]] += h[2] + h[5]
        pheals = [[round(h[0] - start, 3), idx[h[2]], h[3], h[4], h[5], h[6], h[7]]
                  for h in vheals if h[1] == healer and h[2] in idx and start - 1 <= h[0] <= end + 1]
        other = collections.Counter()
        other_events = []
        for h in vheals:
            if h[1] != healer and h[2] in idx and start - 1 <= h[0] <= end + 1:
                other[idx[h[2]]] += h[5] - h[6]
                if h[5] - h[6] > 0:
                    other_events.append([round(h[0] - start, 3), idx[h[2]], h[5] - h[6]])
        gap = (vpulls[i + 1][0][0] - end) if i + 1 < len(vpulls) else None
        # Effective healing in the gap after the pull (the healer's, and the others'), by target.
        gap_end = vpulls[i + 1][0][0] - 1 if i + 1 < len(vpulls) else end + 1 + PULL_GAP
        gap_heals, gap_other = collections.Counter(), collections.Counter()
        for h in vheals:
            if h[2] in idx and end + 1 < h[0] < gap_end:
                (gap_heals if h[1] == healer else gap_other)[idx[h[2]]] += h[5] - h[6]

        def mana_near(t, before):
            best = None
            for s in vmana:
                if before and s[0] <= t and t - s[0] < 30:
                    best = s
                if not before and s[0] >= t:
                    if s[0] - t < 30:
                        best = s
                    break
            return [round(best[0] - t0, 1), best[1], best[2]] if best else None

        out_pulls.append({
            'start': rel(start), 'duration': round(end - start, 3), 'gap_after': round(gap, 1) if gap is not None else None,
            'tank': tank_melee.most_common(1)[0][0] if tank_melee else None,
            'mobs': [[mobs.get(g, ['?', 0, 0])[0], mobs.get(g, ['?', 0, 0])[1], mobs.get(g, ['?', 0, 0])[2]] for g in mob_ids],
            'hits': hits,
            'heals': pheals,
            'other_heals': {str(k): v for k, v in other.items()},
            'other_heal_events': other_events,
            'gap_heals': {str(k): v for k, v in gap_heals.items()},
            'gap_other_heals': {str(k): v for k, v in gap_other.items()},
            'mana_before': mana_near(start, True), 'mana_after': mana_near(end, True),
        })
    return {
        'id': '%s_%02d' % (stay['log'].replace('WoWCombatLog-', '').replace('.txt.xz', ''), number),
        'log': stay['log'],
        'dungeon': stay['dungeon'],
        'start': datetime.fromtimestamp(t0).isoformat(timespec='seconds'),
        'level': level,
        'duration': round(t1 - t0, 1),
        'healer': idx.get(healer) if healer in idx else None,
        'tank': idx.get(tank) if tank in idx else None,
        'members': mlist,
        'pulls': out_pulls,
        'deaths': [[rel(t), idx[g]] for t, g in deaths if g in idx and span[0] <= t <= span[1] + PULL_GAP],
        'mana': [[rel(t), c, mx] for t, c, mx in vmana if span[0] <= t <= span[1] + PULL_GAP],
        'hit_fields': ['at', 'member', 'amount', 'pre_mitigation', 'school', 'absorbed', 'blocked', 'resisted',
                       'overkill', 'crit', 'mob', 'kind (0 melee, 1 spell, 2 periodic, 3 ranged, 4 environment)'],
        'heal_fields': ['at', 'target', 'spell_id', 'spell', 'amount', 'overheal', 'crit'],
    }


def do_log(path):
    out = []
    for stay in read_log(path):
        members, hits, heals, mana, deaths, mobs = parse_stay(stay)
        for vpulls in split_visits(cut_pulls(hits)):
            if len(vpulls) < MIN_PULLS:
                continue
            v = build_visit(stay, vpulls, members, heals, mana, deaths, mobs, len(out) + 1)
            if v:
                out.append(v)
    return out


def quadfit(ps):
    """Least squares y = a x^2 + b x + c, by the normal equations."""
    S = [sum(x ** k for x, _ in ps) for k in range(5)]
    T = [sum(y * x ** k for x, y in ps) for k in range(3)]
    m = [[S[4], S[3], S[2], T[2]], [S[3], S[2], S[1], T[1]], [S[2], S[1], S[0], T[0]]]
    for i in range(3):
        piv = max(range(i, 3), key=lambda r: abs(m[r][i]))
        m[i], m[piv] = m[piv], m[i]
        for r in range(3):
            if r != i:
                f = m[r][i] / m[i][i]
                m[r] = [m[r][k] - f * m[i][k] for k in range(4)]
    return [m[i][3] / m[i][i] for i in range(3)]


def fit_curve(visits):
    """Max health by level for tanks and the others: a least-squares quadratic on each visit's
    members (their own level and median health), and the medians by level next to it."""
    pts = {'tank': [], 'other': []}
    for v in visits:
        for m in v['members']:
            if m['level'] and m['max_health']:
                pts['tank' if m['role'] == 'tank' else 'other'].append((m['level'], m['max_health']))
    out = {'note': 'Party max health by level (tools/dungeon_logs/extract.py --curve). health(L) = a*L^2 + b*L + c.',
           'fit': {}, 'by_level': {}}
    for role, ps in pts.items():
        a, b, c = quadfit(ps)
        out['fit'][role] = {'a': round(a, 4), 'b': round(b, 3), 'c': round(c, 1), 'points': len(ps),
                            'levels': [min(p[0] for p in ps), max(p[0] for p in ps)]}
        by = collections.defaultdict(list)
        for l, h in ps:
            by[l].append(h)
        for l in sorted(by):
            out['by_level'].setdefault(str(l), {})[role] = {'median': round(statistics.median(by[l])), 'n': len(by[l])}
    return out


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--out', default=DEFAULT_OUT)
    ap.add_argument('--curve', action='store_true', help='also write tools/dungeon_logs/health_curve.json')
    ap.add_argument('--only', nargs='*', help='only these log names')
    args = ap.parse_args()
    files = sorted(glob.glob(os.path.join(LOGS, '*.txt.xz')))
    if args.only:
        files = [f for f in files if os.path.basename(f) in args.only]
    with multiprocessing.Pool(min(16, os.cpu_count() or 4)) as pool:
        results = pool.map(do_log, files)
    visits = [v for r in results for v in r]
    os.makedirs(os.path.join(args.out, 'visits'), exist_ok=True)
    for f in glob.glob(os.path.join(args.out, 'visits', '*.json')):
        os.remove(f)
    index = []
    for v in visits:
        with open(os.path.join(args.out, 'visits', v['id'] + '.json'), 'w') as fh:
            json.dump(v, fh, separators=(',', ':'))
        members = v['members']
        healer = members[v['healer']] if v['healer'] is not None else None
        tank = members[v['tank']] if v['tank'] is not None else None
        index.append({
            'id': v['id'], 'dungeon': v['dungeon'], 'level': v['level'], 'start': v['start'],
            'minutes': round(v['duration'] / 60, 1), 'pulls': len(v['pulls']), 'members': len(members),
            'healer_class': healer['class'] if healer else None, 'tank_class': tank['class'] if tank else None,
            'deaths': len(v['deaths']), 'hits': sum(len(p['hits']) for p in v['pulls']),
        })
    with open(os.path.join(args.out, 'index.json'), 'w') as fh:
        json.dump(index, fh, indent=1)
    print('%d visits, %d pulls, written to %s' % (len(visits), sum(len(v['pulls']) for v in visits), args.out))
    if args.curve:
        curve = fit_curve(visits)
        with open(os.path.join(HERE, 'health_curve.json'), 'w') as fh:
            json.dump(curve, fh, indent=1)
        print('health curve:', json.dumps(curve['fit']))


if __name__ == '__main__':
    main()
