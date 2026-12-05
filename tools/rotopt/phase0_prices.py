#!/usr/bin/env python3
"""Price the Phase 0 BiS lists' items in gold per DPS, from our auction house scans.

    python3 tools/rotopt/phase0_prices.py                     # print the tables of every spec
    python3 tools/rotopt/phase0_prices.py --write             # save gold and goldPerDps in phase0_content.json
    python3 tools/rotopt/phase0_prices.py --spec mage_fire    # one spec, or a comma list
    python3 tools/rotopt/phase0_prices.py --sets              # each spec's gear set's total gold, faction and build copies too

One run prices every spec's list in tools/rotopt/phase0_specs.json (the one
bis_phase0.sh writes for it). An item's gold is the same on every list, but its
DPS isn't, so goldPerDps is a table by spec: {"mage_fire": 160.0, "mage_frost": 12.4}.
bis_phase0.sh and the gear auditor read the spec's own number. Only an item
that beats the cheaper items of its slot on a list gets a number for that spec,
since the line only matters for those, and an item with no number on any list
has no gold either.

The Phase 0 list doesn't pick an item that costs too much gold for the DPS it
adds (user, 2026-11-22). bis_phase0.sh makes every item whose goldPerDps is
over MAX_GOLD_PER_DPS (30 by default) a -gear-no-pick item, and marks it
"infeasible" on the list. This script works out the numbers it reads.

An item's gold is the cheapest of three prices. One is what it sells for on
the auction house now: the newest day BayovCore priced it in its scans. Prices
move a lot this early (Brain Hacker went from about 500g to 255g in a week,
and Mooncloth from 21g to 56g), so an older day says little about what we'd
pay today. The second is what its recipe's materials sell for there, since we
can craft it or have it crafted (the recipe's pattern isn't counted).

The third is the effort of farming it in a dungeon (user, 2026-11-22). We
count the hours it takes at 30g an hour (--gold-per-hour). Without it a rare
drop cost nothing, so the list picked Treant's Bane (a 0.38% drop from the
Dire Maul tribute) over Brain Hacker (255g on the auction house). The hours
are the runs we expect times the time of a run. The runs are 1 / (drop chance
x roll share), and the share is 1 (--roll-share): we assume only we roll on a
dungeon drop (user, 2026-11-25; it was 0.5, one other player, until then). A run takes the dungeon's typical clear
time plus 20 minutes (--run-overhead), for getting there and finding a group
(user, 2026-11-22). When an item drops from several bosses, we take the one
with the fewest hours.

So a bind on pickup drop costs only its effort, and a bind on equip drop costs
the cheaper of its effort and the auction house. An item that is also a quest
reward, a vendor item or a reputation reward gets no effort price yet, and
neither does a world drop outside dungeons (its chance is too small to farm,
so only the auction house counts). An item that has none of these prices
costs nothing, like before.

Its DPS is what it adds over the best item we'd wear instead, which is the
best item of the slot that costs less and is feasible itself. We go through a
slot from the cheapest item up, so a 250g item is measured against the best
of the free and cheap ones, and a 500g item may be measured against that 250g
one when it's worth its price. Rings and trinkets take two slots, so there the
item is measured against the second best cheaper item, the one it would push
out. goldPerDps is (gold - that item's gold) / (DPS gained). An item that
doesn't beat the cheaper one gets no goldPerDps, because the list never picks
it over that one anyway.

The DPS comes from each list's own losses (ui/<dir>/bis/level60_phase0_<spec>
.bis.json, or the spec's "out"), and infeasible items are ranked with their
real loss, so their numbers are there too. The picks can move after a rerun, so
run this again after one and see whether anything crosses the line.

The scans are BayovCore's BayovAuctionData saved variables. We take the
newest such file under the WoW folder (--wow, or $WOW_DIR), or the one --ah
names. The recipes are the client's SpellEffect and SpellReagents tables from
wago.tools, in ~/forever-logs/wago/<build>/ (--wago).

The drops come from the WoW folder's BayovUI wiki, the newest copy of it under
bayovui/addons or the game's AddOns. BayovWikiGear says which items bind on
pickup and which dungeon bosses drop them, with the chance from Naowh's
Dungeon Journal. BayovWikiDungeons says which wing each boss is in. When the
wiki doesn't know a chance (it has 0 or no boss), we take AtlasLoot Classic's
droprate.lua from the game's AddOns, for the bosses of that dungeon. That is
where Treant's Bane's 0.38% comes from: AtlasLoot puts the tribute's loot on
Cho'Rush the Observer. A trash drop with no AtlasLoot rate gets no effort
price, because its chance is per mob and not per run. The clear times are
estimates in RUN_MINUTES below.
"""
import argparse
import csv
import glob
import json
import os
import re
import statistics
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, '..', '..'))
CONTENT = os.path.join(HERE, 'phase0_content.json')
SPECS = os.path.join(HERE, 'phase0_specs.json')
WAGO = os.path.expanduser('~/forever-logs/wago')

