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
import argparse, copy, json, math, os, random, statistics, subprocess, sys, time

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
    # Gharalis is traded between two tanks: the bench's one tank holds him for one stretch, since holding him for the
    # main tank's whole time (66 s) piles bites and bleeds on one tank that the game spreads over two. Vicious Bite and
    # Boiling Scream are set by hand (not in 'log'): the bleed starts with each bite, 15 s into the stretch, which the
    # logs' rates alone don't give (gharalis.json abilitiesSource). Rotting Spit's hit and DoT take the logs' rates.
    # 'schools' overrides Warcraft Logs' school of a spell with the client's (both scripts read it).
    # 'handoff' is the health share under which a stretch's tank hands him over (tankSwaps.handoffBelow) and 'gap90'
    # the gaps' 90th percentile, both fit in the tank bench (warrior Balanced, 150 fights a setting, client
    # 1.60.1.71619): see HANDOFF_TEXT.
    'gharalis': {'ids': {'forever': 3345}, 'length': 'stint', 'weapon': {}, 'swap': True, 'log': [1263733, 1263738],
                 'handoff': 0, 'gap90': 40.0,
                 # raid_from_logs.py leaves this off the non-tanks: the tank side has his swings.
                 'raid_skip': {1: 'his melee on players the logs don\'t call tanks (a third tank taking him for a few '
                                  'swings at a swap: 1% of the non-tanks\' damage in the 10 kills of client 1.60.1.71619): his '
                                  'swings are the tank side\'s'}},
    # Rotting Spit (1263733, 1263738) takes Warcraft Logs' school, Shadow: the 1.60.1.71427 client's SpellMisc
    # SchoolMask is 32 for both (1263733 was 8, Nature, in 71346; 1263738 was already 32), and every kill since
    # 2026-12-12 logs both as Shadow. Until 2026-12-16 'schools' set both to Nature from the tooltip text.
    # Kathris's Shrouding Bolt is set by hand (not in 'log'): 60% of the bolts on his tanks came while he meleed nobody,
    # so its rate is the kill's, not a minute of tanking, and each landed bolt raised the next on that tank by about 10%
    # (kathris.json abilitiesSource).
    # Shriek 1269546 is set by hand too (not in 'log'): it reached his main tank twice in the 24 kills of 2026-12-13
    # and never in the 15 since client 1.60.1.71619, which didn't change it, so it keeps the 24 kills' hit and share.
    # Still 'swap' after client 1.60.1.71619, though one tank held him for the whole kill in 9 of its 12 kills (swaps a
    # kill 0, 0 and 2 at the 10th, 50th and 90th percentile): tankSwapSeconds is the median hold of the 3 kills that
    # swapped, and it switches on the benches' kill-long fight of his stretches and gaps, where every stretch goes to
    # the main tank (mainTankShare 1.0), as in the median kill. Without it the bench's fight is 31 s of tanking with
    # his once-a-kill casts in each, which put 2.3 times the logs' ability damage on the tank (check_files).
    'kathris': {'ids': {'forever': 3346}, 'length': 'tanking', 'weapon': {}, 'swap': True,
                'log': [1289435, 1269554]},
    # Her own Shoot 1272941 and Charged Shot 1272771 take the logs' rates too: the miner has seen them on her main tanks
    # since the kills of client 1.60.1.71619 (its boss abilities left them out before, and they were set by hand).
    'dusksong': {'ids': {'forever': 3340}, 'length': 'tanking', 'weapon': {},
                 'log': [1272982, 1307008, 1272962, 1272941, 1272771],
                 # raid_from_logs.py leaves these off the non-tanks.
                 'raid_skip': {
                     1272771: 'it hits her target (in the logs 47 of 81 on a tank and most of the rest on paladins and '
                              'druids, her first target before the Stormwraith comes), so it is a BossTarget event of the tank side',
                     1272973: 'Ruination, 9,471 to 11,027 Shadow, more than a non-tank\'s health: it killed 11 of its 12 '
                              'targets, in 2 of the 6 kills, which no healer can prevent, so it only made every healer\'s carry the same'}},
    # Raids trade Anara between two tanks too (5 of the 6 kills, 3 to 8 swaps), so 'swap'.
    'anara': {'ids': {'forever': 3341}, 'length': 'tanking', 'weapon': {}, 'swap': True,
              # Gravity Well 1294928 is set by hand (not in 'log'): it hit her main tank once in the 6 kills of
              # 2026-12-12 and 13 and never in the 6 after the December 15 hotfix (which didn't change it), so it
              # keeps the first kills' hit and rate (anara.json abilitiesSource).
              # Starfall 1294728 reached her main tank in the kills of client 1.60.1.71619 (3 in 6), so it has an event too.
              'log': [1270650, 1270651, 1271100, 1271047, 1293991, 1271351, 1294848, 1270830, 1271008, 1271352,
                      1294728]},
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
# A state of the main tank's (heal_states) with fewer seconds over the kills has no rate of its own: the tank bench
# heals it at the clean one.
MIN_STATE_SECONDS = 60
MIN_ABILITY_HITS = 8


