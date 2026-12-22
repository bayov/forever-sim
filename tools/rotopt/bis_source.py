#!/usr/bin/env python3
"""Split each BiS list entry's note into the short lines the BiS views show.

    python3 tools/rotopt/bis_source.py                 # every ui/*/bis/*.bis.json
    python3 tools/rotopt/bis_source.py <list.bis.json> ...

A list entry's `note` is the hand check's text (phase0_content.json, through
item_pool.json): where the item comes from, which site said so, when Forever
revealed it and where its stats came from, all joined by " · ". BayovCore's BiS
tab and the Enhancement page showed it whole under each item, which was far too
long (user, 2026-12-22). So we write three short fields next to it:

- `source`: where the item comes from, and nothing else. "Barrow Deeps - Ravus
  and Darlissa" for a boss drop, "Barrow Deeps" when the boss isn't known, or the
  plain source for the rest ("Quest: For All To See", "Leatherworking 300",
  "Pix Xizzix").
- `caveat`: a few words on what changes whether we can get the item or trust its
  source ("source unknown", "AB unconfirmed", "needs raid essence", "75 Reals").
  The views show it dim after the source.
- `detail`: the bookkeeping, for the item's tooltip only ("revealed 2026-12-15 ·
  stats from client build 71427").

None of them name a third party site (wowtbc.gg, AllTheThings, AtlasLoot,
foreverchanges.pro, Wowhead, Warcraft Logs, guide sites): the user doesn't care
which site said where an item drops, so a part that is only about a site goes.
The note itself stays as it was, since bis.py reads prices and quests out of it.

When the note says nothing about the source (or there is no note), the item
pool's sources give it ("Scholomance - Darkmaster Gandling").

The rules read the notes as the hand check writes them. A part no rule knows
goes to `detail`, so the row only ever grows by what a rule lets through.
"""
import glob
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
POOL = os.path.join(HERE, 'item_pool.json')

SEP = ' · '

# Words that name a third party site. A part that still names one after we cut
# its site parentheses is dropped.
SITE = re.compile(r"wowtbc|AllTheThings|AtlasLoot|foreverchanges|[Ww]owhead|Warcraft Logs|method\.gg|icy-veins"
                  r"|item_pool|\bguides? (item|alt|pick)\b|\bguide's\b")

# Instances whose name can stand first in a "Zone, Boss" part. The pool's raid
# and dungeon sources add the rest (zones()).
ZONES = {"Barrow Deeps", "Hyjal Summit", "Onyxia's Lair", "Lower Blackrock Spire", "Upper Blackrock Spire",
         "Blackrock Spire", "Blackrock Depths", "Dire Maul", "Dire Maul East", "Dire Maul North",
         "Dire Maul West", "Scholomance", "Stratholme", "Blackmaw Hold", "Sunken Temple", "Molten Core",
         "Zul'Gurub", "Blackwing Lair", "Maraudon", "Zul'Farrak", "Uldaman"}


def zones(pool):
    out = set(ZONES)
    for row in pool.values():
        for s in row.get('sources') or []:
            if s.get('kind') in ('raid', 'dungeon', 'world boss') and s.get('where'):
                out.add(s['where'].split(', ')[0])
    return out


def strip_parens(s):
    """s without the parentheses that cite a site, a user ruling or a standard:
    "Barrow Deeps, Chillhowl (wowtbc.gg)" is "Barrow Deeps, Chillhowl". Parentheses
    nest ("(Wowhead Forever (5 of 62 kills); worn in logs, D)"), so we match them by
    depth."""
    out, i = [], 0
    while i < len(s):
        if s[i] == '(':
            depth, j = 0, i
            while j < len(s):
                depth += {'(': 1, ')': -1}.get(s[j], 0)
                if depth == 0:
                    break
                j += 1
            inner = s[i + 1:j]
            if (SITE.search(inner) or re.search(r'\buser\b|\bstandards \d+|\bour (item )?data\b|in logs', inner)
                    or re.fullmatch(r'\d{4}-\d\d-\d\d', inner.strip())):
                # The space before it goes too.
                while out and out[-1] == ' ':
                    out.pop()
                i = j + 1
                continue
            out.append(s[i:j + 1])
            i = j + 1
            continue
        out.append(s[i])
        i += 1
    return ''.join(out).strip()