# The two lists whose two picks share one list (docs/bis_lists.md).
TWO_SLOTS = {'finger', 'trinket'}
# Avail values we don't price: we can't get the item, or not before the raids.
SKIP_AVAIL = {'doubtful', 'out'}
# A material's SpellEffect "create item" effect.
CREATE_ITEM = '24'

# A dungeon's typical clear time at level 60 in minutes, by its BayovWikiDungeons key, and by
# wing where a wing is its own run. They are estimates of a group that knows the dungeon, for
# the boss in question rather than a full clear.
#
# We checked them against the user's own runs in the Forever Dungeon Journal's run log (Bayov-Oom,
# November 2026): Dire Maul East took 13 and 19 min, North 29, Stratholme's Service Entrance 31
# to 36, Main Gate 44, Lower Blackrock Spire 41, Alcaz Prison 18 and 28, and Shaper's Terrace 68.
# Its Scholomance and Blackrock Depths runs (an hour to almost four) were while leveling, with
# quests and wipes, so we don't take those.
RUN_MINUTES = {
    'DireMaul': {'East': 20, 'West': 35, 'North': 30},
    'Stratholme': {'Main Gate': 45, 'Service Entrance': 35},
    'BlackrockDepths': {'Detention Block': 20, 'Ring of Law': 30, 'Shadowforge City': 75},
    'Scholomance': 75,
    'LowerBlackrockSpire': 45,
    'UpperBlackrockSpire': 60,
    'BlackmawHold': 45,
    'ShapersTerrace': 70,
    'AlcazPrison': 25,
    'SunkenTemple': 60,
    'Maraudon': 60,
    'ZulFarrak': 45,
    'Uldaman': 50,
}
# A dungeon RUN_MINUTES doesn't have.
DEFAULT_RUN_MINUTES = 60

# Prices set by hand, {item ID: {name, gold, gpd: {spec: gold per DPS}, reason}}. apply_prices (--write) puts
# them in phase0_content.json after the computed numbers, so they win and survive a run. For an item the
# script's rule can't price: it has no known drop chance or AH price, and on a list where a cheaper item is
# better (Destiny, 195g, loses 0 to Blackblade's 2.75) it never gets a goldPerDps at all. Say why in reason,
# and remove the row when the script can price the item itself.
HAND_PRICES = {
    12592: {'name': 'Blackblade of Shahram', 'gold': 2500.0, 'gpd': {'ret': 424.4},
            'reason': 'General Drakkisath (UBRS) has no known drop chance, so about 2500g by hand; on the ret list '
                      'Destiny (195g) is better and cheaper, so the rule gives no number; 2500 / 5.89 over Warblade '
                      'of Caer Darrow (2026-11-26)'},
    14555: {'name': "Alcor's Sunrazor", 'gold': 300.0, 'gpd': {'rogue_seal_fate_daggers': 58.8},
            'reason': "a random world drop with no dungeon source, so the script can't price it; the note's "
                      'about 300g on the Classic AH, over Glacial Blade (free) at +5.1 DPS (paired 20k, seeds 1 / '
                      '1000003, 2026-12-05): 300 / 5.1'},
}


