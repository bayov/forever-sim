"""Write the tank side of the encounter files from Warcraft Logs numbers.

The boss's melee, its abilities on the tank, the fight's length and the healing a raid puts on its
main tank, from what `wclcli.py tank -o` mined (tools/encounters/logs/*.json). docs/tank_sim.md,
Encounters, says how the numbers were picked.

    python3 tools/encounters/from_logs.py --site forever tools/encounters/logs/forever_hyjal_tank.json
    python3 tools/encounters/from_logs.py --site anniversary tools/encounters/logs/anniversary_*.json
    python3 tools/encounters/from_logs.py --site sod tools/encounters/logs/sod_*.json

WoW Forever's own bosses (Hyjal Summit, the benches' set) are tools/encounters/<boss>.json; the
Classic bosses they replaced (2026-12-13) are tools/encounters/classic/, the Anniversary realms'
logs there and Season of Discovery's in classic/sod/.

The template (the bosses, their abilities and abilitiesSource) is the boss's own file, whatever
logs it took last. For a Classic boss, a weapon damage ability (`weapon`) takes the logs' hits, or
scales with the melee when they're too few, and the other abilities keep their client spell data
and script timers. For a Forever boss, every ability event in the template whose spell is in `log`
takes its rate from the logs (its hits or ticks a minute of tanking) and, with enough hits, its
damage, and the logs' abilities on the tank left out of the template are spread over the kept ones.

A log's swings had a raid's debuffs on the boss (Demoralizing Shout, Curse of Weakness,
Thunder Clap), and the bench puts the requests' own on him again, so the weapon damage and swing
speed are taken back through them (`tankbench -boss-stats`): under the bench's debuffs the sim's
boss swings as the log's did. That assumes the logged raids had about the bench's debuffs.
"""
import argparse, copy, json, os, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, '../..'))
REQUEST = 'tools/tankbench/req/warrior_protection.json'

SITES = {
    # WoW Forever's own realms (forever.warcraftlogs.com): Hyjal Summit is zone 3002.
    'forever': {'label': 'WoW Forever', 'tier': 'logs: Forever', 'subdomain': 'forever'},
    'sod': {'label': 'Season of Discovery', 'tier': 'logs: Season of Discovery', 'subdomain': 'sod'},
    # The Anniversary realms' Hardcore realms (Doomhowl, Soulseeker), which share the vanilla
    # site with Classic Era: fresh.warcraftlogs.com's API serves the Classic progression realms.
    'anniversary': {'label': 'the Anniversary Hardcore realms', 'tier': 'logs: Anniversary', 'subdomain': 'vanilla'},
    'era': {'label': 'Classic Era', 'tier': 'logs: Era', 'subdomain': 'vanilla'},
}
DIFFICULTY = {3: 'Normal', 4: 'Heroic', 5: 'Mythic'}

