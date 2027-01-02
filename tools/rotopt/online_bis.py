#!/usr/bin/env python3
"""Score full BiS sets from online guides against our own BiS lists, on the same random seeds.

An online set that beats ours, or an item our search never looked at, means our list needs a fix
(user, 2027-01-01). The online lists are in docs/online_bis/phase<N>.json, and our lists are the
ones of tools/rotopt/bis_phase0.sh (docs/bis_lists.md):

  tools/rotopt/online_bis.py run --specs mage_frost --work <folder>
  tools/rotopt/online_bis.py merge --work <folder>

`run` writes <folder>/<spec>.json for each spec, and skips a spec whose file is already there for
the same lists and sim. So several machines can each do some specs, and `merge` makes the table of
all their files: docs/online_bis/phase<N>_result.json and .md.

The input is {"sets": [{"spec", "source", "url", "date", "variant", "faction", "slots", "notes"}]},
where slots has each slot's item IDs, best first (finger and trinket: the two picks, then the
alternatives). A set with "excludedFromStats" (old, partial or for before the raids) is left out,
and counted in the report, unless --flagged asks for it. A page's own enchants aren't used.

How a set is scored
-------------------
The way the list scores its own picks, through rotopt -gear-eval-sets: the list's race, talents,
fight length and use_dur, and its request's professions, rotation and consumables. A tank or healer
set gets the tank or healer score over the report's bosses. Each slot has our enchant where it fits
the item, or else the best one of our list that does. A Sharpening Stone becomes a Weightstone on a
blunt weapon, and the other way round.

Each slot takes the page's best item that the class can wear and the unique-equip limits allow. A
slot the page leaves empty gets our pick. We score the set twice when it holds something a player
can't get under our list's rules (another phase, the other faction, a profession the build doesn't
have, the wrong weapon setup): "as listed" with it, and "obtainable" with our pick in its place.
Every item we pass over is in the report.

Each online item is also scored alone: our set with only that item swapped in. That covers the
items of each set that differ from ours, and every other listed item that our list never simmed.
A swap can win even when the whole online set loses.

Two pages with the same set are scored once, and the report names them all.

rank_gear_sets.py writes PvP rank gear as such sets (--input), to find where it beats our lists.

Every set runs on the same rolls as our picks, on --seeds blocks of seeds. What clearly loses on the
first block stops there, but for the best online set, so the time goes to the close calls. The error of a difference
is the larger of the blocks' spread and the paired error over the iterations. A win is a difference
of more than --sure errors and more than --floor points. We ask for 3 errors, not 2, because a run
over every spec makes hundreds of comparisons, and at 2 a few would win by luck.
"""
import argparse, collections, hashlib, json, math, os, re, subprocess, sys, tempfile, time
from datetime import date

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "tools/rotopt"))
sys.path.insert(0, os.path.join(ROOT, "tools/dps_report"))
import bis_sets as bs  # noqa: E402
from bis_sets import GEAR_SLOTS, PAIRS, TWO_HAND, log  # noqa: E402

MAINHAND, OFFHAND = 14, 15
SLOT_NAMES = list(dict.fromkeys(GEAR_SLOTS))
# The specs whose own sessions run this (docs/spec_sessions.md), so a run without --specs skips them.
ROUTED = ["enh", "enh_report", "priest_holy", "priest_discipline", "warrior_protection_balanced",
          "warrior_protection_max_threat", "warrior_protection_max_survival", "warrior_protection_max_dps"]
# What a score depends on besides the lists and the pool: a result is stale when one of these changed.
SIM_PATHS = ["sim", "proto", "assets/database", "tools/rotopt/*.go", "tools/rotopt/heal_scale.json", "tools/tankscore",
             "tools/healscore", "tools/encounters", "tools/healbench/req", "tools/dps_report/req", "tools/tankbench/req"]
# Items pages list that our database leaves out on purpose (coordinator of the 2027-01-01 comparison).
NOT_IN_DB = {16481: "a PvP bracer the game never released", 16482: "a PvP belt the game never released",
             10725: "the sim doesn't model its summon", 254679: "a bow with no known source"}
NOTED_IDS = {"Gnomish Battle Chicken": 10725, "Gnomish Battle...": 10725}  # the notes name it without its ID
OWN = "our own list"  # the source of --self-check's set
ITERS = {"dps": 20000, "tank": 5000, "heal": 2000}
SCREEN_ITERS = {"dps": 2000, "tank": 300, "heal": 300}


# ---- our lists ----

def list_path(key, spec, phase, faction=None):
    """The spec's list at the phase (bis_phase0.sh list_path), or its copy for the other faction."""
    path = spec.get("out") or f"ui/{spec['dir']}/bis/level60_phase0_{key}.bis.json"
    path = path.replace("level60_phase0", f"level60_phase{phase}")
    return path.replace(".bis.json", f"_{faction.lower()}.bis.json") if faction else path


def load_list(key, spec, path, args):
    """Our list as a bis_sets context, for any spec and with every slot open."""
    c = bs.Ctx()
    c.args, c.key, c.spec, c.path = args, key, spec, path
    c.bis = json.load(open(os.path.join(ROOT, path)))
    bs.load_db(c)
    c.req = json.load(open(bs.req_path_of(spec)))
    player = bs.player_of(c.req)
    c.notes = []
    if player["talentsString"] != c.bis["talents"]:
        c.notes.append("the spec's talents changed since the list was ranked; scored on the list's")
    player["talentsString"] = c.bis["talents"]
    player["race"] = "Race" + c.bis["race"]
    c.kind = spec.get("bench") or "dps"
    if c.kind == "dps" and len(c.bis["durations"]) != 1:
        sys.exit(f"{path} has more than one fight length")
    # A bench spec's bosses take the fight length's place (bench_flags).
    c.dur = c.bis["durations"][0]
    c.use_dur = 0 if spec.get("bench") else c.bis.get("use_dur", 0)
    set_entries(c)
    return c


def set_entries(c):
    """The list's picks, enchants, entries and random suffixes on c."""
    c.picks = bs.picks_of(c.bis)
    c.slot_enchant = bs.pick_enchants(c.bis, c.picks)
    c.entry = {}  # (list slot, id) -> (rank from 1, entry), the best of an item's rolls
    c.suffix = {}
    for name, entries in c.bis["slots"].items():
        for i, e in enumerate(entries):
            c.entry.setdefault((name, e["id"]), (i + 1, e))
        # The pick's own roll, or the best ranked one.
        for e in sorted(entries, key=lambda e: not e.get("bis")):
            if e.get("suffix"):
                c.suffix.setdefault(e["id"], e["suffix"])


