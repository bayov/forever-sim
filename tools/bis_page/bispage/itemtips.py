"""Forever item tooltips (HTML) for the page: ctx.item_tip(id) (core.py) builds them with Builder.

Sources, in order of trust:
  1. Forever client tables (wago, the spec's client_build): ItemEffect + spell text rendered by
     tools/sources/spelltext.py, ItemSet + ItemSetSpell for set bonuses. Wins over everything for effect text.
  2. Wowhead Forever tooltip (nether.wowhead.com/forever/tooltip/item/<id>?dataEnv=16), cached by ctx.wowhead_item.
     Layout, bind, unique, stat lines. Its proc numbers are level scaled (Blackrock Slicer "2692 damage"), so the
     client text replaces them.
  3. db.json (the sim): cross-checked against 2, and used for items Wowhead lacks.
  4. Classic text (assets/db_inputs/wowhead_item_tooltips.csv) only when nothing else has the effect: marked with
     a last dim line "Effect text from Classic".
Moved from the Enhancement page's forever_tips.py (2026-12-27) with its rules unchanged.
"""
import csv
import difflib
import html
import json
import os
import re
import sys

from bispage import core

R = core.REPO
wago = core.import_repo_tool('tools/sources', 'wago')
spelltext = core.import_repo_tool('tools/sources', 'spelltext')
B = '1.60.1.71309'  # set by Builder from the spec's client_build
CLASSIC_NOTE = '<span class="dim">Effect text from Classic</span>'

STAT = ['Strength', 'Agility', 'Stamina', 'Intellect', 'Spirit', 'SpellPower', 'ArcanePower', 'FirePower', 'FrostPower', 'HolyPower',
        'NaturePower', 'ShadowPower', 'MP5', 'SpellHit', 'SpellCrit', 'SpellHaste', 'SpellPenetration', 'AttackPower', 'MeleeHit',
        'MeleeCrit', 'MeleeHaste', 'ArmorPenetration', 'Expertise', 'Mana', 'Energy', 'Rage', 'Armor', 'RangedAttackPower', 'Defense',
        'Block', 'BlockValue', 'Dodge', 'Parry', 'Resilience', 'Health', 'ArcaneResistance', 'FireResistance', 'FrostResistance',
        'NatureResistance', 'ShadowResistance', 'BonusArmor', 'HealingPower', 'SpellDamage', 'FeralAttackPower']
HIT_PER_PCT, CRIT_PER_PCT = 10.0, 14.0   # sim/core/ruleset.go: Forever has no rating, these turn the stored rating back to percent
ITEM_SLOT = {1: 'Head', 2: 'Neck', 3: 'Shoulder', 4: 'Back', 5: 'Chest', 6: 'Wrist', 7: 'Hands', 8: 'Waist', 9: 'Legs', 10: 'Feet',
             11: 'Finger', 12: 'Trinket', 13: 'Weapon', 14: 'Ranged'}
ARMOR = {1: 'Cloth', 2: 'Leather', 3: 'Mail', 4: 'Plate'}
WEAPON = {1: 'Axe', 2: 'Dagger', 3: 'Fist Weapon', 4: 'Mace', 5: 'Held In Off-hand', 6: 'Polearm', 7: 'Shield', 8: 'Staff', 9: 'Sword'}
HAND = {1: 'Main Hand', 2: 'One-Hand', 3: 'Off Hand', 4: 'Two-Hand'}
RANGED = {1: 'Bow', 2: 'Crossbow', 3: 'Gun', 4: 'Idol', 5: 'Libram', 6: 'Thrown', 7: 'Totem', 8: 'Wand', 9: 'Sigil'}


def esc(s):
    return html.escape(s, quote=False)


def plain(t):
    t = re.sub(r'<!--.*?-->', '', t)
    t = re.sub(r'<[^>]+>', '', t)
    return re.sub(r'\s+', ' ', html.unescape(t).replace('\xa0', ' ')).strip()


def fnum(v):
    return str(int(v)) if float(v).is_integer() else ('%.1f' % v).rstrip('0').rstrip('.')


