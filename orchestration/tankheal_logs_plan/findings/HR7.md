# HR7: Prayer of Mending's crit gap, and the reach and jump rules of PoM and Chain Heal

Everything here comes from the shared WCL cache (0 points spent) and the client tables in
~/.cache/wow-data/wago/1.60.1.71346. The scripts are in this folder: extract.py builds pom_rows.pkl,
one row per PoM heal; an1-an11.py run the crit breakdowns; scan.py covers the whole cache; pos.py and
possum.py measure reach and jumps; party.py checks parties; trig.py and trig2.py find what triggered
each PoM.
Log sets: heal_logs.json ("pre", Dec 12-13, 33 priest-kills, 1,956 PoM heals) and heal_logs_post.json ("post",
Dec 16, 40 priest-kills, 1,928 PoM heals). The whole-cache scan has 9,292 PoM heals from 178 priest-fights.

## 1. PoM crit: what is ruled out

| Hypothesis | Test | Result |
|---|---|---|
| Logging artifact (WCL marks hitType 2 wrongly) | raw (amount+overheal+absorbed) / that priest's median non-crit | Crits sit at exactly 1.50x (pre: 346 of 589 crits at exactly 1.50, the rest within ±0.1 from snapshot differences), non-crits at 1.00x. No 2.25x cluster. **They are real crits.** |
| A crit rolled once per cast (snapshot) | crits per cast vs binomial | Pre, 276 casts with 5 heals: 0-5 crits observed 44/90/102/33/5/2, binomial expects 45/99/86/37/8/0.7. Dispersion ratio 0.96 (post 1.21, n=70). **Each heal rolls on its own.** |
| The bearer's crit (class, gear) | rate by bearer class; chi² across bearers | Warrior 30.0% (577), Paladin 30.3%, Druid 28.8%, Shaman 30.2%, Rogue 34.7%, Mage 32.5%, Warlock 35.8%, other Priest 31.9%, Hunter 21.5% (65), self 21.7% (46). Across bearers chi² 61/52 df (pre) and 50.5/60 (post): no bearer effect beyond noise (a bearer-crit rule would spread Warriors and Mages by 15+ points). Hunters run low in both sets (19.8%, n=177, z≈2.6), but nothing in the client explains it. |
| What triggered it (damage, a heal, a crit hit) | rate by trigger | Damage 31.3%, heal 30.1%, nothing seen 27.6% (pre). Hits of each hitType give the same rate. **No effect.** |
| Jump number or time since cast | rate by stack before the heal; secs since cast | First heal (on the cast target) 25.5% (n=1,000); jumps 27-29%. 0-5 s 28.8%, 5-10 s 31.4%. Flat within noise. |
| A talent, set bonus or label mod | every priest SpellEffect whose class mask touches the heal (word3 0x200000), the cast (word1 0x20, word2 0x400) or the aura; label 18 (every priest spell) mods; every spell text naming "Mending" | Only Inner Focus (+25% crit, mask covers the heal) and Twin Disciplines (+5% healing) touch the heal 1313379/1313381. Holy Specialization covers only the cast 401859. T1 2-5P (set 2104): Spirit, Fear Ward CD, +healing, PoM/Penance CD. Virtuous (1675) and Prophecy sets: nothing for PoM. TAQ 2P: +2 charges. **No client source.** |
| A buff on the priest | each buff present vs absent, PoM against the same priest's other heals (difference-in-differences) | No buff stands out with any consistency (all ±0.15, n 40-900, noisy). |
| Inner Focus | IF up at heal time | 26 of 52 heals crit (50%), against 27% without IF. So the heal's crit is rolled when the heal lands, with the priest's mods at that moment, as the client's IF mask says. |
| Foreverchanges / Wowhead / tuning posts | db_inputs (foreverchanges_* hold loot and suffixes only), wowhead tooltips (SoD text), forever_dates.go (the Dec 15 tuning has no PoM line) | Nothing. |

