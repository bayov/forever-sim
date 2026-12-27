"""Put the raid side of Warcraft Logs' boss fights into the encounter files (docs/healing_sim.md).

Reads what `tools/warcraftlogs/wclcli.py raid -o` mined (tools/encounters/logs/<site>_<zone>_raid.json)
and, per boss, replaces the file's raid damage on the players who aren't tanks (the `raidDamage`
events with `who` NotTanks) with the logs' abilities, and writes what real raids had: `raidHealing`
(healers, their healing, deaths), `raidSource` and `raidReports`. The tank side (the boss's melee,
the BossTarget and Tanks events, `healing`, `source`, `reports`) is the tank sim's and stays as it is.

    python3 tools/encounters/raid_from_logs.py --site forever tools/encounters/logs/forever_hyjal_raid.json
    python3 tools/encounters/raid_from_logs.py --site anniversary tools/encounters/logs/anniversary_*_raid.json
    python3 tools/encounters/raid_from_logs.py --site sod tools/encounters/logs/sod_*_raid.json

Run it after from_logs.py, which writes a Classic site's files from tools/encounters/classic's own (so
from the Anniversary raid side until this puts each site's own back). A site's files are where
from_logs.py puts them: Forever's in tools/encounters, the Classic sites' under classic/.
"""
import argparse, json, math, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
from from_logs import BOSSES, SITES, fmt, merge_mined, site_dir, stretch  # noqa: E402
import check_files  # noqa: E402

# An ability goes in when it's at least this share of the non-tanks' damage taken and shows up in
# this share of the fights (Chromaggus has two of his five breaths a kill, so each is in a few). The rest,
# under 1% together on the Hyjal bosses, is spread over these (fill).
MIN_SHARE = 0.005
MIN_FIGHTS = 0.1
# The share of the kills an add tank's ability must be in (add_tank_events): more than one kill in ten.
ADD_TANK_FIGHTS = 0.2
# Hitting at least this share of the non-tanks a cast is hitting them all.
ALL = 0.9
# An ability whose median first cast comes after the bench's fight is over (Kathris's Shriek, at 274 s in the one
# kill of 4 that had it, against a 261 s median kill) is moved to this share of the fight, so its damage is in.
LATEST = 0.9

SCHOOLS = {1: 'SpellSchoolPhysical', 2: 'SpellSchoolHoly', 4: 'SpellSchoolFire', 8: 'SpellSchoolNature',
           16: 'SpellSchoolFrost', 32: 'SpellSchoolShadow', 64: 'SpellSchoolArcane'}


def school(mask):
    """A school mask's proto school: the lowest bit of a multi-school ability (Shadowflame is Shadow and Fire)."""
    mask = int(mask or 0)
    for bit, name in sorted(SCHOOLS.items(), reverse=True):
        if mask == bit:
            return name
    for bit, name in sorted(SCHOOLS.items()):
        if mask and mask & bit:
            return name
    return 'SpellSchoolPhysical'


def raw_each(row):
    """An ability's unmitigated damage a second on each non-tank: the miner's raw_dtps_each, or for a file mined
    before it had one, the landed damage over the median hit's landed share."""
    if 'raw_dtps_each' in row:
        return row['raw_dtps_each']
    if row['raw_median'] > 0 and row['landed_median'] > 0:
        return row['dtps_each'] * max(1, row['raw_median'] / row['landed_median'])
    return row['dtps_each']


def per_target(first, every, kill, share=0, ticks=0, tick_seconds=0):
    """The hits (or ticks) one non-tank takes on average from an event in a fight of kill seconds, as the engine casts
    it (sim/core/raid_damage.go): one cast at first, then waits drawn at random with every as their mean (every 0:
    no more), each cast on share of the non-tanks (0: all of them), so on this one with that chance. A ticking event
    ticks tick_seconds apart from the cast and restarts when a later cast reaches the same player, so an application
    keeps its j-th tick when no cast reaches the player within j tick_seconds (exp(-rate j tick_seconds)), and the
    fight's end cuts the rest. The heal bench's raid role runs the logs' median kill with no spread
    (healscore: DurationVariation 0), so kill is fixed."""
    s = share or 1
    left = kill - first
    if left < 0:
        return 0
    rate = s / every if every > 0 else 0
    if not ticks:
        return s + rate * left
    tot, j = 0, 1
    while j <= ticks and j * tick_seconds <= left:
        t = j * tick_seconds
        tot += math.exp(-rate * t) * (s + rate * (left - t))
        j += 1
    return tot


