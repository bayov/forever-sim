#!/usr/bin/env python3
"""Find every full gear set within a few tenths of a percent of a BiS list's picks.

A BiS list (ui/<spec>/bis/*.bis.json, tools/rotopt/bis_phase0.sh) marks one item a slot as the
pick. When another set is almost as good, its items are BiS too, and the player can take
whichever comes first (user, 2026-12-18). This writes those sets next to the list, as
<list minus .bis.json>.sets.json, sorted by DPS with the picks first:

  tools/rotopt/bis_sets.py ui/enhancement_shaman/bis/level60_phase1.bis.json

Every set is a full set: each slot holds the pick or an item of the slot's list (the rings as an
unordered pair), with the list's enchant on the slot. The trinkets are always the picks, since the
player swaps them all the time and they aren't part of a "set" (user, 2026-12-31). We leave out
what the list ranks only for a condition (the "zero" items), and keep the doubtful items, since
the list may pick one. The sets keep the unique-equip limits the search keeps (no item twice in
the paired slots, one item of a unique-equip category, two Artisan's Tier pieces).

The sets are scored the way the list scores its picks: its fight (durations, use_dur, talents,
the spec's report request from tools/rotopt/phase0_specs.json), through rotopt -gear-eval-sets.

How we search. A set close to the picks is the picks with a few items swapped, and two swaps
mostly add up, except when they meet at the melee hit cap or at a set bonus. For example,
Deepburn Mantle in place of the Spiritcaller Spaulders loses the 5-piece bonus, but with
Spiritcaller Leggings on the legs the set keeps 5 pieces, so the pair is near the picks while
each swap alone is far. So we search in rounds:

1. Every single swap, screened at --screen-iters with labeled rands (each kind of roll its own
   random source, so two sets' runs stay on the same rolls and their difference is less noisy).
   We also sim the picks with 0.5% and 1% less hit to get what 1% hit is worth.
2. Pairs of swaps: each single within --wide of the threshold takes a second swap of that reach
   when the two could land near the threshold. We add the second swap's single loss to the
   first's, but work its hit part out again at the first set's hit (a model: what 1% hit is
   worth, up to --hit-cap). When the second swap changes the count of a set the first changed
   (it gives back a set piece the first took off, or the other way round, or it adds a second
   piece of a set the first started), up to --set-credit comes off too. A pair is screened when
   that estimate is within --margin of the threshold.
3. Up to --max-swaps swaps: each item's best --keep sets (and with --beam, the best sets of the
   round whatever their items) grow by one more swap the same way, from their screened loss and
   hit. With --depth-budget, a round screens only that many new sets, the best estimates first.
4. Each item's best few sets, when they screened near the threshold, are confirmed at
   --confirm-iters on each of --seeds disjoint seed blocks (the list's own scoring, no labeled
   rands), all sets on the same random numbers. The loss of a set is its mean difference to the
   picks over the blocks. --confirm-within also confirms every set that screened near the
   threshold, so we know how many sets there are, not only each item's best. --cache reuses an
   earlier run's screened and confirmed sets on the same sim.

Each item then gets its best confirmed set, but a set with fewer swaps wins when it's within
the noise of the best. The file keeps every such set within --threshold-pct of the picks. When
a set beats the picks by more than the noise, the run stops before it writes anything.

It takes about an hour on 16 cores at the defaults for the Enhancement Phase 1 list.
"""
import argparse, json, math, os, subprocess, sys, tempfile, time
from datetime import date

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
GEAR_SLOTS = ["head", "neck", "shoulder", "back", "chest", "wrist", "hands", "waist", "legs", "feet",
              "finger", "finger", "trinket", "trinket", "mainhand", "offhand", "ranged"]