# Instance names as the game's dungeon finder says them.
ALIAS = {"The Barrow Deeps": "Barrow Deeps", "The Temple of Atal'Hakkar": "Sunken Temple"}


def dash(zone, boss):
    """ "Barrow Deeps - Ravus and Darlissa", or the zone alone with no boss."""
    zone = ALIAS.get(zone.strip(), zone.strip())
    boss = re.sub(r'^Drop: ', '', (boss or '').strip())
    if not boss or re.match(r'(?i)boss not known', boss):
        return zone
    return f'{zone} - {boss}'


# Caveats: parts (or the tail of a part) that change whether we can get the item
# or trust where it comes from, as a few words.
CAVEATS = [
    (r'Arathi Basin in Forever unconfirmed', 'AB unconfirmed'),
    (r'AV queue unconfirmed', 'AV unconfirmed'),
    (r'summon (unconfirmed|not confirmed open)( in Forever)?', 'summon unconfirmed'),
    (r'not confirmed (open|elsewhere yet)', 'unconfirmed'),
    (r'not in guides yet', 'unconfirmed'),
    (r'quest reward unconfirmed|source unconfirmed|quest chain not checked in game', 'unconfirmed'),
    (r'Forever card drops unconfirmed', 'card drops unconfirmed'),
    (r'no rep source found yet', 'no rep source yet'),
    (r'.*may not drop in Forever', 'may not drop'),
    (r'(Classic source, )?Forever (drop not seen|source unknown)', 'Forever source unknown'),
    (r'(no |drop )?source (not known yet|unknown|not in our data( yet)?)|no source in (db|our data)|zone unknown'
     r'|not in Forever data', 'source unknown'),
    (r'(recipe|pattern|plans|schematic|formula)( \(?\d+\)?)? (has|have) no (known )?source.*'
     r'|(recipe|pattern|plans|schematic|formula) source not (in (our )?data|checked).*'
     r'|(plans|pattern) not found in the data.*', lambda m: f'{m.group(0).split()[0].lower()} source unknown'),
    (r'(the )?(station|Master Forge|Loom) blueprint (not seen dropping yet|is unsure.*)', 'no station yet'),
    (r'not on our AH yet', 'not on AH yet'),
    (r'(needs|Needs) (Malleable Essence of Nature|raid essence).*', 'needs raid essence'),
    (r'reagents not in data, may need raid essence.*', 'may need raid essence'),
    (r'.*Alliance only', 'Alliance only'),
    (r'warlock only', 'warlock only'),
    (r'Needs (\w+) to wear.*', lambda m: f'needs {m.group(1)}'),
    (r'unique with .+', None),
    (r'token for this slot not known yet', 'token source unknown'),
    (r'the server calls the item invalid', 'invalid item'),
]
CAVEATS = [(re.compile(p, re.I), w) for p, w in CAVEATS]

# Parts we drop: our own bookkeeping and site talk, with no news for the player.
DROP = re.compile(
    r'^(price restored|Switch: |Tier 1 chest, gloves and legs: no confirmed|both factions: |the step \d+ notes'
    r'|ilvl \d+, its id|ilvl \d+ \(below|epic BoE, ilvl|under the ilvl \d+ floor|was out of Phase|open from Phase'
    r'|in at phase|the Forever class sets from the same chain|\w+ pick(, with \w+)?$|AoE pick$|Pick: user'
    r'|Retribution guide|Holy Paladin guide|unsure, used by standards|the of the \w+ roll is|random suffix$'
    r'|owned$|confirmed in game|price not in data|AH price not checked|reagents unchecked|Classic world drop$'
    r'|Skipped for now$|Five Thunders \d+ kept$|Horde gets |.*\bstandards \d+)')

def stats_words(s):
    """What a "stats from ..." tail says without its site: "stats from client build
    71427", "stats seen in game", or nothing when only a site gave them."""
    s = s.strip()
    m = re.match(r'stats from the client \(build (\d+)\)(.*)$', s)
    if m:
        rest = m.group(2).lstrip('; ').strip()
        return ['stats from client build ' + m.group(1)] + ([strip_parens(x) for x in rest.split('; ') if x] if rest else [])
    if re.match(r'stats seen in game', s):
        return ['stats seen in game']
    return []


