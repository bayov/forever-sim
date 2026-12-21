"""How often elites, raid trash and dungeon mobs crit players on Forever, from Warcraft Logs (docs/tank_sim.md,
"Elites and dungeon bosses").

    W="python3 tools/warcraftlogs/wcltrash.py --site forever"
    $W --budget 5 find --reports-from avoid.json -o rfights.json     # wcltanks avoid's raid reports: their trash
    $W --budget 60 find --zone 3000 --dungeon Stratholme --dungeon Scholomance -o dfights.json   # dungeon runs
    $W --budget 150 fetch rfights.json dfights.json -o swings.json
    $W records swings.json --sheets ADUMP -o recs.json              # players of a tank class with no sheet
    go run -tags with_db ./tools/wclsim -in recs.json -tank-requests SH/req
    go run -tags with_db ./tools/tankbench -iters 1 -labeled -dump SH/dump -encounter tools/encounters/gharalis.json SH/req/*.json
    $W table swings.json --sheets ADUMP --sheets SH/dump -o table.md

Warcraft Logs gives what we need in two queries a raid report (the whole report, kept to its trash fights and the
adds of its boss fights) or a dungeon run (Warcraft Logs makes a whole run one fight), plus combatantinfo:

- the enemies' white swings (DamageDone as Enemies, ability 1 "Melee"): each swing's outcome on each player;
- the players' white swings (DamageDone, ability 1, includeResources): each carries its NPC target's level
  (Warcraft Logs calls it itemLevel; 63 on every Hyjal boss) and maximum health. Only --level-reports raid
  reports read them (they cost about 4x as much); the rest take the NPCs' levels by NPC id.

Kinds: Warcraft Logs marks an encounter's bosses "Boss". The rest is "elite" when its health is at least
--elite-hp (default 15000: Hyjal's trash has 18k-1.2M, its summoned saplings and archers 9k) and "normal" below.
In a dungeon that split is by size only: Classic's level 58-60 dungeon elites run 8-40k.

The players' Defense: a tank class player's (warrior, paladin, druid, shaman) from its tank bench sheet (wcltanks
avoid's sheets, or `records` then wclsim -tank-requests and tankbench -dump on its own gear and talents, matched
by report and name). A sheet is at level 60, so its bonus Defense is the sheet's less 300. Everyone else counts
as Defense 5 x its level (no Defense on its gear). A tank class player with no sheet gets rows with no
expectation. Players are level 60 in the raids; in a dungeon a player's level comes from its own white swings,
whose glance rate against NPCs of known level gives the gap (`player_level`), and only level 60s count unless
--any-level.

`table` compares the outcomes with two rules, per swing, from the attacker's level L, the player's level P and
bonus Defense B:

- Classic: crit 5% + 0.04% x (5L - 5P - B), never under 0;
- Forever as the sim has it (sim/core/target.go, newWeaponAttackTable): 0.2% x (L - P) - 0.04% x B, never under 0.

Both expectations are for a table that isn't full: warriors in Shield Block and paladins in Holy Shield push
crits off it, so their rows fall short of Classic's (docs/tank_sim.md); druids and non-tanks are the clean test.
"""
import argparse, collections, glob, json, math, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wcl
from wclcli import WHITE, interval

RAID_ZONES = {3001, 3002, 3003}
DUNGEON_ZONE = 3000
GLANCE, CRIT, CRIT_BLOCK, CRIT_RESIST = 6, 2, 5, 17
OUTCOME_OF = {0: 'miss', 7: 'dodge', 8: 'parry', 4: 'block', 5: 'block', 2: 'crit', 15: 'crush', 1: 'hit',
              6: 'hit', 10: 'miss', 14: 'miss', 16: 'hit', 17: 'crit'}
OUTCOMES = ('miss', 'dodge', 'parry', 'block', 'crit', 'crush', 'hit')
TANK_CLASSES = {'Warrior', 'Paladin', 'Druid', 'Shaman'}