# Each boss: its Warcraft Logs encounter on each site, what its fight length is (the kill's
# length, the main tank's time on him, or his longest stretch on one tank), and its weapon damage
# abilities: the file's spell ID and the IDs the logs show it as. A Forever boss instead names the
# spells whose events take their rate and damage from the logs (`log`), and `swap` sets the boss's
# tank swaps to the logs' median stretch on one tank.
BOSSES = {
    # WoW Forever's Hyjal Summit (zone 3002, 20 players): the benches' bosses since 2026-12-13.
    # Gharalis is traded between two or three tanks: the bench's one tank holds him for one stretch, since holding him
    # for the main tank's whole time (63 s) piles bites and bleeds on one tank that the game spreads over two or three.
    # His abilities on the tank are set by hand (no 'log'): the bleed starts with each bite, 15 s into the stretch,
    # which the logs' rates alone don't give (gharalis.json abilitiesSource).
    'gharalis': {'ids': {'forever': 3345}, 'length': 'stint', 'weapon': {}, 'swap': True},
    'kathris': {'ids': {'forever': 3346}, 'length': 'tanking', 'weapon': {}, 'swap': True, 'log': [1269404]},
    'dusksong': {'ids': {'forever': 3340}, 'length': 'tanking', 'weapon': {}, 'log': [1272982, 1307008, 1272962],
                 # raid_from_logs.py leaves these off the non-tanks. Her Shoot and Charged Shot are on the tank by hand.
                 'raid_skip': {
                     1272771: 'it hits her target (in the logs 47 of 81 on a tank and most of the rest on paladins and '
                              'druids, her first target before the Stormwraith comes), so it is a BossTarget event of the tank side',
                     1272973: 'Ruination, 9,471 to 11,027 Shadow, more than a non-tank\'s health: it killed 11 of its 12 '
                              'targets, in 2 of the 6 kills, which no healer can prevent, so it only made every healer\'s carry the same'}},
    'anara': {'ids': {'forever': 3341}, 'length': 'tanking', 'weapon': {},
              'log': [1270650, 1270651, 1271100, 1271047, 1293991]},
    # The Classic bosses the benches used until 2026-12-13 (tools/encounters/classic).
    'magmadar': {'ids': {'sod': 100664, 'anniversary': 50664, 'era': 50664}, 'length': 'fight', 'weapon': {}},
    'golemagg': {'ids': {'sod': 100670, 'anniversary': 50670, 'era': 50670}, 'length': 'fight',
                 # Double Attack's extra swings log as white swings, so they're in the swing rate.
                 'weapon': {18943: 'in swings'}},
    # Elemental Fire procs on his landed hits: about 3 in 4 swings on the Anniversary realms, far
    # fewer in Season of Discovery, so its rate is the logs' (its hits a minute of tanking).
    'ragnaros': {'ids': {'sod': 100672, 'anniversary': 50672, 'era': 50672}, 'length': 'tanking', 'weapon': {},
                 'log_rate': {20564: '20564'}},
    'onyxia': {'ids': {'sod': 151084, 'anniversary': 51084, 'era': 51084}, 'length': 'tanking',
               'weapon': {19983: [19983], 19633: [19633]}},
    'broodlord': {'ids': {'sod': 100612, 'anniversary': 50612, 'era': 50612}, 'length': 'fight',
                  'weapon': {24573: [24573], 18670: [18670], 15284: [15284, 15754]}},
    'vaelastrasz': {'ids': {'sod': 100611, 'anniversary': 50611, 'era': 50611}, 'length': 'stint',
                    'weapon': {19983: [19983]}},
    'chromaggus': {'ids': {'sod': 100616, 'anniversary': 50616, 'era': 50616}, 'length': 'fight', 'weapon': {}},
}
CLASSIC = os.path.join(HERE, 'classic')


def is_forever(boss):
    return 'forever' in BOSSES[boss]['ids']


def site_dir(site):
    """Where a site's files are: Forever's in tools/encounters, the Anniversary realms' in classic/ (they scored tanks
    until 2026-12-13, the user, 2026-11-02), the other sites' in classic/<site>."""
    return HERE if site == 'forever' else CLASSIC if site == 'anniversary' else os.path.join(CLASSIC, site)


LENGTHS = {'fight': ('lengths', 'the kills\' length'),
           'tanking': ('tankings', "the main tank's time on him a kill"),
           'stint': ('stints', "his longest stretch on one tank a kill")}

# Fewer normal hits than this and a range isn't worth fitting.
MIN_HITS = 20
MIN_ABILITY_HITS = 8


def pctl(xs, p):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, max(0, round(p / 100 * (len(xs) - 1))))] if xs else 0


def median(xs):
    return pctl(xs, 50)


def stretch(p05, p95):
    """The range of an even roll whose 5th and 95th percentiles are these."""
    w = (p95 - p05) / 0.9
    return p05 - 0.05 * w, p95 + 0.05 * w


def boss_stats(path):
    out = subprocess.run(['go', 'run', '-tags=with_db', './tools/tankbench', '-boss-stats', '-encounter', path, REQUEST],
                         cwd=ROOT, capture_output=True, text=True, check=True).stdout
    return json.loads(next(l for l in out.splitlines() if l.startswith('{')))


