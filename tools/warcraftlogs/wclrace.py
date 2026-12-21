"""Players' races in a Warcraft Logs report, read off the racials they use.

Warcraft Logs doesn't record a player's race, but every race on WoW Forever has racials that
show up in the log: Touch of the Grave's drains are Undead, a Blood Fury is an Orc, Eureka! a
Gnome. The racials are ui/core/forever/racials.json's (tools/sources/racials.py builds it from
the client), plus the spells they set off that only the log shows (LOG_ONLY below). One events
query a report, filtered to those IDs, reads every player's: usually a single page, about 1 point.

A player who never used a racial in the report has no race here. Walk on Air and Wind Blessed
belong to both Skyborne races; a player seen only with those is told apart by the report's
faction, which the other players' races give (a raid is one faction).

    import wclrace
    races = wclrace.report_races(code)      # {actor id: Race}
    wclrace.player_race(code, actor_id)     # 'Undead', or None when the log doesn't show it
"""
import collections, json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wcl

DATA_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../ui/core/forever/racials.json')

ALLIANCE = {'Human', 'Dwarf', 'NightElf', 'Gnome', 'HighOrderSkyborne'}
HORDE = {'Orc', 'Undead', 'Tauren', 'Troll', 'WindshaperSkyborne'}
RACES = ALLIANCE | HORDE
# Racials that two races share: seen alone, they narrow the race down to these.
SHARED = {'Skyborne': {'Alliance': 'HighOrderSkyborne', 'Horde': 'WindshaperSkyborne'}}
# racials.json's race keys, where they differ from ours.
RACE_KEYS = {'RaceNightElf': 'NightElf', 'RaceSkyborneHighOrder': 'HighOrderSkyborne',
             'RaceSkyborneWindshaper': 'WindshaperSkyborne'}

# Spells of a racial that racials.json doesn't list, read off Forever reports' ability lists
# (2026-12-21). Touch of the Grave's procs (1260189, 1260201) never show in a log; its drain does.
LOG_ONLY = {
    1260198: ('Undead', 'Touch of the Grave'),
    20578: ('Undead', 'Cannibalize'),
    1312643: ('Tauren', 'Cultivation'),
    1299038: ('Tauren', 'Plainsrunning'),
    1270842: ('HighOrderSkyborne', 'Energized'),  # Read Leyline's buff
    1259691: ('HighOrderSkyborne', 'Attuned'),  # Read Leyline at a Ley Line
    1270893: ('WindshaperSkyborne', 'Charged'),  # Skysight at a convergence; matched by its name only
}


def load_racials(path=DATA_PATH):
    """{spell id: (race, name)}: racials.json's racials and LOG_ONLY. A spell two races list is
    'Skyborne' (Walk on Air, Wind Blessed)."""
    races = collections.defaultdict(set)
    names = {}
    for key, racials in json.load(open(path)).items():
        race = RACE_KEYS.get(key, key.removeprefix('Race'))
        assert race in RACES, key
        for r in racials:
            for v in r['variants']:
                races[v['spellId']].add(race)
                names[v['spellId']] = r['name']
    out = {}
    for sid, rs in races.items():
        if len(rs) == 1:
            out[sid] = (next(iter(rs)), names[sid])
        else:
            assert rs == {'HighOrderSkyborne', 'WindshaperSkyborne'}, (sid, rs)
            out[sid] = ('Skyborne', names[sid])
    for sid, x in LOG_ONLY.items():
        assert sid not in out, sid
        out[sid] = x
    return out


RACIALS = load_racials()


def racial_events(code):
    """Every friendly event of a racial spell in the whole report, page by page."""
    meta = wcl.report_meta(code)
    ids = ', '.join(str(i) for i in sorted(RACIALS))
    args = {'code': code, 'end': meta['endTime'] - meta['startTime'],
            'filter': f'ability.id IN ({ids})'}
    out, start = [], 0
    while start is not None:
        args['start'] = start
        d = wcl.query('''query($code: String!, $start: Float, $end: Float, $filter: String) {
            reportData { report(code: $code) {
                events(startTime: $start, endTime: $end, dataType: All, filterExpression: $filter,
                       limit: 10000) { data nextPageTimestamp }
            } } }''', args)['reportData']['report']['events']
        out += d['data']
        start = d['nextPageTimestamp']
    return out


def races_from_events(evs, players, racials=None):
    """Work out races from racial events.

    players is the set of player actor IDs (pets and NPCs never count). Returns
    {actor id: {'race': race or None, 'seen': {race: {spell name: count}}}}. race is None when
    the player's racials point at two races (a mislabelled ID, or a spell an item also casts):
    'seen' says what was found.
    """
    racials = racials or RACIALS
    seen = collections.defaultdict(lambda: collections.defaultdict(collections.Counter))
    for e in evs:
        src = e.get('sourceID')
        ab = e.get('abilityGameID')
        if src not in players or ab not in racials:
            continue
        race, name = racials[ab]
        seen[src][race][name] += 1
    out = {}
    for pid, by_race in seen.items():
        specific = [r for r in by_race if r in RACES]
        shared = [r for r in by_race if r in SHARED]
        if len(specific) > 1 or len(shared) > 1:
            race = None
        elif specific:
            race = specific[0]
            # A shared racial must fit the race found: Walk on Air on an Orc is a conflict.
            if shared and race not in SHARED[shared[0]].values():
                race = None
        else:
            race = shared[0]
        out[pid] = {'race': race, 'seen': {r: dict(c) for r, c in by_race.items()}}
    # The report's faction tells the two Skyborne apart.
    known = {x['race'] for x in out.values() if x['race'] in RACES}
    faction = ('Alliance' if known and known <= ALLIANCE else
               'Horde' if known and known <= HORDE else None)
    for x in out.values():
        if x['race'] in SHARED and faction:
            x['race'] = SHARED[x['race']][faction]
    return out


def report_race_details(code):
    meta = wcl.report_meta(code)
    players = {x['id'] for x in meta['masterData']['actors'] if x['type'] == 'Player'}
    return races_from_events(racial_events(code), players)


def report_races(code):
    """{actor id: race} for the players whose race the report shows."""
    return {pid: x['race'] for pid, x in report_race_details(code).items() if x['race']}


def player_race(code, actor_id):
    return report_races(code).get(actor_id)


def cmd_races(a):
    """List each player of the reports with the race their racials show."""
    for code in a.code:
        meta = wcl.report_meta(code)
        details = report_race_details(code)
        players = sorted((x for x in meta['masterData']['actors'] if x['type'] == 'Player'),
                         key=lambda x: (x['subType'], x['name']))
        print(f'{code}: {meta["title"]}, {len(details)} of {len(players)} players by their racials')
        for x in players:
            d = details.get(x['id'])
            race = (d['race'] or 'conflict') if d else '?'
            why = ('; '.join(f'{r}: ' + ', '.join(f'{n} {c}' for n, c in names.items())
                             for r, names in d['seen'].items()) if d else '')
            print(f"  {x['name']:<22} {x['subType']:<8} {race:<20} {why}")


def tag_sample(entries, want=None):
    """Put each sample entry's race in entry['race'] and, with want, keep only those races."""
    by_code = {}
    out = []
    for entry in entries:
        if entry['code'] not in by_code:
            by_code[entry['code']] = report_races(entry['code'])
        entry['race'] = by_code[entry['code']].get(entry['player'])
        if not want or entry['race'] in want:
            out.append(entry)
    return out


def add_parser(sub):
    s = sub.add_parser('races', help="players' races, from the racials they use")
    s.add_argument('code', nargs='+', help='report codes')
