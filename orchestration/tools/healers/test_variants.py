"""The healer variant switches leave the shipped requests alone, and the screen reads healbench's tables right.

    python3 -m unittest orchestration/tools/healers/test_variants.py   (from the repo root)
"""
import math, os, sys, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import screen  # noqa: E402
import variants  # noqa: E402


def spells(req):
    return [it['action'].get('castSpell', {}).get('spellId', {}).get('spellId')
            for it in variants.player(req)['rotation']['priorityList']]


class TestVariants(unittest.TestCase):
    def test_base_is_shipped_and_switches_change(self):
        self.assertEqual(variants.check(), [])

    def test_stopcast_hook(self):
        p = variants.player(variants.request('priest_holy', ['stopcast=0.75']))
        self.assertEqual(p['stopCastOverheal'], 0.75)
        self.assertNotIn('stopCastOverheal', variants.player(variants.request('priest_holy', [])))

    def test_combined_switches(self):
        name, knobs = variants.resolve('druid_restoration_raid', 'wg_first+rj_first')
        self.assertEqual((name, knobs), ('wg_first+rj_first', ['wg_first=1', 'rj_first=1']))
        s = spells(variants.request('druid_restoration_raid', knobs))
        # Wild Growth, then Rejuvenation, then the Regrowth at whoever is under 95%.
        wg, rj, rg = s.index(1238215), s.index(25299), s.index(9858, s.index(17116) + 2)
        self.assertLess(wg, rj)
        self.assertLess(rj, rg)

    def test_shaman_chain_heal_order_keeps_gates(self):
        req = variants.request('shaman_restoration_raid', ['ch=2,3,1'])
        pl = variants.player(req)['rotation']['priorityList']
        ch = [it for it in pl if it['action'].get('castSpell', {}).get('spellId', {}).get('spellId') in (1064, 10622, 10623)]
        self.assertEqual([it['action']['castSpell']['spellId']['spellId'] for it in ch], [10622, 10623, 1064])
        # The raid shaman's shipped gate is 70% of the heal, kept on each rank.
        self.assertTrue(all(it['action']['condition']['cmp']['rhs']['math']['rhs']['const']['val'] == '0.7' for it in ch))


SAMPLE = """Boss, role raid
Team: ...

| Healer | HPS | Mana left | Carry | Carry SE | Capped |
|---|---|---|---|---|---|
| p__base | 500 | 5000 | 1.200 | 0.0400 | - |
| p__a | 520 | 4000 | 1.260 | 0.0400 | - |

Paired SE of the carry gap (row less column), on the same fights:

| Healer | p__base | p__a |
|---|---|---|
| p__base | - | 0.0120 |
| p__a | 0.0120 | - |
"""


class TestScreen(unittest.TestCase):
    def test_parse_and_gain(self):
        rows, pse = screen.parse(SAMPLE)
        g = screen.gains(rows, pse, 'p__base')['p__a']
        self.assertAlmostEqual(g['gain'], 0.05)
        self.assertAlmostEqual(g['err'], 0.01)

    def test_combine(self):
        mean, err = screen.combine([{'gain': 0.02, 'err': 0.03}, {'gain': 0.04, 'err': 0.04}])
        self.assertAlmostEqual(mean, 0.03)
        self.assertAlmostEqual(err, math.sqrt(0.03 ** 2 + 0.04 ** 2) / 2)


if __name__ == '__main__':
    unittest.main()
