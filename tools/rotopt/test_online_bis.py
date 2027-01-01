"""Run: python3 -m pytest -q tools/rotopt/test_online_bis.py (no sims)"""
import os, sys

import pytest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import bis_sets as bs  # noqa: E402
import online_bis as ob  # noqa: E402

G = {n: i for i, n in reversed(list(enumerate(bs.GEAR_SLOTS)))}  # a slot's first gear slot
OURS = {"head": [1], "neck": [2], "shoulder": [3], "back": [4], "chest": [5], "wrist": [6], "hands": [7], "waist": [8],
        "legs": [9], "feet": [10], "finger": [11, 12], "trinket": [13, 14], "mainhand": [15], "offhand": [16], "ranged": [17]}
MORE = {"head": [101], "finger": [111], "mainhand": [115], "offhand": [116]}  # ranked under the picks
PAGE = {n: [i + 200 for i in l] for n, l in OURS.items()}  # an online set that shares nothing with ours
TYPES = {"mainhand": {"type": bs.WEAPON, "handType": 1, "weaponType": 9}, "offhand": {"type": bs.WEAPON, "handType": 3, "weaponType": bs.HELD}}


class Args:
    artisan_tier_cap = 2
    phase = 1


def context(two_hand=False, **items):
    """Our list as a context, and what our rules say of each item: all fine. items changes an item's
    database row, like i211={"uniqueCategory": 5}."""
    c = bs.Ctx()
    c.args, c.key, c.spec, c.path, c.kind = Args, "test", {"weapons": "any"}, "test.bis.json", "dps"
    c.items, c.enchants = {}, {}
    slots = {}
    for name in ob.SLOT_NAMES:
        for i in OURS[name] + MORE.get(name, []) + PAGE[name]:
            c.items[i] = {"id": i, "name": f"Item {i}", **TYPES.get(name, {})}
        slots[name] = [{"id": i, "bis": True, "loss": 0} for i in OURS[name]] + [{"id": i, "loss": 5.0} for i in MORE.get(name, [])]
    if two_hand:
        c.items[15]["handType"] = bs.TWO_HAND
        slots["offhand"] = [{"id": 116, "loss": 3.0}]
    for k, v in items.items():
        c.items[int(k[1:])].update(v)
    c.bis = {"slots": slots, "enchants": {}, "dps": 1000.0, "race": "Orc", "faction": "Horde"}
    ob.set_entries(c)
    facts = {}
    for name in ob.SLOT_NAMES:
        for i in OURS[name] + MORE.get(name, []) + PAGE[name]:
            at = [name + "1", name + "2"] if name in ("finger", "trinket") else [name]
            facts[i] = {"inDB": True, "inPool": True, "reasons": [], "slots": at, "poolSlots": at}
    return c, facts


def page(**slots):
    return {**PAGE, **slots}


def test_full_page_is_taken_as_listed():
    c, facts = context()
    b = ob.build_set(c, facts, PAGE)
    assert b["listed"] == b["obtainable"] == tuple(i + 200 for i in c.picks)
    assert not b["filled"] and not b["skipped"] and not b["replaced"]


def test_empty_slots_take_our_picks():
    c, facts = context()
    b = ob.build_set(c, facts, page(neck=[], finger=[211], ranged=None))
    assert b["listed"][G["neck"]] == 2 and b["listed"][G["ranged"]] == 17
    assert b["listed"][10:12] == (211, 12)
    assert [(f["slot"], f["id"]) for f in b["filled"]] == [("neck", 2), ("finger", 12), ("ranged", 17)]


def test_fill_never_doubles_a_ring():
    c, facts = context()
    b = ob.build_set(c, facts, page(finger=[12]))  # the page has our second ring
    assert set(b["listed"][10:12]) == {11, 12}