def enchant(c, g, iid):
    """The enchant an item gets in gear slot g: ours for the slot, or the best of our list that fits."""
    e = bs.enchant_for(c, g, iid)
    if e or iid == c.picks[g]:
        return e
    lists = [GEAR_SLOTS[g]] + (["mainhand"] if g == OFFHAND else [])
    for name in lists:
        for e in c.bis.get("enchants", {}).get(name, []):
            if e.get("avail") not in ("out", "infeasible", "skipped") and bs.fits(c, e["id"], iid):
                return e["id"]
    return None


# ---- what we know of the online items (rotopt -gear-pool-why) ----

def weapon_flags(spec):
    """bis_phase0.sh weapon_flags."""
    out = ["-gear-rank-two-hand-only"] if spec["weapons"] == "two-hand" else ["-gear-weapons", spec["weapons"]]
    for field, flag in (("mhTypes", "-gear-mh-types"), ("ohTypes", "-gear-oh-types")):
        if spec.get(field):
            out += [flag, spec[field]]
    return out


def item_facts(c, ids, pool):
    """What our search's rules say of each item (whyRow in pool_why.go), by ID."""
    if not ids:
        return {}
    with tempfile.TemporaryDirectory() as tmp:
        settings, apl, out = (os.path.join(tmp, n) for n in ("settings.json", "apl.json", "why.json"))
        json.dump(c.req, open(settings, "w"))
        json.dump(bs.player_of(c.req)["rotation"], open(apl, "w"))
        cmd = [c.rotopt, "-apl", apl, "-settings", settings, "-durs", "170", "-gear-search", "-gear-pool", pool,
               "-gear-pool-phase", str(c.args.phase), "-gear-content", "tools/rotopt/phase0_content.json",
               *weapon_flags(c.spec), "-gear-pool-why", ",".join(map(str, sorted(ids))), "-gear-pool-why-out", out]
        r = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
        if r.returncode != 0:
            sys.exit(f"rotopt -gear-pool-why failed: {r.stdout[-2000:]}{r.stderr[-2000:]}")
        facts = {int(k): v for k, v in json.load(open(out)).items()}
    for iid, why in no_picks().items():
        if iid in facts:
            facts[iid]["reasons"].append({"rule": "no pick", "why": why})
    # A two-hander list's search also tries one handers, but the list never ranks them.
    if c.spec["weapons"] == "two-hand":
        for iid, f in facts.items():
            if set(f["slots"]) & {"mainhand", "offhand"} and c.items[iid].get("handType") != TWO_HAND:
                f["reasons"].append({"rule": "weapon setup", "why": "the list only ranks two-handers"})
    return facts


def name_of(c, iid):
    return c.items[iid]["name"] if iid in c.items else f"item {iid}"


def same_name(c, iid):
    """The other items of our database with this item's name but another item level, as [[id, item level]]:
    a crafted and a raid tier piece can share a name, and a page's item may be matched to the wrong one."""
    if not hasattr(c, "by_name"):
        c.by_name = collections.defaultdict(list)
        for i, item in c.items.items():
            c.by_name[item["name"]].append(i)
    item = c.items.get(iid)
    if not item:
        return []
    ilvl = item.get("ilvl", 0)
    return [[i, c.items[i].get("ilvl", 0)] for i in sorted(c.by_name[item["name"]]) if c.items[i].get("ilvl", 0) != ilvl]


def raid_twin(c, iid):
    """The raid version of a crafted tier piece: same name and set, a higher item level, not crafted. 0 without one."""
    def crafted(i):
        return any("crafted" in s for s in i.get("sources", []))
    item = c.items.get(iid, {})
    if not item.get("setId") or not crafted(item):
        return 0
    return max((i for i, v in same_name(c, iid) if v > item.get("ilvl", 0) and c.items[i].get("setId") == item["setId"]
                and not crafted(c.items[i])), key=lambda i: c.items[i].get("ilvl", 0), default=0)


def versions_of(c, slots):
    """A page's lists as [(version, slots)]: as linked, and with each crafted tier piece as its raid version,
    since a page may link the one and mean the other."""
    raid = {n: list(dict.fromkeys(raid_twin(c, i) or i for i in l or [])) for n, l in slots.items()}
    linked = {n: list(l or []) for n, l in slots.items()}
    return [("as linked", linked)] + ([("with the raid versions", raid)] if raid != linked else [])


def no_picks(path=os.path.join(ROOT, "tools/rotopt/phase0_content.json")):
    """The items a list only swaps in, never picks, with the reason ("noPick" in the hand check, swap_only in bis_phase0.sh)."""
    return {int(k): v["noPick"] for k, v in json.load(open(path)).items() if v.get("noPick")}


def class_cant(f):
    """Whether the class can't wear the item in any slot."""
    return f["inDB"] and (not f["slots"] or any(r["rule"] == "class" for r in f["reasons"]))


def cant_wear(f, name):
    """Why the character can't wear the item in the list slot at all, or ""."""
    if not f["inDB"]:
        return "not in our item database, so the sim can't wear it"
    for r in f["reasons"]:
        if r["rule"] == "class":
            return r["why"]
    if not f["slots"]:
        return "the class can't wear it"
    if not any(s.rstrip("12") == name for s in f["slots"]):
        return "goes in " + " or ".join(dict.fromkeys(s.rstrip("12") for s in f["slots"])) + ", not here"
    return ""


def cant_get(f):
    """Why a player can't have the item under our list's rules, or ""."""
    return "; ".join(r["why"] for r in f["reasons"] if r["rule"] != "class")


def explain(c, iid, name, f, shortlist):
    """Whether our list ranked the item, and if not why: (status, text). The statuses: pick, ranked,
    simmed (the full sims had it, but it isn't on the list), cut (in the pool, never simmed), rule
    (a rule leaves it out) and never (never in the pool)."""
    got = c.entry.get((name, iid))
    if got:
        rank, e = got
        if e.get("bis"):
            return "pick", "our pick"
        return "ranked", f"#{rank} on our list, loses {e.get('loss', 0):.1f}"
    if not f["inDB"]:
        return "never", "not in our item database"
    never = [r["why"] for r in f["reasons"] if r["rule"] == "never pooled"]
    if never:
        return "never", "no row in the item pool: " + "; ".join(never)
    if f["reasons"]:
        return "rule", "; ".join(r["why"] for r in f["reasons"])
    if cant_wear(f, name):
        return "rule", cant_wear(f, name)
    if not any(s.rstrip("12") == name for s in f["poolSlots"]):
        types = c.spec.get({"mainhand": "mhTypes", "offhand": "ohTypes"}.get(name))
        return "cut", f"our search only tries {types or c.spec['weapons']} weapons as the {name}, so it was never simmed there"
    if shortlist is None:
        return "cut", "in the pool, but not on the list (no shortlist file to say how far it got)"
    if iid in shortlist.get(name, ()):
        return "simmed", f"simmed, but under the list's best {len(c.bis['slots'].get(name, []))} or no better than an empty slot"
    return "cut", "in the pool, but its score kept it off the shortlist, so it was never simmed"