def detail_of(part):
    """The tooltip words for a part, as a list (empty to drop it)."""
    p = strip_parens(part)
    m = re.match(r'(?i)^revealed( by)? (\d{4}-\d\d-\d\d|in game(?: \w{3} \d+)?|\w{3} \d+)(?:,\s*(.*))?$', p)
    if m:
        out = [f'revealed{m.group(1) or ""} {m.group(2)}']
        if m.group(3):
            rest = m.group(3)
            if rest.startswith('stats'):
                out += stats_words(rest)
            elif not SITE.search(rest):
                out.append(rest)
        return out
    if p.startswith('stats '):
        return stats_words(p)
    if DROP.match(p) or SITE.search(p) or not p:
        return []
    return [p]


def caveat_of(part):
    """The caveat a whole part says, or None."""
    return caveat_in(part)[0] if caveat_in(part)[1] == '' else None


def caveat_in(part):
    """(caveat, the rest of the part) for a part that says a caveat in full or in a
    clause: "Dungeon Set 2 chain (patch 1.10), summon unconfirmed in Forever" is
    ("summon unconfirmed", "Dungeon Set 2 chain (patch 1.10)"). (None, part) when it
    says none."""
    p = part.strip()
    for rx, words in CAVEATS:
        m = rx.fullmatch(p)
        rest = ''
        if not m:
            m = rx.search(p)
            if not m or m.start() == 0 and m.end() == len(p):
                continue
            # Only a whole clause counts, between commas or the ends.
            before, after = p[:m.start()].rstrip(), p[m.end():].lstrip()
            if before and not before.endswith(',') or after and not after.startswith(','):
                continue
            rest = (before.rstrip(',') + ' ' + after.lstrip(',')).strip()
        if words is None:
            return m.group(0).strip(), rest
        return (words(m) if callable(words) else words), rest
    return None, p


def price(part):
    """A price part as a short caveat: "On AH ~20g" is "~20g", "pattern on AH ~33g"
    is "pattern ~33g", "75 Reals" stays. None when it isn't one."""
    p = part.strip()
    m = re.fullmatch(r'(?:On|on) AH ~([\d.]+g)', p)
    if m:
        return '~' + m.group(1)
    m = re.fullmatch(r'(pattern|plans|formula|schematic|Sewing Machine|Loom|Master Forge|[A-Z][\w\' ]+?) on AH ~([\d.]+g)', p)
    if m:
        return f'{m.group(1)} ~{m.group(2)}'
    if re.fullmatch(r'\d+ (Reals|Merchant\'s Favor)', p):
        return p
    return None