def test_fill_keeps_the_unique_limits():
    c, facts = context(i211={"uniqueCategory": 5}, i12={"uniqueCategory": 5})
    b = ob.build_set(c, facts, page(finger=[211]))
    assert b["listed"][10:12] == (211, 11)


def test_our_own_list_comes_back_as_our_picks():
    for two_hand in (False, True):
        c, facts = context(two_hand)
        if two_hand:
            c.picks[G["offhand"]] = 0
        b = ob.build_set(c, facts, ob.own_set(c)["slots"])
        assert b["listed"] == b["obtainable"] == tuple(c.picks)


def test_an_item_we_dont_know_is_reported_and_passed_over():
    c, facts = context()
    facts[999] = {"inDB": False, "slots": [], "reasons": []}
    b = ob.build_set(c, facts, page(head=[999, 201]))
    assert b["listed"][0] == 201
    assert b["skipped"] == [{"slot": "head", "id": 999, "name": "item 999", "why": "not in our item database, so the sim can't wear it"}]


def test_class_and_slot_rules():
    c, facts = context()
    facts[201]["reasons"] = [{"rule": "class", "why": "the class can't wear plate"}]
    facts[203]["slots"] = ["chest"]
    facts[204]["slots"] = []
    # An item the class can't wear gives the slot to our pick, whatever the page ranks under it.
    b = ob.build_set(c, facts, page(head=[201, 101]))
    assert b["listed"][0] == 1 and b["listed"][2] == 3 and b["listed"][3] == 4
    assert [(s["id"], s["by"], s["why"]) for s in b["unwearable"]] == [
        (201, 1, "the class can't wear plate"), (204, 4, "the class can't wear it")]
    assert [s["why"] for s in b["skipped"]] == ["goes in chest, not here"]
    assert [s["slot"] for s in b["filled"]] == ["shoulder"]


def test_third_artisans_tier_piece_is_passed_over():
    tier = {"uniqueCategory": bs.ARTISAN_TIER}
    c, facts = context(i203=tier, i207=tier, i209=tier)
    b = ob.build_set(c, facts, PAGE)
    assert b["listed"][G["shoulder"]] == 203 and b["listed"][G["hands"]] == 207 and b["listed"][G["legs"]] == 9
    assert [s["id"] for s in b["skipped"]] == [209]


def test_what_a_player_cant_get_is_scored_both_ways():
    c, facts = context()
    facts[201]["reasons"] = [{"rule": "phase", "why": "phase 3: later"}]
    facts[213]["reasons"] = [{"rule": "faction", "why": "only the other faction gets it (item)"}]
    b = ob.build_set(c, facts, PAGE)
    assert b["listed"][0] == 201 and b["obtainable"][0] == 1
    assert b["listed"][12:14] == (213, 214) and b["obtainable"][12:14] == (13, 214)
    assert [(r["id"], r["by"], r["why"]) for r in b["replaced"]] == [
        (201, 1, "phase 3: later"), (213, 13, "only the other faction gets it (item)")]


def test_two_hander_leaves_the_off_hand_empty():
    c, facts = context(i215={"handType": bs.TWO_HAND})
    b = ob.build_set(c, facts, PAGE)
    assert b["listed"][14:16] == (215, 0)
    assert b["skipped"][0]["why"] == "no off hand next to a two-hander"
    assert not any(f["slot"] == "offhand" for f in b["filled"])


def test_one_hander_next_to_our_two_hander_list_gets_an_off_hand():
    c, facts = context(two_hand=True)
    b = ob.build_set(c, facts, page(offhand=[]))
    assert b["listed"][14:16] == (215, 116)


def test_our_two_hander_takes_the_place_of_both_weapons():
    c, facts = context(two_hand=True)
    facts[215]["reasons"] = [{"rule": "phase", "why": "phase 2"}]
    b = ob.build_set(c, facts, PAGE)
    assert b["listed"][14:16] == (215, 216) and b["obtainable"][14:16] == (15, 0)
    assert [r["id"] for r in b["replaced"]] == [215, 216]