# How much newer another account's prices have to be before we say so.
MUCH_NEWER = 6 * 3600


def account_of(path):
    return os.path.basename(os.path.dirname(os.path.dirname(path)))


def newest_ah_file(wow):
    """The main's newest BayovAuctionData.lua, or another account's when the main has none.

    Two accounts of ours play the same client, often at once, and the main's is
    the one that ends in #1. We say so when another one's prices are much newer.
    """
    paths = glob.glob(os.path.join(wow, '*', 'WTF', 'Account', '*', 'SavedVariables', 'BayovAuctionData.lua'))
    if not paths:
        return None
    ours = max([p for p in paths if account_of(p).endswith('#1')] or paths, key=os.path.getmtime)
    newest = max(paths, key=os.path.getmtime)
    if os.path.getmtime(newest) - os.path.getmtime(ours) > MUCH_NEWER:
        print(f"note: {account_of(newest)} has newer prices than {account_of(ours)}'s, which we use. "
              f'--ah reads them: {newest}')
    return ours


def middle(values):
    return statistics.median(values) if values else None


def parse_price(record):
    """An item's price in gold out of BayovCore's string (AuctionDB.lua, WHAT WE KEEP).

    The newest day's price (days come newest first), or the last look's when no
    day has one. A day still in progress keeps its looks as "p/p/p", and we take
    their middle.
    """
    parts = record.split(';')
    for day in parts[1:]:
        f = day.split(',')
        if len(f) > 1 and f[1]:
            return middle([int(p) for p in f[1].split('/')]) / 10000
    head = parts[0].split(',')
    for p in (head[1:2] + head[3:4]):
        if p:
            return int(p) / 10000
    return None


def load_prices(path):
    """{item ID: gold} from a BayovAuctionData.lua, over every realm in it.

    Random suffix keys ("id:suffix") give the item the cheapest of its suffixes.
    """
    with open(path, encoding='utf-8', errors='replace') as f:
        text = f.read()
    prices = {}
    for key, record in re.findall(r'\["(\d+(?::\d+)?)"\] = "([^"]*)"', text):
        gold = parse_price(record)
        if gold is None:
            continue
        iid = int(key.split(':')[0])
        if iid not in prices or gold < prices[iid]:
            prices[iid] = gold
    return prices


def latest_wago(base):
    builds = [d for d in glob.glob(os.path.join(base, '*'))
              if os.path.exists(os.path.join(d, 'SpellEffect.csv')) and os.path.exists(os.path.join(d, 'SpellReagents.csv'))]
    return max(builds, key=lambda d: [int(x) for x in re.findall(r'\d+', os.path.basename(d))]) if builds else None


def load_recipes(wago):
    """{item ID: [(material ID, count)]} for every item a spell creates."""
    creates = {}
    with open(os.path.join(wago, 'SpellEffect.csv'), encoding='utf-8') as f:
        for row in csv.DictReader(f):
            if row['Effect'] == CREATE_ITEM and row['EffectItemType'] != '0':
                creates.setdefault(int(row['SpellID']), int(row['EffectItemType']))
    recipes = {}
    with open(os.path.join(wago, 'SpellReagents.csv'), encoding='utf-8') as f:
        for row in csv.DictReader(f):
            item = creates.get(int(row['SpellID']))
            if item is None:
                continue
            mats = [(int(row[f'Reagent_{i}']), int(row[f'ReagentCount_{i}'])) for i in range(8)
                    if row.get(f'Reagent_{i}', '0') not in ('0', '')]
            if mats:
                recipes.setdefault(item, mats)
    return recipes


def newest_file(wow, pattern):
    """The newest file matching pattern under the WoW folder, in BayovUI's source or the game's AddOns."""
    paths = (glob.glob(os.path.join(wow, 'bayovui', 'addons', pattern))
             + glob.glob(os.path.join(wow, '*', 'Interface', 'AddOns', pattern)))
    return max(paths, key=os.path.getmtime) if paths else None