def pctl(xs, p):
    """The p-th percentile (0 to 100) of xs, interpolated between the two nearest values (as numpy's and
    wclraid.py's): with a handful of kills, a nearest rank jumps a whole kill."""
    xs = sorted(xs)
    if not xs:
        return 0
    k = p / 100 * (len(xs) - 1)
    i = int(k)
    return xs[i] + (xs[min(i + 1, len(xs) - 1)] - xs[i]) * (k - i)


def median(xs):
    """The true median: the mean of the two middle values of an even count (pctl's nearest rank took the upper
    one, which made Kathris's tank time 63 s against the logs' 48.6 s)."""
    return statistics.median(xs) if xs else 0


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


# A logged outcome on the tank the sim's event doesn't make: a full resist (under Forever only a binary spell
# resists whole, and the events always land), an immunity, and for an event that isn't melee a miss. A melee event
# (melee true) rolls the tank's miss, dodge, parry and block itself, so those count as casts for it.
NOT_LANDED = {'resist', 'immune'}
NOT_LANDED_SPELL = NOT_LANDED | {'miss'}


def landed_share(row, melee):
    """The share of an ability's logged uses on the tank its event stands for (Shrouding Bolt: 10 of 28 fully
    resisted). The proto has no resist chance for an event, so its rate is the landed ones'."""
    oc = row['outcomes']
    n = sum(oc.values())
    drop = NOT_LANDED if melee else NOT_LANDED_SPELL
    return sum(v for k, v in oc.items() if k not in drop) / n if n else 1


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


def first_use(row, dur, kill):
    """When an event starts in the file's fight: the logs' first use on the main tank (median), as it is when that
    is in the fight's first half. A later one is put in the fight's second half in the logs' order and spacing, their
    times from half the fight to the kill's end taken onto half the fight to 0.9 of it. Capping them all at half the
    fight put Anara's eight once-a-fight events at 43.5 s together, where the logs have them from 44 to 142 s."""
    t = row.get('first_tanked_median', row['first_median'])
    half, late = dur / 2, 0.9 * dur
    if t <= half:
        return t
    return half + (min(t, kill) - half) / max(kill - half, 1e-9) * (late - half)