def event_of(row, fights, fill, kill, schools):
    """A raidDamage event (protojson) for one mined ability, and a sentence on where it's from.

    Its hits and share come from the logs' casts, and its rate from the damage they dealt: the rate at which the
    engine's casts (per_target) deal the logs' unmitigated damage a second on each non-tank (raw_dtps_each: what
    landed, before armor and resistances), times fill, which spreads the abilities under the line over the ones above
    it. An ability under one cast a kill comes once at its first cast, on as many non-tanks as make its damage
    (share). Casts are a rough count for a ground effect that ticks on whoever stands in it, the damage isn't.

    Also returns the unmitigated damage the event deals a second on each non-tank over the kill, to check.
    """
    raw = row['raw_p05'] > 0 and row['raw_p95'] > 0
    if raw:
        lo, hi = stretch(row['raw_p05'], row['raw_p95'])
    else:
        lo, hi = 0.9 * row['landed_median'], 1.1 * row['landed_median']
    lo, hi = max(1, round(lo)), max(1, round(hi))
    # Melee (1) and the environment's Lava, Fire and Falling (under 100) aren't spells.
    sch, why = schools.get(row['ability'], (school(row['school']), None))
    ev = {'spellId': 0 if row['ability'] < 100 else row['ability'], 'school': sch,
          'minDamage': lo, 'maxDamage': hi, 'who': 'NotTanks'}
    share = row['hit_fraction'] if row['hit_fraction'] < ALL else 0
    first = row['first']
    moved = first > LATEST * kill
    if moved:
        first = LATEST * kill
    ev['firstAt'] = round(first, 1)
    ticks = tick_s = 0
    if row['tick']:
        ticks = max(1, round(row['hits_per_target']))
        tick_s = round(row['tick_seconds'] or 1, 2)
        ev['ticks'], ev['tickSeconds'] = ticks, tick_s
    elif row['ability'] == 1:
        ev['melee'] = True
    want = row['raw_dtps_each'] * fill  # unmitigated a second on each non-tank
    hit = (lo + hi) / 2
    once = per_target(ev['firstAt'], 0, kill, share, ticks, tick_s) * hit / kill
    if want <= once:
        # Under one cast a kill: once, on fewer of them.
        share = (share or 1) * want / once
        every = 0
    else:
        # A ticking event deals most at some rate and less at a faster one, whose casts restart its DoTs before they
        # tick: bisect on the slow side of that peak (Gharalis's 24-tick Boiling Scream of the 71619 kills went to
        # the fast side, a cast every 0.05 s that never ticked).
        grid = [0.05 * 1.05 ** k for k in range(int(math.log(1e6 / 0.05) / math.log(1.05)) + 1)]
        lo_e = max(grid, key=lambda e: per_target(ev['firstAt'], e, kill, share, ticks, tick_s)) if ticks else 0.05
        hi_e = 1e6
        for _ in range(100):
            mid = (lo_e * hi_e) ** 0.5
            got = per_target(ev['firstAt'], mid, kill, share, ticks, tick_s) * hit / kill
            lo_e, hi_e = (mid, hi_e) if got > want else (lo_e, mid)
        every = round((lo_e * hi_e) ** 0.5, 2)
        ev['everySeconds'] = every
        ev['randomTiming'] = True
    if share:
        ev['share'] = round(share, 3)
        ev = {k: ev[k] for k in ('spellId', 'school', 'minDamage', 'maxDamage', 'who', 'share', 'firstAt', 'ticks',
                                 'tickSeconds', 'melee', 'everySeconds', 'randomTiming') if k in ev}
    dealt = per_target(ev['firstAt'], ev.get('everySeconds', 0), kill, ev.get('share', 0), ticks, tick_s) * hit / kill
    what = 'unmitigated' if raw else 'landed (no unmitigated amount in the logs)'
    mit = row['dtps_each'] / row['raw_dtps_each'] if row['raw_dtps_each'] else 1
    text = (f'{row["name"]} {row["ability"]}{" ticks" if row["tick"] else ""} from {row["source"]} '
            f'({100 * row["share"]:.0f}% of the non-tanks\' damage, in {row["fights"]} of {fights} kills'
            + (f'; {why}' if why else '') + f'): '
            f'{fmt(lo)} to {fmt(hi)} {what}, the 5th to 95th percentile stretched to an even roll; '
            f'{100 * row["hit_fraction"]:.0f}% of the non-tanks a cast (10th to 90th percentile {100 * row["hit_fraction_p10"]:.0f} to '
            f'{100 * row["hit_fraction_p90"]:.0f}), {row["raw_dtps_each"]:.1f} unmitigated a second on each '
            f'({100 * mit:.0f}% of it landing in the logs), so '
            + (f'a cast every {ev["everySeconds"]} s at random after the first' if ev.get('everySeconds') else
               f'one cast a kill on {100 * ev["share"]:.0f}% of them (under one cast a kill in the logs)')
            + f' (the logs count {row["casts_per_second"] * 60:.1f} casts a minute), '
            f'the first at {row["first"]:.0f} s (median) of a {kill:.0f} s kill'
            + (f', moved to {ev["firstAt"]:.0f} s so it comes in the median kill' if moved else '')
            + (f', {ev["ticks"]} ticks {ev["tickSeconds"]} s apart' if row['tick'] else '') + '.')
    return ev, text, dealt