def test_a_unique_weapon_goes_in_one_hand():
    c, facts = context()
    facts[215].update(once=True, slots=["mainhand", "offhand"])
    b = ob.build_set(c, facts, page(offhand=[215, 216]))
    assert b["listed"][14:16] == (215, 216)
    assert b["skipped"][0]["why"] == "a character can only hold one"


def test_swaps():
    c, facts = context()
    one, note = ob.swap_in(c, facts, 201, "head")
    assert [g[0] for g in one] == [201] and not note
    two, _ = ob.swap_in(c, facts, 213, "trinket")  # trinkets aren't fixed here
    assert sorted(g[12:14] for g in two) == [(13, 213), (213, 14)]


def test_swap_past_a_unique_limit_says_so():
    tier = {"uniqueCategory": bs.ARTISAN_TIER}
    c, facts = context(i3=tier, i7=tier, i209=tier)
    gears, note = ob.swap_in(c, facts, 209, "legs")
    assert not gears and "unique-equip limit" in note


def test_weapon_swaps_next_to_a_two_hander():
    c, facts = context(two_hand=True)
    gears, note = ob.swap_in(c, facts, 215, "mainhand", 216)
    assert gears[0][14:16] == (215, 216) and note == "with Item 216 in the off hand"
    gears, _ = ob.swap_in(c, facts, 215, "mainhand")
    assert gears[0][14:16] == (215, 116)
    gears, note = ob.swap_in(c, facts, 216, "offhand")
    assert not gears and note
    c, facts = context(i215={"handType": bs.TWO_HAND})
    assert ob.swap_in(c, facts, 215, "mainhand")[0][0][14:16] == (215, 0)


@pytest.mark.parametrize("fact, entry, shortlist, status", [
    ({}, True, None, "ranked"),
    ({"inDB": False}, False, None, "never"),
    ({"reasons": [{"rule": "never pooled", "why": "item level 44"}]}, False, None, "never"),
    ({"reasons": [{"rule": "phase", "why": "phase 2"}]}, False, None, "rule"),
    ({}, False, {"head": {201}}, "simmed"),
    ({}, False, {"head": {1}}, "cut"),
])
def test_why_our_list_doesnt_rank_an_item(fact, entry, shortlist, status):
    c, facts = context()
    iid = 101 if entry else 201
    facts[iid].update(fact)
    got, why = ob.explain(c, iid, "head", facts[iid], shortlist)
    assert got == status and why


def test_a_name_two_items_share_is_reported():
    c, _ = context(i201={"name": "Spaulders", "ilvl": 60}, i202={"name": "Spaulders", "ilvl": 71}, i203={"name": "Spaulders", "ilvl": 60})
    assert ob.same_name(c, 201) == [[202, 71]] and ob.same_name(c, 202) == [[201, 60], [203, 60]]
    assert not ob.same_name(c, 204) and not ob.same_name(c, 999)


def test_a_weapon_our_search_never_tries_in_that_hand():
    c, facts = context()
    c.spec["mhTypes"] = "Dagger"
    facts[215].update(slots=["mainhand", "offhand"], poolSlots=["offhand"])
    got, why = ob.explain(c, 215, "mainhand", facts[215], {"mainhand": {215}})
    assert got == "cut" and "only tries Dagger weapons as the mainhand" in why


def test_verdicts():
    def blocks(*diffs, se=0.1):
        return [{0: {"dps": 100.0}, 1: {"dps": 100.0 + d, "diff_se": se}} for d in diffs]
    assert ob.compare(blocks(2, 2.1, 1.9), 1, 3, 0.5)["verdict"] == "wins"
    assert ob.compare(blocks(-2, -2.1, -1.9), 1, 3, 0.5)["verdict"] == "loses"
    assert ob.compare(blocks(0.4, 0.4, 0.4, se=0.01), 1, 3, 0.5)["verdict"] == "tie"  # under the floor
    assert ob.compare(blocks(4, 0, 2), 1, 3, 0.5)["verdict"] == "tie"  # the blocks disagree
    assert ob.compare(blocks(2, 2, 2, se=3), 1, 3, 0.5)["verdict"] == "tie"  # the iterations are noisy
    same = ob.compare(blocks(0, 0, 0), 1, 3, 0.5)
    assert same["diff"] == 0 and same["verdict"] == "tie"