def fmt(x):
    return f'{x:,.0f}'


def expected_hits(first, every, dur, var, ticks=0, tick_seconds=0):
    """The hits (or ticks) a timer at first then every every seconds (0: once) makes on average in a fight of dur ± var
    seconds (the sim rolls the length evenly in between). A ticking event's ticks stop at the next application, which
    restarts it (a sim DoT refreshes, it doesn't stack)."""
    n, tot = 200, 0
    for i in range(n):
        d = dur - var + (i + 0.5) / n * 2 * var
        c = first
        while c < d:
            nxt = c + every if every > 0 else float('inf')
            if ticks:
                tot += sum(1 for j in range(1, ticks + 1) if c + j * tick_seconds < min(d, nxt))
            else:
                tot += 1
            if every <= 0:
                break
            c = nxt
    return tot / n


def timer_for(count, first, dur, var, ticks=0, tick_seconds=0):
    """firstAt and everySeconds (0: once) that make count hits or ticks on average, or as near as a ticking event's
    applications come without overlapping (every no shorter than its ticks). first None starts the timer half a cycle
    in (a stretch of the fight, whose phase is anyone's), else at first."""
    def at(every):
        return every / 2 if first is None else first
    if first is not None and count <= expected_hits(first, 0, dur, var, ticks, tick_seconds):
        return first, 0
    lo, hi = max(0.5, ticks * tick_seconds), 20 * dur
    for _ in range(50):
        mid = (lo + hi) / 2
        lo, hi = (mid, hi) if expected_hits(at(mid), mid, dur, var, ticks, tick_seconds) > count else (lo, mid)
    every = (lo + hi) / 2
    return at(every), every


def log_row(m, ev):
    """The mined row of a template event: its ticks' row for a ticking event, else its hits'."""
    return m['abilities'].get(f'{ev["spellId"]} tick' if ev.get('ticks') else str(ev['spellId']))