def add_tank_events(m, d, kill):
    """The add tanks' damage (wclraid.py add_tank_abilities): the tank of an enemy the logs don't mark a boss, such as
    Sylvestris Dusksong herself, whom some raids give a tank of her own. Events with who Tanks at the rate of the
    logs over all kills' time (most kills had no add tank), for a bench to put on a tank of its own. Each ability with
    5% or more of it, in ADD_TANK_FIGHTS of the kills or more; a hit's unmitigated amount is the
    file's own event of that spell, or the logs' mean. The kill share keeps out a stray: Gharalis has no adds, and in
    one of the 10 kills of client 1.60.1.71619 a tank took Kathris's swings and a few Boiling Screams, which gave his
    file an add tank's melee once a fight."""
    rows = [r for r in m.get('add_tank_abilities') or [] if r['fights'] >= ADD_TANK_FIGHTS * m['fights']]
    tot = sum(r['raw_dtps'] for r in rows)
    if not tot:
        return None
    own = {e['spellId']: e for e in d['encounter']['raidDamage']}
    events, texts = [], []
    landed_types = {'1', '2', '4', '5', '6', '15', '16', '17'}
    for r in rows:
        if r['raw_dtps'] < 0.05 * tot:
            continue
        n_land = sum(v for k, v in r['hit_types'].items() if k in landed_types)
        melee = r['ability'] == 1 or any(k in r['hit_types'] for k in ('7', '8'))
        mine = own.get(r['ability'])
        if mine:
            lo, hi = mine['minDamage'], mine['maxDamage']
        else:
            mean = r['raw_dtps'] * m['seconds_total'] / max(n_land, 1)
            lo, hi = round(0.95 * mean), round(1.05 * mean)
        # The casts a kill that deal the logs' unmitigated damage a second: the landed ones, or for a melee one (it
        # rolls the tank's avoidance and block) every use. The engine's first cast is at 0, the rest every at random.
        casts = r['raw_dtps'] * kill / ((lo + hi) / 2) / (n_land / r['hits'] if melee and r['hits'] else 1)
        every = round(kill / max(casts - 1, 1e-9), 2)
        ev = {'spellId': 0 if r['ability'] < 100 else r['ability'],
              'school': school(r['school']), 'minDamage': lo, 'maxDamage': hi, 'who': 'Tanks',
              'firstAt': 0, 'everySeconds': every, 'randomTiming': True}
        if melee and not r['tick']:
            ev['melee'] = True
        events.append(ev)
        texts.append(f'{r["name"]} {r["ability"]} from {r["source"]} ({r["raw_dtps"]:.1f} unmitigated a second, '
                     f'{r["hits"]} uses in {r["fights"]} kills)')
    return {'raidDamage': events, 'dtps': round(m['dtps_add_tanks_total'], 1), 'dtpsUnmitigated': round(tot, 1),
            'notes': (f'What the add tanks took, over every kill\'s time ({m["fights"]} kills; only some kills had one): '
                      + '; '.join(texts) + '. The tank bench leaves it out (its one tank holds the boss); a bench '
                      'with a tank of its own for the add gives it these. The proto has no who for one tank but the '
                      'boss\'s target, so they are kept apart from encounter.raidDamage.')}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--site', choices=SITES, required=True)
    ap.add_argument('--out', help='where the files are (default: by site, as from_logs.py: tools/encounters for Forever, '
                    'tools/encounters/classic for the Anniversary realms, classic/<site> for the others)')
    ap.add_argument('--boss', action='append', help='only this boss (repeat for more)')
    ap.add_argument('mined', nargs='+', help="wclcli.py raid -o files of this site")
    a = ap.parse_args()
    a.out = a.out or site_dir(a.site)
    site = SITES[a.site]
    mined = merge_mined(a.mined)
    for boss, cfg in BOSSES.items():
        if a.boss and boss not in a.boss:
            continue
        enc_id = cfg['ids'].get(a.site)
        if enc_id is None:
            continue
        if enc_id not in mined:
            print(f'{boss}: no raid numbers for encounter {enc_id}, left as it is', file=sys.stderr)
            continue
        m, mined_path = mined[enc_id]
        path = os.path.join(a.out, boss + '.json')
        d = json.load(open(path))
        rows = [r for r in m['abilities'] if r['share'] >= MIN_SHARE and r['fights'] >= MIN_FIGHTS * m['fights']
                and r['source'] not in ('friendly', '?') and r['casts_per_second'] > 0]
        events, texts = [], []
        # The abilities the boss's config leaves off the non-tanks (cfg['raid_skip']: an attack on the boss's target that
        # the logs count on a player they don't call a tank, a hit no healer can keep anyone through): their damage is
        # dropped, not spread over the rest.
        skip = cfg.get('raid_skip', {})
        for r in rows:
            if r['ability'] in skip:
                texts.append(f'{r["name"]} {r["ability"]}{" ticks" if r["tick"] else ""} ({100 * r["share"]:.0f}% of the '
                             f'non-tanks\' damage) is left out: {skip[r["ability"]]}.')
        for r in rows:
            r.setdefault('raw_dtps_each', raw_each(r))
        kill = round(m['seconds_median'])  # the heal bench's raid fight (raidHealing.fightSeconds[1])
        raw_total = m.get('raw_dtps_others_each') or sum(r['raw_dtps_each'] for r in rows) / max(sum(r['share'] for r in rows), 1e-9)
        covered = sum(r['raw_dtps_each'] for r in rows) / raw_total
        fill = 1 / covered
        skipped = fill * sum(r['raw_dtps_each'] for r in rows if r['ability'] in skip)
        rows = [r for r in rows if r['ability'] not in skip]
        sim_dtps = 0
        for r in rows:
            ev, text, dealt = event_of(r, m['fights'], fill, kill, cfg.get('schools', {}))
            events.append(ev)
            texts.append(text)
            sim_dtps += dealt
        target = raw_total - skipped
        # An Everyone event of the tank side's (Vaelastrasz's Fire Nova) that the logs now give for
        # the non-tanks keeps its numbers on the tanks only, so nobody takes it twice.
        mined_ids = {ev['spellId'] for ev in events if ev['spellId']}
        kept = []
        for e in d['encounter'].get('raidDamage', []):
            if e.get('who') == 'NotTanks':
                continue
            if e.get('who', 'Everyone') == 'Everyone' and e.get('spellId') in mined_ids:
                e = dict(e, who='Tanks')
                texts.append(f'{e["spellId"]}\'s Everyone event keeps its own numbers on the tanks only.')
            kept.append(e)
        d['encounter']['raidDamage'] = kept + events

        h = m
        d['raidHealing'] = {
            'raidSize': round(h['players_median']), 'tanks': round(h['tanks_median']),
            'addTanks': round(h['add_tanks_median']), 'dtpsAddTanks': round(h['dtps_add_tanks_total']),
            'healers': round(h['healers_median']), 'healersRange': [h['healers_min'], h['healers_max']],
            'healerClasses': {k: round(v, 2) for k, v in sorted(h['healer_classes'].items(), key=lambda x: -x[1])},
            'hpsEachHealer': round(h['hps_each_median']),
            'raidHps': round(h['hps_effective']), 'raidHpsWithOverheal': round(h['hps_total']),
            'hpsOnTanks': round(h['hps_tanks_effective']), 'hpsOnOthers': round(h['hps_others_effective']),
            'hpsOnOthersWithOverheal': round(h['hps_others_total']),
            'dtpsEachOther': round(h['dtps_others_each'], 1),
            'dtpsEachOtherUnmitigated': round(raw_total, 1), 'dtpsEachOtherModeled': round(target, 1),
            'schoolsEachOther': {school(k)[11:]: {'landed': round(v['landed'], 1), 'unmitigated': round(v['raw'], 1),
                                                  'landedShare': round(v['landed'] / v['raw'], 2) if v['raw'] else 1}
                                 for k, v in h.get('schools_others_each', {}).items() if v['raw'] >= 0.5},
            'dtpsTanks': round(h['dtps_tanks_total']),
            'deathsOthersPerKill': round(h['deaths_others_mean'], 2), 'deathsTanksPerKill': round(h['deaths_tanks_mean'], 2),
            'killsWithoutDeath': f'{h["deathless_fights"]}/{h["fights"]}',
            'fightSeconds': [round(h['seconds_p10']), round(h['seconds_median']), round(h['seconds_p90'])],
            'notes': (f'What {site["label"]} raids had on {m["name"]} ({m["fights"]} kills, Warcraft Logs): the median kill\'s '
                      f'raid of {h["players_median"]:.0f} with {h["tanks_median"]:.0f} tanks ({h["add_tanks_median"]:.0f} of them on adds, '
                      f'who took {fmt(h["dtps_add_tanks_total"])} a second together, not in the events), '
                      f'{h["healers_median"]:.0f} healers by Warcraft Logs\' healer role ({100 * h["healers_share"]:.0f}% of the healing), '
                      f'each {fmt(h["hps_each_median"])} HPS with overheal. The raid healed {fmt(h["hps_effective"])} a second '
                      f'({fmt(h["hps_tanks_effective"])} on the tanks, {fmt(h["hps_others_effective"])} on the rest, '
                      f'{100 * (1 - h["hps_others_effective"] / max(h["hps_others_total"], 1)):.0f}% overheal on the rest). '
                      f'Each non-tank took {h["dtps_others_each"]:.1f} a second after mitigation, {raw_total:.1f} before it '
                      f'(dtpsEachOtherUnmitigated: the unmitigated amount of what landed), {target:.1f} of that in the '
                      f'events (dtpsEachOtherModeled: without the abilities left out); schoolsEachOther is each school\'s '
                      f'landed and unmitigated damage a second on each, and the share that landed (the logs\' armor and '
                      f'resistances, which the bench\'s players have their own of). Fight length is the 10th '
                      f'percentile, median and 90th percentile kill. For the healing sim to check its healer counts against.'),
        }
        d['raidSource'] = (f'[logs: {site["label"]}] The raidDamage events with who NotTanks: Warcraft Logs, {m["fights"]} kills '
                           f'(tools/warcraftlogs/wclcli.py raid, {mined_path}): the abilities that dealt {MIN_SHARE * 100:.1f}% or more '
                           f'of the non-tanks\' damage taken in {MIN_FIGHTS * 100:.0f}% or more of the kills, '
                           f'{100 * covered:.1f}% of its unmitigated amount together, their rates scaled by {fill:.3f} for the rest. '
                           f'Each is a share of the non-tanks, so the file fits any raid size. Each rate is the one at which '
                           f'the engine\'s casts (one at the first cast, then waits at random) deal the logs\' unmitigated '
                           f'damage a second on each non-tank over the bench\'s {kill} s fight, the logs\' median kill; '
                           f'what lands is the bench players\' armor and resistances\' to say. '
                           + ' '.join(texts)
                           + f' Together they deal {sim_dtps:.1f} unmitigated a second on each non-tank over a median kill, '
                             f'against {target:.1f} in the logs without the abilities left out ({raw_total:.1f} with them; '
                             f'{h["dtps_others_each"]:.1f} landed).')
        add = add_tank_events(m, d, kill)
        if add:
            d['addTank'] = add
        else:
            d.pop('addTank', None)
        d['raidReports'] = m['reports']
        with open(path, 'w') as f:
            json.dump(d, f, indent=1, ensure_ascii=False)
            f.write('\n')
        # The check: the events cast as the engine casts them (check_files.py simulates them on its own, so a rate
        # formula that misses a cast shows there and not in sim_dtps, which per_target solved for).
        mc, _ = check_files.raid_side(d, 2000)
        print(f'{boss}: {len(events)} raid events, {100 * covered:.0f}% of the non-tanks\' damage, '
              f'{sim_dtps:.1f} unmitigated a second each by the formula, {mc:.1f} simulated '
              f'(logs {target:.1f}, {h["dtps_others_each"]:.1f} landed); '
              f'{h["healers_median"]:.0f} healers of {h["players_median"]:.0f} -> {os.path.relpath(path, ROOT)}')


if __name__ == '__main__':
    main()
