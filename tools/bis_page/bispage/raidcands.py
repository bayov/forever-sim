"""The raid drops the spec can use, for the Raids tab and its swap sims (the old combo_page/raids_cands.py).

Each candidate is one item we could wear: a boss or trash drop, or an item that a dropped token, quest
item or pattern turns into (Head of Onyxia -> For All To See -> Onyxia Tooth Pendant).

Sources, all read only:
  - BayovWikiDungeons Data.lua (wow repo): in-game boss names, drop chances, the quest chains.
  - BayovCore's raidloot.json (wow repo): foreverchanges.pro and wowtbc.gg loot, keyed by NPC.
  - assets/db_inputs/wowtbc_raid_loot.json (this repo).
  - BayovCore UpgradesBiSData.lua (wow repo): token turn-ins (Corrupted Boots of the Harbinger ->
    Spiritcaller Treads).
  - the sim's item db for slots, armor and class limits, and the BiS list for raid loot no table has.

The raids, what the spec can wear and the reagents our professions turn into gear come from the spec's
"raids" config.
"""
import json
import re

from bispage import luatab

# The item db's item types, as list slots.
SLOT_OF_TYPE = {1: 'head', 2: 'neck', 3: 'shoulder', 4: 'back', 5: 'chest', 6: 'wrist', 7: 'hands', 8: 'waist', 9: 'legs',
                10: 'feet', 11: 'finger', 12: 'trinket', 13: 'mainhand', 14: 'ranged'}
# raidloot.json's slot names, as list slots.
RL_SLOT = {'head': 'head', 'neck': 'neck', 'shoulder': 'shoulder', 'back': 'back', 'chest': 'chest', 'wrist': 'wrist',
           'hands': 'hands', 'waist': 'waist', 'legs': 'legs', 'feet': 'feet', 'finger': 'finger', 'trinket': 'trinket',
           'two-hand': 'mainhand', 'one-hand': 'mainhand', 'main hand': 'mainhand', 'relic': 'ranged'}
ARMOR_NAMES = {1: 'cloth', 2: 'leather', 3: 'mail', 4: 'plate'}
FACTION_ID = {'Horde': 1, 'Alliance': 2}
OTHER_SIDE = {'Horde': 'Alliance', 'Alliance': 'Horde'}


def raid_aliases(raids):
    """{raid name as other sources write it: wiki key}: the name with and without "The "."""
    out = {}
    for r in raids:
        if r['key'] == '?':
            continue
        out[r['name']] = r['key']
        out[re.sub(r'^The ', '', r['name'])] = r['key']
    return out


def raid_note_re(raids):
    """A regex for a list note that starts with a raid's name ("Hyjal Summit, Bandalar (...)")."""
    names = sorted({re.sub(r'^The ', '', r['name']) for r in raids if r['key'] != '?'}, key=len, reverse=True)
    return '(' + '|'.join('(?:The )?' + re.escape(n) for n in names) + ')'


def usable(iid, db, rl_items, u, side):
    """(list slot, None) when the spec can wear the item, or (None, why not). u is the "usable" config."""
    armor_ok = set(u['armor'])
    x = db.get(iid)
    if x:
        al = x.get('classAllowlist')
        if al and u['class_id'] not in al:
            return None, 'class'
        if x.get('factionRestriction') == FACTION_ID[OTHER_SIDE[side]]:
            return None, OTHER_SIDE[side]
        t = x['type']
        if t == 13:
            if x.get('weaponType') not in u['weapon_types']:
                return None, 'weapon type'
            if x.get('handType') == 3 and not u.get('off_hand'):
                return None, 'off hand only'
        if t == 14 and x.get('rangedWeaponType') not in u['ranged_types']:
            return None, 'ranged'
        if x.get('armorType') in ARMOR_NAMES and x['armorType'] not in armor_ok:
            return None, ARMOR_NAMES[x['armorType']]
        if t not in SLOT_OF_TYPE:
            return None, 'not gear'
        return SLOT_OF_TYPE[t], None
    it = rl_items.get(str(iid))
    if not it or not it.get('slot'):
        return None, 'not gear'
    cl = it.get('classes')
    if cl and u['class'] not in [c.lower() for c in cl]:
        return None, 'class'
    if it.get('type') in ARMOR_NAMES.values() and it['type'] not in {ARMOR_NAMES[a] for a in armor_ok}:
        return None, it['type']
    if it['slot'] in ('two-hand', 'one-hand', 'main hand') and it.get('type') not in u['weapon_names']:
        return None, 'weapon type'
    if it['slot'] == 'relic' and it.get('type') not in u['ranged_names']:
        return None, 'ranged'
    if it['slot'] not in RL_SLOT:
        return None, 'slot ' + it['slot']
    return RL_SLOT[it['slot']], None