# ---------------------------------------------------------------- wowhead Forever tooltip -> parts
def parse_wh(tip):
    tip = re.sub(r'<div class="whtt-(?:sellprice|extra)[^>]*>.*?</div>', '', tip, flags=re.S)
    p = {'name': plain(re.search(r'<b class="q\d">(.*?)</b>', tip).group(1)),
         'q': int(re.search(r'<b class="q(\d)">', tip).group(1))}
    m = re.search(r'<!--bo-->(.*?)<!--ue-->', tip, re.S)
    p['bind'] = [plain(x) for x in re.split(r'<br ?/?>', m.group(1)) if plain(x)] if m else []
    m = re.search(r'<table width="100%"><tr><td>(.*?)</td><th>(.*?)</th></tr></table>', tip, re.S)
    p['slot'] = (plain(m.group(1)), plain(m.group(2))) if m else None
    m = re.search(r'<!--dmg-->(.*?)</span>', tip)
    p['dmg'] = plain(m.group(1)) if m else None
    m = re.search(r'<!--spd-->([\d.]+)', tip)
    p['speed'] = m.group(1) if m else None
    m = re.search(r'<!--dps-->(\(.*?\))', tip)
    p['dps'] = m.group(1) if m else None
    m = re.search(r'<span class="q"><br>Item Level <!--ilvl-->(\d+)', tip)
    p['ilvl'] = int(m.group(1)) if m else None
    tables = re.split(r'</td></tr></table><table><tr><td>', tip)
    b1 = tables[0]
    b2 = tables[1] if len(tables) > 1 else ''
    m = re.search(r'Classes: (.*?)</div>', b1, re.S)
    p['classes'] = plain(m.group(1)) if m else None
    b1 = re.sub(r'<div class="wowhead-tooltip-item-classes">.*?</div>', '', b1, flags=re.S)
    b1 = re.sub(r'<table.*?</table>', '', b1, flags=re.S)
    b1 = re.sub(r'<!--dps-->\(.*?\)', '', b1)
    b1 = re.sub(r'<!--nstart-->.*?<!--nend-->|<!--bo-->.*?<!--ue-->', '', b1, flags=re.S)
    b1 = re.sub(r'<span class="q"><br>Item Level.*?</span>', '', b1)
    stats = []
    for part in re.split(r'<br ?/?>', b1):
        txt = plain(part)
        if not txt or txt.startswith('Durability') or txt.startswith('Unique'):
            continue
        g = 'class="q2"' in part
        stats.append(('g' if g else 'w', txt))
    p['stats'] = stats
    m = re.search(r'Requires Level <!--rlvl-->(\d+)', b2)
    p['req'] = int(m.group(1)) if m else None
    sm = re.search(r'<br ?/?><br ?/?><span class="q"><a href="/forever/item-set=(\d+)/[^"]*" class="q">(.*?)</a> \((\d+)/(\d+)\)</span>(.*)', b2, re.S)
    p['set'] = None
    if sm:
        rest = sm.group(5)
        pieces = [plain(x) for x in re.findall(r'<span><!--si[^>]*-->(.*?)</span>', rest, re.S)]
        bon = [(int(a), plain(t)) for a, t in re.findall(r'\((\d+)\) Set : (.*?)</span>(?=<br|</span>)', rest, re.S)]
        p['set'] = {'id': int(sm.group(1)), 'name': plain(sm.group(2)), 'pieces': pieces, 'bonus': bon}
        b2 = b2[:sm.start()]
    b2 = re.sub(r'Requires Level <!--rlvl-->\d+', '', b2)
    eff, other = [], []
    for part in re.split(r'<br ?/?>', b2):
        txt = plain(part)
        if not txt or txt.startswith('Added in Season of Discovery'):
            continue
        if re.match(r'(Equip|Use|Chance on hit):', txt):
            eff.append(txt)
        else:
            other.append(('q' if 'class="q"' in part else 'w', txt))
    p['eff'], p['other'] = eff, other
    return p


# ---------------------------------------------------------------- client tables
ixe, ie, itemsets, setspells = {}, {}, {}, {}
SPD = {'0': 'Use', '1': 'Equip', '2': 'Chance on hit'}


def load_client():
    for r in wago.rows('ItemXItemEffect', B):
        ixe.setdefault(int(r['ItemID']), []).append(int(r['ItemEffectID']))
    for r in wago.rows('ItemEffect', B):
        ie[int(r['ID'])] = r
    for r in wago.rows('ItemSet', B):
        itemsets[int(r['ID'])] = r
    for r in wago.rows('ItemSetSpell', B):
        setspells.setdefault(int(r['ItemSetID']), []).append(r)


