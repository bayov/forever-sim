"""Check each Forever boss file's damage against the logs it came from, by simulating its events as the engine casts them.

For each boss (from_logs.py's Forever bosses), two numbers, each the expected unmitigated damage a second (before
armor, resistances and absorbs) against the logs' own:

- The tank side: the boss's melee and his events on the boss's target and the tanks (BossTarget and Tanks), on the
  tank bench's one tank over the file's duration ± durationVariation, against what the logs' main tanks took a second
  of tanking (wclcli.py tank: every swing at its unmitigated median, every ability use that landed at its own, and the
  hand-set abilities the miner can't see, from_logs.py BOSSES tank_extra).
- The raid side: the NotTanks events on each non-tank over the logs' median kill, as the heal bench's raid role runs
  it, against raidHealing.dtpsEachOtherModeled (wclraid.py: what landed on the non-tanks, before mitigation, without
  the abilities raid_from_logs.py leaves out).

The events are simulated here on their own, not with the formulas the scripts solved their rates with: one cast at
firstAt, then a wait of everySeconds spread evenly by spreadSeconds either side, or drawn at random with
randomTiming; each cast on share of the group (the chance of one more for the fraction, and on one target the
chance it lands); a ticking event's ticks tickSeconds apart, restarted by the next cast on the same player and cut
at the fight's end (sim/core/raid_damage.go). A boss's melee is its swing every swingSpeed under the bench's attack
speed, at its mean weapon damage (tankbench -boss-stats). So a rate that misses the engine's first cast, or a DoT
the next cast cuts short, shows here.

    python3 tools/encounters/check_files.py            # every Forever boss, fails past 5%
    python3 tools/encounters/check_files.py --boss kathris --fights 20000
"""
import argparse, json, math, os, random, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
from from_logs import BOSSES, NOT_LANDED, NOT_LANDED_SPELL, boss_stats, is_forever, stretches  # noqa: E402

TOLERANCE = 0.05


def cast_times(ev, length, rng):
    """When the engine casts an event in a fight of this length."""
    t = max(ev.get('firstAt', 0), 0)
    every = max(ev.get('everySeconds', 0), 0)
    spread = max(ev.get('spreadSeconds', 0), 0)
    out = []
    while t < length:
        out.append(t)
        if every <= 0:
            break
        if ev.get('randomTiming'):
            wait = rng.expovariate(1 / every)
        elif spread:
            wait = every - spread + rng.random() * 2 * spread
        else:
            wait = every
        t += max(wait, 0.001)
    return out


def targets_hit(ev, group, rng):
    """The players of the group a cast reaches (raidDamageTargets)."""
    share = ev.get('share', 0)
    count = ev.get('count', 0)
    if share > 0:
        n = share * len(group)
        count = int(n)
        if rng.random() < n - count:
            count += 1
        if count == 0:
            return []
    if count <= 0 or count >= len(group):
        return list(group)
    return rng.sample(group, count)


def simulate(events, players, length_of, fights, seed=1, swaps=None):
    """The mean unmitigated damage a second on each of the players over fights fights: events all hit the group of
    players (who decides the group before this is called), length_of(rng) rolls a fight's length. With swaps (a
    tankSwaps), the fight is the tank bench's swap fight: a cast lands only in a stretch, and the damage is a second of
    stretch, a hit or tick counted only in one, as the logs' are a second of tanking."""
    rng = random.Random(seed)
    total = seconds = 0
    group = list(range(players))
    for _ in range(fights):
        length = length_of(rng)
        if swaps:
            on = stretches(rng, length, swaps)
            inside = lambda t: any(a <= t < b for a, b in on)
            seconds += sum(b - a for a, b in on)
        else:
            inside = lambda t: True
            seconds += length
        for ev in events:
            hit = (ev['minDamage'] + max(ev['maxDamage'], ev['minDamage'])) / 2
            ticks, tick_s = ev.get('ticks', 0), ev.get('tickSeconds', 0)
            tick = hit
            # A melee hit that leaves a DoT where it lands (dotMinDamage): the hit every cast, then the DoT's ticks at
            # their own damage on the share of hits that land.
            on_hit = bool(ev.get('melee') and ticks and tick_s and ev.get('dotMinDamage', 0) > 0)
            if on_hit:
                tick = (ev['dotMinDamage'] + max(ev.get('dotMaxDamage', 0), ev['dotMinDamage'])) / 2
            last = {}  # player -> the time of its application
            for t in cast_times(ev, length, rng):
                if not inside(t):
                    continue
                for p in targets_hit(ev, group, rng):
                    if on_hit:
                        total += hit
                        if rng.random() >= ev.get('_landed', 1):
                            continue
                    elif not ticks or not tick_s:
                        total += hit
                        continue
                    if p in last:  # the earlier application's ticks up to now, then it restarts
                        a = last[p]
                        total += tick * sum(1 for j in range(1, ticks + 1) if a + j * tick_s < t and inside(a + j * tick_s))
                    last[p] = t
            for a in last.values():
                total += tick * sum(1 for j in range(1, ticks + 1) if a + j * tick_s <= length and inside(a + j * tick_s))
    return total / seconds / players