PAIRS = {10: 11, 11: 10, 12: 13, 13: 12}
FIXED = {"trinket"}  # list slots every set keeps the picks in (user, 2026-12-31)
ARTISAN_TIER = 708
TWO_HAND = 4  # HandType
WEAPON = 13  # ItemType
HELD, SHIELD, STAFF = 5, 7, 8  # WeaponType: an item held in the off hand, a shield, a staff
TWO_HAND_ENCHANT = 1  # EnchantType
HELD_ENCHANTS = {2: SHIELD, 4: STAFF, 5: HELD}  # EnchantType -> the one WeaponType it goes on


def log(*a):
    print(time.strftime("%H:%M:%S"), *a, file=sys.stderr, flush=True)


class Ctx:
    pass


def load_db(c):
    """The item database on c: items and enchants by ID."""
    db = json.load(open(os.path.join(ROOT, "assets/database/db.json")))
    c.items = {i["id"]: i for i in db["items"]}
    c.enchants = {e["effectId"]: e for e in db["enchants"]}


def specs_table():
    return json.load(open(os.path.join(ROOT, "tools/rotopt/phase0_specs.json")))["specs"]


def req_path_of(spec):
    """The request a spec's fight comes from (bis_phase0.sh req_file)."""
    return os.path.join(ROOT, spec.get("reqFile") or f"tools/dps_report/req/{spec['req']}.json")


def player_of(req):
    return req["raid"]["parties"][0]["players"][0]


def picks_of(bis):
    """A list's picks, in gear slot order, 0 for an empty slot."""
    out, taken = [], {}
    for name in GEAR_SLOTS:
        picks = [e for e in bis["slots"].get(name, []) if e.get("bis")]
        k = taken.get(name, 0)
        taken[name] = k + 1
        out.append(picks[k]["id"] if k < len(picks) else 0)
    return out


def pick_enchants(bis, picks):
    """Each gear slot's enchant: the pick's."""
    out = {}
    for g, name in enumerate(GEAR_SLOTS):
        e = next((e for e in bis["slots"].get(name, []) if e.get("bis") and e["id"] == picks[g]), None)
        if e and e.get("enchant"):
            out[g] = e["enchant"]
    return out


def load(args):
    c = Ctx()
    c.args = args
    c.bis = json.load(open(args.bis))
    load_db(c)
    req_path = req_path_of(specs_table()[c.bis["spec"]])
    c.req = json.load(open(req_path))
    player = player_of(c.req)
    player["talentsString"] = c.bis["talents"]
    if player["race"] != "Race" + c.bis["race"]:
        sys.exit(f"the list is for {c.bis['race']}, the request {req_path} for {player['race']}")
    if len(c.bis["durations"]) != 1:
        sys.exit("the list has more than one fight length")
    c.dur = c.bis["durations"][0]
    c.use_dur = c.bis.get("use_dur", 0)

    # The picks, in gear slot order, and each slot's list.
    slots = c.bis["slots"]
    c.picks = picks_of(c.bis)
    c.entry = {}  # id -> list entry
    c.cands = {}  # list slot -> ids we may swap in
    for name, entries in slots.items():
        ids = []
        for e in entries:
            c.entry[e["id"]] = e
            if name in FIXED or e.get("zero") or e.get("avail") in ("out", "infeasible", "skipped"):
                continue
            if name == "mainhand" and c.items[e["id"]].get("handType") != TWO_HAND:
                continue
            ids.append(e["id"])
        c.cands[name] = ids
    c.slot_enchant = pick_enchants(c.bis, c.picks)
    c.suffix = {e["id"]: e["suffix"] for e in c.entry.values() if e.get("suffix")}
    c.threshold = None
    return c


def fits(c, ench, item_id):
    """Whether the enchant goes on the item: the item rules of rotopt's enchantFitsItem
    (tools/rotopt/bis_enchants.go). Armor kits' item level floor is under every item we rank."""
    e, it = c.enchants.get(ench), c.items[item_id]
    if not e:
        return True
    types = [e.get("type")] + e.get("extraTypes", [])
    if it.get("type") not in types:
        return False
    kind, weapon = e.get("enchantType"), it.get("weaponType")
    if it.get("type") == WEAPON:
        if kind in HELD_ENCHANTS:
            return weapon == HELD_ENCHANTS[kind]
        if kind == TWO_HAND_ENCHANT:
            return it.get("handType") == TWO_HAND
        return weapon not in (SHIELD, HELD)
    return True