def client_effects(item_id):
    """[(trigger prefix, rendered text)] of the item's Forever client effects that have text."""
    out = []
    for e in (ie[x] for x in ixe.get(item_id, []) if x in ie):
        pre = SPD.get(e['TriggerType'])
        d = spelltext.description(int(e['SpellID']), B).strip()
        if pre and d:
            out.append((pre, re.sub(r'\s+', ' ', d.replace('\xa0', ' '))))
    return out


PROC = re.compile(r'\s*\(Proc chance:[^)]*\)')
COOLDOWN = re.compile(r'\s*\((?:\d+ (?:Min|Sec)[^)]*Cooldown)\)$')


def merge_effects(wh_lines, cl, flags):
    """wowhead's effect lines, with the client's text where it differs (wowhead scales proc numbers by level).

    A client effect is matched to the wowhead line with the same trigger word and the most similar text. The
    "(Proc chance: ..)" note is wowhead's own and not in the client text, so it is dropped. The cooldown note stays."""
    out = [PROC.sub('', l) for l in wh_lines]
    used = set()
    for pre, d in cl:
        best, score = None, 0.0
        for n, line in enumerate(out):
            if n in used or not line.startswith(pre + ':'):
                continue
            core = COOLDOWN.sub('', line[len(pre) + 2:])
            r = difflib.SequenceMatcher(None, core, d).ratio()
            if r > score:
                best, score = n, r
        if best is None or score < 0.55:
            if pre != 'Equip' or score:
                flags.append(f'client effect not found in wowhead text: {pre}: {d}')
            continue
        used.add(best)
        if '?' in d:
            flags.append('client text has an unfilled value, wowhead text kept: ' + d)
            continue
        line = out[best]
        cd = COOLDOWN.search(line)
        core = COOLDOWN.sub('', line[len(pre) + 2:])
        if core != d:
            out[best] = f'{pre}: {d}' + (cd.group(0) if cd else '')
    return out


# ---------------------------------------------------------------- db.json stats as lines, and as a dict to compare
def db_stat_dict(it):
    s = {STAT[i]: v for i, v in enumerate(it['stats']) if v and i < len(STAT)}
    crit = (s.pop('MeleeCrit', 0) + s.pop('SpellCrit', 0)) + (it.get('critRating') or 0) / CRIT_PER_PCT
    hit = (s.pop('MeleeHit', 0) + s.pop('SpellHit', 0)) + (it.get('hitRating') or 0) / HIT_PER_PCT
    if crit:
        s['Crit%'] = round(crit, 2)
    if hit:
        s['Hit%'] = round(hit, 2)
    return s


WH_PATTERNS = [
    (r'^([\d,]+) Armor$', 'Armor'), (r'^\+([\d,]+) Armor$', 'BonusArmor'),
    (r'^\+(\d+) (Strength|Agility|Stamina|Intellect|Spirit)$', None),
    (r'^\+(\d+) (Arcane|Fire|Frost|Nature|Shadow) Resistance$', 'res'),
    (r'^(?:Equip: )?Restores \+?(\d+) mana per 5 sec\.$', 'MP5'),
    (r'^Equip: Increases damage and healing done by magical spells and effects by up to (\d+)\.$', 'SpellPower'),
    (r'^Equip: Increases damage done by (Arcane|Fire|Frost|Holy|Nature|Shadow) spells and effects by up to (\d+)\.$', 'power'),
    (r'^Equip: Increases healing done by up to (\d+) and damage done by up to (\d+) for all magical spells and effects\.$', 'heal+dmg'),
    (r'^Equip: Increases healing done by spells and effects by up to (\d+)\.$', 'HealingPower'),
    (r'^Equip: \+(\d+) Attack Power\.$', 'AttackPower'),
    (r'^Equip: Improves your chance to get a critical strike .*?by ([\d.]+)%\.$', 'Crit%'),
    (r'^Equip: Improves your chance to get a Critical Strike .*?by ([\d.]+)%\.$', 'Crit%'),
    (r'^Equip: Improves your chance to hit .*?by ([\d.]+)%\.$', 'Hit%'),
    (r'^Equip: Reduces chance to be Dodged or Parried by ([\d.]+)%\.$', 'Expertise'),
    (r'^Equip: Increases your chance to dodge an attack by ([\d.]+)%\.$', 'Dodge'),
    (r'^Equip: Increases your chance to Dodge an attack by ([\d.]+)%\.$', 'Dodge'),
    (r'^Equip: Increases your chance to parry an attack by ([\d.]+)%\.$', 'Parry'),
    (r'^Equip: Increases your chance to Parry an attack by ([\d.]+)%\.$', 'Parry'),
    (r'^Equip: Increased Defense \+(\d+)\.$', 'Defense'),
    (r'^Equip: Your spells pierce (\d+) Magical Resistance\.$', 'SpellPenetration'),
    (r'^Equip: Increases your attack and casting speed by (\d+)%\.$', 'Haste'),
]