def log_events(m, cfg, events, dur, var):
    """A Forever boss's abilities on the tank from the logs: each event whose spell is in cfg['log'] on a timer that
    lands the logs' hits (or ticks) a minute of tanking over the file's fight on average, its waits spread by a fifth
    either side, every use counted. Its share, the chance a cast reaches the tank, is the share of the uses that
    landed (landed_share: the event has no full resist of its own), and for an ability under once a fight, which
    comes once at the logs' first use, also how often it came at all. It starts at the logs' first use (median; one
    past half the fight in the second half in the logs' order, first_use), or for a fight that is one tank's stretch (length stint), half a cycle in, since a stretch
    starts anywhere in the boss's timers. The logs' abilities on the tank that no event of the file stands for (by spell) are spread
    over the logged ones (fill, by their landed damage a second); events of one spell and kind (two stacks of a
    bleed) share its rate. The damage is the logs' unmitigated 5th to 95th percentile stretched to an even roll when
    it has 8 hits or more and isn't skewed (95th under 1.5 times the median), else the template's.
    Returns sentences on where each number is from."""
    dps = {k: r['per_minute'] * r['landed_median'] / 60 for k, r in m['abilities'].items()}
    side = [ev for ev in events if ev.get('who') != 'NotTanks']  # the raid side's are raid_from_logs.py's
    modeled = {ev['spellId'] for ev in side}
    mine = [ev for ev in side if ev['spellId'] in cfg.get('log', ())]
    keys = {}
    for ev in mine:
        row = log_row(m, ev)
        if row is None:
            sys.exit(f'{m["name"]}: no logged row for event {ev["spellId"]}{" ticks" if ev.get("ticks") else ""}')
        keys.setdefault((ev['spellId'], bool(ev.get('ticks'))), []).append(ev)
    kept = sum(dps[f'{sid} tick' if t else str(sid)] for sid, t in keys)
    missing = {k: v for k, v in dps.items() if m['abilities'][k]['id'] not in modeled}
    fill = (kept + sum(missing.values())) / kept if kept else 1
    if missing:
        names = ', '.join(f'{m["abilities"][k]["name"]}{" ticks" if m["abilities"][k]["tick"] else ""} {fmt(v)}'
                          for k, v in sorted(missing.items(), key=lambda x: -x[1]))
        text = [f'the logs\' abilities on the tank that no event stands for ({names}: {sum(missing.values()):.1f} of '
                f'{fmt(sum(dps.values()))} landed a second) spread over the logged ones, their rates times {fill:.3f}']
    else:
        text = ['every ability the logs show on the tank has an event']
    for (sid, ticking), evs in keys.items():
        row = log_row(m, evs[0])
        hits = sum(row['outcomes'].values())
        landed = landed_share(row, evs[0].get('melee'))
        for ev in evs:
            ticks, tick_s = ev.get('ticks') or 0, ev.get('tickSeconds') or 0
            count = row['per_minute'] * fill * dur / 60 / len(evs)
            first = None if cfg['length'] == 'stint' else first_use(row, dur, m['length_median'])
            first, every = timer_for(count, first, dur, var, ticks, tick_s)
            first, every = round(first, 1), round(every, 1)
            once = expected_hits(first, every, dur, var, ticks, tick_s)
            # share on an event of one target is the chance a cast reaches it: the uses that land (a full resist
            # isn't an outcome the event has), and for one under once a fight at the logs' first use, how often
            # it comes at all.
            share = landed * min(1, count / once) if once else landed
            got = once * share
            ev['firstAt'] = first
            ev.pop('randomTiming', None)
            if share < 0.995:
                ev['share'] = round(share, 3)
            else:
                ev.pop('share', None)
            if every:
                ev['everySeconds'], ev['spreadSeconds'] = every, round(every / 5, 1)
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
        oc = ', '.join(f'{v} {k}' for k, v in sorted(row['outcomes'].items(), key=lambda x: -x[1]))
        text.append(f'{row["name"]} {sid}{" ticks" if ticking else ""} {row["per_minute"]:.2f} a minute of tanking'
                    + (f' ({oc}: {100 * landed:.0f}% of them land, the event\'s share)' if landed < 1 else '')
                    + (f' in {len(evs)} events' if len(evs) > 1 else '')
                    + (f', {ev["ticks"]} ticks {ev["tickSeconds"]} s apart an application (a new one restarts it)' if ticking else '')
                    + f', first at {ev["firstAt"]:.0f} s'
                    + (f' then every {ev["everySeconds"]} s' if ev.get('everySeconds') else ' once')
                    + (f', reaching the tank {100 * ev["share"]:.0f}% of the time (share)' if ev.get('share') else '')
                    + f' ({got * len(evs):.2f} {"ticks" if ticking else "hits"} landing a fight on average, the logs\' '
                    + f'{count * landed * len(evs):.2f}), {dmg}')
    return text


def swap_length(rng, q):
    """A stretch's or gap's length from its 10th, 50th and 90th percentiles, as the engine draws it
    (sim/core/tank_swap_stretches.go swapLength)."""
    z = max(-2.5, min(2.5, rng.gauss(0, 1)))
    z90 = 1.2815515655446004
    return max(0, q[1] + z / z90 * (q[1] - q[0])) if z < 0 else q[1] + z / z90 * (q[2] - q[1])


def stretches(rng, length, sw):
    """A swap fight's stretches, [(start, end)], as the engine's registerSwapStretches makes them: the boss melees a
    tank for a stretch from the pull, then nobody for a gap, and so on."""
    out, t, on = [], 0.0, True
    while t < length:
        d = swap_length(rng, sw['stretchSeconds'] if on else sw['gapSeconds'])
        if on:
            out.append((t, min(length, t + d)))
        t, on = t + max(d, 0.001), not on
    return out