def enchant_for(c, g, item_id):
    ench = c.slot_enchant.get(g)
    if ench is None or fits(c, ench, item_id):
        return ench
    for e in c.bis.get("enchants", {}).get(GEAR_SLOTS[g], []):
        if e.get("avail") in ("out", "infeasible", "skipped"):
            continue
        if fits(c, e["id"], item_id):
            return e["id"]
    return None


def item_specs(c, gear, enchant=enchant_for):
    """The set as the sim's ItemSpecs, each with its suffix and the enchant enchant(c, slot, item)."""
    out = []
    for g, iid in enumerate(gear):
        if not iid:
            out.append({})
            continue
        spec = {"id": iid}
        if iid in c.suffix:
            spec["randomSuffix"] = c.suffix[iid]
        ench = enchant(c, g, iid)
        if ench:
            spec["enchant"] = ench
        out.append(spec)
    return out


def key(gear):
    g = list(gear)
    for a, b in ((10, 11), (12, 13)):
        g[a], g[b] = sorted((g[a], g[b]))
    return tuple(g)


def valid(c, gear):
    if gear[10] == gear[11] or gear[12] == gear[13]:
        return False
    return unique_ok(c, gear)


def unique_ok(c, gear):
    """Whether gear keeps the limit of each unique-equip category."""
    counts = {}
    for iid in gear:
        cat = c.items[iid].get("uniqueCategory") if iid else None
        if cat:
            counts[cat] = counts.get(cat, 0) + 1
            if counts[cat] > (c.args.artisan_tier_cap if cat == ARTISAN_TIER else 1):
                return False
    return True


def swaps(c, gear, iid, name):
    """The sets that put item iid of list slot name into gear: one, or two for a ring."""
    out = []
    for g, n in enumerate(GEAR_SLOTS):
        if n != name or gear[g] == iid:
            continue
        if g in PAIRS and gear[PAIRS[g]] == iid:
            continue
        new = list(gear)
        new[g] = iid
        if valid(c, new):
            out.append(tuple(new))
    return out


def changed(c, gear):
    """The gear slots where gear differs from the picks (a ring pair counts once per item)."""
    out = []
    for g in range(17):
        if g in (11, 13):
            continue
        if g in (10, 12):
            a, b = {gear[g], gear[g + 1]}, {c.picks[g], c.picks[g + 1]}
            out += [(GEAR_SLOTS[g], i) for i in sorted(a - b)]
        elif gear[g] != c.picks[g]:
            out.append((GEAR_SLOTS[g], gear[g]))
    return out


def keeps_fixed(c, gear):
    """Whether gear has the picks in every FIXED slot. The sets of an earlier run may not."""
    return not any(name in FIXED for name, _ in changed(c, gear))


def set_counts(c, gear):
    counts = {}
    for iid in gear:
        s = c.items[iid].get("setId") if iid else None
        if s:
            counts[s] = counts.get(s, 0) + 1
    return counts


def run_eval(c, sets, iters, seed, labeled, extra=()):
    """Scores the sets (a list of gear tuples, the picks first), in one rotopt run."""
    return eval_entries(c, [{"name": str(i), "items": item_specs(c, g)} for i, g in enumerate(sets)], iters, seed, labeled, extra)