def read_shortlist(path):
    """The items of each slot that reached the full sims (shortlist.go), None without the file."""
    path = os.path.join(ROOT, path.replace(".bis.json", ".shortlist.json"))
    if not os.path.exists(path):
        return None
    return {name: {r["id"] for r in rows} for name, rows in json.load(open(path))["slots"].items()}


# ---- an online page's lists as full sets ----

def two_hander(c, iid):
    return bool(iid) and c.items[iid].get("handType") == TWO_HAND


def clash(c, facts, gear, g, iid):
    """Why the item can't go in gear slot g next to the rest of gear, or ""."""
    if g in PAIRS and gear[PAIRS[g]] == iid:
        return "already in the other slot"
    if g in (MAINHAND, OFFHAND):
        other = gear[MAINHAND + OFFHAND - g]
        if other == iid and facts.get(iid, {}).get("once"):
            return "a character can only hold one"
        if g == OFFHAND and two_hander(c, other):
            return "no off hand next to a two-hander"
        if g == MAINHAND and other and two_hander(c, iid):
            return "a two-hander leaves no room for the off hand"
    new = list(gear)
    new[g] = iid
    if not bs.unique_ok(c, new):
        return "one more than its unique-equip limit allows"
    return ""


def fill(c, facts, gear, g):
    """Our pick for gear slot g, or the best of our list that can go next to the rest of gear (0: none)."""
    name = GEAR_SLOTS[g]
    ours = [c.picks[g]] + ([c.picks[PAIRS[g]]] if g in PAIRS else [])
    ours += [e["id"] for e in c.bis["slots"].get(name, [])
             if not e.get("zero") and not any(r["rule"] == "no pick" for r in facts.get(e["id"], {}).get("reasons", ()))
             and e.get("avail") not in ("out", "infeasible", "skipped")]
    return next((i for i in ours if i and not clash(c, facts, gear, g, i)), 0)


def fill_empty(c, facts, gear):
    """Our items in the empty slots of gear. Returns (the full set, [(gear slot, item)] filled,
    [(gear slot, item)] taken off because our two-hander fills both hands)."""
    gear, filled, off = list(gear), [], []
    if not gear[MAINHAND] and gear[OFFHAND] and two_hander(c, c.picks[MAINHAND]):
        off.append((OFFHAND, gear[OFFHAND]))
        gear[OFFHAND] = 0
    for g in range(len(GEAR_SLOTS)):
        if gear[g] or g == OFFHAND and two_hander(c, gear[MAINHAND]):
            continue
        gear[g] = fill(c, facts, gear, g)
        if gear[g]:
            filled.append((g, gear[g]))
    return gear, filled, off


def build_set(c, facts, slots):
    """An online page's lists as a set: the "listed" gear, the "obtainable" one (the same when a
    player can get all of it), and what we passed over, filled and replaced. A slot whose listed item
    the class can't wear takes our pick (the coordinator's rule, 2027-01-01)."""
    gear, skipped, bad = [0] * len(GEAR_SLOTS), [], []
    for name in SLOT_NAMES:
        places = [g for g, n in enumerate(GEAR_SLOTS) if n == name]
        for iid in slots.get(name) or []:
            if not places:
                break
            if class_cant(facts[iid]):
                bad.append((places.pop(0), iid))
                continue
            why = cant_wear(facts[iid], name) or clash(c, facts, gear, places[0], iid)
            if why:
                skipped.append({"slot": name, "id": iid, "name": name_of(c, iid), "why": why})
            else:
                gear[places.pop(0)] = iid
    page = list(gear)
    listed, filled, off = fill_empty(c, facts, page)
    fair = [0 if iid and cant_get(facts[iid]) else iid for iid in page]
    gone = [(g, page[g]) for g in range(len(page)) if page[g] and not fair[g]]
    # Without one of the page's weapons the other may have nothing to go with.
    fair, _, off_fair = fill_empty(c, facts, fair)

    def rows(pairs, **more):
        return [{"slot": GEAR_SLOTS[g], "id": i, "name": name_of(c, i), **{k: v(g, i) for k, v in more.items()}} for g, i in pairs]

    by = {"by": lambda g, i: fair[g], "byName": lambda g, i: name_of(c, fair[g]) if fair[g] else "nothing"}
    skipped += rows(off, why=lambda g, i: "the page has no main hand for it, and our pick is a two-hander")
    replaced = rows(gone, why=lambda g, i: cant_get(facts[i]), **by)
    replaced += rows([x for x in off_fair if x not in off], why=lambda g, i: "its main hand isn't obtainable, and our pick is a two-hander", **by)
    unwearable = rows(bad, why=lambda g, i: cant_wear(facts[i], GEAR_SLOTS[g]), by=lambda g, i: listed[g],
                      byName=lambda g, i: name_of(c, listed[g]) if listed[g] else "nothing")
    filled = [x for x in filled if x[0] not in dict(bad)]
    return {"listed": tuple(listed), "obtainable": tuple(fair), "skipped": skipped, "filled": rows(filled), "replaced": replaced,
            "unwearable": unwearable}


def swap_in(c, facts, iid, name, partner=0):
    """Our set with only the item in it: a list of sets (two for a ring or trinket), and a note.
    Next to our two-hander a one hander needs an off hand: partner, or the best of our list."""
    picks = tuple(c.picks)
    if name == "mainhand" or name == "offhand":
        gear = list(picks)
        if name == "offhand":
            if two_hander(c, gear[MAINHAND]):
                return [], "our pick is a two-hander, so it only counts with the page's main hand"
            g = OFFHAND
        else:
            g = MAINHAND
            if two_hander(c, iid):
                gear[OFFHAND] = 0
        why = clash(c, facts, gear, g, iid)
        if why:
            return [], why
        gear[g] = iid
        if g == MAINHAND and not two_hander(c, iid) and two_hander(c, picks[MAINHAND]):
            gear[OFFHAND] = partner if partner and not clash(c, facts, gear, OFFHAND, partner) else fill(c, facts, gear, OFFHAND)
            if gear[OFFHAND]:
                return [tuple(gear)], "with " + name_of(c, gear[OFFHAND]) + " in the off hand"
        return [tuple(gear)], ""
    out = bs.swaps(c, picks, iid, name)
    return out, "" if out else "our set is at its unique-equip limit without it"