The priest's own crit: inside these sets it barely varies between priests. The variance of
other-heal crit across priests is almost all binomial noise (reliability 0.03-0.07, scan.pkl / an9.py),
so the logs can't tell how PoM crit scales with the priest's crit. The 4%-crit priest from the plan is
noise (2 crits in 48 heals). Joint per-priest likelihoods (an5.py, an7.py): "same rate as other heals"
and "the client's rule, no Holy Specialization on the heal" lose by 77 and 188 log-units. A flat +8.5,
×1.5, and two independent rolls fit about equally well (within 5 log-units), and a constant rate fits
worse (-37). Priests do differ beyond noise in the pre set (chi² 38.8/18). Four of them wear Virtuous
Robe+Crown, have CombatantInfo critSpell 28, and crit PoM 37% with other heals at 17%. That's 4 priests,
so it suggests something but proves nothing.

**Cause: server-side and not in any data we hold.** The client gives the PoM heal less crit than
other heals, since Holy Specialization's mask misses it. Yet in the logs it crits about 1.75 times as
often. The heal is real, it rolls when the heal lands (Inner Focus counts at that moment), it's
independent per heal, and it doesn't depend on the bearer or the trigger. Most likely the server's PoM
script rolls crit for the heal on top of the triggered spell's own roll, or adds a crit bonus. Calling it
a "measurement artifact" is ruled out.

### Measured size

| Set | PoM crit | Same priests' reference crit | Gap |
|---|---|---|---|
| pre (Dec 12-13) | 30.1% (1,956) | direct heals 16.8% (1,463), Renew ticks 16.8% (5,284) | +13.3 |
| post (Dec 16) | 24.8% (1,928) | direct 17.7% (198), Renew ticks 13.0% (585), pooled 14.2% | +10.6 |
| whole cache | 27.4% (9,292) | direct heals 18.0% (6,592) | +9.4 |
| pre+post pooled | 27.5% (3,884) | 16.5% (7,530) | **+11.0** |

Pre and post differ (30.1 vs 24.8, z≈3.8), but so do their priests' crits (Renew ticks 16.8 vs 13.0).
The gap is +13 and +11, so it's not clear a change came in on Dec 15.

### Proposed rule (HR9, for the user's ruling 3)

**(b) Forever measurement tier: PoM's heal crit chance = the crit chance the sim gives it today (the
priest's spell crit + Holy Specialization + Inner Focus) + 11 points.** That's
`heal.BonusCritRating += 11 * core.CritRatingPerCritChance` on the Forever PoM heal in
sim/priest/healing.go (~:630). It takes the sim's PoM from about 19% to about 30%, against the logs' 27.5%
pooled. Inner Focus stays as it is (logs 50% with IF up: flat predicts 0.27+0.25 ≈ 0.52). The test pins
the rate. Cite n=3,884 (+9.4 on the 9,292 of the whole cache).

There is an alternative with no parameter: two independent rolls, 1-(1-c)². It predicts 30.8% pre and 26.4% post,
which fits as well. But it puts 1.65x on crit's marginal value for PoM, with nothing to back that up, and
with Inner Focus on both rolls it predicts 67% against the measured 50% (n=52). So I recommend flat.
Option (a), keeping the client's rule and documenting the gap, leaves PoM about 11 points (roughly 7% of
its healing) short.

## 2. PoM trigger share: the plan's 8.2% is a window artifact

The PoM heal is logged 21 ms after the PoM aura's removebuff (median, p90 32 ms). The trigger is at the
removebuff. Measured from the removebuff (trig.py, pre, n=1,956):

- a direct heal (non-PoM, non-tick) on the bearer within -5..+1 ms: **30.8%**, and 97% of those land on
  the same ms (582 of 603). Baseline at +700 ms is 0.3%. The heals are Chain Heal 165, Flash of Light 91,
  Bloom 57, the priest's own Flash Heal 53, Regrowth 42 and others (trig2.py).
- damage on the bearer within -5..+1 ms: 25.1% (baseline 0.3%). Neither seen: 44% within 5 ms, 23% within
  -40..+10 ms (damage or heals the cache doesn't show).

So by the sim's definition (any heal, the priest's own included) **about 31% of the logs' PoM charges are
used up by heals, against the sim's 16%**. pom_any.py's 8.2% looked within 15 ms of the PoM *heal*, and
missed the ~20 ms offset. HR8's target "heal-triggered share toward ~8%" should read **toward ~31%**.
That fits the jump rule below: PoM goes to injured players, who get healed.

## 3. Reach shares per boss (for HR8)