def eval_entries(c, entries, iters, seed, labeled, extra=()):
    """Scores the sets of entries (evalSet in bis_sets.go), the picks first, in one rotopt run."""
    with tempfile.TemporaryDirectory() as tmp:
        settings = os.path.join(tmp, "settings.json")
        apl = os.path.join(tmp, "apl.json")
        json.dump(c.req, open(settings, "w"))
        json.dump(c.req["raid"]["parties"][0]["players"][0]["rotation"], open(apl, "w"))
        inp, out = os.path.join(tmp, "sets.json"), os.path.join(tmp, "out.json")
        json.dump({"sets": entries}, open(inp, "w"))
        cmd = [c.rotopt, "-apl", apl, "-settings", settings, "-durs", str(c.dur), "-confirm-iters", str(iters),
               "-seed", str(seed), "-gear-eval-sets", inp, "-gear-eval-out", out,
               f"-gear-eval-labeled-rands={'true' if labeled else 'false'}"]
        if c.use_dur:
            cmd += ["-use-dur", str(c.use_dur), "-use-iters", str(c.args.use_iters)]
        cmd += list(extra)
        r = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
        if r.returncode != 0:
            sys.exit(f"rotopt failed: {r.stdout[-2000:]}{r.stderr[-2000:]}")
        for line in r.stderr.splitlines():
            if line.startswith("warning"):
                log(line)
        return json.load(open(out))


class Screen:
    """Screened sets, by key: the gear as we made it (each swap in the place of the pick it
    replaced), its loss against the picks and its hit."""

    def __init__(self, c):
        self.c = c
        self.res = {}
        for d in c.args.cache or []:
            path = os.path.join(d, "screen.json")
            if not os.path.exists(path):
                continue
            meta = os.path.join(d, "meta.json")
            sim = json.load(open(meta)).get("sim") if os.path.exists(meta) else None
            if sim and sim != sim_commit():
                log(f"{path}: screened on sim {sim}, not {sim_commit()} (reused anyway: the caller vouches it's the same sim)")
            rows = json.load(open(path))
            # Each loss is against that run's picks. When the list was ranked again since, the
            # picks moved (2026-12-22: Drape of the Black March and Destructive Bindings came in),
            # so we measure every loss again from our picks: the same seed and iterations give
            # the same numbers, so the earlier run's loss of our picks is the shift. Without our
            # picks in it, the earlier run can't be lined up, and we screen again.
            base = next((r["loss"] for r in rows if key(r["gear"]) == key(c.picks)), None)
            if base is None:
                log(f"{path}: never screened our picks, not reused")
                continue
            n = 0
            for r in rows:
                g = tuple(r["gear"])
                if key(g) not in self.res and keeps_fixed(c, g):
                    self.res[key(g)] = (g, r["loss"] - base, r["hit"])
                    n += 1
            log(f"{path}: {n} screened sets from an earlier run" + (f" (losses moved by {base:+.2f} to our picks)" if base else ""))

    def run(self, sets, label):
        c = self.c
        todo = {}
        for s in sets:
            k = key(s)
            if k not in self.res and k not in todo:
                todo[k] = s
        if not todo:
            return
        t0 = time.time()
        todo = list(todo.values())
        for i in range(0, len(todo), c.args.batch):
            part = todo[i:i + c.args.batch]
            scores = run_eval(c, [tuple(c.picks)] + part, c.args.screen_iters, 1, True)
            base = scores[0]["dps"]
            self.res.setdefault(key(c.picks), (tuple(c.picks), 0.0, scores[0]["hit"]))
            for g, s in zip(part, scores[1:]):
                self.res[key(g)] = (g, base - s["dps"], s["hit"])
        log(f"{label}: screened {len(todo)} sets in {time.time() - t0:.0f}s")

    def loss(self, gear):
        return self.res[key(gear)][1]

    def hit(self, gear):
        return self.res[key(gear)][2]


def hit_loss(c, h):
    return c.hit_value * max(0.0, c.args.hit_cap - h)