def test_clear_losers_stop_after_the_first_block():
    c, _ = context()
    c.args.sure, c.args.floor = 3, 0.5
    block = {0: {"dps": 100.0}, 1: {"dps": 90.0, "diff_se": 0.1}, 2: {"dps": 99.8, "diff_se": 0.1},
             3: {"dps": 80.0, "diff_se": 0.1}, 4: {"dps": 70.0, "diff_se": 0.1}}
    assert ob.still_open(c, block, [3, 4]) == [0, 2, 3]  # the best online set goes on
    assert ob.still_open(c, block, []) == [0, 2]
    # An entry that stopped is judged on the block it ran on.
    assert ob.compare([block, {0: {"dps": 200.0}}], 1, 3, 0.5)["diff"] == -10


def score_without_sims(monkeypatch, tmp_path, c, facts, sets):
    """score_list with every set scored the sum of its item IDs."""
    def fake(c, entries, *_):
        return [{"dps": float(sum(i.get("id", 0) for i in e["items"])), "se": 0.1, "diff_se": 0.1} for e in entries]
    monkeypatch.setattr(bs, "eval_entries", fake)
    monkeypatch.setattr(ob, "item_facts", lambda *_: facts)
    monkeypatch.setattr(ob, "git", lambda *_: "")
    a = c.args
    a.iters, a.seeds, a.seed_gap, a.use_iters, a.sure, a.floor = 10, 3, 1000, 10, 3, 0.5
    c.req, c.sim, c.dur, c.use_dur, c.notes, c.bis["durations"] = {}, "sim", 170, 0, [], [170]
    return ob.score_list(c, sets, "pool", str(tmp_path))


def test_pages_with_the_same_set_are_scored_once(monkeypatch, tmp_path):
    c, facts = context()
    swapped = page(finger=[212, 211])  # the same two rings
    sets = [{"source": "one", "slots": PAGE}, {"source": "two", "slots": swapped}, {"source": "three", "slots": page(head=[101])},
            ob.own_set(c)]
    l = score_without_sims(monkeypatch, tmp_path, c, facts, sets)
    assert [(s["source"], [x["source"] for x in s["also"]]) for s in l["sets"]] == [("one", ["two"]), ("three", []), (ob.OWN, [])]
    # Our picks, 17 items and the second place of 2 rings and 2 trinkets, the head of "three", and 3 full sets.
    assert l["entries"] == 1 + 17 + 4 + 1 + 3
    assert l["sets"][0]["scores"]["obtainable"]["diff"] == 200 * 17
    assert l["sets"][-1]["scores"]["listed"]["diff"] == 0
    assert "one, two |" in ob.markdown([{"spec": "test", "notes": [], "lists": [l]}], 1)