def melee_share(sw, fights=4000):
    """The share of the kill the boss melees in the engine's swap model (tankscore.SwapFight's kill length)."""
    rng, k, tot, mel = random.Random(1), sw['killSeconds'], 0.0, 0.0
    for _ in range(fights):
        length = k[1] + (k[2] - k[0]) / 2 * rng.uniform(-1, 1)
        tot += length
        mel += sum(b - a for a, b in stretches(rng, length, sw))
    return mel / tot


# A wait before the boss's first stretch or after his last longer than this is a gap (Dusksong's Stormwraith comes
# about a minute into the pull; Gharalis melees nobody for his last 30 to 60 s).
EDGE_GAP_SECONDS = 2


def fit_gaps(sw):
    """The gaps' 90th percentile set so the engine's model melees the logs' share of the kill
    (meleeSeconds / killSeconds): it draws every length on its own, from the pull with a stretch, so a boss whose
    melee time sits in one long wait (Dusksong's minute before her Stormwraith) or after his last stretch melees too
    much of the kill on the percentiles alone (Dusksong 97% against the logs' 77%). Each draw of the model's is a
    normal deviate apart, so a higher 90th percentile is a longer mean gap and a lower share."""
    want = sw['meleeSeconds'][1] / sw['killSeconds'][1]
    lo, hi = sw['gapSeconds'][1], max(sw['gapSeconds'][2], sw['gapSeconds'][1]) * 8 + 10
    for _ in range(30):
        mid = (lo + hi) / 2
        if melee_share({**sw, 'gapSeconds': sw['gapSeconds'][:2] + [mid]}) > want:
            lo = mid
        else:
            hi = mid
    return round((lo + hi) / 2, 1)


HANDOFF_TEXT = (
    'handoffBelow is the health share under which the stretch\'s tank hands the boss over at once (the engine\'s '
    'Target.tank_swap_handoff_health), fit in the tank bench (warrior Balanced, 150 fights a setting) to the logs\' '
    'handoffHealth and stretchSeconds. On Gharalis it is 0, none, since client 1.60.1.71619 cut his damage: the '
    'logs\' tanks give him up at 0.55, 0.86 and 0.98 of their health, and the bench\'s, with no threshold, end '
    'their stretches at 0.75, 0.91 and 1.00, in stretches of 6.4, 10.0 and 27.3 s, 5 a kill (the logs: 7.0, 10.0 and '
    '27.2 s, 6 a kill). A threshold under 0.5 never fires (0.5 hands him over 0.07 times a kill), and 0.7, 0.6 times '
    'a kill, shortens the stretches (5.7, 9.4, 22.9 s) away from the logs. (The 2026-12-14 fit of the kills before '
    'it was 0.1: its tanks ran low.) The gaps\' 90th percentile is 40 s, set in the bench so he melees the logs\' '
    '42% of the kill (0.42 in the bench; the logs\' own 43 s gave 0.39, 60.8 s from fit_gaps 0.34). On Kathris and '
    'Anara no threshold moved the fit (0.1 to 0.3 handed off 0.1 to 0.4 times a kill on the kills of 2026-12-14), so '
    'they have none; Dusksong\'s tank never handed her over.')


# What meleeShare is with gap90: the share the gaps' 90th was fit to in the tank bench, not this model's.
HANDOFF_SHARE = 'the logs\' 0.42, fit in the tank bench (warrior Balanced, client 1.60.1.71619); meleeShare[1] is this script\'s model'