def load_drops(paths):
    """{item ID: [(dungeon key, npc or None, chance)]} from BayovWikiGear's Data*.lua files.

    Only items we'd farm: ones a dungeon drops that aren't also a quest reward,
    a vendor item or a reputation reward (WikiGear.lua's header has the format).
    """
    drops = {}
    for path in paths:
        with open(path, encoding='utf-8', errors='replace') as f:
            text = f.read()
        for iid, record in re.findall(r'G\[(\d+)\] = "([^"]*)"', text):
            fields = record.split('|')
            kinds, sources = fields[0], fields[-1]
            if 'd' not in kinds or set(kinds) & set('qvr'):
                continue
            for s in sources.split(';'):
                f = s.split(':')
                if f[0] == 'd' and len(f) == 4:
                    drops.setdefault(int(iid), []).append((f[1], int(f[2]) if f[2] else None, float(f[3] or 0)))
    return drops


def load_bosses(path):
    """{npc or chest ID: (dungeon key, wing or None)} from BayovWikiDungeons' Data.lua."""
    with open(path, encoding='utf-8', errors='replace') as f:
        text = f.read()
    bosses = {}
    for key, record in re.findall(r'^    (\w+) = \[\[(\{ name = .*?)\]\],?$', text, re.M):
        wings = re.search(r'wings = \{ ([^}]*) \}', record)
        wings = re.findall(r'"([^"]*)"', wings.group(1)) if wings else []
        # A boss's own fields come before its first nested table, so [^{}]* stays on that boss.
        for m in re.finditer(r'\{ (?:npc = (\d+), )?name = "(?:[^"\\]|\\.)*"([^{}]*)', record):
            chest = re.search(r'\bchest = (\d+)', m.group(2))
            npc = m.group(1) or (chest and chest.group(1))
            wing = re.search(r'\bwing = (\d+)', m.group(2))
            if npc:
                bosses.setdefault(int(npc), (key, wings[int(wing.group(1)) - 1] if wing and wings else None))
    return bosses


def load_droprates(path):
    """{item ID: {npc: chance}} from AtlasLoot Classic's droprate.lua, its data part only.

    The lines after the data change some rates for Classic's early phases, and we
    keep the final ones, like BayovUI's wiki.py does.
    """
    with open(path, encoding='utf-8', errors='replace') as f:
        text = f.read()
    start, end = text.find('--##START-DATA##'), text.find('--##END-DATA##')
    rates = {}
    for npc, body in re.findall(r'\[(\d+)\] = \{([^{}]*)\}', text[start:end]):
        for iid, rate in re.findall(r'\[(\d+)\] = ([\d.]+)', body):
            rates.setdefault(int(iid), {})[int(npc)] = float(rate)
    return rates


def drop_sources(iid, drops, bosses, rates):
    """[(dungeon key, wing, chance)] an item can be farmed from.

    The wiki's chance when it knows one. Else AtlasLoot's, from the bosses it
    puts the item on in the same dungeon (it has Treant's Bane on Cho'Rush the
    Observer, where the wiki has the Gordok Tribute chest with no chance). A
    boss the wiki doesn't know counts when the item drops in one dungeon only.
    """
    wiki = drops.get(iid, [])
    found = {npc: (key, chance) for key, npc, chance in wiki if npc and chance > 0}
    keys = {key for key, _, _ in wiki}
    for npc, rate in rates.get(iid, {}).items():
        key = bosses.get(npc, (next(iter(keys)) if len(keys) == 1 else None, None))[0]
        if npc not in found and key in keys and rate > 0:
            found[npc] = (key, rate)
    return [(key, bosses.get(npc, (key, None))[1], chance) for npc, (key, chance) in found.items()]


def run_minutes(key, wing):
    m = RUN_MINUTES.get(key, DEFAULT_RUN_MINUTES)
    if isinstance(m, dict):
        m = m.get(wing) or max(m.values())
    return m