def classic_crit(level, player_level, bonus):
    """Classic: 5% plus 0.04% a point of the attacker's skill (5 a level) over the defender's Defense."""
    return max(0.0, 0.05 + 0.0004 * (5 * level - (5 * player_level + bonus)))


def forever_crit(level, player_level, bonus):
    """The sim's Forever rule (newWeaponAttackTable): 0.2% a level over the player, less 0.04% a bonus Defense
    point."""
    return max(0.0, 0.002 * (level - player_level) - 0.0004 * bonus)


# find: the fights to read.

def cmd_find(a):
    reports = []
    for path in a.reports_from or []:
        # wcltanks avoid or measure records: their reports, which have tank bench sheets.
        for code in dict.fromkeys(r['report'] for r in json.load(open(path))):
            reports.append((None, code))
    for z in a.zone or []:
        page = 1
        while page <= a.pages:
            r = wcl.query('''query($z: Int, $p: Int) { reportData { reports(zoneID: $z, page: $p, limit: 100) {
                data { code title startTime endTime zone { id name } } has_more_pages } } }''',
                          {'z': z, 'p': page}, ttl=wcl.DAY)['reportData']['reports']
            reports += [(z, x['code']) for x in r['data']]
            if not r['has_more_pages']:
                break
            page += 1
    out = json.load(open(a.out)) if a.append and os.path.exists(a.out) else []
    have = {x['code'] for x in out}
    n = 0
    for z, code in reports:
        if code in have:
            continue
        try:
            meta = wcl.report_meta(code)
        except wcl.BudgetError as err:
            print(f'stopped: {err}', file=sys.stderr)
            break
        except RuntimeError as err:
            if 'archived' in str(err) or 'permission' in str(err):
                continue
            raise
        have.add(code)
        z = z or (meta.get('zone') or {}).get('id')
        if z in RAID_ZONES:
            trash = [f['id'] for f in meta['fights'] if not f.get('encounterID')]
            if len(trash) >= a.min_trash:
                out.append({'code': code, 'zone': z, 'kind': 'raid', 'fights': trash,
                            'bosses': [f['id'] for f in meta['fights'] if f.get('encounterID')]})
                n += 1
        else:
            for f in meta['fights']:
                if f.get('encounterID') and (not a.dungeon or f['name'] in a.dungeon):
                    out.append({'code': code, 'zone': z, 'kind': 'dungeon', 'fights': [f['id']], 'name': f['name'],
                                'secs': (f['endTime'] - f['startTime']) / 1000})
                    n += 1
    json.dump(out, open(a.out, 'w'), indent=1)
    print(f'{n} new entries, {len(out)} in {a.out}', file=sys.stderr)
    print(collections.Counter(x.get('name', 'raid') for x in out).most_common(), file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


# fetch: the swings both ways.

def npc_info(meta, friendly):
    """{(actor id, instance): [level, max health, glances by players, player swings]} from the players' white
    swings with includeResources, and {player id: {NPC level: [glances, swings]}} for player levels."""
    actors = {x['id']: x for x in meta['masterData']['actors']}
    npc = {}
    by_player = collections.defaultdict(lambda: collections.defaultdict(lambda: [0, 0]))
    for e in friendly:
        if e.get('type') != 'damage' or e.get('resourceActor') != 2:
            continue
        t = actors.get(e.get('targetID'), {})
        if t.get('type') != 'NPC' or e.get('itemLevel') is None:
            continue
        k = (e['targetID'], e.get('targetInstance', 0))
        v = npc.setdefault(k, [e['itemLevel'], e.get('maxHitPoints'), 0, 0])
        v[1] = max(v[1] or 0, e.get('maxHitPoints') or 0)
        if actors.get(e.get('sourceID'), {}).get('type') == 'Player':
            v[2] += e.get('hitType') == GLANCE
            v[3] += 1
            p = by_player[e['sourceID']][e['itemLevel']]
            p[0] += e.get('hitType') == GLANCE
            p[1] += 1
    return npc, by_player


def fetch_entry(x, friendly=True):
    code = x['code']
    meta = wcl.report_meta(code)
    actors = {y['id']: y for y in meta['masterData']['actors']}
    fights = {f['id']: f for f in meta['fights']}
    want = set(x['fights'])
    if x['kind'] == 'raid':
        # The whole report in one go (its pages are far fewer than a query a trash fight), kept to its trash.
        en = wcl.events(code, None, 'DamageDone', hostility='Enemies', ability_id=WHITE)
        # The players' swings cost about 4x as much (includeResources): a few reports give every trash NPC's
        # level, which the rest take by NPC id.
        fr = wcl.events(code, None, 'DamageDone', ability_id=WHITE, resources=True) if friendly else []
    else:
        f = x['fights'][0]
        en = wcl.events(code, f, 'DamageDone', hostility='Enemies', ability_id=WHITE)
        fr = wcl.events(code, f, 'DamageDone', ability_id=WHITE, resources=True)
    npc, by_player = npc_info(meta, fr)
    swings = []
    for e in en:
        if e.get('type') != 'damage' or e.get('abilityGameID') != WHITE:
            continue
        src, tgt = actors.get(e.get('sourceID'), {}), actors.get(e.get('targetID'), {})
        if tgt.get('type') != 'Player' or src.get('type') not in ('NPC', 'Boss'):
            continue
        fid = e.get('fight')
        boss_fight = bool(fights.get(fid, {}).get('encounterID')) if x['kind'] == 'raid' else False
        if x['kind'] == 'raid' and fid not in want and not boss_fight:
            continue
        info = npc.get((e['sourceID'], e.get('sourceInstance', 0)))
        swings.append([fid, src.get('gameID'), src.get('name'), src.get('subType'), info[0] if info else None,
                       info[1] if info else None, e['targetID'], e.get('hitType'), 1 if boss_fight else 0])
    # NPCs with no player swing on them: their gameID's level from any instance that had one.
    by_game = collections.defaultdict(collections.Counter)
    for (aid, _), v in npc.items():
        by_game[actors[aid].get('gameID')][(v[0], v[1])] += v[3] or 1
    levels = {str(g): c.most_common(1)[0][0] for g, c in by_game.items()}
    glance = collections.defaultdict(lambda: [0, 0])
    for (aid, _), v in npc.items():
        g = glance[f"{actors[aid].get('gameID')}:{v[0]}"]
        g[0] += v[2]
        g[1] += v[3]
    players = {str(p): {'name': actors[p].get('name'), 'class': actors[p].get('subType'),
                        'glance': {str(l): v for l, v in d.items()}} for p, d in by_player.items()}
    for s in swings:
        p = s[6]
        players.setdefault(str(p), {'name': actors[p].get('name'), 'class': actors[p].get('subType'), 'glance': {}})
    return {'code': code, 'kind': x['kind'], 'zone': x['zone'], 'name': x.get('name'), 'swings': swings,
            'levels': levels, 'glance': dict(glance), 'players': players}


class _NotCached(Exception):
    pass


def cached_only(fn, *args, **kw):
    """fn's answer from the cache alone, or None."""
    post = wcl._post

    def refuse(*_, **__):
        raise _NotCached()
    wcl._post = refuse
    try:
        return fn(*args, **kw)
    except _NotCached:
        return None
    finally:
        wcl._post = post


def combatants(x, spend=True):
    """{player id: combatantinfo in wcltanks avoid's shape} for an entry. A raid report's come from its boss
    kills (the cached ones first: wcltanks avoid read them), a dungeon run's from the run."""
    fights = x['fights'] if x['kind'] == 'dungeon' else x.get('bosses') or []
    got = {}
    order = [(f, False) for f in fights] + ([(fights[0], True)] if spend and fights else [])
    for fid, fetch in order:
        evs = (wcl.events(x['code'], fid, data_type='CombatantInfo') if fetch else
               cached_only(wcl.events, x['code'], fid, data_type='CombatantInfo'))
        for e in evs or []:
            if e.get('type') == 'combatantinfo' and e.get('gear'):
                got.setdefault(str(e['sourceID']), e)
        if got and x['kind'] == 'raid' and len(got) >= 15:
            break
        if got and fetch:
            break
    out = {}
    for pid, c in got.items():
        out[pid] = {'gear': [{'slot': i, 'id': g['id'], 'ilvl': g.get('itemLevel'), 'enchant': g.get('permanentEnchant'),
                              'temp_enchant': g.get('temporaryEnchant'), 'gems': g.get('gems', []),
                              'bonusIDs': g.get('bonusIDs', [])} for i, g in enumerate(c.get('gear') or [])],
                    'talents_raw': {'talentTree': c.get('talentTree'), 'talents': c.get('talents'),
                                    'specID': c.get('specID')},
                    'stats': {k: c.get(k) for k in ('strength', 'agility', 'stamina', 'armor', 'specID')}}
    return out


def cmd_fetch(a):
    entries = []
    for p in a.fights:
        entries += json.load(open(p))
    out = json.load(open(a.out)) if os.path.exists(a.out) and not a.fresh else []
    have = {(r['code'], r.get('name')) for r in out}
    n = 0
    byk = {(x['code'], x.get('name')): x for x in entries}
    try:
        for r in out:
            if 'ci' not in r and (r['code'], r.get('name')) in byk:
                r['ci'] = combatants(byk[(r['code'], r.get('name'))], spend=not a.no_spend_ci)
    except wcl.BudgetError as err:
        print(f'stopped: {err}', file=sys.stderr)
        json.dump(out, open(a.out, 'w'))
        return
    nfr = sum(1 for r in out if r['kind'] == 'raid' and r['levels'])
    for x in entries:
        if (x['code'], x.get('name')) in have:
            continue
        if a.kind and x['kind'] != a.kind:
            continue
        if a.limit and n >= a.limit:
            break
        try:
            friendly = x['kind'] == 'dungeon' or nfr < a.level_reports
            rec = fetch_entry(x, friendly)
            rec['ci'] = combatants(x, spend=not a.no_spend_ci)
            nfr += x['kind'] == 'raid' and friendly
        except wcl.BudgetError as err:
            print(f'stopped: {err}', file=sys.stderr)
            break
        except RuntimeError as err:
            if 'archived' in str(err) or 'permission' in str(err):
                continue
            raise
        n += 1
        have.add((x['code'], x.get('name')))
        out.append(rec)
        print(f"{x['code']} {x.get('name') or 'raid'}: {len(rec['swings'])} swings", file=sys.stderr)
        json.dump(out, open(a.out, 'w'))
    json.dump(out, open(a.out, 'w'))
    print(f'{len(out)} records', file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


# table: the counts against the rules.

def load_sheets(dirs):
    """{(report, name): (Defense, block chance)} from tankbench -dump folders and wclsim's manifests beside them."""
    out = {}
    for d in dirs:
        mans = glob.glob(os.path.join(d, '..', '*', 'manifest.json')) + glob.glob(os.path.join(d, 'manifest.json'))
        man = {}
        for m in mans:
            for x in json.load(open(m)):
                man[x['file'][:-5]] = x
        for p in glob.glob(os.path.join(d, '*.json')):
            base = os.path.basename(p)[:-5]
            x = next((man[k] for k in (base, base.rsplit('_', 1)[0]) if k in man), None)
            if not x:
                continue
            try:
                sh = json.load(open(p))['raidMetrics']['parties'][0]['players'][0]['tankSheet']
            except (KeyError, IndexError, ValueError):
                continue
            out[(x['report'], x['name'])] = (sh['defense'], sh.get('block', 0))
    return out


def player_level(info, npc_glance):
    """A dungeon player's level from its white swings: the glance rate is 10% + 10% a level the NPC is over it
    (Classic's table, which Forever's raid bosses fit within a level), so each NPC level's rate gives a gap. None
    when it swung fewer than 40 times."""
    best = None
    tot = sum(v[1] for v in info['glance'].values())
    if tot < 40:
        return None
    # Maximum likelihood over levels 10-60.
    for L in range(10, 61):
        ll = 0.0
        for lv, (g, n) in info['glance'].items():
            p = min(0.4, max(0.1 + 0.1 * (int(lv) - L), 0.005)) if int(lv) >= L else 0.005
            ll += g * math.log(p) + (n - g) * math.log(1 - p)
        if best is None or ll > best[0]:
            best = (ll, L)
    return best[1]


def cmd_table(a):
    recs = []
    for p in a.swings:
        recs += json.load(open(p))
    sheets = load_sheets(a.sheets or [])
    rows = collections.defaultdict(lambda: {'n': 0, 'oc': collections.Counter(), 'classic': 0.0, 'forever': 0.0,
                                            'cvar': 0.0, 'fvar': 0.0})
    npcs = collections.defaultdict(lambda: {'n': 0, 'crit': 0, 'levels': collections.Counter(), 'hp': 0,
                                            'kind': None, 'classic': 0.0, 'zone': None})
    glance_by_level = collections.defaultdict(lambda: [0, 0])
    skipped = collections.Counter()
    known = collections.defaultdict(collections.Counter)
    for r in recs:
        for g, v in r['levels'].items():
            known[(r['kind'], g)][tuple(v)] += 1
    known = {k: c.most_common(1)[0][0] for k, c in known.items()}
    for r in recs:
        for k, (g, n) in r['glance'].items():
            if r['kind'] == 'raid':
                lv = int(k.split(':')[1])
                glance_by_level[lv][0] += g
                glance_by_level[lv][1] += n
        plevel = {}
        for pid, info in r['players'].items():
            plevel[pid] = 60 if r['kind'] == 'raid' else player_level(info, r['glance'])
        for fid, gid, name, sub, lv, hp, tgt, ht, boss_fight in r['swings']:
            if lv is None:
                lv, hp = (r['levels'].get(str(gid)) or known.get((r['kind'], str(gid))) or (None, None))
            if lv is None:
                skipped['no level'] += 1
                continue
            info = r['players'].get(str(tgt), {})
            pl = plevel.get(str(tgt))
            if pl is None:
                skipped['no player level'] += 1
                continue
            if pl != 60 and not a.any_level:
                skipped['player under 60'] += 1
                continue
            cls = info.get('class')
            sheet = sheets.get((r['code'], info.get('name')))
            # bonus Defense: a sheet's is at level 60 (the bench's), so its bonus is the sheet's less 300.
            if sheet:
                bonus, who = sheet[0] - 300, 'tank (sheet)'
            elif cls in TANK_CLASSES:
                bonus, who = None, 'tank class, no sheet'
            else:
                bonus, who = 0, 'non-tank'
            if sub == 'Boss':
                kind = 'raid boss' if r['kind'] == 'raid' else 'dungeon boss'
            elif (hp or 0) >= a.elite_hp:
                kind = 'raid elite' if r['kind'] == 'raid' else 'dungeon elite'
            else:
                kind = 'raid normal' if r['kind'] == 'raid' else 'dungeon normal'
            if r['kind'] == 'raid' and boss_fight and sub != 'Boss':
                kind = 'raid boss-fight add'
            gap = lv - pl
            if pl != 60:
                who += f' L{pl // 10 * 10}-{pl // 10 * 10 + 9}' if a.bands else f' L{pl}'
            for key in ((kind, gap, who, cls if who != 'non-tank' else 'non-tank'), (kind, gap, who, 'all'),
                        (kind, 'all', who, 'all')):
                R = rows[key]
                R['n'] += 1
                R['oc'][OUTCOME_OF.get(ht, 'other')] += 1
                if bonus is not None:
                    c = classic_crit(lv, pl, bonus)
                    f = forever_crit(lv, pl, bonus)
                    R['classic'] += c
                    R['forever'] += f
                    R['cvar'] += c * (1 - c)
                    R['fvar'] += f * (1 - f)
                    R['ndef'] = R.get('ndef', 0) + 1
                    R['def'] = R.get('def', 0) + 5 * pl + bonus
            N = npcs[(gid, name, r['kind'])]
            N['n'] += 1
            N['crit'] += OUTCOME_OF.get(ht) == 'crit'
            N['levels'][lv] += 1
            N['hp'] = max(N['hp'], hp or 0)
            N['kind'] = kind
    lines = ['# Elite, trash and dungeon-boss white swings on players, Forever (Warcraft Logs)', '',
             f"{len(recs)} records ({sum(r['kind'] == 'raid' for r in recs)} raid reports, "
             f"{sum(r['kind'] == 'dungeon' for r in recs)} dungeon runs). Skipped swings: {dict(skipped)}.", '',
             '## Glancing by NPC level (players\' white swings in raid reports: checks the level field)', '',
             '| NPC level | swings | glance | 95% |', '|---|---|---|---|']
    for lv in sorted(glance_by_level):
        g, n = glance_by_level[lv]
        if n >= 20:
            lines.append(f'| {lv} | {n} | {100 * g / n:.1f}% | {interval(g, n)} |')
    lines += ['', '## Crit by attacker, level gap and defender', '',
              'Expected crits are the sums of each swing\'s chance under each rule (table not full); "z" is '
              '(observed - expected) / sqrt(sum p(1-p)).', '',
              '| attacker | gap | defender | class | swings | mean Defense | crit | crit % (95%) | Classic exp | z | '
              'Forever exp | z | miss | dodge | parry | block | crush |',
              '|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|']

    def order(k):
        return (k[0], str(k[1]), k[2], k[3] != 'all', k[3])
    for key in sorted(rows, key=order):
        R = rows[key]
        n = R['n']
        if n < a.min_swings:
            continue
        oc = R['oc']
        c = oc['crit']
        share = lambda o: f"{100 * oc[o] / n:.1f}"
        if R.get('ndef'):
            ce, fe = R['classic'], R['forever']
            cz = (c - ce) / math.sqrt(R['cvar']) if R['cvar'] > 0 else float('nan')
            fz = (c - fe) / math.sqrt(R['fvar']) if R['fvar'] > 0 else float('inf') if c > fe else 0
            exp = f"{ce:.1f} | {cz:+.1f} | {fe:.1f} | {fz:+.1f}"
            dmean = f"{R['def'] / R['ndef']:.0f}"
        else:
            exp, dmean = '- | - | - | -', '?'
        lines.append(f"| {key[0]} | {key[1]} | {key[2]} | {key[3]} | {n} | {dmean} | {c} | {100 * c / n:.2f} "
                     f"({interval(c, n)}) | {exp} | {share('miss')} | {share('dodge')} | {share('parry')} | "
                     f"{share('block')} | {share('crush')} |")
    lines += ['', '## Attackers (swings on players, crits)', '', '| NPC | id | where | kind | level | max health | swings | crit |',
              '|---|---|---|---|---|---|---|---|']
    for (gid, name, where), N in sorted(npcs.items(), key=lambda kv: -kv[1]['n'])[:a.top]:
        lv = '/'.join(str(x) for x, _ in N['levels'].most_common())
        lines.append(f"| {name} | {gid} | {where} | {N['kind']} | {lv} | {N['hp']} | {N['n']} | {N['crit']} |")
    text = '\n'.join(lines) + '\n'
    if a.out:
        open(a.out, 'w').write(text)
    print(text)


def cmd_records(a):
    """wcltanks avoid-shaped records of the players of a tank class who took swings and have no sheet, for
    `wclsim -tank-requests` and `tankbench -dump` (their Defense from their gear and talents)."""
    recs = []
    for p in a.swings:
        recs += json.load(open(p))
    sheets = load_sheets(a.sheets or [])
    out = []
    for r in recs:
        taken = collections.Counter(s[6] for s in r['swings'])
        for pid, c in (r.get('ci') or {}).items():
            info = r['players'].get(pid) or {}
            if info.get('class') not in TANK_CLASSES or taken[int(pid)] < a.min_swings:
                continue
            if (r['code'], info.get('name')) in sheets:
                continue
            out.append({'report': r['code'], 'fight': (r.get('fight_ids') or [0])[0], 'encounter': 0, 'boss': a.boss,
                        'name': info.get('name'), 'class': info.get('class'), 'actor_id': int(pid),
                        'white': {'swings': taken[int(pid)], 'outcomes': {}}, **c})
    seen = set()
    out = [x for x in out if not ((x['report'], x['name']) in seen or seen.add((x['report'], x['name'])))]
    json.dump(out, open(a.out, 'w'), indent=1)
    print(f'{len(out)} records: {dict(collections.Counter(x["class"] for x in out))}', file=sys.stderr)


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--site', default='forever')
    ap.add_argument('--budget', type=float, default=50)
    sub = ap.add_subparsers(dest='cmd', required=True)
    s = sub.add_parser('find', help='the newest reports of zones: raid trash fights, dungeon runs')
    s.add_argument('--zone', type=int, action='append', help='3000 Dungeons, 3001-3003 the raids')
    s.add_argument('--reports-from', action='append', help="the reports of wcltanks avoid's records (they have sheets)")
    s.add_argument('--pages', type=int, default=1, help='listing pages of 100 reports a zone')
    s.add_argument('--dungeon', action='append', help="keep only these runs (Warcraft Logs' names, e.g. Stratholme)")
    s.add_argument('--min-trash', type=int, default=5, help='raid reports with fewer trash fights are left out')
    s.add_argument('--append', action='store_true')
    s.add_argument('-o', '--out', required=True)
    s = sub.add_parser('fetch', help='the white swings both ways of each entry of find\'s files')
    s.add_argument('fights', nargs='+')
    s.add_argument('-o', '--out', required=True)
    s.add_argument('--kind', choices=('raid', 'dungeon'))
    s.add_argument('--limit', type=int, default=0, help='entries to read at most this run')
    s.add_argument('--fresh', action='store_true', help="start -o over instead of adding to it")
    s.add_argument('--no-spend-ci', action='store_true', help='take combatantinfo from the cache only')
    s.add_argument('--level-reports', type=int, default=6,
                   help="raid reports whose players' swings are read for the NPCs' levels (the rest use them by id)")
    s = sub.add_parser('table', help='crit by attacker, level gap and defender, against both rules')
    s.add_argument('swings', nargs='+')
    s.add_argument('--sheets', action='append', help='tankbench -dump folders (with a wclsim manifest.json)')
    s.add_argument('--elite-hp', type=int, default=15000)
    s.add_argument('--min-swings', type=int, default=50)
    s.add_argument('--top', type=int, default=40)
    s.add_argument('--any-level', action='store_true', help='keep dungeon players under level 60')
    s.add_argument('--bands', action='store_true', help="with --any-level, group players by ten levels")
    s.add_argument('-o', '--out')
    s = sub.add_parser('records', help="tank-class players with no sheet, for wclsim -tank-requests")
    s.add_argument('swings', nargs='+')
    s.add_argument('--sheets', action='append')
    s.add_argument('--min-swings', type=int, default=20)
    s.add_argument('--boss', default='gharalis', help="the request's file name part (any bench boss: only the sheet is read)")
    s.add_argument('-o', '--out', required=True)
    a = ap.parse_args()
    wcl.SITE = a.site
    wcl.BUDGET = a.budget
    {'find': cmd_find, 'fetch': cmd_fetch, 'table': cmd_table, 'records': cmd_records}[a.cmd](a)


if __name__ == '__main__':
    main()