def log_events(m, cfg, events, dur, var):
    """A Forever boss's abilities on the tank from the logs: each event whose spell is in cfg['log'] on a timer that
    lands the logs' hits (or ticks) a minute of tanking over the file's fight on average, its waits spread by a fifth
    either side. It starts at the logs' first use (median, at most half the fight in), or for a fight that is one
    tank's stretch (length stint), half a cycle in, since a stretch starts anywhere in the boss's timers. The logs' abilities on the tank left out of
    the template are spread over the kept ones (fill, by their landed damage a second); events of one spell and kind
    (two stacks of a bleed) share its rate. The damage is the logs' unmitigated 5th to 95th percentile stretched to
    an even roll when it has 8 hits or more and isn't skewed (95th under 1.5 times the median), else the template's.
    Returns sentences on where each number is from."""
    dps = {k: r['per_minute'] * r['landed_median'] / 60 for k, r in m['abilities'].items()}
    mine = [ev for ev in events if ev['spellId'] in cfg.get('log', ()) and ev.get('who') != 'NotTanks']  # the raid side's
    keys = {}
    for ev in mine:
        row = log_row(m, ev)
        if row is None:
            sys.exit(f'{m["name"]}: no logged row for event {ev["spellId"]}{" ticks" if ev.get("ticks") else ""}')
        keys.setdefault((ev['spellId'], bool(ev.get('ticks'))), []).append(ev)
    kept = sum(dps[f'{sid} tick' if t else str(sid)] for sid, t in keys)
    fill = sum(dps.values()) / kept if kept else 1
    text = [f'the logs\' other abilities on the tank ({fmt(sum(dps.values()) - kept)} of {fmt(sum(dps.values()))} '
            f'landed a second) spread over these, their rates times {fill:.2f}']
    for (sid, ticking), evs in keys.items():
        row = log_row(m, evs[0])
        hits = sum(row['outcomes'].values())
        for ev in evs:
            count = row['per_minute'] * fill * dur / 60 / len(evs)
            first = None if cfg['length'] == 'stint' else min(row.get('first_tanked_median', row['first_median']), dur / 2)
            first, every = timer_for(count, first, dur, var, ev.get('ticks') or 0, ev.get('tickSeconds') or 0)
            got = expected_hits(first, every, dur, var, ev.get('ticks') or 0, ev.get('tickSeconds') or 0)
            ev['firstAt'] = round(first, 1)
            ev.pop('randomTiming', None)
            if every:
                ev['everySeconds'], ev['spreadSeconds'] = round(every, 1), round(every / 5, 1)
            else:
                ev.pop('everySeconds', None)
                ev.pop('spreadSeconds', None)
        p05, med, p95 = row['unmitigated_p05'], row['unmitigated_median'], row['unmitigated_p95']
        if p05 > 0 and hits >= MIN_ABILITY_HITS and p95 <= 1.5 * med:
            lo, hi = stretch(p05, p95)
            for ev in evs:
                ev['minDamage'], ev['maxDamage'] = round(lo), round(hi)
            dmg = f'{fmt(lo)} to {fmt(hi)} unmitigated from {hits} hits'
        else:
            dmg = (f'the template\'s {fmt(evs[0]["minDamage"])} to {fmt(evs[0]["maxDamage"])} ({hits} hits, unmitigated '
                   + (f'{fmt(p05)}, {fmt(med)}, {fmt(p95)} at the 5th, 50th and 95th percentile' if p05 > 0 else 'not logged') + ')')
        ev = evs[0]
        text.append(f'{row["name"]} {sid}{" ticks" if ticking else ""} {row["per_minute"]:.2f} a minute of tanking'
                    + (f' in {len(evs)} events' if len(evs) > 1 else '')
                    + (f', {ev["ticks"]} ticks {ev["tickSeconds"]} s apart an application (a new one restarts it)' if ticking else '')
                    + f', first at {ev["firstAt"]:.0f} s'
                    + (f' then every {ev["everySeconds"]} s' if ev.get('everySeconds') else ' once')
                    + f' ({got * len(evs):.1f} {"ticks" if ticking else "hits"} a fight on average, the logs\' rate '
                    + f'{count * len(evs):.1f}), {dmg}')
    return text