def swap_stats(sw, min_swings=3):
    """A boss's tank swaps from what wclcli.py tank --swaps mined: each kill's stretches on a tank (3 swings or more:
    a lone swing is a taunt's overlap), the gaps between them (the boss on nobody: casting, moving, an intermission),
    the holds (from a tank taking him to the next tank taking him), and the tanks' health taking him back and handing
    him over. Returns the file's tankSwaps (the 10th, 50th and 90th percentile of each)."""
    def q(xs, nd=1):
        return [round(pctl(xs, 10), nd), round(median(xs), nd), round(pctl(xs, 90), nd)] if xs else []
    kills, stretches, gaps, melee, mt_share, holds, swaps, back, hand, tanks = [], [], [], [], [], [], [], [], [], []
    for k in sw['kills']:
        st = [x for x in k['stints'] if x['swings'] >= min_swings]
        if not st:
            continue
        kills.append(k['seconds'])
        tanks.append(len({x['tank'] for x in st}))
        stretches.append(len(st))
        gaps += [b['start'] - (a['start'] + a['seconds']) for a, b in zip(st, st[1:])]
        gaps += [g for g in (st[0]['start'], k['seconds'] - st[-1]['start'] - st[-1]['seconds']) if g > EDGE_GAP_SECONDS]
        tot = sum(x['seconds'] for x in st)
        melee.append(tot)
        mt_share.append(sum(x['seconds'] for x in st if x['tank'] == 0) / tot)
        hs = []
        for x in st:
            if not hs or hs[-1][0] != x['tank']:
                hs.append((x['tank'], x['start']))
        swaps.append(len(hs) - 1)
        holds += [b[1] - a[1] for a, b in zip(hs, hs[1:])]
        seen = set()
        for x in st:
            if x['tank'] in seen and x['health_start'] is not None:
                back.append(x['health_start'])
            seen.add(x['tank'])
            if x['health_end'] is not None:
                hand.append(x['health_end'])
    out = {'kills': len(kills), 'killSeconds': q(kills, 0), 'tanks': median(tanks), 'stretches': q(stretches),
           'stretchSeconds': q([x['seconds'] for k in sw['kills'] for x in k['stints'] if x['swings'] >= min_swings]),
           'gapSeconds': q(gaps), 'meleeSeconds': q(melee, 0), 'mainTankShare': round(median(mt_share), 2),
           'swaps': q(swaps), 'holdSeconds': q(holds), 'retakeHealth': q(back, 2), 'handoffHealth': q(hand, 2)}
    if len(out['gapSeconds']) == 3 and len(out['stretchSeconds']) == 3:
        out['gapSecondsLogs'] = out['gapSeconds']
        out['gapSeconds'] = out['gapSeconds'][:2] + [fit_gaps(out)]
        out['meleeShare'] = [round(out['meleeSeconds'][1] / out['killSeconds'][1], 2), round(melee_share(out), 2)]
    return out


def melee_from(m, st):
    """The file's minBaseDamage, damageSpread and swingSpeed from the log's normal hits."""
    # The roll within a kill, centred on the median over all kills: the spread between raids is
    # their debuffs, which the bench sets itself. The width is the 5th to 95th percentile of each hit over its own
    # kill's median, stretched; its centre is the median itself, the hit check_files counts every swing at. Centred
    # on the stretched percentiles instead, a lopsided spread moved the mean off the logs' hits: the kills of client
    # 1.60.1.71619 put Anara's hits at about 3,600 and 4,600 in the same kill (0.81 to 1.04 of its median), which
    # dealt 7% under the logs, and Gharalis's at 0.97 to 1.22, 10% over.
    lo, hi = stretch(m['unmitigated_median'] * m['unmitigated_rel_p05'], m['unmitigated_median'] * m['unmitigated_rel_p95'])
    half = (hi - lo) / 2
    lo, hi = m['unmitigated_median'] - half, m['unmitigated_median'] + half
    k = 1 + st['attackPower'] * st['apCoefficient']
    dd = st['damageDone']
    base = (lo / dd - st['flatDamage']) / k
    spread = (hi / dd - st['flatDamage']) / base - k
    # The mean gap between swings while he's on the tank (parry haste in), back through Thunder Clap.
    # Parry haste is in it, so the files keep parryHaste false (docs/tank_sim.md, tank_mechanics-20261104-3).
    swings = sum(v for k2, v in m['swings'].items())
    gap = m['tanking_seconds'] / swings
    return round(base, 1), round(spread, 4), round(gap * st['attackSpeed'], 2), lo, hi, gap