# ---- scoring ----

def bench_flags(c, folder):
    """The scoring flags of a tank or healer spec (bis_phase0.sh bench_flags)."""
    if c.kind == "dps":
        return []
    import tankheal  # the report's bosses
    bosses = ",".join(f"tools/encounters/{b}.json" for b in tankheal.BOSSES)
    if c.kind == "tank":
        return ["-tank", c.spec["tankPreset"], "-tank-encounter", bosses]
    out = ["-heal-roles", c.spec["healRoles"], "-heal-encounter", bosses]
    if c.spec.get("raidReqFile"):
        raid = json.load(open(os.path.join(ROOT, c.spec["raidReqFile"])))
        bs.player_of(raid)["race"] = "Race" + c.bis["race"]
        path = os.path.join(folder, c.key + ".raid.json")
        json.dump(raid, open(path, "w"))
        out += ["-heal-raid-settings", path]
    return out


def entry(c, name, gear, full=False):
    """A set for bis_sets.eval_entries. A full set measures its use values on itself, as our list
    does for its picks, and a swap takes ours where it has the same uses, as the list's ranking does."""
    return {"name": name, "items": bs.item_specs(c, gear, enchant), "freshUses": full,
            "fitStones": (gear[MAINHAND], gear[OFFHAND]) != (c.picks[MAINHAND], c.picks[OFFHAND])}


def git(*args):
    return subprocess.run(["git", *args], cwd=ROOT, capture_output=True, text=True).stdout.strip()


def sim_key():
    """What the scores depend on: the files of SIM_PATHS, with the uncommitted changes to them."""
    return digest(git("ls-files", "-s", "--", *SIM_PATHS), git("diff", "HEAD", "--", *SIM_PATHS))


def digest(*values):
    return hashlib.sha256(json.dumps(values, sort_keys=True).encode()).hexdigest()[:16]


def still_open(c, block, online):
    """What goes on after the first seed block: our picks (0), what doesn't clearly lose there, and
    the best of the online sets (their entries in online)."""
    a = c.args
    keep = {i for i in block if i == 0 or compare([block], i, a.sure, a.floor)["verdict"] != "loses"}
    return sorted(keep | {max(online, key=lambda i: block[i]["dps"])} if online else keep)


def run_blocks(c, entries, online, folder):
    """The entries' scores on each seed block, as {entry: score}. What clearly loses on the first
    block is done. Finished blocks are kept on disk, so a stopped run goes on."""
    a = c.args
    path = os.path.join(folder, c.key + ".runs.json")
    runs = json.load(open(path)) if os.path.exists(path) else {}
    iters = a.iters or ITERS[c.kind]
    flags = bench_flags(c, folder)
    blocks, seconds, at = [], 0, list(range(len(entries)))
    for b in range(a.seeds):
        seed = 1 + b * a.seed_gap
        extra = flags + ["-gear-eval-paired"]
        if c.kind == "heal" and b:
            extra += ["-heal-seed", str(seed)]  # block 0 keeps the list's own seed
        part = [entries[i] for i in at]
        k = digest(c.sim, c.req, part, iters, a.use_iters, c.dur, c.use_dur, seed, extra)
        if k not in runs:
            t0 = time.time()
            rows = bs.eval_entries(c, part, iters, seed, True, extra)
            runs[k] = {"rows": rows, "seconds": round(time.time() - t0, 1)}
            write(path, runs)
            log(f"{c.key}: seed {seed}, {len(part)} sets in {runs[k]['seconds']:.0f}s")
        blocks.append(dict(zip(at, runs[k]["rows"])))
        seconds += runs[k]["seconds"]
        if b == 0:
            at = still_open(c, blocks[0], online)
    return blocks, seconds, iters


def compare(blocks, i, sure, floor):
    """Entry i's score and its difference to our picks (entry 0) over the seed blocks it ran on."""
    blocks = [b for b in blocks if i in b]
    diff, spread = bs.mean_se([b[i]["dps"] - b[0]["dps"] for b in blocks])
    paired = math.sqrt(sum(b[i].get("diff_se", 0) ** 2 for b in blocks)) / len(blocks)
    se = max(spread, paired)
    clear = max(sure * se, floor)
    out = {"score": round(bs.mean_se([b[i]["dps"] for b in blocks])[0], 2), "blocks": len(blocks), "diff": round(diff, 2), "se": round(se, 2),
           "verdict": "wins" if diff > clear else "loses" if diff < -clear else "tie"}
    if blocks[0][i].get("stones"):
        out["stones"] = blocks[0][i]["stones"]
    return out


def pick_suffixes(c, ids, facts):
    """Each random suffix item our list has no roll for gets the roll that scores best on our set."""
    out = {}
    for iid in ids:
        rolls = facts[iid].get("suffixes")
        name = next((s.rstrip("12") for s in facts[iid]["slots"]), None)
        if not rolls or iid in c.suffix or not name:
            continue
        entries, gears = [entry(c, "picks", c.picks)], []
        for roll in rolls:
            c.suffix[iid] = roll
            for gear in swap_in(c, facts, iid, name)[0][:1]:
                entries.append(entry(c, str(roll), gear))
                gears.append(roll)
        c.suffix[iid] = rolls[0]
        if gears:
            scores = bs.eval_entries(c, entries, SCREEN_ITERS[c.kind], 1, True, bench_flags(c, c.folder))[1:]
            c.suffix[iid] = max(zip(gears, scores), key=lambda x: x[1]["dps"])[0]
        out[iid] = c.suffix[iid]
        log(f"{c.key}: {name_of(c, iid)} has no suffix on the page, scored with the best of {len(rolls)} rolls ({c.suffix[iid]})")
    return out


def stored_score(c, ours, iters):
    """Our score next to the list's own."""
    sim = c.bis.get("sim", "").rstrip("+")
    commits = git("rev-list", "--count", f"{sim}..HEAD", "--", "sim") if sim else ""
    return {"list": c.bis["dps"], "ours": ours["score"], "se": ours["se"], "diff": round(ours["score"] - c.bis["dps"], 2),
            "listSim": c.bis.get("sim"), "simCommitsSince": int(commits) if commits.isdigit() else None}