def search(c):
    a = c.args
    T = c.threshold
    sc = Screen(c)
    picks = tuple(c.picks)

    # 1. Single swaps, and what hit is worth.
    singles = {}
    for name, ids in c.cands.items():
        for iid in ids:
            for s in swaps(c, picks, iid, name):
                singles[s] = iid
    sc.run(list(singles), "single swaps")
    h0 = sc.hit(picks)
    full = run_eval(c, [picks], a.screen_iters * 4, 1, True)[0]["dps"]
    hv = []
    for d in (0.5, 1.0):
        r = run_eval(c, [picks], a.screen_iters * 4, 1, True, ("-bonus", f"MeleeHit={-d}"))
        hv.append((full - r[0]["dps"]) / d)
    c.hit_value = max(0.0, sum(hv) / len(hv))
    log(f"picks at {h0:.2f}% hit, 1% hit below the {a.hit_cap}% cap is worth {c.hit_value:.1f} DPS")

    # What each swap does alone, by (gear slot, item): its loss, hit change and set piece changes.
    info = {}
    sp = set_counts(c, picks)
    for s, iid in singles.items():
        g = next(g for g in range(17) if s[g] != picks[g])
        sn = set_counts(c, s)
        dset = {k: sn.get(k, 0) - sp.get(k, 0) for k in set(sp) | set(sn) if sn.get(k, 0) != sp.get(k, 0)}
        info[(g, iid)] = (sc.loss(s), sc.hit(s) - h0, dset)

    def promising(gear, m):
        """Whether swap m on a screened set could land near the threshold. Its single loss adds
        to the set's, but for the hit model's part, which we work out again at the set's hit.
        When it changes a set the set already changed (gives back a piece the set lost, takes
        one it added, or adds to a set it started), we take up to --set-credit off."""
        lm, dh, dset = info[m]
        loss, hit = sc.loss(gear), sc.hit(gear)
        est = loss + lm - (hit_loss(c, h0 + dh) - hit_loss(c, h0)) + (hit_loss(c, hit + dh) - hit_loss(c, hit))
        have = set_counts(c, gear)
        # Taking off a second piece of a set never wins a bonus back, so that gets no credit.
        if any((have.get(k, 0) - sp.get(k, 0)) * v < 0 or (have.get(k, 0) > sp.get(k, 0) and v > 0)
               for k, v in dset.items()):
            est -= a.set_credit
        return est

    wide = [m for m, v in info.items() if v[0] <= T + a.wide]
    log(f"{len(wide)} swaps within {T + a.wide:.1f} DPS alone")

    def moves_of(gear):
        return [(g, gear[g]) for g in range(17) if gear[g] != picks[g]]

    def grow(seeds, label):
        new = {}
        for gear in seeds:
            moves = moves_of(gear)
            used = {g for g, _ in moves}
            for m in wide:
                g, iid = m
                if g in used:
                    continue
                est = promising(gear, m)
                if est > T + a.margin:
                    continue
                ng = list(gear)
                ng[g] = iid
                if valid(c, ng):
                    k = key(ng)
                    if k not in new or est < new[k][0]:
                        new[k] = (est, tuple(ng))
        # The most promising first, when there are more than --depth-budget new ones.
        todo = sorted((v for k, v in new.items() if k not in sc.res), key=lambda v: v[0])
        if a.depth_budget and len(todo) > a.depth_budget:
            log(f"{label}: {len(todo)} promising sets, screening the best {a.depth_budget} by estimate"
                f" (up to {todo[a.depth_budget - 1][0]:.1f} DPS)")
            todo = todo[:a.depth_budget]
        sc.run([g for _, g in todo] + [g for k, (_, g) in new.items() if k in sc.res], label)

    def best_per_item(n, swaps_count):
        """Each swapped-in item's best n screened sets of swaps_count swaps, near the threshold."""
        by = {}
        for gear, loss, _ in sc.res.values():
            if len(moves_of(gear)) == swaps_count:
                for m in moves_of(gear):
                    by.setdefault(m, []).append((loss, gear))
        out = set()
        for lst in by.values():
            lst.sort()
            out |= {gear for loss, gear in lst[:n] if loss <= T + a.margin}
        # And the best --beam sets of that size, whatever items they hold.
        if a.beam:
            near = sorted((loss, gear) for gear, loss, _ in sc.res.values()
                          if len(moves_of(gear)) == swaps_count and loss <= T + a.margin)
            out |= {gear for _, gear in near[:a.beam]}
        return out

    # 2 and 3. Grow sets one swap at a time: every single within the wide reach, then each
    # item's best few sets.
    seeds = [s for s in singles if sc.loss(s) <= T + a.wide]
    for depth in range(2, a.max_swaps + 1):
        grow(seeds, f"{depth} swaps")
        seeds = best_per_item(a.keep, depth)
        if not seeds:
            break
    return sc