def source_from_part(part, known):
    """The source line a note's first part gives, or None when it isn't one.
    Answers (source, caveat or None)."""
    p = strip_parens(part)
    cav = None
    # A tail that only casts doubt: "Blackmaw Hold, not confirmed open".
    m = re.match(r'^(.*?),\s*(not confirmed (?:open|elsewhere yet)|no source in our data.*)$', p)
    if m:
        p, cav = m.group(1).strip(), caveat_of(m.group(2)) or 'unconfirmed'
    p = re.sub(r',\s*(confirmed in game|quest not named in our data)\b.*$', '', p).strip()
    if re.match(r'^(LW|LW craft)$', p):
        return 'Leatherworking', cav
    if p == 'quest':
        return 'Quest', cav
    if re.search(r'(?i)hides its stats|on Classic stats', p) or p == 'BoE' or re.match(r'(Loom|Sewing Machine|Master Forge)\b', p):
        return None, cav
    # "Barrow Deeps, Khalith the Dreadspinner, AllTheThings says Well of Sorrow"
    p = re.sub(r',\s*[^,]*\b(says|lists)\b.*$', '', p).strip()
    if not p:
        return None, cav
    bare = re.sub(r'\s*\([^()]*\)', '', p).strip()
    if caveat_of(bare):
        c = caveat_of(bare)
        return ('No known source', None) if c == 'source unknown' else (None, c)
    if re.match(r'(?i)^(seen|looted|seen equipped|revealed) |below the pool|under the ilvl|item data reqrep|^npc \d+|^also ', bare):
        return None, cav
    m = re.match(r'^Needs (\w+ \d+) to use$', bare)
    if m:
        return None, 'needs ' + m.group(1)
    if re.match(r'^No known source\b', bare):
        return 'No known source', cav
    if re.search(r"Dungeon Set 2 copy", bare):
        return 'Dungeon Set 2 quest', cav
    if re.search(r'says world drop', p):
        return 'World drop', 'unconfirmed'
    if re.match(r'(?i)^Forever item with no source', p):
        return 'No known source', None
    if re.match(r'(?i)^(Forever raid loot|Forever item by its ID|Forever raid-tier|Forever ilvl \d+ .*likely'
                r'|likely (Barrow Deeps|Hyjal Summit))', p):
        return 'Raid loot', 'source unknown'
    if SITE.search(bare):
        return None, cav
    if re.match(r'(?i)^no source in our data|^No known source$|^Revealed \d', p):
        return 'No known source', None
    m = re.match(r'^(.+?),? tier set\b', p)
    if m:
        return f'{m.group(1)} tier set', cav
    m = re.match(r'^(.+?) rings: reputation from (.+?)(?:,|$)', p)
    if m:
        return f'{m.group(1)} reputation', cav
    m = re.match(r'^(\w[\w\' ]*?) Exalted \(Horde\) or .*open to both factions', p)
    if m:
        return f'{m.group(1)} Exalted', cav
    m = re.match(r'^Quest reward: (.+)$', p)
    if m:
        return f'Quest: {m.group(1)}', cav
    if re.match(r'^Random world drop', p):
        return 'World drop', cav
    m = re.match(r'^Drop: ([^,]+), (.+)$', p)
    if m and m.group(2) in known:
        return dash(m.group(2), m.group(1)), cav
    # "Barrow Deeps trash, BoE", "Hyjal Summit, Trash"
    m = re.match(r'^(?:The )?([^,]+?) trash(?:, (BoE))?$', p)
    if m and m.group(1) in known:
        return dash(m.group(1), 'Trash'), m.group(2) or cav
    m = re.match(r'^(?:The )?([^,]+), (.+)$', p)
    if m and (m.group(1) in known or 'The ' + m.group(1) in known):
        return dash(m.group(1), m.group(2)), cav
    if p in known or re.sub(r'^The ', '', p) in known:
        return dash(p, None), cav
    # "General Drakkisath (Upper Blackrock Spire)", "Hel'nurath (Dire Maul East, summoned)"
    m = re.match(r'^([^()]+) \(([^(),]+)(, summoned)?\)$', p)
    if m and m.group(2) in known and not p.startswith('Quest'):
        return dash(m.group(2), m.group(1)), cav
    m = re.fullmatch(r'(?:On|on) AH ~([\d.]+g)', p)
    if m:
        return 'Auction House', '~' + m.group(1)
    if caveat_of(p) or DROP.match(p) or re.match(r'(?i)^(revealed|stats |Skipped for now|Five Thunders \d+ kept)', p):
        return None, cav
    return p, cav


def pool_source(row):
    """The pool's own sources as one line, for an entry whose note says nothing
    of where it comes from."""
    srcs = row.get('sources') or [] if row else []
    drops = [s for s in srcs if s.get('kind') in ('raid', 'dungeon', 'world boss') and s.get('where')]
    if drops:
        # The most specific first: one with a boss.
        named = [s for s in drops if ', ' in s['where'] and not re.search(r'(?i)boss not known', s['where'])]
        pick = (named or drops)[0]['where']
        zone, _, boss = pick.partition(', ')
        line = dash(zone, boss)
        more = len({s['where'] for s in named}) - 1 if named else 0
        return line + (f' +{more} more' if more > 0 else '')
    for s in srcs:
        k, w = s.get('kind'), s.get('where') or ''
        if k == 'quest' and w:
            return 'Quest: ' + w
        if k == 'crafted':
            return w or 'Crafted'
        if k == 'vendor' and w:
            return 'Vendor: ' + w
        if k in ('reputation', 'pvp reputation') and w:
            return w
        if k == 'world drop':
            return 'World drop'
        if k == 'auction house':
            return 'Auction House'
    return None


