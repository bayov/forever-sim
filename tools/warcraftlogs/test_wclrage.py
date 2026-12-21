"""wclrage's readers on a synthetic fight: a hit taken is the step to its own reading, a swing is the step to the
reading of its Melee cast, and anything unlogged or read before a cost in between rules a step out."""
import os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wclrage

TANK, BOSS = 1, 90


def res(rage):
    return [{'type': 1, 'amount': int(rage * 10), 'max': 1000}]


def hit(t, rage, unmit=1000, amount=400, ab=1, **kw):
    return {'timestamp': t, 'type': 'damage', 'sourceID': BOSS, 'targetID': TANK, 'abilityGameID': ab, 'hitType': 1,
            'amount': amount, 'unmitigatedAmount': unmit, 'resourceActor': 2, 'classResources': res(rage), **kw}


def heal(t, rage):
    return {'timestamp': t, 'type': 'heal', 'sourceID': 5, 'targetID': TANK, 'abilityGameID': 7, 'hitType': 1,
            'amount': 100, 'resourceActor': 2, 'classResources': res(rage)}


def cast(t, rage, ab):
    return {'timestamp': t, 'type': 'cast', 'sourceID': TANK, 'targetID': BOSS, 'abilityGameID': ab, 'resourceActor': 1,
            'classResources': res(rage)}


def own_hit(t, ht=1):
    return {'timestamp': t, 'type': 'damage', 'sourceID': TANK, 'targetID': BOSS, 'abilityGameID': 1, 'hitType': ht, 'amount': 300}


NAMES = {1: ('Melee', '1'), 7: ('Heal', '2'), 20: ('Heroic Strike', '1')}


def test_hit_step_is_the_reading_difference():
    evs = [heal(0, 10.0), hit(500, 17.7)]
    steps = wclrage.hit_steps(evs, TANK, NAMES, {}, {BOSS})
    assert len(steps) == 1 and abs(steps[0][2] - 7.7) < 1e-9 and steps[0][1] == 'melee'


def test_hit_after_a_special_cast_is_left_out():
    # a cast reads before its cost, so the step to the next hit mixes the cost in
    evs = [cast(0, 30.0, 20), hit(400, 25.0)]
    assert wclrage.hit_steps(evs, TANK, NAMES, {}, {BOSS}) == []


def test_hit_with_own_swing_between_is_left_out():
    evs = [heal(0, 10.0), own_hit(200), hit(500, 25.0)]
    assert wclrage.hit_steps(evs, TANK, NAMES, {}, {BOSS}) == []


def test_swing_step_is_the_melee_cast_reading():
    evs = [heal(0, 10.0), cast(500, 16.9, 1), own_hit(500, 2)]
    out = wclrage.swing_steps(evs, TANK, NAMES, {BOSS})
    assert len(out) == 1 and abs(out[0][2] - 6.9) < 1e-9 and out[0][1] == 2


def test_swing_after_an_extra_attack_is_left_out():
    evs = [heal(0, 10.0), own_hit(100), cast(500, 23.0, 1), own_hit(500)]
    assert wclrage.swing_steps(evs, TANK, NAMES, {BOSS}) == []


def test_rule_gain_matches_the_sim_rule():
    # a 1500 hit from a level 63 Rage user at A = 0.38 gives 2.5 x 0.62 x 1500 / c(63)
    e = hit(0, 0, unmit=1500)
    want = 2.5 * 0.62 * 1500 / (0.0091107836 * 63 ** 2 + 3.225598133 * 63 + 4.2652911)
    assert abs(wclrage.gain0('melee', False) * 1500 - want) < 1e-9
    assert abs(wclrage.gain0('special-physical', False) - 2 * wclrage.gain0('melee', False)) < 1e-12
    assert abs(wclrage.gain0('melee', True) / wclrage.gain0('melee', False) - 0.57) < 1e-12


def test_rule_gain_reads_what_landed_off_a_melee_auto():
    # a Rupture-like physical tick, 600 before armor and 195 landed, gives 2 x 195's Rage, not 600's
    tick = {'abilityGameID': 7, 'tick': True, 'amount': 190, 'absorbed': 5, 'unmitigatedAmount': 600}
    assert abs(wclrage.rule_gain(tick, 'tick-physical', 0.9, False) - 2 * wclrage.gain0('melee', False) * 195) < 1e-9
    swing = {'abilityGameID': 1, 'amount': 900, 'absorbed': 0, 'unmitigatedAmount': 1500}
    assert abs(wclrage.rule_gain(swing, 'melee', 0.9, False) - wclrage.gain0('melee', False) * 1350) < 1e-9