def unmatched(notes):
    """The items a page lists that its "slots" lack, from the input's "unmatched: <slot>: <name> (id N)
    [why]; ..." note. An item the input "added last" is in the slots. A note may be cut off ("...")."""
    out = []
    for part in (notes or "").split(" | "):
        if not part.startswith("unmatched: "):
            continue
        for text in re.split(r"; (?=[a-z]+: |[^;]*\.\.\.$)", part[len("unmatched: "):]):
            m = re.match(r"([a-z]+): (.*?)(?: \(id (\d+)\))?(?: \[(.*?)\]?)?$", text)
            if not m or m[1] not in SLOT_NAMES:
                out.append({"slot": "unknown slot", "id": None, "name": text, "why": "the input's note is cut off here"})
                continue
            slot, name, iid, why = m.groups()
            if (why or "").startswith("added last"):
                continue
            iid = int(iid) if iid else NOTED_IDS.get(name)
            if iid in NOT_IN_DB:
                why = f"unavailable, not in our database: {NOT_IN_DB[iid]}"
            elif (why or "").startswith("no"):
                why = "not in our database"
            out.append({"slot": slot, "id": iid, "name": name or f"item {iid}", "why": why or "the input's note is cut off here"})
    return out


def merge_copies(results, clusters):
    """The results with the sites of a cluster (the input's marks of who copies whom) as one: the best of
    them, with the others under "copies"."""
    out, heads = [], {}
    for r in sorted(results, key=lambda r: -r["scores"]["obtainable"]["diff"]):
        at = next((n for n, l in enumerate(clusters) if r["source"] in l), None)
        if at is not None and at in heads:
            heads[at]["copies"].append(r)
            continue
        r["copies"] = []
        out.append(r)
        if at is not None:
            heads[at] = r
    return out


def score_list(c, sets, pool, folder, clusters=()):
    """Everything about the online sets of one of our lists."""
    a = c.args
    c.folder = folder
    ids = {i for s in sets for l in s["slots"].values() for i in l or []} | {i for i in c.picks if i}
    ids |= {raid_twin(c, i) for i in ids} - {0}
    facts = item_facts(c, ids | {e["id"] for es in c.bis["slots"].values() for e in es}, pool)
    shortlist = read_shortlist(c.path)
    suffixes = pick_suffixes(c, sorted(ids), facts)
    picks = tuple(c.picks)
    entries, results = [entry(c, "picks", picks, True)], []
    swaps = {}  # (slot, id) -> {"entries": [index], "note"}

    def add_swap(iid, name, partner=0):
        if (name, iid) in swaps or iid in [picks[g] for g, n in enumerate(GEAR_SLOTS) if n == name]:
            return
        gears, note = swap_in(c, facts, iid, name, partner)
        at = []
        for gear in gears:
            at.append(len(entries))
            entries.append(entry(c, f"{name} {iid}", gear))
        swaps[(name, iid)] = {"at": at, "note": note}

    items, distinct = {}, {}  # distinct: a set's gear -> its result
    for s in sets:
        r = {k: s.get(k) for k in ("source", "url", "date", "variant", "faction", "notes")}
        every = [("as linked", s["slots"])] if s["source"] == OWN else versions_of(c, s["slots"])
        built = [(v, slots, build_set(c, facts, slots)) for v, slots in every]
        # A crafted piece that no slot takes changes nothing.
        built = [b for n, b in enumerate(built) if not n or b[2]["listed"] != built[0][2]["listed"]]
        r["versions"] = []
        for v, slots, b in built:
            r["versions"].append({"version": v, **{k: b[k] for k in ("filled", "replaced", "unwearable")},
                                  "skipped": b["skipped"] + unmatched(s.get("notes")),
                                  "gear": {k: gear_rows(c, b[k]) for k in ("listed", "obtainable")},
                                  "at": {k: b[k] for k in ("listed", "obtainable")}})
        same = None if s["source"] == OWN else tuple(bs.key(v["at"][k]) for v in r["versions"] for k in ("listed", "obtainable"))
        if same in distinct:
            distinct[same]["also"].append(r)
        else:
            r["also"] = []
            distinct[same] = r
            results.append(r)
        for v, slots, b in built:
            page = {(n, i) for n, l in slots.items() for i in l or []}
            for g, iid in enumerate(b["listed"]):
                if iid and (GEAR_SLOTS[g], iid) in page:
                    add_swap(iid, GEAR_SLOTS[g], b["listed"][OFFHAND] if g == MAINHAND else 0)
            for name, l in slots.items():
                for n, iid in enumerate(l or []):
                    if v != "as linked" and iid in (s["slots"].get(name) or []):
                        continue  # the page links it itself
                    if (name, iid) not in items:
                        status, text = explain(c, iid, name, facts[iid], shortlist)
                        items[(name, iid)] = {"slot": name, "id": iid, "name": name_of(c, iid), "status": status, "why": text,
                                              "obtainable": not cant_get(facts[iid]) and facts[iid]["inDB"], "on": []}
                        others = same_name(c, iid)
                        if others:
                            items[(name, iid)].update(ilvl=c.items[iid].get("ilvl", 0), sameName=others)
                        for k in ("effect", "hidden"):
                            if facts[iid].get(k):
                                items[(name, iid)][k] = facts[iid][k]
                    where = s.get("variant") if v == "as linked" else " ".join(filter(None, (s.get("variant"), "raid version")))
                    items[(name, iid)]["on"].append([s.get("source"), where, n + 1])
                    if items[(name, iid)]["status"] in ("never", "cut") and not cant_wear(facts[iid], name):
                        add_swap(iid, name)
    shared = [i for i in items.values() if i.get("sameName")]
    if shared:
        log(f"{c.key}: {len(shared)} online items share their name with an item of another item level, the report names both IDs")
    # The full sets come after the swaps, which take our use values.
    full = {}  # a full set's gear -> its entry
    for r in results:
        for v in r["versions"]:
            v["index"] = {}
            for k, gear in v.pop("at").items():
                if bs.key(gear) not in full:
                    full[bs.key(gear)] = len(entries)
                    entries.append(entry(c, f"set {len(entries)} {k}", gear, True))
                v["index"][k] = full[bs.key(gear)]
    online = [v["index"]["obtainable"] for r in results if r["source"] != OWN for v in r["versions"]]
    blocks, seconds, iters = run_blocks(c, entries, online, folder)
    ours = compare(blocks, 0, a.sure, a.floor)
    ours["se"] = round(math.sqrt(sum(b[0]["se"] ** 2 for b in blocks)) / len(blocks), 2)
    for r in results:
        versions = r.pop("versions")
        for v in versions:
            v["scores"] = {k: compare(blocks, i, a.sure, a.floor) for k, i in v.pop("index").items()}
        # The page is judged by its better version, and a page with the same sets by the same one.
        best = max(range(len(versions)), key=lambda n: versions[n]["scores"]["obtainable"]["diff"])
        r.update(versions[best], other=[{k: v[k] for k in ("version", "scores")} for n, v in enumerate(versions) if n != best])
        for p in r["also"]:
            mine = p.pop("versions")[best]
            p.update({k: mine[k] for k in ("version", "skipped", "filled", "replaced", "unwearable")})
        # The items the sim may sell short, so a loss is no proof.
        r["doubts"] = [f"{e['name']} ({e['slot']}): {doubt(facts[e['id']])}" for e in r["gear"]["listed"] if doubt(facts[e["id"]])]
    for key, item in items.items():
        sw = swaps.get(key)
        if sw and sw["at"]:
            item["swap"] = max((compare(blocks, i, a.sure, a.floor) for i in sw["at"]), key=lambda x: x["diff"])
        if sw and sw["note"]:
            item["swapNote"] = sw["note"]
        if key[1] in suffixes:
            item["suffix"] = suffixes[key[1]]
    return {"list": c.path, "race": c.bis["race"], "faction": c.bis.get("faction"), "kind": c.kind, "durations": c.bis["durations"],
            "use_dur": c.use_dur, "notes": c.notes, "ours": ours, "stored": stored_score(c, ours, iters),
            "iters": iters, "seeds": a.seeds, "entries": len(entries), "seconds": round(seconds, 1),
            "sets": merge_copies(results, clusters), "items": list(items.values())}