def drop_effort(sources, gold_per_hour, roll_share, run_overhead):
    """(gold, how) for farming an item from its easiest source, or None with no source.

    Runs = 1 / (chance x roll share), and each run takes the dungeon's clear time
    plus run_overhead minutes (see the docstring at the top).
    """
    best = None
    for key, wing, chance in sources:
        runs = 100 / (chance * roll_share)
        hours = runs * (run_minutes(key, wing) + run_overhead) / 60
        if best is None or hours < best[0]:
            best = (hours, runs, key, wing, chance)
    if best is None:
        return None
    hours, runs, key, wing, chance = best
    where = key + (f' {wing}' if wing else '')
    return hours * gold_per_hour, f'effort: {where} {chance:g}%, {runs:.0f} runs, {hours:.0f}h'


def item_gold(iid, prices, recipes, effort=None):
    """(gold, how) for an item, the cheapest of the auction house, its materials and
    its effort ({item ID: (gold, how)}), or (None, None)."""
    options = []
    if iid in prices:
        options.append((prices[iid], 'AH'))
    mats = recipes.get(iid)
    if mats and all(m in prices for m, _ in mats):
        options.append((sum(prices[m] * n for m, n in mats), 'materials'))
    if effort and iid in effort:
        options.append(effort[iid])
    return min(options) if options else (None, None)


def price_slot(slot, entries, content, prices, recipes, max_gpd, effort=None):
    """Price one list's entries: [{id, name, gold, how, gpd, over}] from the cheapest up."""
    rows = []
    for e in entries:
        c = content.get(str(e['id']), {})
        if c.get('avail') in SKIP_AVAIL:
            continue
        gold, how = item_gold(e['id'], prices, recipes, effort)
        rows.append({'id': e['id'], 'name': e['name'], 'loss': e['loss'], 'gold': gold, 'how': how,
                     'gpd': None, 'over': None, 'pick': bool(e.get('bis')),
                     # An item infeasible for its reputation stays so whatever it costs.
                     'rep': c.get('avail') == 'infeasible'})
    # Same item twice (a ring with two suffixes): keep the better.
    feasible = []
    for r in sorted(rows, key=lambda r: (r['gold'] or 0, r['loss'])):
        cheaper = sorted((f for f in feasible if (f['gold'] or 0) < (r['gold'] or 0)), key=lambda f: f['loss'])
        k = 1 if slot in TWO_SLOTS else 0
        base = cheaper[k] if len(cheaper) > k else (cheaper[-1] if cheaper else None)
        if r['gold'] and base is not None:
            gain = base['loss'] - r['loss']
            if gain > 0:
                r['gpd'] = round((r['gold'] - (base['gold'] or 0)) / gain, 1)
                r['over'] = base['name']
        if not r['rep'] and (r['gpd'] is None or r['gpd'] <= max_gpd):
            feasible.append(r)
    return rows


def list_path(spec, row):
    """A spec's list, as bis_phase0.sh's list_path has it."""
    return os.path.join(ROOT, row.get('out') or f"ui/{row['dir']}/bis/level60_phase0_{spec}.bis.json")


def spec_gpd(c, spec):
    """An item's goldPerDps on a spec's list, from its content entry, or None."""
    g = c.get('goldPerDps')
    return g.get(spec) if isinstance(g, dict) else None


