"""wago.py's choice of cached client tables, on a fake cache (tools/wagocache tests the Go side)."""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wago  # noqa: E402

TABLES = {
    '1.15.9.69722': ['SpellName', 'OnlyClassic'],
    '1.60.1.71542': ['SpellName', 'ItemBonus', 'TraitNodeEntry', 'Old'],
    '1.60.1.71619': ['SpellName', 'ItemBonus'],
    '1.60.1.71619+hf': ['SpellName'],
    '1.60.2.71567': ['SpellName', 'Old'],
    '1.60.1.71700': ['SpellName', 'New'],
    'hotfixes': ['SpellName', 'OnlyHotfixes'],
}


def fake(tmp_path):
    for folder, tables in TABLES.items():
        (tmp_path / folder).mkdir()
        for t in tables:
            (tmp_path / folder / (t + '.csv')).write_text('ID\n')
    return str(tmp_path)


def test_forever_builds(tmp_path):
    root = fake(tmp_path)
    cases = [
        ('SpellName', '1.60.1.71619',
         ['1.60.1.71619+hf', '1.60.1.71619', '1.60.1.71700', '1.60.2.71567', '1.60.1.71542']),
        ('ItemBonus', '1.60.1.71619', ['1.60.1.71619', '1.60.1.71542']),
        ('TraitNodeEntry', '1.60.1.71619', ['1.60.1.71542']),
        ('Old', '1.60.1.71619', ['1.60.2.71567', '1.60.1.71542']),
        ('New', '1.60.1.71619', ['1.60.1.71700']),
        ('OnlyClassic', '1.60.1.71619', []),
        ('OnlyHotfixes', '1.60.1.71619', []),
    ]
    for table, current, want in cases:
        assert wago.forever_builds(table, root, current) == want, table
    assert wago.table_path('ItemBonus', root, '1.60.1.71619') == os.path.join(root, '1.60.1.71619', 'ItemBonus.csv')
    assert wago.table_path('OnlyClassic', root, '1.60.1.71619') is None


def test_pinned_is_a_forever_build():
    assert wago.FOREVER_DIR.fullmatch(wago.pinned())
    assert wago.current_build() == wago.pinned()