def mean_se(values):
    """The mean of the seed blocks' values, and its standard error from their spread (0 for one)."""
    n = len(values)
    mean = sum(values) / n
    if n < 2:
        return mean, 0.0
    return mean, math.sqrt(sum((v - mean) ** 2 for v in values) / (n - 1)) / math.sqrt(n)


def confirm(c, sets):
    a = c.args
    picks = tuple(c.picks)
    sets = [picks] + [s for s in sets if s != picks]
    blocks = []
    for b in range(a.seeds):
        seed = 1 + b * a.seed_gap
        t0 = time.time()
        res = []
        for i in range(1, max(len(sets), 2), a.batch):
            res.append(run_eval(c, [picks] + sets[i:i + a.batch], a.confirm_iters, seed, False))
        # Every batch has the picks first: the same runs, so the same numbers.
        row = [res[0][0]] + [s for r in res for s in r[1:]]
        blocks.append(row)
        log(f"confirm seed {seed}: {len(sets)} sets in {time.time() - t0:.0f}s")
    out = {}
    for i, s in enumerate(sets):
        dps = [blk[i]["dps"] for blk in blocks]
        diffs = [blk[0]["dps"] - blk[i]["dps"] for blk in blocks]
        n = len(blocks)
        mean = sum(dps) / n
        se = math.sqrt(sum(blk[i]["se"] ** 2 for blk in blocks)) / n
        loss, loss_se = mean_se(diffs)
        out[s] = {"dps": mean, "se": se, "loss": loss, "loss_se": loss_se, "hit": blocks[0][i]["hit"], "diffs": diffs}
    return out


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("bis", nargs="?", default="ui/enhancement_shaman/bis/level60_phase1.bis.json")
    p.add_argument("--out", help="the sets file (the list's path with .sets.json by default)")
    p.add_argument("--threshold-pct", type=float, default=0.5)
    p.add_argument("--screen-iters", type=int, default=4000)
    p.add_argument("--confirm-iters", type=int, default=50000, help="iterations of each seed block")
    p.add_argument("--seeds", type=int, default=3, help="disjoint seed blocks the confirm runs")
    p.add_argument("--seed-gap", type=int, default=1000000)
    p.add_argument("--use-iters", type=int, default=20000)
    p.add_argument("--wide", type=float, default=20.0, help="swaps that may meet at a set bonus lose at most the threshold plus this alone")
    p.add_argument("--margin", type=float, default=2.5, help="screened sets this far past the threshold still count")
    p.add_argument("--set-credit", type=float, default=30.0, help="what a swap that gives a set bonus back may win back at most, for the screen's pick")
    p.add_argument("--keep", type=int, default=3, help="each item's best sets that grow and go to the confirm")
    p.add_argument("--max-swaps", type=int, default=4)
    p.add_argument("--beam", type=int, default=0, help="the best this many sets of each size also grow, whatever items they hold")
    p.add_argument("--depth-budget", type=int, default=0, help="screen at most this many new sets a round, the best estimates first (0: all)")
    p.add_argument("--confirm-keep", type=int, help="each item's best sets that go to the confirm (--keep by default)")
    p.add_argument("--confirm-within", type=float, help="also confirm every set that screened this far past the threshold, not only each item's best --keep")
    p.add_argument("--cache", action="append", help="a --work folder of an earlier run on the same sim: its screened sets, and its confirmed ones at the same iterations and seeds, are not simmed again (repeatable)")
    p.add_argument("--hit-cap", type=float, default=8.0)
    p.add_argument("--artisan-tier-cap", type=int, default=2)
    p.add_argument("--batch", type=int, default=400)
    p.add_argument("--work", help="where the screened and confirmed sets go (a new temporary folder by default)")
    p.add_argument("--reuse", help="a --work folder of an earlier run: pick and write the sets from its confirmed ones, with no sims")
    p.add_argument("--allow-better", action="store_true", help="write the sets even when one beats the picks by more than the noise")
    p.add_argument("--rotopt", help="a rotopt binary with -gear-eval-sets (built from this checkout by default)")
    args = p.parse_args()
    os.chdir(ROOT)
    c = load(args)
    out_path = args.out or args.bis.replace(".bis.json", ".sets.json")
    tmpdir = tempfile.mkdtemp()
    c.rotopt = args.rotopt or os.path.join(tmpdir, "rotopt")
    if not args.rotopt and not args.reuse:
        subprocess.run(["go", "build", "--tags=with_db", "-o", c.rotopt, "./tools/rotopt"], check=True)
    c.threshold = args.threshold_pct / 100 * c.bis["dps"]
    log(f"{args.bis}: picks {c.bis['dps']}, threshold {c.threshold:.2f} DPS for the search")

    if args.reuse:
        conf = {tuple(r["gear"]): r for r in json.load(open(os.path.join(args.reuse, "confirm.json")))
                if keeps_fixed(c, r["gear"])}
        for k, v in json.load(open(os.path.join(args.reuse, "meta.json"))).items():
            setattr(args, k, v)
    else:
        conf = search_and_confirm(c, args)
    select_and_write(c, args, conf, out_path)


