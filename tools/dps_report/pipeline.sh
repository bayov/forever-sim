#!/bin/bash
# pipeline.sh: every sim step of the DPS report for a set of builds, in one command.
#
#   pipeline.sh hydrate [ids...]        empty $DASH_DIR's outputs, load every build's raw pack (raw/<id>.tgz), rebuild
#                                       the datasets and check their sim numbers against the published report; a
#                                       build outside [ids] that differs stops it (orchestration/dash_raw_store.md)
#   pipeline.sh plan  <ids...>          count every step's sims and check each script can enumerate its work (seconds)
#   pipeline.sh run   <ids...>          add the ids' duty and encounter variants, clean them, plan, then the sim
#                                       steps; prints a timestamp per step, and at the end where the time went (timing.py)
#   pipeline.sh resume <ids...>         run without the clean, to finish a run that stopped (every step skips done work)
#   pipeline.sh clean <ids...>          drop these builds from every raw output, so every step re-sims them
#   pipeline.sh probe [ids...]          which stale builds really moved (probe.py check): each one's sims at a tenth of
#                                       their iterations against the probe in its raw pack; prints what to re-sim, and
#                                       publish records the ones it cleared (default ids: what stale.mjs lists)
#   pipeline.sh publish [ids...]        build_data.py, the sample fights of [ids] and their variants (events.py),
#                                       every dataset into ui/dps_report/data, and provenance and raw packs for them;
#                                       after a probe, it checks the audit first and records the cleared builds;
#                                       it stops when a build outside [ids] changed against origin/master, or when
#                                       anything is still stale after the records (publish_guard.py)
#   pipeline.sh shard <k> <n> [ids...]  the ids of shard k of n (0-based): each build with its variants, balanced by
#                                       estimated cost (parallel.py shard; parallel.py plan shards a run this way)
#   pipeline.sh pack  <tgz> <ids...>    these builds' raw outputs, to merge on another machine (a shard's hand-back)
#   pipeline.sh unpack <tgz>            merge a pack into $DASH_DIR: drops its builds as run does (rawstore.py clean),
#                                       then adds their files, result lines and ablation entries, as a run of them would
#   pipeline.sh tankheal [tank|heal]    the Tanking and Healing modes' sims alone (tankheal.py run: tankbench and
#                                       healbench, every preset, seven bosses, races; then publish)
#   pipeline.sh benchprobe [tank|heal] [--presets <stem,...>]
#                                       which stale Tanking and Healing presets really moved (tankheal.py probe check):
#                                       each one's sims at a tenth of the sizes against the probe in the mode's pack;
#                                       prints the presets to re-sim (tankheal.py run <mode> --presets ...), and
#                                       publish records the ones it cleared
#   pipeline.sh bins [--force]          build every binary of the three modes into $DASH_BIN with its STAMP.json
#                                       (build_bins.py). Run, resume, probe, tankheal and publish <ids> refuse
#                                       binaries the stamp doesn't match to the code
#
# The Tanking and Healing modes (tankheal.py) ride along: run with no ids (or TANKHEAL=1) runs their sims after the
# DPS steps (TANKHEAL=0 never does), hydrate unpacks their raw packs (raw/bench/<mode>.tgz), publish builds their
# datasets (tank_*, heal_*) before the copy and, for a mode simmed since, records it (stale.mjs --record-bench) and
# packs it.
#
# After a code or data change (a game update), stale.mjs says what may have moved: hydrate, probe, run <what probe
# names>, publish <the same ids>. Re-sim a few builds: hydrate, run <ids>, publish <ids>. Add a preset: write req/<id>.*, then the same. Remove one:
# delete req/<id>.*, hydrate, publish. A text or page-data change: hydrate, publish. Everything stale (a shared sim
# input changed): run, publish, with no hydrate. Then commit ui/dps_report/data, provenance.json, raw/ and changes/
# together.
#
# Ids default to every request in $DASH_DIR/req. Builds run longest first (rogues, then hunters ...), so the last
# minutes of each step are not one slow build alone. Every sim splits its iterations into DASH_SPLITS parts (default
# 4, a report switch, sim/core/report_switches.go) run in parallel, so the raw outputs don't depend on the machine.
# tankheal.py sets the same default for the benches. P=4 processes keep a 4-core machine busy to the end. One
# wowsimcli serves every DPS step, each with its switches in the environment (DASH_NAMES, DASH_RACIALS_OFF, DASH_ASSUME).
set -euo pipefail
T="$(cd "$(dirname "$0")" && pwd)"
R="$(cd "$T/../.." && pwd)"
export DASH_DIR="${DASH_DIR:-$T}" DASH_SPLITS="${DASH_SPLITS:-4}"
cd "$DASH_DIR"
P=${P:-4}
cmd=${1:-}; shift || true

