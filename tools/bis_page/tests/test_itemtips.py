#!/usr/bin/env python3
"""Tests for the item tooltip builder (the game's line order and colours, db.json over stale Wowhead numbers):
python3 tools/bis_page/tests/test_itemtips.py"""
import os
import re
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import itemtips as T  # noqa: E402

# Wowhead Forever's tooltip for Spiritcaller Armor (cut to what the parser reads), from before the item's rework
WH = ('<table><tr><td><!--nstart--><b class="q4">Spiritcaller Armor</b><!--nend--><span class="q"><br>Item Level <!--ilvl-->65</span>'
      '<!--bo--><br>Binds when picked up<!--ue--><!--ue--><table width="100%"><tr><td>Chest</td><th><span class="q1">Mail</span></th>'
      '</tr></table><span><!--amr-->416 Armor</span><br><span><!--stat4-->+20 Strength</span><br><span><!--stat7-->+25 Stamina</span>'
      '<br>+10 Nature Resistance<div class="wowhead-tooltip-item-classes">Classes: <a href="/forever/class=7/shaman" class="c7">Shaman'
      '</a></div></td></tr></table><table><tr><td>Requires Level <!--rlvl-->60<br><span class="q2">Equip: Increases damage and healing'
      ' done by magical spells and effects by up to <span><!--rtg41-->12</span>.</span><br /><br /><span class="q"><a href="/forever/'
      'item-set=2110/the-spiritcallers-rage" class="q">The Spiritcaller\'s Rage</a> (0/2)</span><div class="q0 indent"><span><!--si280957-->'
      '<a href="/forever/item=280957/spiritcaller-crown">Spiritcaller Crown</a></span><br /><span><!--si280955:273934--><a href="/forever/'
      'item=280955/spiritcaller-armor">Spiritcaller Armor</a></span></div><br /><span class="q0"><span>(2) Set : <a href="x">Increases'
      ' your attack speed and casting speed by 1%.</a></span><br /><span>(2) Set : <a href="x">+24 Attack Power.</a></span></span><br>'
      '</td></tr></table>')


def item(**kw):
    stats = [0] * len(T.STAT)
    for k, v in kw.pop('stats', {}).items():
        stats[T.STAT.index(k)] = v
    it = {'id': 280955, 'name': 'Spiritcaller Armor', 'type': 5, 'armorType': 3, 'ilvl': 72, 'requiredLevel': 60, 'quality': 4, 'stats': stats}
    it.update(kw)
    return it


def lines(html):
    """The tooltip as plain lines (a double line reads "left | right")."""
    html = re.sub(r'</td><th>', ' | ', html)
    html = re.sub(r'<table[^>]*>|</table>', '<br>', html)
    return [T.plain(x) for x in re.split(r'<br>', html) if T.plain(x)]


class TooltipTest(unittest.TestCase):
    def build(self, it, worn=(), prof=None):
        flags = []
        html, _ = T.tooltip(it, T.parse_wh(WH), None, flags, {}, worn, prof)
        return html, flags

    def test_db_stats_replace_wowhead_numbers_from_before_a_rework(self):
        html, flags = self.build(item(stats={'Armor': 458, 'Strength': 22, 'Stamina': 21, 'NatureResistance': 10, 'SpellPower': 13}))
        ls = lines(html)
        self.assertIn('458 Armor', ls)
        self.assertIn('+21 Stamina', ls)
        self.assertNotIn('+25 Stamina', ls)
        self.assertIn('Equip: Increases damage and healing done by magical spells and effects by up to 13.', ls)
        self.assertTrue(any(f.startswith('stats from db.json') for f in flags))

    def test_client_line_order(self):
        ls = lines(self.build(item(stats={'Armor': 416, 'Strength': 20, 'Stamina': 25, 'NatureResistance': 10, 'SpellPower': 12}))[0])
        self.assertEqual(ls[:4], ['Spiritcaller Armor | ilvl 72', 'Binds when picked up', 'Chest | Mail', '416 Armor'])
        order = [next(i for i, x in enumerate(ls) if x.startswith(p)) for p in ('+20 Strength', 'Classes:', 'Requires Level', 'Equip:', 'The Spiritcaller')]
        self.assertEqual(order, sorted(order))

    def test_set_keeps_both_bonuses_at_one_count_and_marks_worn_pieces(self):
        html, _ = self.build(item(stats={'Armor': 416}), worn={273934})
        self.assertIn("The Spiritcaller's Rage (1/2)", html)
        self.assertIn('<span class="tt-on">&nbsp;&nbsp;Spiritcaller Armor</span>', html)
        self.assertIn('<span class="tt-off">&nbsp;&nbsp;Spiritcaller Crown</span>', html)
        self.assertIn('<span class="tt-off">(2) Set: +24 Attack Power.</span>', html)
        self.assertIn('(2) Set: Increases your attack speed and casting speed by 1%.', html)
        html, _ = self.build(item(stats={'Armor': 416}), worn={280955, 280957})
        self.assertIn('<span class="q2">(2) Set: +24 Attack Power.</span>', html)

    def test_weapon_damage_per_second_has_one_decimal(self):
        it = item(type=13, handType=4, weaponType=1, weaponDamageMin=198, weaponDamageMax=298, weaponSpeed=3.7)
        ls = lines(T.tooltip(it, None, None, [], {})[0])
        self.assertIn('198 - 298 Damage | Speed 3.70', ls)
        self.assertIn('(67.0 damage per second)', ls)

    def test_negative_stat_and_missing_profession(self):
        self.assertIn('-5 Spirit', T.db_lines(item(stats={'Spirit': -5}))[0])
        p = T.parse_wh(WH)
        p['other'] = ['Requires Tailoring (300)', 'Requires Leatherworking (300)']
        html, _ = T.tooltip(item(stats={'Armor': 416}), p, None, [], {}, (), {'Engineering', 'Leatherworking'})
        self.assertIn('<span class="tt-red">Requires Tailoring (300)</span>', html)
        self.assertIn('<br>Requires Leatherworking (300)', html)


if __name__ == '__main__':
    unittest.main()