def doubt(f):
    """What the sim may miss of an item, or ""."""
    out = []
    if f.get("effect", "").startswith("not modelled"):
        out.append("the sim doesn't model its " + f["effect"].split(": ")[1])
    if f.get("hidden"):
        out.append("Forever hides its real stats")
    return ", ".join(out)


def gear_rows(c, gear):
    return [{"slot": GEAR_SLOTS[g], "id": i, "name": name_of(c, i), **({"suffix": c.suffix[i]} if i in c.suffix else {}),
             **({"enchant": e} if (e := enchant(c, g, i)) else {})} for g, i in enumerate(gear) if i]


def lists_for(key, spec, sets, phase):
    """Which of our lists the spec's online sets are scored against: [(path, sets)], and what's missing."""
    path = list_path(key, spec, phase)
    if not os.path.exists(os.path.join(ROOT, path)):
        return [], [f"we have no Phase {phase} list ({path})"]
    out, notes = [(path, sets)], []
    faction = json.load(open(os.path.join(ROOT, path))).get("faction")
    for other in sorted({s["faction"] for s in sets if s.get("faction") and s["faction"] != faction}):
        copy = list_path(key, spec, phase, other)
        if os.path.exists(os.path.join(ROOT, copy)):
            out.append((copy, [s for s in sets if s.get("faction") == other]))
        else:
            notes.append(f"we have no {other} copy of this list, so {other} sets are scored on the {faction} one")
    return out, notes


def run_spec(key, spec, sets, args, folder, rotopt, pool, sim, clusters=()):
    out = os.path.join(folder, key + ".json")
    flagged = 0 if args.flagged else sum(bool(s.get("excludedFromStats")) for s in sets)
    sets = [s for s in sets if args.flagged or not s.get("excludedFromStats")]
    lists, notes = lists_for(key, spec, sets, args.phase)
    if flagged:
        notes.append(f"{flagged} old, partial or pre-raid sets were left out")
    inputs = digest(sim, sets, [open(os.path.join(ROOT, p)).read() for p, _ in lists], pool and open(pool).read(), args.iters, args.seeds, args.seed_gap,
                    args.use_iters, args.sure, args.floor, args.self_check, clusters)
    if os.path.exists(out) and not args.force and json.load(open(out)).get("inputs") == inputs:
        log(f"{key}: done already ({out})")
        return
    doc = {"spec": key, "phase": args.phase, "made": date.today().isoformat(), "commit": bs.sim_commit(), "sim": sim,
           "inputs": inputs, "sure": args.sure, "floor": args.floor, "notes": notes, "flaggedOut": flagged, "lists": []}
    if not sets:
        notes.append("no online set to compare with")
        lists = []
    for path, listed in lists:
        c = load_list(key, spec, path, args)
        c.rotopt, c.sim = rotopt, sim
        if args.self_check:
            listed = listed + [own_set(c)]
        doc["lists"].append(score_list(c, listed, pool, folder, clusters))
    write(out, doc)
    log(f"{key}: wrote {out}")


def own_set(c):
    """Our own picks as if a page listed them (--self-check): every difference must be exactly 0."""
    slots = {}
    for g, name in enumerate(GEAR_SLOTS):
        slots.setdefault(name, []).extend([c.picks[g]] if c.picks[g] else [])
    return {"spec": c.key, "source": OWN, "variant": "self check", "faction": c.bis.get("faction"), "slots": slots}


def write(path, doc):
    with open(path + ".tmp", "w") as f:
        json.dump(doc, f, indent=1)
        f.write("\n")
    os.replace(path + ".tmp", path)


# ---- the table ----

def best_set(l):
    """The online set with the best obtainable score, None without one."""
    return max((s for s in l["sets"] if s["source"] != OWN), key=lambda s: s["scores"]["obtainable"]["diff"], default=None)


def title(doc, l):
    return doc["spec"] if l is doc["lists"][0] else f"{doc['spec']} ({l['faction']} copy)"


def pm(x):
    return f"{x['diff']:+.1f} ± {x['se']:.1f}"


def pages(l):
    """Every online page of a list's results, with the ones that share a set."""
    return [p for s in l["sets"] for r in [s, *s.get("copies", [])] for p in [r, *r.get("also", [])]]


def sources(s):
    """The pages with this set, and the sites with a near copy of it."""
    out = ", ".join(source(p) for p in [s, *s.get("also", [])])
    near = [source(p) for r in s.get("copies", []) for p in [r, *r.get("also", [])]]
    return out + (f"; near copies: {', '.join(near)}" if near else "")