def apply_prices(content, priced, on_list):
    """Save a pass's prices in content, and return how many entries changed.

    priced is {spec: {item ID: row}} for what this pass priced, and on_list
    {spec: item IDs} of the lists it read. Only those specs' goldPerDps change on
    those items: a spec this pass didn't run keeps its numbers, and an item on no
    list it read keeps its prices and its avail tag (the Enhancement pass of
    5e556ff1e dropped Nacreous Shell Necklace's price that way). An item on a
    list that gets no goldPerDps there now loses that spec's old one, and its
    gold goes with its last number. A goldPerDps that is still one number is the
    Enhancement list's, from before the lists were priced by spec.
    """
    gold = {}
    for rows in priced.values():
        for iid, r in rows.items():
            if r['gpd'] is not None:
                gold[iid] = round(r['gold'], 1)
    changed = 0
    for iid in sorted(set(content) | set(gold), key=int):
        c = content.get(iid)
        if c is None:
            c = {'name': next(rows[iid]['name'] for rows in priced.values() if iid in rows)}
        old = {k: c[k] for k in ('gold', 'goldPerDps') if k in c}
        g = c.get('goldPerDps')
        gpd = dict(g) if isinstance(g, dict) else ({'enh': g} if g is not None else {})
        for spec, ids in on_list.items():
            r = priced.get(spec, {}).get(iid)
            if r is not None and r['gpd'] is not None:
                gpd[spec] = r['gpd']
            elif iid in ids:
                gpd.pop(spec, None)
        new = {'gold': gold.get(iid, c.get('gold')), 'goldPerDps': dict(sorted(gpd.items()))} if gpd else {}
        if old != new:
            changed += 1
            for k in ('gold', 'goldPerDps'):
                c.pop(k, None)
            c.update(new)
            content[iid] = c
    return changed


def apply_hand_prices(content, hand=None):
    """Put HAND_PRICES in content after apply_prices, over whatever the script computed, and return
    how many entries changed. Another spec's number on the item stays."""
    changed = 0
    for iid, h in (HAND_PRICES if hand is None else hand).items():
        c = content.setdefault(str(iid), {'name': h['name']})
        g = c.get('goldPerDps')
        gpd = dict(g) if isinstance(g, dict) else ({'enh': g} if g is not None else {})
        gpd.update(h['gpd'])
        new = {'gold': h['gold'], 'goldPerDps': dict(sorted(gpd.items()))}
        if {k: c.get(k) for k in new} != new:
            changed += 1
            c.update(new)
    return changed


def content_text(content):
    """phase0_content.json's text: one entry per line, by item ID."""
    keys = sorted(content, key=int)
    return '{\n' + ''.join(f'  {json.dumps(k)}: {json.dumps(content[k], ensure_ascii=False)}'
                            f'{"," if i < len(keys) - 1 else ""}\n' for i, k in enumerate(keys)) + '}\n'


def variant_lists(root, spec, row, table=None):
    """The faction and build copies of a spec's BiS list, as [(label, path)]: every
    <list minus .bis.json>_<variant>.bis.json next to it (_horde, _alliance, ...), other specs' lists left out."""
    def base(s, r):
        p = list_path(s, r)
        return p[:-len('.bis.json')] if p.endswith('.bis.json') else p
    mine = base(spec, row)
    others = [base(s, r) for s, r in (table or {}).items() if s != spec]
    out = []
    for path in sorted(glob.glob(glob.escape(mine) + '_*.bis.json')):
        if any(o.startswith(mine + '_') and path.startswith(o) for o in others):
            continue
        out.append((spec + path[len(mine):-len('.bis.json')], path))
    return out


def set_paths(root, spec, row, table=None):
    """The gear sets of a spec to price, as [(label, path)]: its gearOut and every set named
    <gearOut minus .gear.json>_<variant>.gear.json next to it, the faction copies (_horde, _alliance,
    bis_phase0.sh RACE) and build variants such as Retribution's _shock and _undead. A set that
    belongs to another spec of the table (fury_dw next to fury) is left to that spec."""
    def base(s, r):
        p = os.path.join(root, r.get('gearOut') or f"ui/{r['dir']}/gear_sets/level60_phase0_{s}.gear.json")
        return p[:-len('.gear.json')] if p.endswith('.gear.json') else p
    mine = base(spec, row)
    others = [base(s, r) for s, r in (table or {}).items() if s != spec]
    out = [(spec, mine + '.gear.json')]
    for path in sorted(glob.glob(glob.escape(mine) + '_*.gear.json')):
        if any(o.startswith(mine + '_') and path.startswith(o) for o in others):
            continue
        out.append((spec + path[len(mine):-len('.gear.json')], path))
    return out