def raid_side(d, fights):
    """The file's NotTanks events on each non-tank, against the logs."""
    rh = d['raidHealing']
    players = max(1, rh['raidSize'] - rh['tanks'])
    kill = rh['fightSeconds'][1]
    evs = [e for e in d['encounter']['raidDamage'] if e.get('who') == 'NotTanks']
    got = simulate(evs, players, lambda rng: kill, fights)
    return got, rh.get('dtpsEachOtherModeled')


def logged_tank(m, cfg, melee_ids, skip=()):
    """What the logs' main tanks took a second of tanking, unmitigated: every swing at the normal hits' median, and each
    ability's uses that landed (for an ability the file has as a melee hit, every use) at its own median."""
    swings = sum(m['swings'].values())
    melee = swings * m['unmitigated_median'] / m['tanking_seconds']
    abil = 0
    for k, r in m['abilities'].items():
        if r['id'] in skip:
            continue
        drop = NOT_LANDED if r['id'] in melee_ids else NOT_LANDED_SPELL
        n = sum(v for o, v in r['outcomes'].items() if o not in drop)
        per = r['unmitigated_median'] or r['landed_median']
        abil += n * per / m['tanking_seconds']
    extra = sum(per_min / 60 * per for per_min, per, _ in cfg.get('tank_extra', {}).values())
    return melee, abil + extra


AVOIDED = NOT_LANDED_SPELL | {'dodge', 'parry'}


def landed_on_tank(m, spell_id):
    """The share of a melee ability's uses on the logs' main tanks that landed (blocks too): the share of its hits
    that leave their DoT (dotMinDamage), since a dodge, parry or miss leaves none."""
    for r in m['abilities'].values():
        if r['id'] == spell_id and not r.get('tick'):
            n = sum(r['outcomes'].values())
            return sum(v for o, v in r['outcomes'].items() if o not in AVOIDED) / n if n else 1
    return 1


def tank_side(d, m, cfg, fights, stats):
    """The file's melee and BossTarget and Tanks events on one tank, against the logs."""
    enc = d['encounter']
    dur, var = enc['duration'], enc.get('durationVariation', 0)
    evs = [e for e in enc['raidDamage'] if e.get('who', 'Everyone') in ('BossTarget', 'Tanks', 'Everyone')]
    # An event that lands in the swap fight's gaps too (inGaps, Kathris's Shrouding Bolt) has the kill's rate, not a
    # second of tanking, and grows with its stacks: it's left out on both sides (its file says where its rate is from).
    gaps = {e['spellId'] for e in evs if e.get('inGaps')}
    evs = [e for e in evs if not e.get('inGaps')]
    evs = [dict(e, _landed=landed_on_tank(m, e['spellId'])) if e.get('dotMinDamage') else e for e in evs]
    # A boss the tank bench fights for the whole kill (tankscore.SwapFight: tankSwaps with killSeconds and stretches)
    # is checked over that fight, a second of his stretches; another over the file's own length.
    sw = d.get('tankSwaps') or {}
    swapping = any(t.get('tankSwapSeconds', 0) > 0 for t in enc['targets'])
    if swapping and len(sw.get('killSeconds') or []) == 3 and sw.get('stretchSeconds') and sw.get('gapSeconds'):
        k = sw['killSeconds']
        abil = simulate(evs, 1, lambda rng: max(1, k[1] + (k[2] - k[0]) / 2 * (2 * rng.random() - 1)), fights, swaps=sw)
    else:
        abil = simulate(evs, 1, lambda rng: dur - var + rng.random() * 2 * var, fights)
    t = enc['targets'][0]
    melee = None
    if stats:
        k = 1 + stats['attackPower'] * stats['apCoefficient']
        lo = (t['minBaseDamage'] * k + stats['flatDamage']) * stats['damageDone']
        hi = (t['minBaseDamage'] * (k + t['damageSpread']) + stats['flatDamage']) * stats['damageDone']
        melee = (lo + hi) / 2 / (t['swingSpeed'] / stats['attackSpeed'])
    log_melee, log_abil = logged_tank(m, cfg, {e['spellId'] for e in evs if e.get('melee')}, gaps)
    return melee, abil, log_melee, log_abil, sorted(gaps)