# Sources that say less than the pool's: "Quest", "Trash", "Zone drop".
WEAK = re.compile(r'^(Quest|Quest reward|Trash|Trash drop|Zone drop|Dungeon set|Drop, boss not in our data)$')

PROF = r'(Alchemy|Blacksmithing|Enchanting|Engineering|Leatherworking|Tailoring|Jewelcrafting|Cooking)'


def bookkeeping(s):
    """Whether a bit of text is only our own record keeping (dates, IDs, which pass
    found it), with nothing for the player."""
    return bool(re.search(r'\d{4}-\d\d-\d\d|\bpool\b|re-rank|\b(npc|NPC|spell|zone|set) \d+|^\d+$|item data'
                          r'|hand check|\bbuild \d+', s)) or bool(SITE.search(s))


def tidy(source, known):
    """A source line cut to where the item comes from: (source, detail parts, caveats).
    Parentheses, a second clause and a quest's zone move to the tooltip."""
    more, why = [], []
    s = source.strip()
    # "dungeon: Blackrock Spire; dungeon: Blackrock Spire, Trash", "Vendor: Pix Xizzix (...); also crafted"
    if '; ' in s:
        s, rest = s.split('; ', 1)
        if not bookkeeping(rest):
            more.append(rest)
    m = re.match(r'(?i)^dungeon: ([^,]+)(?:, (.+))?$', s)
    if m:
        s = dash(m.group(1), m.group(2))
    m = re.match(r'^vendor: (.+)$', s)
    if m:
        s = 'Vendor: ' + m.group(1)
    # Parentheses go to the tooltip, or away when they are our bookkeeping.
    def out(m):
        inner = m.group(1)
        if 'token' in inner:
            why.append('token')
        if not bookkeeping(inner) and 'token' not in inner:
            more.append(inner)
        return ''
    while re.search(r'\s*\(([^()]*)\)', s):
        s = re.sub(r'\s*\(([^()]*)\)', out, s, count=1)
    s = s.strip()
    m = re.match(r'^Drop: (.+), ([^,]+)$', s)
    if m and m.group(2) in known:
        s = dash(m.group(2), m.group(1))
    elif m and m.group(1) in known:
        s = dash(m.group(1), m.group(2))
    m = re.match(r'^Drop: (.+?) trash$', s)
    if m:
        s = dash(m.group(1), 'Trash')
    m = re.match(r'^Drop: ([^,]+), ([^,]+)$', s)
    if m:
        s = dash(m.group(2), m.group(1))
    m = re.match(r'^Drop: ([^,]+)$', s)
    if m:
        s = m.group(1)
    m = re.match(r'^Vendor ([A-Z].*)$', s)
    if m:
        s = 'Vendor: ' + m.group(1)
    m = re.match(r'^Quest reward, (.+)$', s)
    if m and m.group(1) not in known:
        s = 'Quest: ' + m.group(1)
    m = re.match(r'^' + PROF + r'( \d+)?( in Forever)?( craft)?(, epic)?(?:, (.+))?$', s)
    if m:
        s = m.group(1) + (m.group(2) or '')
        rest = m.group(6)
        if rest:
            c = caveat_of(rest)
            if c:
                why.append(c)
            elif not bookkeeping(rest):
                more.append(rest)
    # A quest's zone, when the line is long: "Quest: Message in a Bottle, Stranglethorn Vale".
    m = re.match(r'^(Quest: .+), ([A-Z][\w\' ]+)$', s)
    if m and len(s) > 40:
        s = m.group(1)
        more.append(m.group(2))
    # A second clause: "Darkspear Raiders rep like the other ..., its level not in our data".
    if len(s) > 44:
        m = re.match(r'^(.{8,}?)(,| like the| taken as) ([a-z].*)$', s)
        if m:
            s = m.group(1)
            if not bookkeeping(m.group(3)):
                more.append(m.group(3))
    c = caveat_of(s)
    if c:
        why.append(c)
        s = 'No known source' if 'source' in c else s
    return s.strip(' ,'), more, why