def melee_from(m, st):
    """The file's minBaseDamage, damageSpread and swingSpeed from the log's normal hits."""
    # The roll within a kill, around the median over all kills: the spread between raids is
    # their debuffs, which the bench sets itself.
    lo, hi = stretch(m['unmitigated_median'] * m['unmitigated_rel_p05'], m['unmitigated_median'] * m['unmitigated_rel_p95'])
    k = 1 + st['attackPower'] * st['apCoefficient']
    dd = st['damageDone']
    base = (lo / dd - st['flatDamage']) / k
    spread = (hi / dd - st['flatDamage']) / base - k
    # The mean gap between swings while he's on the tank (parry haste in), back through Thunder Clap.
    # Parry haste is in it, so the files keep parryHaste false (docs/tank_sim.md, tank_mechanics-20261104-3).
    swings = sum(v for k2, v in m['swings'].items())
    gap = m['tanking_seconds'] / swings
    return round(base, 1), round(spread, 4), round(gap * st['attackSpeed'], 2), lo, hi, gap


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--site', choices=SITES, required=True)
    ap.add_argument('--out', help='where the files are (default: by site, tools/encounters for Forever, whose files score '
                    'tanks and healers, tools/encounters/classic for the Anniversary realms, classic/<site> for the others)')
    ap.add_argument('--template', help='the files whose bosses and abilities are kept (default: tools/encounters for '
                    'a Forever boss, tools/encounters/classic for a Classic one)')
    ap.add_argument('--boss', action='append', help='only this boss (repeat for more)')
    ap.add_argument('mined', nargs='+', help="wclcli.py tank -o files of this site")
    a = ap.parse_args()
    a.out = a.out or site_dir(a.site)
    site = SITES[a.site]
    mined = {}
    for path in a.mined:
        data = json.load(open(path))
        if isinstance(data, list):
            continue  # a sample file (the fights read), not what tank mined
        for enc, m in data.items():
            if not enc.startswith('_'):
                mined[int(enc)] = (m, os.path.relpath(path, ROOT))
    os.makedirs(a.out, exist_ok=True)
    for boss, cfg in BOSSES.items():
        if a.boss and boss not in a.boss:
            continue
        enc_id = cfg['ids'].get(a.site)
        if enc_id is None:
            continue
        if enc_id not in mined:
            print(f'{boss}: no log numbers for encounter {enc_id}, left as it is', file=sys.stderr)
            continue
        m, mined_path = mined[enc_id]
        tpl_path = os.path.join(a.template or (HERE if is_forever(boss) else CLASSIC), boss + '.json')
        d = json.load(open(tpl_path))
        st = boss_stats(os.path.relpath(tpl_path, ROOT))
        target = d['encounter']['targets'][0]
        if m['unmitigated_hits'] < MIN_HITS:
            print(f'{boss}: only {m["unmitigated_hits"]} normal hits, melee left as it is', file=sys.stderr)
            continue
        k0 = 1 + st['attackPower'] * st['apCoefficient']
        old_mid = target['minBaseDamage'] * (k0 + target['damageSpread'] / 2)
        base, spread, swing, lo, hi, gap = melee_from(m, st)
        target['minBaseDamage'], target['damageSpread'], target['swingSpeed'] = base, spread, swing
        scale = base * (k0 + spread / 2) / old_mid

        # The weapon damage abilities: the log's hits, or the file's scaled with the melee.
        ab_text = []
        events = d['encounter'].get('raidDamage', [])
        for ev in list(events):
            if ev['spellId'] in cfg.get('log_rate', {}):
                row = m['abilities'].get(cfg['log_rate'][ev['spellId']])
                if row:
                    ev['everySeconds'] = round(60 / row['per_minute'], 2)
                    if ev is events[0] or not ev.get('ticks'):
                        ab_text.append(f'{row["name"]} {ev["spellId"]} {row["per_minute"]:.1f} a minute of tanking')
            ids = cfg['weapon'].get(ev['spellId'])
            if ids is None:
                continue
            if ids == 'in swings':
                events.remove(ev)
                continue
            rows = [m['abilities'][str(i)] for i in ids if str(i) in m['abilities']]
            hits = sum(r['outcomes'].get('hit', 0) for r in rows)
            if rows and hits >= MIN_ABILITY_HITS:
                r = max(rows, key=lambda r: r['outcomes'].get('hit', 0))
                alo, ahi = stretch(r['unmitigated_p05'], r['unmitigated_p95'])
                ev['minDamage'], ev['maxDamage'] = round(alo), round(ahi)
                ab_text.append(f'{r["name"]} {ev["spellId"]} {fmt(alo)} to {fmt(ahi)} from {hits} hits')
            else:
                ev['minDamage'], ev['maxDamage'] = round(ev['minDamage'] * scale), round(ev['maxDamage'] * scale)
                ab_text.append(f'{ev["spellId"]} scaled with the melee ({hits} hits in the logs, too few)')

        # The fight's length.
        key, what = LENGTHS[cfg['length']]
        xs = m[key]
        dur = median(xs)
        var = min((pctl(xs, 90) - pctl(xs, 10)) / 2, dur / 2)
        d['encounter']['duration'] = round(dur)
        d['encounter']['durationVariation'] = round(var)
        if cfg.get('log'):
            ab_text += log_events(m, cfg, events, round(dur), round(var))
        if cfg.get('swap'):
            target['tankSwapSeconds'] = round(median(m['stints']))
            ab_text.append(f'tank swaps every {target["tankSwapSeconds"]} s, the median of each kill\'s longest stretch on one '
                           f'tank (10th to 90th percentile {pctl(m["stints"], 10):.0f} to {pctl(m["stints"], 90):.0f} s)')

        # The healing on the main tank.
        h = m['file_healing']
        healers = max(1, round(h['healers']))
        hps_each = m['healers_hps'] / healers
        cast = healers / m['healers_heals_ps']
        d['healing'] = {
            'healers': healers, 'hpsEach': round(hps_each), 'castSeconds': round(cast, 2),
            'notes': (f'From {site["label"]}\'s logs ({m["fights"]} kills): while the boss was on the main tank, '
                      f'{healers} healers had 5% or more of its healing (the median kill), and the healing it took '
                      f'from others was {fmt(m["healers_hps"])} a second with overheal and absorbs '
                      f'({m["hps_effective"] / max(m["hps_total"], 1) * 100:.0f}% of the heals effective), '
                      f'{m["healers_heals_ps"]:.2f} heals and HoT ticks a second, against {fmt(m["dtps"])} damage taken '
                      f'a second. The tank\'s own heals ({m["own_share"] * 100:.0f}% of its healing) are left out. '
                      f'Main tanks: {", ".join(f"{k} {v}" for k, v in sorted(m["tank_classes"].items(), key=lambda x: -x[1]))}.'),
        }

        diff = ', '.join(DIFFICULTY.get(x, str(x)) for x in m['difficulty'])
        dates = [time.strftime('%Y-%m-%d', time.gmtime(t / 1000)) for t in m.get('dates', [])]
        when = f', {min(dates)} to {max(dates)}' if dates else ''
        melee = (f'[{site["tier"]}] Melee {fmt(lo * 1)} to {fmt(hi)} before armor under the bench\'s raid debuffs, '
                 f'a swing every {gap:.2f} s on the tank: Warcraft Logs, {m["fights"]} kills on {site["label"]} '
                 f'({diff}{when}): the median of {m["unmitigated_hits"]} normal hits\' unmitigatedAmount '
                 f'({fmt(m["unmitigated_median"])}), the 5th to 95th percentile of each hit over its own kill\'s median '
                 f'({m["unmitigated_rel_hits"]} hits) stretched to an even roll, and the swings a second while he was on the main tank. '
                 f'Taken back through the debuffs the bench puts on him (attack power {st["baseAttackPower"]:.0f} to '
                 f'{st["attackPower"]:.0f}, {st["flatDamage"]:+.0f} a swing, attack speed {st["attackSpeed"]:.3f}): '
                 f'{fmt(base)} weapon damage, spread {spread:.3f}, a {swing:.2f} s swing. '
                 f'Length: {what}, median {dur:.0f} s (10th to 90th percentile {pctl(xs, 10):.0f} to {pctl(xs, 90):.0f}).')
        if ab_text:
            if cfg.get('log'):
                melee += ' Abilities from the logs: ' + '; '.join(ab_text) + '.'
            elif cfg.get('weapon'):
                melee += ' Weapon damage abilities: ' + '; '.join(ab_text) + '.'
            else:
                text = '; '.join(ab_text)
                melee += ' ' + text[0].upper() + text[1:] + '.'
        # A boss whose abilities aren't fit to the logs (no 'log') has them set by hand in the file.
        hand = is_forever(boss) and not cfg.get('log')
        d['source'] = melee + (' Abilities (set by hand from the kills\' events): ' if hand else ' Abilities: ') + d['abilitiesSource']
        d['reports'] = m['reports']
        d['warcraftLogs'] = {'site': site['subdomain'], 'encounter': enc_id, 'zone': d['warcraftLogs']['zone'],
                             'difficulty': diff, 'mined': mined_path}
        out = os.path.join(a.out, boss + '.json')
        with open(out, 'w') as f:
            json.dump(d, f, indent=1, ensure_ascii=False)
            f.write('\n')
        print(f'{boss}: melee {fmt(lo)} to {fmt(hi)} every {gap:.2f} s (was weapon {old_mid:,.0f} mid, now {base * (k0 + spread / 2):,.0f}), '
              f'{dur:.0f} ± {var:.0f} s, {healers} healers at {hps_each:.0f} HPS in {cast:.2f} s heals -> {os.path.relpath(out, ROOT)}')


if __name__ == '__main__':
    main()