def mined_tank(d):
    path = os.path.join(ROOT, d['warcraftLogs']['mined'])
    return json.load(open(path))[str(d['warcraftLogs']['encounter'])]


def unchecked(boss):
    """The boss's tank events no side checks: those that land in the swap fight's gaps too (inGaps), which tank_side
    leaves out on both sides, so nothing here tests their rate. [spellId]"""
    d = json.load(open(os.path.join(HERE, boss + '.json')))
    return [e['spellId'] for e in d['encounter']['raidDamage'] if e.get('inGaps')]


def check(boss, fights=4000, melee=True):
    """[(side, file, logs)] for one boss; melee runs tankbench -boss-stats (go). Without it the tank side has no
    check: only its abilities, which don't count toward a pass."""
    path = os.path.join(HERE, boss + '.json')
    d = json.load(open(path))
    cfg = BOSSES[boss]
    out = []
    got, want = raid_side(d, fights)
    out.append(('non-tank', got, want))
    stats = boss_stats(os.path.relpath(path, ROOT)) if melee else None
    m_melee, m_abil, l_melee, l_abil, _ = tank_side(d, mined_tank(d), cfg, fights, stats)
    if m_melee is not None:
        out.append(('tank', m_melee + m_abil, l_melee + l_abil))
    out.append(('tank abilities', m_abil, l_abil))
    return out


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--boss', action='append', help='only this boss (repeat for more)')
    ap.add_argument('--fights', type=int, default=4000, help='fights simulated a side (default 4000)')
    ap.add_argument('--no-melee', action='store_true', help="leave out the boss's melee (which needs go for tankbench "
                    "-boss-stats): the tank side is then not checked, and the run exits 2 when the rest passes")
    a = ap.parse_args()
    bad, skipped = [], []
    for boss in BOSSES:
        if not is_forever(boss) or (a.boss and boss not in a.boss):
            continue
        for side, got, want in check(boss, a.fights, not a.no_melee):
            off = got / want - 1 if want else math.inf
            flag = '' if abs(off) <= TOLERANCE or side == 'tank abilities' else '  OFF'
            print(f'{boss:<9} {side:<15} {got:8.1f} unmitigated a second, logs {want:8.1f} ({100 * off:+.1f}%){flag}')
            if flag:
                bad.append((boss, side))
        if a.no_melee:
            skipped.append(boss)
            print(f'{boss:<9} TANK SIDE SKIPPED (--no-melee): its abilities alone are shown, not checked')
        for sid in unchecked(boss):
            print(f'{boss:<9} not checked: spell {sid} lands in the swap gaps too (inGaps), left out on both sides')
    if bad:
        sys.exit(f'{len(bad)} past {100 * TOLERANCE:.0f}%: ' + ', '.join(f'{b} {s}' for b, s in bad))
    if skipped:
        print(f'TANK SIDE SKIPPED on {", ".join(skipped)} (--no-melee): only the non-tank side passed', file=sys.stderr)
        sys.exit(2)


if __name__ == '__main__':
    main()