def split(entry, row, known):
    """(source, caveat, detail) for a list entry and its pool row."""
    note = entry.get('note') or ''
    parts = [p.strip() for p in note.split(SEP) if p.strip()] if note else []
    source, caveats, details = None, [], []

    def add_caveat(c):
        if c and c not in caveats:
            caveats.append(c)

    rest = []
    for i, part in enumerate(parts):
        if source is None and i <= 1:
            s, c = source_from_part(part, known)
            if s is not None:
                # "The Beast · Blackrock Spire": a boss, then its instance.
                nxt = parts[i + 1] if i + 1 < len(parts) else None
                nxt_zone = nxt and re.sub(r',\s*not confirmed open$', '', nxt)
                if nxt_zone and (nxt_zone in known) and s not in known and ' - ' not in s:
                    if nxt_zone != nxt:
                        add_caveat('unconfirmed')
                    s = dash(nxt_zone, s)
                    parts[i + 1] = ''
                # "Trash · Scholomance, Stratholme"
                elif s == 'Trash' and nxt and all(z.strip() in known for z in nxt.split(',')):
                    s = f'{nxt} - Trash'
                    parts[i + 1] = ''
                source = s
                add_caveat(c)
                # "Hyjal Summit tier set" names its token in the next part.
                continue
            add_caveat(c)
        rest.append(part)
    for part in rest:
        if not part:
            continue
        m = re.match(r'^token: (.+?)(?: \((Corrupted \w+ token)\))?$', strip_parens(part))
        if m and source and source.endswith(' tier set'):
            s, _ = source_from_part(m.group(1), known)
            details.append(source + (f' · {m.group(2)}' if m.group(2) else ''))
            source = s or source
            add_caveat('token')
            continue
        p = strip_parens(part)
        c, left = caveat_in(p)
        if c:
            add_caveat(c)
            if left:
                details += detail_of(left)
            continue
        pr = price(p)
        if pr:
            add_caveat(pr)
            continue
        details += detail_of(part)
    if source is None or WEAK.match(source):
        better = pool_source(row)
        if better and (source is None or ' - ' in better or better.startswith('Quest: ')):
            source = better
    if source is None:
        source = 'No known source'
    source, more, why = tidy(source, known)
    details = more + details
    for c in why:
        add_caveat(c)
    # The recipe's source said three ways is one caveat, and needing the raid
    # essence covers maybe needing it.
    if any(re.fullmatch(r'(pattern|plans|formula|schematic|recipe) source unknown', c) for c in caveats):
        caveats = [c for c in caveats if not re.fullmatch(r'(pattern|plans|formula|schematic|recipe) source unknown', c)]
        caveats.append('recipe source unknown')
    if 'needs raid essence' in caveats:
        caveats = [c for c in caveats if c != 'may need raid essence']
    if source in ('No known source', 'Raid loot'):
        caveats = [c for c in caveats if c != 'source unknown'] if source == 'No known source' else caveats
    # One caveat that says the same as the source goes.
    caveats = [c for c in caveats if c.lower() not in source.lower()]
    details = [d for d in dict.fromkeys(details) if d and not DROP.match(d) and d.lower() not in source.lower()]
    return source, SEP.join(caveats[:3]), SEP.join(details)


def apply(lst, pool, known):
    changed = 0
    for entries in lst.get('slots', {}).values():
        for e in entries:
            source, caveat, detail = split(e, pool.get(e['id']), known)
            before = (e.get('source'), e.get('caveat'), e.get('detail'))
            e['source'] = source
            for k, v in (('caveat', caveat), ('detail', detail)):
                if v:
                    e[k] = v
                else:
                    e.pop(k, None)
            changed += before != (e.get('source'), e.get('caveat'), e.get('detail'))
    return changed


def load_pool():
    return {x['id']: x for x in json.load(open(POOL))['items']}


def main(paths):
    pool = load_pool()
    known = zones(pool)
    paths = paths or sorted(glob.glob(os.path.join(ROOT, 'ui', '*', 'bis', '*.bis.json')))
    for path in paths:
        with open(path) as f:
            text = f.read()
        lst = json.loads(text)
        n = apply(lst, pool, known)
        if n:
            # The lists are written by jq with two space indents, so we keep that.
            out = json.dumps(lst, indent=2, ensure_ascii=False) + '\n'
            with open(path, 'w') as f:
                f.write(out)
            print(f'{path}: {n} entries')


if __name__ == '__main__':
    main(sys.argv[1:])
