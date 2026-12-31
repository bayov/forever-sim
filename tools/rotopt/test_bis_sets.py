"""Run: python3 -m pytest -q tools/rotopt/test_bis_sets.py"""
import os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import bis_sets  # noqa: E402


class C:
    picks = list(range(1, 18))


def gear(**swap):
    g = list(C.picks)
    for k, v in swap.items():
        g[int(k[1:])] = v
    return tuple(g)


def test_keeps_trinkets():
    assert bis_sets.keeps_trinkets(C, gear())
    assert bis_sets.keeps_trinkets(C, gear(g12=14, g13=13))  # the pair is unordered
    assert bis_sets.keeps_trinkets(C, gear(g0=99))
    assert not bis_sets.keeps_trinkets(C, gear(g12=99))


def test_search_never_swaps_a_trinket():
    """The real Enhancement list: its trinkets are picked but none are candidates."""
    class Args:
        bis = os.path.join(bis_sets.ROOT, "ui/enhancement_shaman/bis/level60_phase1.bis.json")
    c = bis_sets.load(Args)
    assert not c.cands["trinket"]
    assert c.picks[12] and c.picks[13]
    assert c.cands["finger"]
