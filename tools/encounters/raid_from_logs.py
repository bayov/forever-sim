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
import argparse, json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
from from_logs import BOSSES, SITES, fmt, site_dir, stretch  # noqa: E402

# An ability goes in when it's at least this share of the non-tanks' damage taken and shows up in
# this share of the fights (Chromaggus has two of his five breaths a kill, so each is in a few).
MIN_SHARE = 0.02
MIN_FIGHTS = 0.1
# Hitting at least this share of the non-tanks a cast is hitting them all.
ALL = 0.9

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


def event_of(row, fights, fill, kill):
    """A raidDamage event (protojson) for one mined ability, and a sentence on where it's from.

    Its hits and share come from the logs' casts, and its rate from the damage it dealt: the casts
    a second that land the logs' damage a second on each non-tank, after the mitigation the logs
    show (landed over unmitigated), times fill, which spreads the abilities under the line over
    the ones above it. It deals that damage after its first cast, so its rate is over the rest of
    the kill (an air phase's Fireballs, a last phase's Eruptions). Casts are a rough count for a
    ground effect that ticks on whoever stands in it, the damage isn't.

    Also returns what the event lands a second on each non-tank over the whole kill, to check.
    """
    raw = row['raw_p05'] > 0 and row['raw_p95'] > 0
    if raw:
        lo, hi = stretch(row['raw_p05'], row['raw_p95'])
    else:
        lo, hi = 0.9 * row['landed_median'], 1.1 * row['landed_median']
    lo, hi = max(1, round(lo)), max(1, round(hi))
    # Melee (1) and the environment's Lava, Fire and Falling (under 100) aren't spells.
    ev = {'spellId': 0 if row['ability'] < 100 else row['ability'], 'school': school(row['school']),
          'minDamage': lo, 'maxDamage': hi, 'who': 'NotTanks'}
    share = row['hit_fraction']
    if share < ALL:
        ev['share'] = round(share, 3)
    ev['firstAt'] = round(row['first'], 1)
    if row['tick']:
        ticks = max(1, round(row['hits_per_target']))
        ev['ticks'] = ticks
        ev['tickSeconds'] = round(row['tick_seconds'] or 1, 2)
    elif row['ability'] == 1:
        ev['melee'] = True
    mitigation = min(1, row['landed_median'] / row['raw_median']) if raw and row['raw_median'] > 0 else 1
    landed_hit = (lo + hi) / 2 * mitigation * (ev.get('share') or 1) * (ev.get('ticks') or 1)
    active = kill / max(kill - row['first'], 0.2 * kill)
    ev['everySeconds'] = round(landed_hit / (row['dtps_each'] * fill * active), 2)
    ev['randomTiming'] = True
    what = 'unmitigated' if raw else 'landed (no unmitigated amount in the logs)'
    text = (f'{row["name"]} {row["ability"]}{" ticks" if row["tick"] else ""} from {row["source"]} '
            f'({100 * row["share"]:.0f}% of the non-tanks\' damage, in {row["fights"]} of {fights} kills): '
            f'{fmt(lo)} to {fmt(hi)} {what}, the 5th to 95th percentile stretched to an even roll; '
            f'{100 * share:.0f}% of the non-tanks a cast (10th to 90th percentile {100 * row["hit_fraction_p10"]:.0f} to '
            f'{100 * row["hit_fraction_p90"]:.0f}), {row["dtps_each"]:.1f} landed a second on each '
            f'({100 * mitigation:.0f}% of it landing), so a cast every {ev["everySeconds"]} s at random '
            f'(the logs count {row["casts_per_second"] * 60:.1f} casts a minute), '
            f'the first at {row["first"]:.0f} s (median) of a {kill:.0f} s kill'
            + (f', {ev["ticks"]} ticks {ev["tickSeconds"]} s apart' if row['tick'] else '') + '.')
    return ev, text, landed_hit / ev['everySeconds'] / active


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
    mined = {}
    for path in a.mined:
        for enc, m in json.load(open(path)).items():
            if not enc.startswith('_'):
                mined[int(enc)] = (m, os.path.relpath(path, ROOT))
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
        covered = sum(r['share'] for r in rows)
        rows = [r for r in rows if r['ability'] not in skip]
        sim_dtps = 0
        for r in rows:
            ev, text, landed = event_of(r, m['fights'], 1 / covered, m['seconds_median'])
            events.append(ev)
            texts.append(text)
            sim_dtps += landed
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
            'dtpsEachOther': round(h['dtps_others_each'], 1), 'dtpsTanks': round(h['dtps_tanks_total']),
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
                      f'Each non-tank took {h["dtps_others_each"]:.1f} a second after mitigation. Fight length is the 10th '
                      f'percentile, median and 90th percentile kill. For the healing sim to check its healer counts against.'),
        }
        d['raidSource'] = (f'[logs: {site["label"]}] The raidDamage events with who NotTanks: Warcraft Logs, {m["fights"]} kills '
                           f'(tools/warcraftlogs/wclcli.py raid, {mined_path}): the abilities that dealt {MIN_SHARE * 100:.0f}% or more '
                           f'of the non-tanks\' damage taken in {MIN_FIGHTS * 100:.0f}% or more of the kills, '
                           f'{100 * covered:.0f}% of it together, their rates scaled by {1 / covered:.2f} for the rest. '
                           f'Each is a share of the non-tanks, so the file fits any raid size. '
                           + ' '.join(texts)
                           + f' Together they land {sim_dtps:.1f} a second on each non-tank over a median kill, '
                             f'at the logs\' mitigation, against {h["dtps_others_each"]:.1f} in the logs.')
        d['raidReports'] = m['reports']
        with open(path, 'w') as f:
            json.dump(d, f, indent=1, ensure_ascii=False)
            f.write('\n')
        print(f'{boss}: {len(events)} raid events, {100 * covered:.0f}% of the non-tanks\' damage, '
              f'{sim_dtps:.1f} landed a second each (logs {h["dtps_others_each"]:.1f}); '
              f'{h["healers_median"]:.0f} healers of {h["players_median"]:.0f} -> {os.path.relpath(path, ROOT)}')


if __name__ == '__main__':
    main()