def search_and_confirm(c, args):
    work = args.work or tempfile.mkdtemp(prefix="bis_sets.")
    os.makedirs(work, exist_ok=True)
    sc = search(c)
    json.dump([{"gear": g, "loss": l, "hit": h} for g, l, h in sc.res.values()], open(os.path.join(work, "screen.json"), "w"))
    k = args.keep if args.confirm_keep is None else args.confirm_keep
    by = {}
    for gk, loss, _ in sc.res.values():
        for m in changed(c, gk):
            by.setdefault(m, []).append((loss, gk))
    todo = set()
    for m, lst in by.items():
        lst.sort()
        for loss, gk in lst[:k]:
            if loss <= c.threshold + args.margin:
                todo.add(gk)
    # Every set that screened within --confirm-within of the threshold, so we know how many
    # sets are near the picks, not only each item's best.
    if args.confirm_within is not None:
        todo |= {gk for gk, loss, _ in sc.res.values() if loss <= c.threshold + args.confirm_within}
    cached = {}
    for d in args.cache or []:
        path, meta = os.path.join(d, "confirm.json"), os.path.join(d, "meta.json")
        if not os.path.exists(path) or not os.path.exists(meta):
            continue
        m = json.load(open(meta))
        if any(m.get(f) != getattr(args, f) for f in ("confirm_iters", "seeds", "seed_gap")):
            log(f"{path}: confirmed at other iterations or seeds, not reused")
            continue
        rows = {key(r.pop("gear")): r for r in json.load(open(path))}
        # Its losses are against its own picks: line them up with ours, seed by seed (see Screen).
        base = rows.get(key(c.picks))
        if base is None:
            log(f"{path}: never confirmed our picks, not reused")
            continue
        for k, r in rows.items():
            if k in cached:
                continue
            diffs = [d - b for d, b in zip(r["diffs"], base["diffs"])]
            n = len(diffs)
            loss = sum(diffs) / n
            loss_se = math.sqrt(sum((d - loss) ** 2 for d in diffs) / (n - 1)) / math.sqrt(n) if n > 1 else 0.0
            cached[k] = dict(r, diffs=diffs, loss=loss, loss_se=loss_se)
    reuse = {g: cached[key(g)] for g in todo if key(g) in cached and g != tuple(c.picks)}
    log(f"confirming {len(todo)} sets ({len(reuse)} confirmed by an earlier run)")
    conf = confirm(c, sorted(g for g in todo if g not in reuse))
    conf.update(reuse)
    json.dump([dict(v, gear=g) for g, v in conf.items()], open(os.path.join(work, "confirm.json"), "w"))
    json.dump({"confirm_iters": args.confirm_iters, "seeds": args.seeds, "seed_gap": args.seed_gap,
               "screen_iters": args.screen_iters, "sim": sim_commit()},
              open(os.path.join(work, "meta.json"), "w"))
    log(f"the screened and confirmed sets are in {work} (--reuse {work} picks them again without sims)")
    return conf