def dates(s):
    return ", ".join(dict.fromkeys(p.get("date") or "no date" for p in [s, *s.get("also", [])]))


def source(s):
    return " ".join(str(x) for x in (f"[{s['source']}]({s['url']})" if s.get("url") else s["source"], s.get("variant") and f"({s['variant']})") if x)


def markdown(docs, phase):
    out = [f"# Phase {phase}: online BiS lists against ours", "",
           "Made by `tools/rotopt/online_bis.py`. Every set is simmed on our list's own fight, race, talents and consumables,",
           "with our enchants, on the same random rolls as our set. Scores are DPS, and tank or healer points for the tanks and",
           "healers. The difference is online minus ours, so plus means the online set is better. We only say that a set wins or",
           "loses when the gap is clear of the noise. The rest is a tie.", "",
           "The best online set is the one that scores best with items a player can get in this phase. Where a page lists an item",
           "nobody can get yet, our pick takes its place.", "",
           "| Spec | Ours | Best online | Difference | Result | Source | Date |", "|---|---:|---:|---:|---|---|---|"]
    for doc in docs:
        if not doc["lists"]:
            out.append(f"| {doc['spec']} | | | | {'; '.join(doc['notes'])} | | |")
        for l in doc["lists"]:
            s = best_set(l)
            if s is None:
                out.append(f"| {title(doc, l)} | {l['ours']['score']:.1f} | | | {'; '.join(doc['notes']) or 'no online set'} | | |")
                continue
            x = s["scores"]["obtainable"]
            result = {"wins": "**online wins**", "loses": "ours wins", "tie": "tie"}[x["verdict"]]
            out.append(f"| {title(doc, l)} | {l['ours']['score']:.1f} | {x['score']:.1f} | {pm(x)} | {result} | {sources(s)} | {dates(s)} |")
    for doc in docs:
        for l in doc["lists"]:
            out += ["", f"## {title(doc, l)}", ""] + spec_lines(doc, l)
    return "\n".join(out) + "\n"


def spec_lines(doc, l):
    """One list's part of the report."""
    out = []
    unit = "DPS" if l["kind"] == "dps" else "points"
    st = l["stored"]
    line = f"Our list: `{l['list']}` ({l['race']}), {l['ours']['score']:.1f} ± {l['ours']['se']:.1f} {unit} here, {st['list']:.1f} in the file"
    if st["simCommitsSince"]:
        line += f" ({st['simCommitsSince']} sim commits ago)"
    out += [line + ".", ""]
    for n in doc["notes"] + l["notes"]:
        out += [f"Note: {n}.", ""]
    online = [s for s in l["sets"] if s["source"] != OWN]
    total = len([p for p in pages(l) if p["source"] != OWN])
    if total > len(online):
        out += [f"{total} online sets, {len(online)} of them different: a set that several pages share and sites that copy each other count once.", ""]
    out += ["| Online set | Date | As listed | With items you can get |", "|---|---|---:|---:|"]
    for s in l["sets"]:
        a, b = s["scores"]["listed"], s["scores"]["obtainable"]
        out.append(f"| {sources(s)} | {dates(s)} | {pm(a)} {a['verdict']} | {pm(b)} {b['verdict']} |")
    both = [(r, o) for s in l["sets"] for r in [s, *s.get("copies", [])] for o in r.get("other", [])]
    items = l["items"]

    def swap(i):
        if not i.get("swap"):
            return f"not scored alone ({i['swapNote']})" if i.get("swapNote") else "not scored"
        return f"{pm(i['swap'])} {unit} on our set" + (f" ({i['swapNote']})" if i.get("swapNote") else "")

    def section(head, rows, text):
        if rows:
            out.extend(["", f"### {head}", ""] + [f"- {text(r)}" for r in rows])

    def label(i):
        return f"{i['name']} ({i['id']}, {i['slot']})"

    def extra(i):
        return f". Careful: {doubt(i)}" if doubt(i) else ""

    wins = sorted((i for i in items if i.get("swap", {}).get("verdict") == "wins"), key=lambda i: -i["swap"]["diff"])
    section("Single items that beat our pick", [i for i in wins if i["obtainable"]], lambda i: f"{label(i)}: {swap(i)}; {i['why']}{extra(i)}")
    section("Better, but not obtainable under our rules", [i for i in wins if not i["obtainable"]], lambda i: f"{label(i)}: {swap(i)}; {i['why']}{extra(i)}")
    section("Never in our pool", [i for i in items if i["status"] == "never"], lambda i: f"{label(i)}: {i['why']}; {swap(i)}{extra(i)}")
    section("In our pool, but never simmed", [i for i in items if i["status"] == "cut"], lambda i: f"{label(i)}: {swap(i)}{extra(i)}" + (f"; {i['why']}" if i["why"].startswith("our search") else ""))
    section("Left out by a rule", [i for i in items if i["status"] == "rule"],
            lambda i: f"{label(i)}: {i['why']}" + (f"; {swap(i)}" if i.get("swap") else "") + extra(i))
    section("Scored twice, as linked and with the raid versions of its crafted tier pieces", both,
            lambda x: f"{', '.join(source(p) for p in [x[0], *x[0].get('also', [])])}: better {x[0]['version']} "
                      f"({pm(x[0]['scores']['obtainable'])} {unit}), {x[1]['version']} {pm(x[1]['scores']['obtainable'])}")
    section("Filled with our item, because the class can't wear the listed one", [(s, r) for s in pages(l) for r in s.get("unwearable", [])],
            lambda x: f"{source(x[0])}: {x[1]['name']} ({x[1]['id']}, {x[1]['slot']}) by {x[1]['byName']}; {x[1]['why']}")
    by = collections.defaultdict(list)
    for s, r in ((s, r) for s in pages(l) for r in s["filled"]):
        by[source(s)].append(f"{r['slot']} ({r['name']})")
    section("Slots the page left empty, filled with our item", list(by.items()), lambda kv: f"{kv[0]}: {', '.join(kv[1])}")
    section("Replaced by our item, because a player can't get it", [(s, r) for s in pages(l) for r in s["replaced"]],
            lambda x: f"{source(x[0])}: {x[1]['name']} ({x[1]['slot']}) by {x[1]['byName']}; {x[1]['why']}")
    section("Listed items we passed over", [(s, r) for s in pages(l) for r in s["skipped"]],
            lambda x: f"{source(x[0])}: {x[1]['name']} ({', '.join(str(v) for v in (x[1]['id'], x[1]['slot']) if v)}): {x[1]['why']}")
    section("Names that belong to more than one item, so check the page means this one", [i for i in items if i.get("sameName")],
            lambda i: f"{i['name']} ({i['slot']}): scored as {i['id']} (item level {i['ilvl']}), but "
                      + ", ".join(f"{n} (item level {v})" for n, v in i["sameName"]) + " has the same name; on "
                      + ", ".join(sorted({f"{a} ({b})" if b else str(a) for a, b, _ in i["on"] if a != OWN}) or ["our own list"]))
    section("Online sets with items the sim may sell short", [s for s in l["sets"] if s["doubts"]],
            lambda s: f"{sources(s)}: {'; '.join(s['doubts'])}")
    return out


