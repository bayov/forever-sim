#!/usr/bin/env python3
"""Tests for the page framework (icons, page assembly, compare): python3 tools/bis_page/tests/test_framework.py"""
import json
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import core, icons, page  # noqa: E402
import compare  # noqa: E402


class FakeCtx:
    """Just what icons.pack and page.status_line read."""

    def __init__(self, folder):
        self.folder = folder
        self.list = {'dps': 1227.04, 'durations': [170], 'use_dur': 170}
        self.spec = {'status': '{dps} DPS · {dur}s · uses at {use_dur}s', 'title': 'T'}
        self.tips, self.ranks = {}, {}

    dur = property(lambda s: s.list['durations'][0])
    use_dur = property(lambda s: s.list['use_dur'])

    def icon_path(self, name):
        p = os.path.join(self.folder, name)
        return p if os.path.exists(p) else None


class IconsTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp()
        for n in ('a_b.jpg', 'inv_misc_questionmark.jpg', 'tbg_1.jpg'):
            open(os.path.join(self.tmp, n), 'wb').write(n.encode())
        self.ctx = FakeCtx(self.tmp)

    def test_img_src_becomes_data_ic_and_each_icon_is_in_the_css_once(self):
        html = '<img class="bi" src="icons/a_b.jpg" width="28"><img src="icons/a_b.jpg" width="18">'
        out, _, css, used, missing = icons.pack(self.ctx, html, '{}')
        self.assertEqual(out.count('data-ic="a_b"'), 2)
        self.assertNotIn('icons/', out)
        self.assertEqual(css.count('img[data-ic="a_b"]'), 1)
        self.assertEqual((used, missing), (['a_b'], []))

    def test_css_url_is_inlined_and_json_strings_lose_the_folder(self):
        html = '<div style="background-image:url(icons/tbg_1.jpg)"></div><script>var D={"x":["N",4,"icons/a_b.jpg"]}</script>'
        out, tips, css, used, _ = icons.pack(self.ctx, html, '{"t":"icons/a_b.jpg"}')
        self.assertIn('url(data:image/jpeg;base64,', out)
        self.assertIn('"N",4,"a_b"', out)
        self.assertEqual(tips, '{"t":"a_b"}')
        self.assertIn('a_b', used)

    def test_missing_icon_falls_back_to_the_question_mark(self):
        out, _, css, used, missing = icons.pack(self.ctx, '<img src="icons/nope.jpg">', '{}')
        self.assertEqual(missing, ['nope'])
        self.assertIn('data-ic="nope"', out)
        self.assertIn('img[data-ic="nope"]', css)


class PageTest(unittest.TestCase):
    def test_status_line_fills_the_list_numbers(self):
        self.assertEqual(page.status_line(FakeCtx('/')), '1227.0 DPS · 170s · uses at 170s')

    def test_first_tab_is_selected(self):
        self.assertIn('aria-selected="true"', page.tab_button({'id': 'bis', 'label': 'BiS'}, True))
        self.assertIn('aria-selected="false"', page.tab_button({'id': 'plan', 'label': 'Plan'}, False))

    def test_every_spec_config_loads_with_its_tabs(self):
        for f in os.listdir(os.path.join(core.TOOL, 'specs')):
            if f.endswith('.json') and not f.startswith('_'):
                s = core.load_spec(f[:-5])
                self.assertTrue(s['tabs'], f)
                for t in s['tabs']:
                    mod = t.get('module', t['id'])
                    self.assertTrue(os.path.exists(os.path.join(core.TOOL, 'bispage', 'tabs', mod + '.py')), mod)


class CompareTest(unittest.TestCase):
    def test_icon_embeddings_normalize_alike(self):
        a = compare.normalize('<img src="icons/x.jpg">', {}, {})
        b = compare.normalize(f'<img src="{icons.BLANK}" data-ic="x">', {}, {})
        self.assertEqual(a, b)

    def test_whitespace_is_ignored(self):
        self.assertEqual(compare.lines('<a>\n  <b>x</b></a>'), compare.lines('<a><b>x</b>\n</a>'))


if __name__ == '__main__':
    unittest.main()