def sim_commit():
    return subprocess.run(["git", "rev-parse", "--short=12", "HEAD"], capture_output=True, text=True).stdout.strip()


def select_and_write(c, args, conf, out_path):
    picks = tuple(c.picks)
    top = conf[picks]["dps"]
    T = args.threshold_pct / 100 * top
    noise = max([v["loss_se"] for v in conf.values()] + [0.05])
    better = [(s, v) for s, v in conf.items() if v["loss"] < -max(2 * v["loss_se"], 0.5)]
    if better:
        for s, v in better:
            log(f"beats the picks by {-v['loss']:.2f} ±{v['loss_se']:.2f}: {changed(c, s)}")
        if not args.allow_better:
            sys.exit("a set beats the picks by more than the noise: rank the list again first (or --allow-better)")

    # Each item's best set; fewer swaps win within the noise.
    best = {}
    for s, v in conf.items():
        for m in changed(c, s) or [(None, None)]:
            best.setdefault(m, []).append((v["loss"], len(changed(c, s)), s))
    chosen = {picks}
    for m, lst in best.items():
        lo = min(l for l, _, _ in lst)
        ok = [x for x in lst if x[0] <= lo + 2 * conf[x[2]]["loss_se"] + 0.1]
        loss, _, s = min(ok, key=lambda x: (x[1], x[0]))
        if loss <= T:
            chosen.add(s)
    sets = sorted(chosen, key=lambda s: (s != picks, -conf[s]["dps"]))

    def slot_items(gear):
        out = {}
        for g, n in enumerate(GEAR_SLOTS):
            if not gear[g]:
                continue
            if n in ("finger", "trinket"):
                out.setdefault(n, []).append(gear[g])
            else:
                out[n] = gear[g]
        return out

    rows = []
    for s in sets:
        v = conf[s]
        ench = {}
        for g in range(17):
            if s[g] and enchant_for(c, g, s[g]) != c.slot_enchant.get(g):
                ench[GEAR_SLOTS[g]] = enchant_for(c, g, s[g])
        row = {"dps": round(v["dps"], 2), "se": round(v["se"], 2), "loss": round(max(v["loss"], 0) if s == picks else v["loss"], 2),
               "loss_se": round(v["loss_se"], 2), "loss_pct": round(100 * v["loss"] / top, 3) if s != picks else 0.0,
               "hit": round(v["hit"], 2), "items": slot_items(s), "enchants": ench}
        if s != picks:
            row["swaps"] = [{"slot": n, "id": i, "name": c.items[i]["name"]} for n, i in changed(c, s)]
        rows.append(row)
    sim = sim_commit()
    doc = {"made": date.today().isoformat(), "sim": sim, "list": os.path.basename(args.bis), "list_dps": c.bis["dps"],
           "durations": c.bis["durations"], "use_dur": c.use_dur, "threshold_pct": args.threshold_pct,
           "iters": args.confirm_iters * args.seeds, "seeds": [1 + b * args.seed_gap for b in range(args.seeds)],
           "top_dps": round(top, 2), "noise": round(noise, 2), "sets": rows}
    with open(out_path, "w") as f:
        json.dump(doc, f, indent=1)
        f.write("\n")
    log(f"wrote {out_path}: {len(rows)} sets within {T:.2f} DPS of the picks ({top:.2f})")


if __name__ == "__main__":
    main()