The raid is sampled every 2 s from the positions of players logged within ±1 s: heal targets
(resourceActor 2) and healer casts. 40 kills, about 11-13 positioned players a sample, x/y in
hundredths of a yard (pos.py):

| Boss | ≤12.5 yd | ≤20 yd | ≤30 yd | samples |
|---|---|---|---|---|
| Gharalis the Abyssal | 0.24 | 0.41 | 0.65 | 959 |
| Kathris the Haunted | 0.47 | 0.73 | 0.95 | 1,122 |
| Sylvestris Dusksong | 0.21 | 0.42 | 0.73 | 1,711 |
| Anara Chillwind | 0.50 | 0.72 | 0.92 | 947 |

There's a bias: only players healed recently have a position, and they cluster near the tank and the
melee more than ranged players do, so these shares are if anything high.

## 4. PoM jump rule (for HR8)

- **Reach:** for 2,434 jumps with both positions, the distance from the bearer to the next bearer has a
  median of 9.3 yd and a p90 of 18.1. 96% are within 20 yd, 99% within 25 (timing noise), none beyond
  30. That confirms 20 yd.
- **Choice: the most injured player in reach, not a random one.** Among at least 3 candidates within 20 yd
  with an HP reading in the last 1.5 s (n=1,406, median 4 candidates), the next bearer had the largest
  deficit 81% of the time (a random pick: 26%). Its mean deficit percentile is 0.12 (random: 0.50), and it
  was at full HP 12% of the time (random: 42%). It was at full HP while someone in reach was hurt only
  4%. The same holds on each boss (took the max 75-83%). The 19% that didn't take the max are what stale
  HP readings would explain.
- **Rule for HR8:** jump to the alive player with no PoM who has the largest health deficit among the
  in-reach set (20 yd share), with ties broken at random. That includes players at full HP when nobody in
  reach is hurt.
- Timing: the next applybuff comes 232 ms after the heal (median, p10 63, p90 454): the missile's travel
  time. The sim jumps at once. It's a small thing, but it's why a heal landing right after a PoM heal
  doesn't trigger it again.
- Amount: **snapshotted at cast**. In 373 of 403 casts every heal had the same non-crit raw amount
  (`extract.py` rows; the rest are within 3%, from absorbs). The sim's PoM heal works out SP when each
  heal lands (`directHeal` in the heal's ApplyEffects). HR8/HR9 could snapshot the amount on the cast.
  It moves little, since SP barely changes in 30 s, but it is the game's rule.

## 5. Chain Heal jump rule (for HR8)

- **Reach:** for 1,877 jumps (each heal event carries its target's position at that moment), the median
  jump is 6.2 yd, the p90 9.4, and 99% are within 12.5 yd (max 17.7 from movement). That confirms 12.5
  yd. The jumps all land in the same ms as the first hit. Hits per cast: 2.79 (Gharalis 2.51; the rest
  2.84-2.88), so about 7% of casts run out of targets in reach.
- **Choice:** the jump target had at least the largest deficit of the others within 12.5 yd 77% of the
  time (n=1,709, a random pick 36%). It was at full HP before the heal only 14% of the time. That's
  most-hurt-in-reach, as target type 45 says, with the gap to 100% put down to stale readings.
- **Party:** party.py takes parties from Prayer of Healing targets: a player healed twice or more by one
  priest's PoH, ambiguous players dropped. With both targets in a known party (n=317), 85.5% of jumps
  stayed in the party. Of the jumps from a target in the shaman's own party, **12 of 93 (13%) left it**
  (mean distance 4.8 yd). So Chain Heal isn't party-restricted in the game. It stays mostly in the party
  because a party stands together. **The sim's `chainHealCandidates` (sim/shaman/healing.go:298-309)
  limits a cast on a shaman-party member to that party, and that's wrong.** HR8 should drop it for the
  in-reach set.

## Left open / asks

- The user's ruling on the PoM crit rule (recommend (b), +11 points, Forever measurement tier).
- If the user wants to know whether Dec 15 changed PoM, a small fetch of more post-Dec-15 priests'
  other heals would do it (the post set has only 198 direct heals; ~20-40 points). It isn't needed for
  the rule.
- The Hunter-bearer dip (19.8%, n=177) has no explanation. It's left as noise.