ids() {  # the given ids or every request, most expensive first
	python3 - "$@" <<'EOF'
import glob, json, os, sys
ids = sys.argv[1:] or sorted(os.path.basename(p)[:-10] for p in glob.glob('req/*.meta.json'))
# core-minutes per base build for every step, probe included, from timing.py on the 2026-11-04 full run (labeled random
# streams, adaptive fight counts); a duty preset, pet variant or long-cooldown variant counts 0.35
W = {'hunter': 12.1, 'warrior': 9.6, 'rogue': 6.5, 'warlock': 5.4, 'shaman': 4.7, 'mage': 4.4, 'druid': 4.3, 'paladin': 4.2, 'priest': 2.5}
cost = lambda i: W.get(i.split('__')[0], 4) * (0.35 if any(json.load(open(f'req/{i}.meta.json')).get(k) for k in ('duty', 'pet', 'longCd')) else 1)
print(' '.join(sorted(ids, key=lambda i: (-cost(i), i))))
EOF
}

case "$cmd" in
hydrate)
	T0=$(date +%s.%N)
	if [ "$PWD" != "$T" ]; then  # a separate $DASH_DIR reads the inputs from this checkout
		for f in req forever_tt_cache fortt_ids.json talent_ids.json asm_apls bin; do [ -e "$f" ] || ln -s "$T/$f" "$f"; done
	fi
	rm -rf out names weights mana rv asm abl probe probe_check data vec tank heal bin_override
	python3 $T/rawstore.py unpack
	python3 $T/tankheal.py unpack
	python3 $T/build_data.py >build_data.log || { tail -20 build_data.log; exit 1; }
	python3 $T/tankheal.py build >tankheal.log || { tail -20 tankheal.log; exit 1; }
	python3 $T/rawstore.py check "$@"
	python3 $T/timing_cli.py phase hydrate $T0
	;;
clean)
	python3 $T/rawstore.py clean "$@"
	;;
probe)
	python3 $T/probe.py check "$@"
	;;