def merge_mined(paths, what='kills'):
    """{encounter id: (mined numbers, file)} from wclcli.py's -o files. An encounter in more than one file takes the file
    with the most kills (its 'fights') and says which won; two with as many kills and different numbers stop the run,
    since the order the files were given in would pick one."""
    mined = {}
    for path in paths:
        data = json.load(open(path))
        if isinstance(data, list):
            continue  # a sample file (the fights read), not what tank mined
        for enc, m in data.items():
            if enc.startswith('_'):
                continue
            rel = os.path.relpath(path, ROOT)
            old = mined.get(int(enc))
            if old is not None:
                n_old, n_new = old[0].get('fights', 0), m.get('fights', 0)
                if n_old == n_new and old[0] != m:
                    sys.exit(f'encounter {enc} is in {old[1]} and {rel} with {n_new} {what} each and different numbers: '
                             'give only the one to use')
                keep = old if n_old >= n_new else (m, rel)
                print(f'encounter {enc}: in {old[1]} ({n_old} {what}) and {rel} ({n_new}); using {keep[1]}', file=sys.stderr)
                if keep is old:
                    continue
            mined[int(enc)] = (m, rel)
    return mined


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
    mined = merge_mined(a.mined)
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
        for ev in events:
            if ev['spellId'] in cfg.get('schools', {}):
                ev['school'] = cfg['schools'][ev['spellId']][0]
        if cfg.get('log'):
            ab_text += log_events(m, cfg, events, round(dur), round(var))
        if m.get('swaps'):
            d['tankSwaps'] = swap_stats(m['swaps'])
            d['tankSwaps']['source'] = (f'Warcraft Logs, {m["fights"]} kills ({mined_path}, wclcli.py tank --swaps): every '
                                        f'player the boss swung at 10 times or more and for 5% or more of his swings is a tank. A gap counts '
                                        f'the wait before his first stretch and after his last when over {EDGE_GAP_SECONDS} s; '
                                        f'gapSecondsLogs are its percentiles, gapSeconds the same with the 90th set so the '
                                        f'engine\'s model melees the logs\' share of the kill (meleeShare: the logs\', the '
                                        f'model\'s; from_logs.py fit_gaps).')
        else:
            d.pop('tankSwaps', None)
        hs = m.get('heal_states')
        if hs and hs.get('tanking', {}).get('seconds') and hs.get('off', {}).get('seconds'):
            def rate(state):
                return round(hs[state]['gross_ps']) if hs.get(state, {}).get('seconds', 0) >= MIN_STATE_SECONDS else 0
            d['reactiveHealing'] = {
                'tanking': rate('tanking'), 'tankingBleeding': rate('tanking_bleeding'),
                'off': rate('off'), 'offBleeding': rate('off_bleeding'), 'bleedSpellIds': hs.get('bleeds', []),
                'source': (f'Warcraft Logs, {m["fights"]} kills ({mined_path}, wclcli.py tank --swaps, heal_states): '
                           f'the healing others put on the main tank a second, with overheal and absorbs, in each of its '
                           f'states over the whole kill, sampled every 0.5 s: tanking (the boss swung at it within 2 s) or '
                           f'off the boss, bleeding (a tick of bleedSpellIds within 1 s) or clean. '
                           + ', '.join(f'{k.replace("_", " ")} {v["seconds"]:.0f} s' for k, v in hs.items()
                                       if isinstance(v, dict)) + '. The tank bench\'s death chance heals at these.'),
            }
        else:
            d.pop('reactiveHealing', None)
        if d.get('tankSwaps'):
            ts = d['tankSwaps']
            ts['handoffBelow'] = cfg.get('handoff', 0)
            if cfg.get('gap90'):
                # The model here has no handoffs, so it melees less of the kill at the raised 90th than the engine; that
                # the engine's handoffs bring it back to the logs' share was fit in the tank bench, not measured here.
                ts['gapSeconds'][2] = cfg['gap90']
                ts['meleeShare'][1] = round(melee_share(ts), 2)
                ts['meleeShareHandoffs'] = HANDOFF_SHARE
            ts['source'] += ' ' + HANDOFF_TEXT
        if cfg.get('swap'):
            ts = d['tankSwaps']
            target['tankSwapSeconds'] = round(ts['holdSeconds'][1])
            ab_text.append(f'tank swaps every {target["tankSwapSeconds"]} s, the median hold (a tank taking him to the next '
                           f'tank taking him, 10th to 90th percentile {ts["holdSeconds"][0]:.0f} to {ts["holdSeconds"][2]:.0f} s; '
                           f'{ts["swaps"][1]:.0f} swaps a kill, tankSwaps)')
        else:
            target.pop('tankSwapSeconds', None)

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
                 f'({m["unmitigated_rel_hits"]} hits) stretched to an even roll centred on that median, and the swings a second while he was on the main tank. '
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