def wh_stat_dict(p):
    """The stat part of a wowhead Forever tooltip as the same dict the db gives. Returns (dict, effect lines left over)."""
    d, left = {}, []
    lines = [t for _, t in p['stats']] + p['eff']
    for t in lines:
        for pat, key in WH_PATTERNS:
            m = re.match(pat, t)
            if not m:
                continue
            if key is None:
                d[m.group(2)] = d.get(m.group(2), 0) + int(m.group(1))
            elif key == 'res':
                d[m.group(2) + 'Resistance'] = int(m.group(1))
            elif key == 'power':
                d[m.group(1) + 'Power'] = int(m.group(2))
            elif key == 'heal+dmg':
                d['SpellPower'], d['HealingPower'] = int(m.group(2)), int(m.group(1)) - int(m.group(2))
            elif key in ('Armor', 'BonusArmor'):
                d[key] = int(m.group(1).replace(',', ''))
            elif key in ('Crit%', 'Hit%'):
                d[key] = round(d.get(key, 0) + float(m.group(1)), 2)
            else:
                d[key] = float(m.group(1)) if '.' in m.group(1) else int(m.group(1))
            break
        else:
            left.append(t)
    return d, left


def compare(it, p):
    diffs = []
    a = db_stat_dict(it)
    b, left = wh_stat_dict(p)
    if a.get('RangedAttackPower') == a.get('AttackPower') or not b.get('AttackPower'):
        a.pop('RangedAttackPower', None)   # db mirrors AP into ranged AP
    for k in sorted(set(a) | set(b)):
        if k == 'Haste':
            continue
        if k not in b and any(re.search(r'(?<!\d)%s(?!\d)' % fnum(a[k]), t) for t in left):
            continue   # wowhead has the value in an effect sentence we do not parse
        if abs(float(a.get(k, 0)) - float(b.get(k, 0))) > 0.011:
            diffs.append(f'{k}: db {a.get(k, 0)} / client-wowhead {b.get(k, 0)}')
    if it.get('requiredLevel') and p['req'] and it['requiredLevel'] != p['req']:
        diffs.append(f"requiredLevel: db {it['requiredLevel']} / {p['req']}")
    if p['ilvl'] and it.get('ilvl') != p['ilvl']:
        diffs.append(f"ilvl: db {it.get('ilvl')} / {p['ilvl']}")
    if it.get('quality') != p['q']:
        diffs.append(f"quality: db {it.get('quality')} / {p['q']}")
    if it.get('weaponDamageMax'):
        want = f"{fnum(it['weaponDamageMin'])} - {fnum(it['weaponDamageMax'])} Damage"
        if want != p['dmg']:
            diffs.append(f"damage: db {want} / {p['dmg']}")
        if p['speed'] and abs(float(p['speed']) - it['weaponSpeed']) > 0.005:
            diffs.append(f"speed: db {it['weaponSpeed']} / {p['speed']}")
    return diffs