publish)
	T0=$(date +%s.%N)
	if [ $# -gt 0 ]; then
		set -- $(python3 $T/rawstore.py variants "$@")  # what run <ids> re-simmed
		python3 $T/rawstore.py lengths  # and all of it at the main fight length, or it'd be recorded current
	fi
	python3 $T/probe.py audit "$@"  # after a probe check: its audit builds must come out unchanged (exits 1 if not)
	PASSED=$(python3 $T/probe.py passed "$@")  # the builds it cleared, recorded below without sims
	python3 $T/tankheal.py probe audit  # after a bench probe check: the same for the Tanking and Healing presets
	BENCH_PASSED=$(python3 $T/tankheal.py probe passed)
	python3 $T/rawstore.py prune  # removed presets: their outputs, packs and sample fights
	rm -rf data
	python3 $T/build_data.py >build_data.log || { tail -20 build_data.log; exit 1; }
	# the sample fights of the re-simmed builds; the event lookups always cover every build's fights
	if [ $# -gt 0 ]; then
		python3 $T/events.py --data "$DASH_DIR/data" --out "$R/ui/dps_report/data/events" "$@"
	else
		python3 $T/events.py --data "$DASH_DIR/data" --out "$R/ui/dps_report/data/events" --lookups-only
	fi
	python3 $T/tankheal.py build >tankheal.log || { tail -20 tankheal.log; exit 1; }  # the tank_* and heal_* datasets
	python3 $T/rawstore.py copy
	BENCHED=$(python3 $T/tankheal.py fresh)  # the Tanking and Healing modes simmed since the last publish
	# before anything is recorded: every build outside the re-simmed ids keeps origin/master's rows (a stale $DASH_DIR
	# once republished old numbers for unrelated builds). DASH_GUARD_SKIP=<reason> when the change is meant to.
	git -C "$R" fetch -q origin master 2>/dev/null || echo "publish: fetch failed; checking against the local origin/master"
	python3 $T/publish_guard.py --base "${DASH_GUARD_BASE:-origin/master}" --bench "$BENCHED" "$@"
	if [ $# -gt 0 ]; then (cd "$R" && node tools/dps_report/stale.mjs --record "$@" --iterations 20000 ${SIM_COMMIT:+--commit $SIM_COMMIT}); fi
	if [ -n "$BENCHED" ]; then
		(cd "$R" && node tools/dps_report/stale.mjs --record-bench $BENCHED --iterations 1000 ${SIM_COMMIT:+--commit $SIM_COMMIT})
		python3 $T/tankheal.py pack && python3 $T/tankheal.py fresh --clear
	fi
	if [ -n "$PASSED" ]; then (cd "$R" && node tools/dps_report/stale.mjs --record $PASSED --by probe ${SIM_COMMIT:+--commit $SIM_COMMIT}); fi
	if [ -n "$BENCH_PASSED" ]; then (cd "$R" && node tools/dps_report/stale.mjs --record-bench $BENCH_PASSED --by probe ${SIM_COMMIT:+--commit $SIM_COMMIT}); fi
	rm -f probe_audit.json probe_check/bench/*/audit.json
	# only the re-simmed builds' packs: the others are already the outputs they were made from
	if [ $# -gt 0 ]; then python3 $T/rawstore.py pack "$@"; fi
	python3 $T/changes.py build  # the Changes tab: the live update against the report's new data
	python3 $T/timing_cli.py phase publish $T0
	python3 $T/publish_guard.py --stale  # no build and no Tanking or Healing preset left stale (DASH_ALLOW_STALE=<reason>)
	echo "next: give the live update public lines for what changed (changes.py check, then changes.py build), check the report (make dps-report-artifact), commit ui/dps_report, tools/dps_report/raw and tools/dps_report/changes together, push, then deploy"
	;;
plan | run | resume)
	tankheal_on() { if [ -n "${TANKHEAL:-}" ]; then [ "$TANKHEAL" != 0 ]; else [ $# -eq 0 ]; fi; }  # TANKHEAL if set
	if [ $# -gt 0 ]; then set -- $(python3 $T/rawstore.py variants "$@"); fi
	ALL=$(ids "$@")
	# Every build must be simmed at one main fight length (dashpaths.py MAIN_SECS). What this run leaves as it is must be
	# at that length already: for resume that's every build with an output, for run and plan the builds it doesn't name.
	if [ "$cmd" = resume ]; then
		python3 $T/rawstore.py lengths $(for i in $ALL; do [ -e out/$i.json ] || echo $i; done)
	else
		python3 $T/rawstore.py lengths $ALL
	fi
	if [ "$cmd" != plan ]; then  # the binaries must match the code (build_bins.py), checked before the clean deletes anything
		python3 $T/build_bins.py guard --what "pipeline.sh $cmd" --bin "${DASH_BIN:-$DASH_DIR/bin}" \
			--need wowsimcli dashstats $(tankheal_on "$@" && echo tankbench healbench) \
			--mark $ALL $([ "$cmd" = run ] && echo --clear)
	fi
	if [ "$cmd" = run ]; then python3 $T/rawstore.py clean $ALL; fi
	BASE=$(for i in $ALL; do python3 -c "import json,sys; m = json.load(open('req/$i.meta.json')); sys.exit(0 if m.get('duty') or m.get('pet') or m.get('longCd') else 1)" || echo $i; done)
	MANA=$(for i in $ALL; do case $i in warrior__* | rogue__*) ;; *) echo $i ;; esac; done)
	python3 - $BASE <<EOF
import os, sys
sys.path.insert(0, '$T')
import run_races, run_assumptions, weights, json
base = sys.argv[1:]
w = sum(len(weights.stat_list(json.load(open(f'req/{b}.meta.json')))[1]) + 2 for b in base)
r = sum(1 for b in base if not json.load(open(f'req/{b}.meta.json')).get('encounter') for _ in run_races.tasks(b))
a = sum(1 for b in base for _ in run_assumptions.tasks(b))
import glob
W = {'hunter': 12.1, 'warrior': 9.6, 'rogue': 6.5, 'warlock': 5.4, 'shaman': 4.7, 'mage': 4.4, 'druid': 4.3, 'paladin': 4.2, 'priest': 2.5}
cost = lambda i: W.get(i.split('__')[0], 4) * (0.35 if any(json.load(open(f'req/{i}.meta.json')).get(k) for k in ('duty', 'pet', 'longCd')) else 1)
every = [os.path.basename(p)[:-10] for p in glob.glob('req/*.meta.json')]
# the whole 68-build set: 310 core-minutes on the 2026-11-04 full run (timing.py; the tank and healer step, about
# 45 min wall, isn't counted)
eta = 310 * sum(cost(i) for i in '$ALL'.split()) / sum(cost(i) for i in every) / os.cpu_count()
print(f'plan: $(echo $ALL | wc -w) builds; weights {w} sims, races {r}, assumption combos {a}, mana $(echo $MANA | wc -w) builds; '
      f'about {eta:.0f} min on {os.cpu_count()} cores')
EOF
	[ "$cmd" = plan ] && exit 0
	# resume skips what a stopped run finished: run_build.py and mana_curves.py --force redo a build whatever is there,
	# and ablate.py redoes every build it is given; the other steps skip done work themselves
	RB=$ALL MANA_FORCE=--force ABL=$BASE
	if [ "$cmd" = resume ]; then
		RB=$(for i in $ALL; do [ -e out/$i.json ] || echo $i; done)
		MANA_FORCE=
		ABL=$(python3 -c "import json,os,sys; d=json.load(open('abl/ablate.json'))['builds'] if os.path.exists('abl/ablate.json') else {}; print(' '.join(b for b in sys.argv[1:] if b not in d))" $BASE)
	fi
	# what every sim costs: the binaries run through timing_cli.py, which logs each call's CPU and wall time to
	# timing/<start>.jsonl (with a line per step below); timing.py sums it up at the end
	REAL_BIN=$(cd "${DASH_BIN:-$DASH_DIR/bin}" && pwd)
	mkdir -p timing/bin
	for b in wowsimcli dashstats tankbench healbench; do
		rm -f timing/bin/$b
		if [ -e "$REAL_BIN/$b" ]; then ln -s "$T/timing_cli.py" timing/bin/$b; fi
	done
	export TIMING_REAL_BIN=$REAL_BIN DASH_BIN=$DASH_DIR/timing/bin TIMING_LOG=$DASH_DIR/timing/$(date -u +%Y%m%dT%H%M%SZ).jsonl
	python3 -c 'import json, os, sys; print(json.dumps({"start": sys.argv[1], "P": int(sys.argv[2]), "cores": os.cpu_count(), "ids": sys.argv[3].split(), "base": sys.argv[4].split()}))' \
		"$cmd" "$P" "$ALL" "$BASE" >"$TIMING_LOG"
	mark() {  # a step starts: its time on screen and in the log, and the step the log's sims count under
		echo "== $1 $(date -u +%H:%M:%S)"
		export TIMING_STEP=$1
		echo "{\"mark\": \"$1\", \"t\": $(date +%s.%N)}" >>"$TIMING_LOG"
	}
	mark run_build
	[ -n "$RB" ] && echo $RB | tr ' ' '\n' | xargs -P$P -n1 python3 $T/run_build.py
	# run_build's "(published ...)" is the request's verify.py note, which can be older than the report: compare with
	# the DPS the report shows (its data, builds.json)
	[ -n "$RB" ] && ROOT="$T/../.." python3 - $RB <<-'PY'
		import json, os, sys
		rep = {b['id']: b['dps'] for b in json.load(open(os.path.join(os.environ['ROOT'], 'ui/dps_report/data/builds.json')))}
		for bid in sys.argv[1:]:
		    new = json.load(open(os.path.join(os.environ['DASH_DIR'], 'out', bid + '.json')))['main']['dps']
		    old = rep.get(bid)
		    print(f"{bid}: {new:.1f} against the report's {old:.1f}" if old is not None else f"{bid}: {new:.1f} (new to the report)")
	PY
	mark weights
	# a run of duty or pet variants alone has no base ids, and these steps given none would run every request
	[ -n "$BASE" ] && echo $BASE | tr ' ' '\n' | xargs -P$P -n1 python3 $T/weights.py
	mark races
	[ -n "$BASE" ] && python3 $T/run_races.py $BASE | tail -3
	mark mana
	[ -n "$MANA" ] && PAR=$P python3 $T/mana_curves.py $MANA_FORCE $MANA | tail -3
	mark ablate
	[ -n "$ABL" ] && ABL_MERGE=1 PAR=$P python3 $T/ablate.py $ABL | tail -1
	mark assumptions
	[ -n "$BASE" ] && PAR=$P python3 $T/run_assumptions.py $BASE | tail -2
	mark probe  # these sims at a tenth of their iterations, kept in the packs for the next probe check
	PROBE_P=$P python3 $T/probe.py run $ALL
	if tankheal_on "$@"; then  # a full run (or TANKHEAL=1): the Tanking and Healing modes too
		mark tankheal
		TH=tank\ heal
		if [ "$cmd" = resume ]; then TH=$(for m in tank heal; do [ -e $m/.fresh ] || echo $m; done); fi
		[ -n "$TH" ] && TANKHEAL_BIN=$DASH_BIN python3 $T/tankheal.py run $TH $([ "$cmd" = resume ] && echo --resume)
	fi
	mark done
	python3 $T/timing.py "$TIMING_LOG"
	echo "next: pipeline.sh publish" $ALL  # every id it ran: a bare publish records, packs and samples none of them
	;;
bins)
	python3 $T/build_bins.py "$@"
	;;
tankheal)
	TANKHEAL_BIN=${TANKHEAL_BIN:-${DASH_BIN:-$DASH_DIR/bin}} python3 $T/tankheal.py run "$@"
	echo "next: pipeline.sh publish"
	;;
benchprobe)
	TANKHEAL_BIN=${TANKHEAL_BIN:-${DASH_BIN:-$DASH_DIR/bin}} python3 $T/tankheal.py probe check "$@"
	;;
shard)
	python3 $T/parallel.py shard "$@"  # each build with its variants, balanced by cost (parallel.dps_shards)
	;;
pack)
	tgz=$1; shift
	tmp=$(mktemp -d)
	python3 - "$tmp" "$@" <<'EOF'
import json, os, shutil, sys
tmp, ids = sys.argv[1], set(sys.argv[2:])
for d, ext in (('out', '.json'), ('names', '.tsv'), ('weights', '.json'), ('mana', '.json'), ('probe', '.json')):
    for i in ids:
        if os.path.exists(f'{d}/{i}{ext}'):
            os.makedirs(f'{tmp}/{d}', exist_ok=True); shutil.copy(f'{d}/{i}{ext}', f'{tmp}/{d}/')
for f in ('rv/results.jsonl', 'asm/results.jsonl'):
    if os.path.exists(f):
        os.makedirs(os.path.dirname(f'{tmp}/{f}'), exist_ok=True)
        open(f'{tmp}/{f}', 'w').writelines(l for l in open(f) if json.loads(l)['build'] in ids)
if os.path.exists('abl/ablate.json'):
    a = json.load(open('abl/ablate.json')); a['builds'] = {b: x for b, x in a['builds'].items() if b in ids}
    os.makedirs(f'{tmp}/abl'); json.dump(a, open(f'{tmp}/abl/ablate.json', 'w'))
EOF
	tar -czf "$tgz" -C "$tmp" . && rm -rf "$tmp" && echo "packed $# builds into $tgz"
	;;
unpack)
	tmp=$(mktemp -d); tar -xzf "$1" -C "$tmp"
	python3 - "$tmp" "$T" <<'EOF'
import glob, json, os, shutil, sys
tmp = sys.argv[1]
sys.path.insert(0, sys.argv[2])
import build_bins, rawstore
ids = {os.path.basename(p)[:-5] for p in glob.glob(f'{tmp}/out/*.json')}
# first what run does before it sims them: drop these builds from every raw output (rawstore.py clean) and their
# DASH_ALLOW_BIN_MISMATCH records (build_bins.py guard --clear), so nothing of an earlier sim of them stays behind
rawstore.clean(ids)
build_bins.clear_builds(ids)
for d in ('out', 'names', 'weights', 'mana', 'probe'):
    for p in glob.glob(f'{tmp}/{d}/*'):
        os.makedirs(d, exist_ok=True); shutil.copy(p, d)
for f in ('rv/results.jsonl', 'asm/results.jsonl'):
    if os.path.exists(f'{tmp}/{f}'):
        new = open(f'{tmp}/{f}').readlines(); got = {json.loads(l)['build'] for l in new}
        old = [l for l in open(f)] if os.path.exists(f) else []
        os.makedirs(os.path.dirname(f), exist_ok=True)
        open(f, 'w').writelines([l for l in old if json.loads(l)['build'] not in got] + new)
if os.path.exists(f'{tmp}/abl/ablate.json'):
    a = json.load(open(f'{tmp}/abl/ablate.json'))
    if os.path.exists('abl/ablate.json'):
        old = json.load(open('abl/ablate.json')); old['builds'].update(a['builds']); a = old
    os.makedirs('abl', exist_ok=True); json.dump(a, open('abl/ablate.json', 'w'), indent=1)
print(f'merged {len(ids)} builds')
EOF
	rm -rf "$tmp"
	;;
*)
	sed -n '2,25p' "$0"; exit 1 ;;
esac