def candidates(ctx):
    """(candidates, dropped). A candidate is {raid, id, name, slot, bosses, way, via, insim, chance or
    unknown}. dropped lists (raid, item, why, note) for what the spec can't use."""
    cfg = ctx.spec['raids']
    raids = cfg['list']
    side = ctx.spec['plan'].get('side', 'Horde')
    wiki = luatab.parse_assign(ctx.wow_path(cfg['wiki_data']), 'BayovWikiDungeonsData')
    bd = luatab.parse_assign(ctx.wow_path(cfg['bis_data']), 'NS.UpgradesBiSData')
    rl = json.load(open(ctx.wow_path(cfg['raidloot'])))
    wt = json.load(open(ctx.path(cfg['wowtbc_loot'])))['items']
    db = ctx.db
    lst = ctx.list
    qsteps = {k: luatab.parse(v) for k, v in wiki['questSteps'].items()}
    alias = raid_aliases(raids)
    keys = [r['key'] for r in raids if r['key'] != '?']
    u = cfg['usable']

    def name_of(iid):
        if iid in db:
            return db[iid]['name']
        it = rl['items'].get(str(iid))
        return it['name'] if it else str(iid)

    # drops: raid -> item -> [boss, ...], the wiki's in-game names first
    drops = {k: {} for k in keys}
    chance = {}
    dungeons = {k: luatab.parse(wiki['dungeons'][k]) for k in keys}
    for key in keys:
        npc = {}
        for b in dungeons[key].get('bosses') or []:
            name = 'Trash' if b.get('trash') else b['name']
            if b.get('npc'):
                npc[str(b['npc'])] = name
            for l in b.get('loot') or []:
                drops[key].setdefault(l[0], [])
                if name not in drops[key][l[0]]:
                    drops[key][l[0]].append(name)
                if l[1]:
                    chance[(key, l[0])] = l[1]
        for bk, ids in rl['loot'].get(key, {}).items():
            name = 'Trash' if bk == 'trash' else npc.get(bk, bk)
            for i in ids:
                v = drops[key].setdefault(i, [])
                if name not in v:
                    v.append(name)
    for x in wt:
        key = alias.get(x['raid'])
        if key in drops:
            v = drops[key].setdefault(x['id'], [])
            if x['boss'] not in v:
                v.append(x['boss'])

    # what a dropped item turns into: item -> [(result, way)]
    turns = {}
    for key in keys:
        for q in dungeons[key].get('quests') or []:
            frm = q.get('from') or {}
            if frm.get('kind') != 'item' or q.get('side') not in (None, 'B', side[0]):
                continue
            chain = q.get('chain') or []
            after = chain[chain.index(q['id']):] if q['id'] in chain else [q['id']]
            for qid in after:
                r = wiki['questRewards'].get(qid) or {}
                for i in (r.get('choices') or []) + (r.get('items') or []):
                    turns.setdefault(frm['id'], []).append((i, qsteps.get(qid, {}).get('name') or q['name']))
    for iid, srcs in bd['sources'].items():
        for s in srcs:
            if s[0] == 'token':
                turns.setdefault(s[4], []).append((iid, 'From ' + s[1]))
    for k, v in (cfg.get('craft_from') or {}).items():
        for i in v:
            turns.setdefault(int(k), []).append((i, 'From ' + name_of(int(k))))
    for key in keys:
        for i in drops[key]:
            it = rl['items'].get(str(i)) or {}
            n = it.get('name') or name_of(i)
            m = re.match(r'(Pattern|Schematic|Plans|Formula): (.*)', n)
            if m:
                made = [x['id'] for x in db.values() if x['name'] == m.group(2) and any('crafted' in s for s in x.get('sources') or [])]
                for r in made:
                    turns.setdefault(i, []).append((r, 'From ' + n))

    cands, dropped = [], []
    seen = set()
    rname = {r['key']: r['name'] for r in raids}
    for key in keys:
        for i, bosses in drops[key].items():
            if i in turns:
                for r, way in turns[i]:
                    slot, why = usable(r, db, rl['items'], u, side)
                    if why:
                        dropped.append((rname[key], name_of(r), why, 'via ' + name_of(i)))
                        continue
                    if (key, r, i) in seen:
                        continue
                    seen.add((key, r, i))
                    cands.append(dict(raid=key, id=r, name=name_of(r), slot=slot, bosses=bosses, way=way, via=i, insim=r in db))
                continue
            slot, why = usable(i, db, rl['items'], u, side)
            if why:
                dropped.append((rname[key], name_of(i), why, ''))
                continue
            cands.append(dict(raid=key, id=i, name=name_of(i), slot=slot, bosses=bosses, way=None, via=None, insim=i in db,
                              chance=chance.get((key, i))))

    # BiS list entries that are raid loot but in no loot table: under their raid with the boss the note
    # names, or "Boss unknown", or in "Raid unknown". Tier pieces whose token has no known drop come in
    # here too, with the token as their way.
    token_of = {iid: s for iid, srcs in bd['sources'].items() for s in srcs if s[0] == 'token'}
    have = {c['id'] for c in cands}
    names = {(c['raid'], c['name']) for c in cands}
    note_re = re.compile(raid_note_re(raids) + r'(?:, ([^(·]+?) \()?')
    for v in lst['slots'].values():
        for e in v:
            n = e.get('note', '')
            if e['id'] in have:
                continue
            m = note_re.match(n)
            key, boss = None, 'Boss unknown'
            if m:
                key = alias[re.sub(r'^The ', '', m.group(1))]
                boss = (m.group(2) or 'Boss unknown').strip()
            elif 'raid loot by its item ID' in n:
                key = '?'
            if not key or 'needs ' in n:
                continue  # Forest Defender's Axe: a craft from disenchanted raid items, not a drop
            slot, why = usable(e['id'], db, rl['items'], u, side)
            if why:
                continue
            if (key, e['name']) in names:
                # Spiritcaller Treads 273935 (item level 60): an older copy of the token piece 280953.
                dropped.append((key, e['name'], 'older copy', str(e['id'])))
                continue
            tk = token_of.get(e['id'])
            have.add(e['id'])
            names.add((key, e['name']))
            cands.append(dict(raid=key, id=e['id'], name=e['name'], slot=slot, bosses=[boss], way=('From ' + tk[1]) if tk else None,
                              via=tk[4] if tk else None, insim=e['id'] in db, unknown=boss == 'Boss unknown'))
    return cands, dropped


def inputs(ctx):
    """The files the candidates come from, for the raids_sim step's cache key."""
    cfg = ctx.spec['raids']
    return [ctx.wow_path(cfg['wiki_data']), ctx.wow_path(cfg['bis_data']), ctx.wow_path(cfg['raidloot']),
            ctx.path(cfg['wowtbc_loot']), ctx.path('assets/database/db.json'), ctx.list_path, cfg, ctx.spec['plan'].get('side')]