# ---------------------------------------------------------------- fallback straight from db.json
def db_lines(it):
    """white stat lines + green Equip lines from db.json, in game wording."""
    s = {STAT[i]: v for i, v in enumerate(it['stats']) if v and i < len(STAT)}
    white, green = [], []
    if s.get('Armor'):
        white.append(f"{fnum(s['Armor'])} Armor")
    for k in ('Strength', 'Agility', 'Stamina', 'Intellect', 'Spirit'):
        if s.get(k):
            white.append(f'+{fnum(s[k])} {k}')
    if s.get('BonusArmor'):
        white.append(f"+{fnum(s['BonusArmor'])} Armor")
    for k in ('Arcane', 'Fire', 'Frost', 'Nature', 'Shadow'):
        if s.get(k + 'Resistance'):
            white.append(f"+{fnum(s[k + 'Resistance'])} {k} Resistance")
    crit = s.get('MeleeCrit', 0) + s.get('SpellCrit', 0) + (it.get('critRating') or 0) / CRIT_PER_PCT
    hit = s.get('MeleeHit', 0) + s.get('SpellHit', 0) + (it.get('hitRating') or 0) / HIT_PER_PCT
    if crit:
        green.append('Equip: Improves your chance to get a critical strike by %.1f%%.' % crit)
    if hit:
        green.append('Equip: Improves your chance to hit by %.1f%%.' % hit)
    if s.get('Expertise'):
        green.append('Equip: Reduces chance to be Dodged or Parried by %.1f%%.' % s['Expertise'])
    if s.get('AttackPower'):
        green.append(f"Equip: +{fnum(s['AttackPower'])} Attack Power.")
    if s.get('SpellPower'):
        green.append(f"Equip: Increases damage and healing done by magical spells and effects by up to {fnum(s['SpellPower'])}.")
    for k in ('Arcane', 'Fire', 'Frost', 'Holy', 'Nature', 'Shadow'):
        if s.get(k + 'Power'):
            green.append(f"Equip: Increases damage done by {k} spells and effects by up to {fnum(s[k + 'Power'])}.")
    if s.get('MP5'):
        green.append(f"Equip: Restores {fnum(s['MP5'])} mana per 5 sec.")
    if s.get('Dodge'):
        green.append(f"Equip: Increases your chance to dodge an attack by {fnum(s['Dodge'])}%.")
    if s.get('Parry'):
        green.append(f"Equip: Increases your chance to parry an attack by {fnum(s['Parry'])}%.")
    if s.get('Defense'):
        green.append(f"Equip: Increased Defense +{fnum(s['Defense'])}.")
    if s.get('SpellPenetration'):
        green.append(f"Equip: Your spells pierce {fnum(s['SpellPenetration'])} Magical Resistance.")
    return white, green


def db_slot(it):
    t = it.get('type')
    if t == 13:
        return HAND.get(it.get('handType'), 'Weapon'), WEAPON.get(it.get('weaponType'), '')
    if t == 14:
        rt = it.get('rangedWeaponType')
        return ('Relic' if rt in (4, 5, 7, 9) else 'Ranged'), RANGED.get(rt, '')
    return ITEM_SLOT.get(t, ''), ARMOR.get(it.get('armorType'), '')


# ---------------------------------------------------------------- set bonuses
def set_block(p, flags):
    st = p['set']
    sid = st['id']
    name = st['name']
    pieces = st['pieces']
    bonus = dict(st['bonus'])
    cl = {}
    for r in setspells.get(sid, []):
        d = spelltext.description(int(r['SpellID']), B).strip()
        d = re.sub(r'\s+', ' ', d.replace('\xa0', ' '))
        if d and '?' not in d:
            cl[int(r['Threshold'])] = d
        elif d:
            flags.append(f'set {sid} {int(r["Threshold"])}pc client text unfilled: {d}')
    if sid in itemsets and itemsets[sid]['Name_lang'] and itemsets[sid]['Name_lang'] != name:
        flags.append(f"set name client {itemsets[sid]['Name_lang']} / wowhead {name}")
    for th, d in cl.items():
        w = PROC.sub('', bonus.get(th, ''))
        if w and w != d and not (w.startswith(d) or d.startswith(w)):
            flags.append(f'set {sid} {th}pc: client "{d}" / wowhead "{bonus[th]}"')
        bonus[th] = d
    lines = [f'{name} (0/{len(pieces)})'] + [f'&nbsp;&nbsp;{esc(x)}' for x in pieces]
    lines[0] = esc(lines[0])
    lines += ['']
    lines += [esc(f'({th}) Set: {t}') for th, t in sorted(bonus.items())]
    return '<span class="dim">' + '<br>'.join(lines) + '</span>'


