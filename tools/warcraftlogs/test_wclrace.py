"""wclrace's race reading on synthetic events: one race per player, conflicts left open, pets ignored,
and the report's faction telling the Skyborne apart."""
import os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wclrace

RACIALS = {
    1: ('Undead', 'Touch of the Grave'),
    2: ('Orc', 'Blood Fury'),
    3: ('Skyborne', 'Walk on Air'),
    4: ('Human', 'Perception'),
    5: ('HighOrderSkyborne', 'Read Leyline'),
}


def ev(src, ab, typ='cast'):
    return {'timestamp': 0, 'type': typ, 'sourceID': src, 'abilityGameID': ab}


def races(evs, players):
    return {k: v['race'] for k, v in wclrace.races_from_events(evs, players, RACIALS).items()}


def test_one_race_each():
    evs = [ev(10, 1, 'heal'), ev(10, 1, 'damage'), ev(11, 2, 'applybuff'), ev(12, 99)]
    assert races(evs, {10, 11, 12}) == {10: 'Undead', 11: 'Orc'}


def test_pets_and_npcs_dont_count():
    assert races([ev(50, 2)], {10}) == {}


def test_two_races_is_a_conflict():
    d = wclrace.races_from_events([ev(10, 1), ev(10, 2)], {10}, RACIALS)
    assert d[10]['race'] is None
    assert set(d[10]['seen']) == {'Undead', 'Orc'}


def test_shared_racial_takes_the_faction():
    assert races([ev(10, 3), ev(11, 2)], {10, 11})[10] == 'WindshaperSkyborne'
    assert races([ev(10, 3), ev(11, 4)], {10, 11})[10] == 'HighOrderSkyborne'
    # No other race to go by: it stays Skyborne.
    assert races([ev(10, 3)], {10}) == {10: 'Skyborne'}


def test_shared_racial_must_fit():
    assert races([ev(10, 3), ev(10, 5)], {10}) == {10: 'HighOrderSkyborne'}
    assert races([ev(10, 3), ev(10, 2)], {10}) == {10: None}


def test_data_file_loads():
    racials = wclrace.load_racials()
    assert racials[20572] == ('Orc', 'Blood Fury')
    assert racials[1260198] == ('Undead', 'Touch of the Grave')
    assert racials[1259416] == ('Skyborne', 'Walk on Air')
    assert racials[1259705] == ('HighOrderSkyborne', 'Read Leyline')
    assert all(r in wclrace.RACES or r in wclrace.SHARED for r, _ in racials.values())


if __name__ == '__main__':
    for name, f in list(globals().items()):
        if name.startswith('test_'):
            f()
    print('ok')