def test_crafted_tier_pieces_are_scored_both_ways(monkeypatch, tmp_path):
    tier = {"name": "Spaulders", "setId": 7}
    crafted = {**tier, "ilvl": 60, "sources": [{"crafted": {}}]}
    c, facts = context(i203=crafted)
    c.items[903] = {"id": 903, **tier, "ilvl": 70, "sources": [{"drop": {}}]}
    c.items[904] = {"id": 904, **tier, "ilvl": 75, "setId": 8}  # another set's piece of that name
    facts[903] = dict(facts[203])
    assert ob.raid_twin(c, 203) == 903 and not ob.raid_twin(c, 903) and not ob.raid_twin(c, 201)
    sets = [{"source": "one", "slots": PAGE}, {"source": "two", "slots": page(shoulder=[903])}, {"source": "three", "slots": page(head=[101])}]
    l = score_without_sims(monkeypatch, tmp_path, c, facts, sets)
    one = next(s for s in l["sets"] if s["source"] == "one")
    assert one["version"] == "with the raid versions" and one["scores"]["obtainable"]["diff"] == 200 * 17 + 700
    assert [(o["version"], o["scores"]["obtainable"]["diff"]) for o in one["other"]] == [("as linked", 200 * 17)]
    assert not next(s for s in l["sets"] if s["source"] == "two")["other"]
    text = ob.markdown([{"spec": "test", "notes": [], "lists": [l]}], 1)
    assert "one: better with the raid versions (+4100.0" in text and "as linked +3400.0" in text


def test_sites_that_copy_each_other_count_once(monkeypatch, tmp_path):
    c, facts = context()
    monkeypatch.setattr(ob, "item_facts", lambda *_: facts)
    sets = [{"source": "one", "slots": page(head=[101])}, {"source": "two", "slots": PAGE}, {"source": "three", "slots": page(head=[1])}]
    l = score_without_sims(monkeypatch, tmp_path, c, facts, sets)
    assert len(l["sets"]) == 3
    l["sets"] = ob.merge_copies(l["sets"], [["one", "two"]])
    assert [(s["source"], [x["source"] for x in s["copies"]]) for s in l["sets"]] == [("two", ["one"]), ("three", [])]
    text = ob.markdown([{"spec": "test", "notes": [], "lists": [l]}], 1)
    assert "two; near copies: one |" in text and "3 online sets, 2 of them different" in text


def test_a_spec_with_nothing_to_compare_is_reported(tmp_path):
    """Without a list of ours, or with flagged sets only: no crash, no sims, and a row that says so."""
    class A(Args):
        flagged = force = self_check = False
        iters, seeds, seed_gap, use_iters, sure, floor = None, 3, 1000, 10, 3, 0.5
    specs = bs.specs_table()
    for phase, flag, why in ((99, False, "we have no Phase 99 list"), (1, True, "1 old, partial or pre-raid sets were left out")):
        A.phase = phase
        ob.run_spec("arms", specs["arms"], [{"spec": "arms", "slots": {}, "excludedFromStats": flag}], A, str(tmp_path), None, None, "sim")
        doc = ob.json.load(open(tmp_path / "arms.json"))
        assert not doc["lists"] and why in "; ".join(doc["notes"])
        assert why in ob.markdown([doc], phase).split("| arms |")[1]


def test_items_missing_from_the_database_are_reported():
    got = ob.unmatched("page phase label: Phase 1 | unmatched: waist:  (id 16482) [not in db]; trinket: Gnomish Battle Chicken [not in db]; "
                       "trinket: Parallax (id 278671) [listed under trinket but db type is 13]; back: Howler's Fur [added last as Howler's "
                       "Furs 272414, its rank on the page unknown]; hands: Justice Gloves [2 db items named Justice Gloves: 273913,280931]; mainhand: Wyr...")
    assert [(x["slot"], x["id"]) for x in got] == [("waist", 16482), ("trinket", 10725), ("trinket", 278671), ("hands", None), ("mainhand", None)]
    assert "never released" in got[0]["why"] and "unavailable" in got[1]["why"] and "type is 13" in got[2]["why"]
    assert "2 db items" in got[3]["why"] and "cut off" in got[4]["why"]
    assert ob.unmatched("unmatched: t...")[0]["why"].endswith("cut off here") and not ob.unmatched(None)