# ---------------------------------------------------------------- build
def tooltip(it, p, classic, flags, diffs_out):
    iid = it['id']
    parts = []          # html strings, joined with <br> except tables
    classic_used = False

    def line(t=''):
        parts.append(('t', t))

    name = esc(p['name'] if p else it['name'])
    q = p['q'] if p else it['quality']
    parts.append(('t', f'<b class="q{q}">{name}</b>'))
    if p:
        for b in p['bind']:
            line(esc(b))
        left, right = p['slot'] if p['slot'] else db_slot(it)
        dbl, dbr = db_slot(it)
        if (left, right) != (dbl, dbr):
            flags.append(f'slot/type: db {dbl}/{dbr} / wowhead {left}/{right}')
        stats = p['stats']
        eff_wh = p['eff']
    else:
        if classic is not None and classic['bind']:
            for b in classic['bind']:
                line(esc(b))
        else:
            if it.get('bindOnPickup'):
                line('Binds when picked up')
            if it.get('unique'):
                line('Unique')
        left, right = db_slot(it)
        white, green = db_lines(it)
        stats = [('w', x) for x in white] + [('g', x) for x in green]
        eff_wh = []
    if left:
        parts.append(('tab', f'<table width="100%"><tr><td>{esc(left)}</td><th>{esc(right)}</th></tr></table>' if right else None))
        if not right:
            parts[-1] = ('t', esc(left))
    if it.get('weaponDamageMax'):
        sp = p['speed'] if p and p['speed'] else '%.2f' % it['weaponSpeed']
        dmg = p['dmg'] if p and p['dmg'] else f"{fnum(it['weaponDamageMin'])} - {fnum(it['weaponDamageMax'])} Damage"
        parts.append(('tab', f'<table width="100%"><tr><td>{esc(dmg)}</td><th>Speed {sp}</th></tr></table>'))
        dps = p['dps'] if p and p['dps'] else '(%.1f damage per second)' % ((it['weaponDamageMin'] + it['weaponDamageMax']) / 2 / it['weaponSpeed'])
        line(esc(dps))
    for kind, t in stats:
        if kind == 'g':
            t = re.sub(r'^Restores \+?(\d+) mana per 5 sec\.$', r'Equip: Restores \1 mana per 5 sec.', t)
            line(f'<span class="q2">{esc(t)}</span>')
        else:
            line(esc(t))
    if p and p['classes']:
        line(esc('Classes: ' + p['classes']))

    # effects
    cl = client_effects(iid)
    if p:
        effs = merge_effects(eff_wh, cl, flags)
    else:
        effs = []
        for pre, d in cl:
            effs.append(f'{pre}: {d}')
        if classic is not None and not cl:
            # Classic's Equip lines that only repeat a stat db.json already prints are not effects
            cl_eff = [PROC.sub('', e) for e in classic['eff'] if not any(re.match(pat, e) for pat, _ in WH_PATTERNS)]
            if cl_eff:
                effs = cl_eff
                classic_used = True
    # classic only effects for wowhead-less items: client first, Classic's text only for what the client lacks
    for e in effs:
        line(f'<span class="q2">{esc(e)}</span>')
    if p and p['req']:
        pass
    req = (p['req'] if p and p['req'] else it.get('requiredLevel'))
    if req:
        line(f'Requires Level {req}')
    if p:
        for k, t in p['other']:
            line(f'<span class="q">{esc(t)}</span>' if k == 'q' else esc(t))
    if it.get('unique') and p and not any(b.startswith('Unique') for b in p['bind']):
        flags.append('db says unique, wowhead tooltip has no Unique line')
    if p and p['set']:
        line('')
        line(set_block(p, flags))
    if classic_used:
        line(CLASSIC_NOTE)
    out = ''
    prev_tab = True
    for kind, t in parts:
        if t is None:
            continue
        if kind == 'tab':
            out += t
            prev_tab = True
        else:
            if not prev_tab:
                out += '<br>'
            out += t
            prev_tab = False
    return out, classic_used


class Builder:
    """Tooltips for one build: loads the client tables and the Classic text once."""

    def __init__(self, ctx):
        global B
        B = ctx.spec.get('client_build', B)
        self.ctx = ctx
        load_client()
        self.classic = {}
        for ln in open(R + '/assets/db_inputs/wowhead_item_tooltips.csv'):
            i, _, j = ln.rstrip('\n').partition(',')
            if i.isdigit():
                self.classic[int(i)] = j
        self.memo = {}
        self.diffs, self.flags = {}, {}

    def tip(self, iid):
        if iid in self.memo:
            return self.memo[iid]
        it = self.ctx.db.get(iid)
        j = self.ctx.wowhead_item(iid)
        p = parse_wh(j['tooltip']) if j else None
        c = None
        if iid in self.classic:
            try:
                c = parse_wh(json.loads(self.classic[iid])['tooltip'])
            except (ValueError, KeyError, AttributeError):
                c = None
        flags = []
        if it is None:
            # not in the sim's db: Wowhead's own tooltip as is
            t = j['tooltip'] if j else ''
            self.memo[iid] = t
            return t
        if p:
            d = compare(it, p)
            if d:
                self.diffs[iid] = {'name': it['name'], 'diffs': d}
        t, _ = tooltip(it, p, c, flags, self.diffs)
        if not p:
            flags.append('not in wowhead Forever: built from db.json + client tables')
        if flags:
            self.flags[iid] = {'name': it['name'], 'flags': flags}
        self.memo[iid] = t
        return t