def merge(args, folders):
    docs = {}
    order = list(bs.specs_table())
    for folder in folders:
        for f in sorted(os.listdir(folder)):
            if f.endswith(".json") and f[:-5] in order:
                doc = json.load(open(os.path.join(folder, f)))
                if doc.get("phase") == args.phase:
                    docs[doc["spec"]] = doc
    docs = [docs[k] for k in order if k in docs]
    if not docs:
        sys.exit(f"no results of phase {args.phase} in {', '.join(folders)}")
    sims = {d["sim"] for d in docs}
    if len(sims) > 1:
        log("the results come from different sims: " + ", ".join(f"{d['spec']} {d['commit']}" for d in docs))
    wanted = {s["spec"] for s in json.load(open(args.input))["sets"]} if os.path.exists(args.input) else set()
    missing = sorted(wanted - {d["spec"] for d in docs})
    if missing:
        log("no result yet for " + ", ".join(missing))
    base = args.out or os.path.join(ROOT, f"docs/online_bis/phase{args.phase}_result")
    os.makedirs(os.path.dirname(os.path.abspath(base)), exist_ok=True)
    write(base + ".json", {"phase": args.phase, "made": date.today().isoformat(), "missing": missing, "specs": docs})
    with open(base + ".md", "w") as f:
        f.write(markdown(docs, args.phase))
    log(f"wrote {base}.json and {base}.md: {len(docs)} specs")


def check_input(sets, specs):
    """The input's mistakes, so a typo in a spec or slot name never drops a set or a slot silently."""
    bad = []
    for n, s in enumerate(sets):
        who = f"set {n + 1} ({s.get('source')})"
        if s.get("spec") not in specs:
            bad.append(f"{who}: spec {s.get('spec')!r} isn't in tools/rotopt/phase0_specs.json")
        bad += [f"{who}: unknown slot {k!r}" for k in s.get("slots", {}) if k not in SLOT_NAMES]
        bad += [f"{who}: {k} has {i!r}, not an item ID" for k, l in s.get("slots", {}).items() for i in l or [] if type(i) is not int]
        if s.get("faction") not in (None, "Alliance", "Horde"):
            bad.append(f"{who}: faction {s['faction']!r} isn't Alliance, Horde or null")
    return bad


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("command", choices=["run", "merge"])
    p.add_argument("--phase", type=int, default=1)
    p.add_argument("--input", help="the online lists (docs/online_bis/phase<N>.json by default)")
    p.add_argument("--work", action="append", help="the folder of the result files (tmp/online_bis by default). merge takes several")
    p.add_argument("--specs", help="comma separated; every spec of the input but the routed ones by default")
    p.add_argument("--routed", action="store_true", help="also the specs whose own sessions run this: " + ", ".join(ROUTED))
    p.add_argument("--flagged", action="store_true", help="also the sets the input flags as old, partial or for before the raids (excludedFromStats)")
    p.add_argument("--iters", type=int, help="iterations of each seed block (by default " + ", ".join(f"{v} {k}" for k, v in ITERS.items()) + ")")
    p.add_argument("--use-iters", type=int, default=20000, help="iterations of each use value run of a DPS list")
    p.add_argument("--seeds", type=int, default=3, help="disjoint seed blocks")
    p.add_argument("--seed-gap", type=int, default=1000000)
    p.add_argument("--sure", type=float, default=3.0, help="a win is a difference of more than this many standard errors")
    p.add_argument("--floor", type=float, default=0.5, help="and of more than this many DPS or points")
    p.add_argument("--artisan-tier-cap", type=int, default=2)
    p.add_argument("--self-check", action="store_true", help="also score our own list as an online set: its difference must be 0")
    p.add_argument("--force", action="store_true", help="run a spec again though its result is there")
    p.add_argument("--rotopt", help="a rotopt binary of this checkout (built by default)")
    p.add_argument("--out", help="merge: the path of the table, without .md")
    args = p.parse_args()
    args.input = args.input or os.path.join(ROOT, f"docs/online_bis/phase{args.phase}.json")
    folders = [os.path.abspath(w) for w in args.work or [os.path.join(ROOT, "tmp/online_bis")]]
    if args.command == "merge":
        return merge(args, folders)
    specs = bs.specs_table()
    every = json.load(open(args.input))["sets"]
    bad = check_input(every, specs)
    if bad:
        sys.exit("\n".join(bad))
    have = [k for k in specs if any(s["spec"] == k for s in every)]
    todo = args.specs.split(",") if args.specs else [k for k in have if args.routed or k not in ROUTED]
    unknown = [k for k in todo if k not in have]
    if unknown:
        sys.exit(f"{args.input} has no set for {', '.join(unknown)}; it has {', '.join(have)}")
    folder = folders[0]
    os.makedirs(folder, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        rotopt = args.rotopt and os.path.abspath(args.rotopt) or os.path.join(tmp, "rotopt")
        if not args.rotopt:
            subprocess.run(["go", "build", "--tags=with_db", "-o", rotopt, "./tools/rotopt"], cwd=ROOT, check=True)
        # A fresh pool, as every bis_phase0.sh run makes, without touching the committed one.
        pool = os.path.join(tmp, "item_pool.json")
        subprocess.run([rotopt, "-item-pool-write", pool, "-gear-content", "tools/rotopt/phase0_content.json"],
                       cwd=ROOT, check=True, capture_output=True)
        sim = sim_key()
        # Which sites copy each other, by spec, is next to the input.
        marks = os.path.join(os.path.dirname(os.path.abspath(args.input)), "diff.json")
        marks = json.load(open(marks)) if os.path.exists(marks) else {}
        for key in todo:
            run_spec(key, specs[key], [s for s in every if s["spec"] == key], args, folder, rotopt, pool, sim,
                     marks.get(key, {}).get("copyClusters", []))


if __name__ == "__main__":
    main()