def test_enchants_fit_the_item():
    c, _ = context(i216={"weaponType": bs.SHIELD})
    c.enchants = {1: {"type": bs.WEAPON}, 2: {"type": bs.WEAPON, "enchantType": 2}, 5: {"type": bs.WEAPON, "enchantType": 5}}
    assert bs.fits(c, 1, 15) and not bs.fits(c, 1, 16) and not bs.fits(c, 1, 216)
    assert bs.fits(c, 2, 216) and not bs.fits(c, 2, 16)
    assert bs.fits(c, 5, 16) and not bs.fits(c, 5, 216)
    # Our held item's enchant doesn't go on a shield, and the list has one that does.
    c.slot_enchant = {ob.OFFHAND: 5}
    c.bis["enchants"] = {"offhand": [{"id": 5}, {"id": 2}]}
    assert ob.enchant(c, ob.OFFHAND, 16) == 5 and ob.enchant(c, ob.OFFHAND, 216) == 2


def test_input_mistakes_are_named():
    bad = ob.check_input([{"spec": "nope", "source": "x", "slots": {"ring": [1], "head": ["2"]}, "faction": "horde"}], {"arms": {}})
    assert len(bad) == 4


def test_lists_for_the_other_faction():
    specs = bs.specs_table()
    lists, notes = ob.lists_for("balance", specs["balance"], [{"faction": "Horde"}, {"faction": None}], 1)
    assert [(p, len(s)) for p, s in lists] == [("ui/balance_druid/bis/level60_phase1_balance.bis.json", 2),
                                               ("ui/balance_druid/bis/level60_phase1_balance_horde.bis.json", 1)]
    lists, notes = ob.lists_for("arms", specs["arms"], [{"faction": "Alliance"}], 1)
    assert len(lists) == 1 and "no Alliance copy" in notes[0]


def test_the_routed_specs_exist():
    assert set(ob.ROUTED) <= set(bs.specs_table())


def test_report():
    def scores(diff, verdict):
        return {"score": 1000 + diff, "diff": diff, "se": 0.2, "verdict": verdict}
    item = {"slot": "head", "id": 201, "name": "Hat", "obtainable": True, "on": []}
    lst = {"list": "x.bis.json", "race": "Orc", "faction": "Horde", "kind": "dps", "notes": [],
           "ours": {"score": 1000.0, "se": 0.3}, "stored": {"list": 1001.0, "simCommitsSince": 2},
           "sets": [{"source": "guide", "url": "http://g", "date": None, "variant": None, "doubts": [],
                     "scores": {"listed": scores(5, "wins"), "obtainable": scores(-4, "loses")},
                     "filled": [{"slot": "neck", "id": 2, "name": "Ours"}],
                     "replaced": [{"slot": "legs", "id": 9, "name": "Later Legs", "by": 1, "byName": "Our Legs", "why": "phase 3"}],
                     "skipped": [{"slot": "feet", "id": 999, "name": "item 999", "why": "not in our item database"}]}],
           "items": [dict(item, status="never", why="no row", swap=scores(3, "wins"), ilvl=60, sameName=[[301, 71]]),
                     dict(item, id=202, name="Cap", status="rule", why="phase 3", obtainable=False, swap=scores(9, "wins"))]}
    text = ob.markdown([{"spec": "arms", "notes": [], "lists": [lst]}, {"spec": "fury", "notes": ["we have no list"], "lists": []}], 1)
    assert "| arms | 1000.0 | 996.0 | -4.0 ± 0.2 | ours wins | [guide](http://g) | no date |" in text
    wins = text.split("### Single items that beat our pick")[1].split("###")[0]
    assert "Hat (201, head): +3.0 ± 0.2 DPS" in wins and "Cap" not in wins
    for line in ("neck (Ours)", "Later Legs (legs) by Our Legs; phase 3", "item 999 (999, feet): not in our item database", "we have no list",
                 "Hat (head): scored as 201 (item level 60), but 301 (item level 71) has the same name"):
        assert line in text
    assert "%" not in text  # gains are never in percent (user, 2026-12-31)