def set_gold(items, prices, recipes, effort, names=None, content=None):
    """A gear set's total gold, items only, and its priced items as 'name 12g (how)'."""
    names, content = names or {}, content or {}
    total, parts = 0, []
    for i in items:
        gold, how = item_gold(i['id'], prices, recipes, effort)
        if gold:
            total += gold
            name = names.get(str(i['id'])) or content.get(str(i['id']), {}).get('name') or i['id']
            parts.append(f"{name} {gold:.0f}g ({how.split(':')[0]})")
    return total, parts


def main():
    ap = argparse.ArgumentParser(description=__doc__.split('\n')[0])
    ap.add_argument('--write', action='store_true', help='save gold and goldPerDps in phase0_content.json')
    ap.add_argument('--spec', help='the specs of phase0_specs.json to price, comma separated (default: all)')
    ap.add_argument('--sets', action='store_true',
                    help="print each spec's gear set (gearOut) and its total gold, items only, and stop")
    ap.add_argument('--list', help='a list to read in place of the spec\'s own, with one --spec')
    ap.add_argument('--ah', help="a BayovAuctionData.lua (default: the main account's newest under --wow)")
    ap.add_argument('--wow', default=os.environ.get('WOW_DIR', '/mnt/d/Gaming/World of Warcraft'))
    ap.add_argument('--wago', help='a wago table folder with SpellEffect.csv and SpellReagents.csv (default: the newest build)')
    ap.add_argument('--max', type=float, default=float(os.environ.get('MAX_GOLD_PER_DPS', 30)),
                    help='the line, for the table and the feasible chain (bis_phase0.sh has its own)')
    ap.add_argument('--gold-per-hour', type=float, default=30, help='what an hour of farming is worth')
    ap.add_argument('--roll-share', type=float, default=1.0,
                    help='our share of a drop: 1 when only we roll on it (0.5 for one other player)')
    ap.add_argument('--run-overhead', type=float, default=20,
                    help="minutes a run takes on top of the clear, for getting there and finding a group")
    args = ap.parse_args()

    with open(SPECS) as f:
        table = json.load(f)['specs']
    specs = args.spec.split(',') if args.spec else list(table)
    for spec in specs:
        if spec not in table:
            sys.exit(f"no spec {spec} in {SPECS}: {', '.join(table)}")
    if args.list and len(specs) != 1:
        sys.exit('--list needs one --spec')
    lists = {}
    for spec in specs:
        path = args.list or list_path(spec, table[spec])
        if not os.path.exists(path):
            sys.exit(f'{spec} has no list at {path}')
        with open(path) as f:
            lists[spec] = json.load(f)
    # The faction and build copies of each list are priced as the spec's own: their picks need a number too.
    owner = {spec: spec for spec in lists}
    if not args.list:
        for spec in specs:
            for label, path in variant_lists(ROOT, spec, table[spec], table):
                with open(path) as f:
                    lists[label] = json.load(f)
                owner[label] = spec

    ah = args.ah or newest_ah_file(args.wow)
    wago = args.wago or latest_wago(WAGO)
    if not ah or not wago:
        sys.exit(f'no auction data ({ah}) or wago tables ({wago})')
    prices, recipes = load_prices(ah), load_recipes(wago)
    with open(CONTENT) as f:
        content = json.load(f)

    gear = sorted(set(glob.glob(os.path.join(os.path.dirname(newest_file(args.wow, 'BayovWikiGear/Data.lua') or ''),
                                             'Data*.lua'))))
    dungeons = newest_file(args.wow, 'BayovWikiDungeons/Data.lua')
    atlas = newest_file(args.wow, 'AtlasLootClassic_DungeonsAndRaids/droprate.lua')
    drops = load_drops(gear) if gear else {}
    bosses = load_bosses(dungeons) if dungeons else {}
    rates = load_droprates(atlas) if atlas else {}
    sets = {}
    if args.sets:
        for spec in specs:
            for label, path in set_paths(ROOT, spec, table[spec], table):
                with open(path) as f:
                    sets[label] = [i for i in json.load(f)['items'] if i and i.get('id')]
    effort, unknown = {}, set()
    for e in ([e for bis in lists.values() for es in bis['slots'].values() for e in es]
              + [{'id': i['id'], 'name': str(i['id'])} for items in sets.values() for i in items]):
        if e['id'] not in drops or e['id'] in effort:
            continue
        r = drop_effort(drop_sources(e['id'], drops, bosses, rates),
                        args.gold_per_hour, args.roll_share, args.run_overhead)
        if r:
            effort[e['id']] = r
        elif content.get(str(e['id']), {}).get('avail') not in SKIP_AVAIL:
            unknown.add(e['name'])

    print(f'prices from {ah}, recipes from {wago}, line {args.max:g}g per DPS')
    print(f'drops from {gear[0] if gear else None}, wings from {dungeons}, AtlasLoot rates from {atlas}')
    print(f'effort at {args.gold_per_hour:g}g per hour, roll share {args.roll_share:g}, run overhead {args.run_overhead:g} min')
    if args.sets:
        names = {str(e['id']): e['name'] for bis in lists.values() for es in bis['slots'].values() for e in es}
        for spec, items in sets.items():
            total, parts = set_gold(items, prices, recipes, effort, names, content)
            print(f"{spec:28s} {total:8.0f}g  {', '.join(parts)}")
        return
    priced = {}
    for spec, bis in lists.items():
        print(f'\n{spec}')
        priced[spec] = {}
        for slot, entries in bis['slots'].items():
            in_slot = {}
            for r in price_slot(slot, entries, content, prices, recipes, args.max, effort):
                if not r['gold']:
                    continue
                # random suffixes of one item in one slot keep the cheapest number (a suffix with no number only when
                # none has one): the line drops an item by its ID, so Lunar Wand of Magic's 107g per DPS used to drop
                # Demonology's pick, Lunar Wand of Shadow Wrath
                prev = in_slot.get(str(r['id']))
                key = lambda x: (x['gpd'] is None, x['gpd'] or 0)
                if prev is None or key(r) < key(prev):
                    in_slot[str(r['id'])] = r
                over = r['gpd'] is not None and r['gpd'] > args.max
                if r['gpd'] is not None:
                    print(f"{slot:9s} {r['name'][:30]:30s} {r['gold']:8.1f}g {r['gpd']:8.1f}g/DPS over "
                          f"{r['over'][:28]:28s}{' PICK' if r['pick'] else '     '}{' OUT' if over else '    '}  {r['how']}")
            for iid, r in in_slot.items():
                # an item on two slots (Felstriker mainhand and offhand) keeps its dearest slot's number: the offhand
                # row, often unpriced, used to overwrite the mainhand's, so the mainhand pick was never marked out
                prev = priced[spec].get(iid)
                if prev is None or (r['gpd'] or 0) > (prev['gpd'] or 0):
                    priced[spec][iid] = r
    # a copy's rows join its spec's, keeping the dearer number of an item both price
    for label in [l for l in priced if owner[l] != l]:
        for iid, r in priced.pop(label).items():
            prev = priced[owner[label]].get(iid)
            if prev is None or (r['gpd'] or 0) > (prev['gpd'] or 0):
                priced[owner[label]][iid] = r
    if unknown:
        print(f"\ndrops with no known chance, so no effort price: {', '.join(sorted(unknown))}")

    if not args.write:
        return
    on_list = {}
    for label, bis in lists.items():
        on_list.setdefault(owner[label], set()).update(
            str(e['id']) for entries in bis['slots'].values() for e in entries)
    changed = apply_prices(content, priced, on_list) + apply_hand_prices(content)
    with open(CONTENT, 'w') as f:
        f.write(content_text(content))
    print(f'wrote {CONTENT}, {changed} entries changed')


if __name__ == '__main__':
    main()
