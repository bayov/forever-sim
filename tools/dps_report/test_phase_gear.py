"""Tests for phase_gear.py and bench_races.gear_out's phase: python3 -m pytest tools/dps_report/test_phase_gear.py -q"""
import json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import phase_gear  # noqa: E402


def put(tree, rel, x):
    p = tree / rel
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_text(json.dumps(x))


def req(items):
    return {'raid': {'parties': [{'players': [{'race': 'RaceOrc', 'equipment': {'items': items}}]}]}}


def get(tree, rel):
    return json.loads((tree / rel).read_text())


def tree_with(tmp_path, phase1=True):
    put(tmp_path, 'ui/warrior/gear_sets/level60_phase0_fury.gear.json', {'items': [{'id': 1}]})
    put(tmp_path, 'ui/tank_warrior/gear_sets/level60_phase0_wp.gear.json', {'items': [{'id': 3}]})
    if phase1:
        put(tmp_path, 'ui/warrior/gear_sets/level60_phase1_fury.gear.json', {'items': [{'id': 2}]})
        put(tmp_path, 'ui/tank_warrior/gear_sets/level60_phase1_wp.gear.json', {'items': [{'id': 4}]})
    for bid in ('warrior__fury_2h', 'warrior__fury_2h-duty-sunder'):
        put(tmp_path, f'tools/dps_report/req/{bid}.meta.json', {'id': bid, 'gearSet': 'level60_phase0_fury'})
        put(tmp_path, f'tools/dps_report/req/{bid}.json', req([{'id': 1}]))
    put(tmp_path, 'tools/dps_report/req/rogue__x.meta.json', {'id': 'rogue__x', 'gearSet': 'level60_phase0_fury'})
    put(tmp_path, 'tools/dps_report/req/rogue__x.json', req([{'id': 1}]))
    put(tmp_path, 'tools/tankbench/req/wp.json', req([{'id': 3}]))
    put(tmp_path, phase_gear.SPECS, {'specs': {'warrior_protection_balanced': {
        'bench': 'tank', 'reqFile': 'tools/tankbench/req/wp.json',
        'gearOut': 'ui/tank_warrior/gear_sets/level60_phase0_wp.gear.json'}}})
    return tmp_path


def test_at_phase():
    assert phase_gear.at_phase('ui/a/bis/level60_phase0.bis.json', 1) == 'ui/a/bis/level60_phase1.bis.json'
    assert phase_gear.at_phase('level60_phase1_fury_horde', 0) == 'level60_phase0_fury_horde'


def test_moves_class_and_back(tmp_path):
    t = tree_with(tmp_path)
    d, _ = phase_gear.dps(str(t), 1, ['warrior'], False)
    b, _ = phase_gear.bench(str(t), 1, ['warrior'], False)
    assert sorted(d) == ['warrior__fury_2h', 'warrior__fury_2h-duty-sunder'] and b == ['warrior_protection_balanced']
    assert get(t, 'tools/dps_report/req/warrior__fury_2h.meta.json')['gearSet'] == 'level60_phase1_fury'
    assert get(t, 'tools/dps_report/req/warrior__fury_2h.json')['raid']['parties'][0]['players'][0]['equipment'] == {'items': [{'id': 2}]}
    assert get(t, 'tools/dps_report/req/rogue__x.meta.json')['gearSet'] == 'level60_phase0_fury'
    assert get(t, 'tools/tankbench/req/wp.json')['raid']['parties'][0]['players'][0]['equipment'] == {'items': [{'id': 4}]}
    import bench_races
    r = get(t, 'tools/tankbench/req/wp.json')
    assert bench_races.gear_out(str(t), str(t / 'tools/tankbench/req/wp.json'), r) == 'ui/tank_warrior/gear_sets/level60_phase1_wp.gear.json'
    phase_gear.dps(str(t), 0, ['warrior__fury_2h'], False)
    assert get(t, 'tools/dps_report/req/warrior__fury_2h-duty-sunder.meta.json')['gearSet'] == 'level60_phase0_fury'


def test_missing_set_keeps(tmp_path):
    t = tree_with(tmp_path, phase1=False)
    d, ds = phase_gear.dps(str(t), 1, [], False)
    b, bs = phase_gear.bench(str(t), 1, [], False)
    assert not d and not b and len(ds) == 3 and bs == ['warrior_protection_balanced']
    assert get(t, 'tools/dps_report/req/warrior__fury_2h.meta.json')['gearSet'] == 'level60_phase0_fury'


def test_synthetic_set_keeps(tmp_path):
    t = tree_with(tmp_path)
    put(t, 'ui/warrior/gear_sets/level60_phase1_fury.gear.json', {'items': [{'id': 995016}, {'id': 2}]})
    d, ds = phase_gear.dps(str(t), 1, ['warrior'], False)
    assert not d and sorted(ds) == ['warrior__fury_2h', 'warrior__fury_2h-duty-sunder']
    assert get(t, 'tools/dps_report/req/warrior__fury_2h.meta.json')['gearSet'] == 'level60_phase0_fury'
