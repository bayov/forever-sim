# /// script
# requires-python = ">=3.10"
# ///
"""What the logged Priest healers did, by level band (docs/dungeon_healing_design.md, phase 4).

Reads the pull files of extract.py (~/.cache/forever-sim/dungeon_pulls) and, for the visits a
Priest healed, splits them by route (D: the healer cast Penance, H: it didn't) and prints, by band
of the visit's level: the healing by spell with its overheal, the healing by rank, the healer's
mana at each pull's start and end and what a pull cost, and how its mana rose in the gaps between
pulls. The logs have no drink auras, so a rise of over 15% (or 30%) of its mana in a gap stands
for a drink.

    uv run tools/dungeon_logs/logged_priests.py

`dungeonbench -validate` prints the same for our Priest at the logged levels.
"""
import json, re, collections, statistics as st, sys, os
src=open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..', 'sim', 'priest', 'healing.go')).read()
ranks={}  # id -> (family, rank, learn)
for fam,var in [('Lesser Heal','LesserHealRanks'),('Heal','HealRanks'),('Greater Heal','GreaterHealRanks'),('Flash Heal','FlashHealRanks'),('Prayer of Healing','PrayerOfHealingRanks'),('Renew','RenewRanks'),('Power Word: Shield','PowerWordShieldRanks'),('Prayer of Mending','PrayerOfMendingRanks'),('Holy Nova','HolyNovaRanks')]:
    body=src.split('var %s = []healRank{'%var)[1].split('\n}')[0]
    rows=re.findall(r'\{(\d+), ([\d.]+), [\d.]+, [\d.]+, (\d+),',body)
    for i,(sid,b,l) in enumerate(rows): ranks[int(sid)]=(fam,i+1,int(l))
learn=collections.defaultdict(list)
for sid,(f,r,l) in ranks.items(): learn[f].append((r,l))
def top(f,level):
    return max([r for r,l in learn[f] if l<=level] or [0])
D=os.path.expanduser('~/.cache/forever-sim/dungeon_pulls')
idx=json.load(open(D+'/index.json'))
def band(l): return '10' if l<20 else '20' if l<30 else '30' if l<40 else '40' if l<50 else '50+'
B=collections.defaultdict(lambda: dict(eff=collections.Counter(),over=collections.Counter(),rk=collections.defaultdict(collections.Counter),casts=collections.Counter(),
    pulls=0,visits=0,deaths=0,secs=0,manaStart=[],manaEnd=[],spent=[],gapRate=[],bigRise=0,gaps=0,gapSecs=0,riseSecs=0,levels=[],maxmana=[]))
for e in idx:
    if e['healer_class']!='Priest' or not e['level']: continue
    v=json.load(open(f"{D}/visits/{e['id']}.json"))
    if v['healer'] is None: continue
    h=v['members'][v['healer']]; L=h['level'] or e['level']
    kind='D' if any('Penance' in h[3] for p in v['pulls'] for h in p['heals']) else 'H'
    bb=[B[band(e['level'])],B[kind+band(e['level'])]]
    for b in bb: b['visits']+=1; b['levels'].append(L); b['deaths']+=len(v['deaths']); b['secs']+=v['duration']; b['maxmana'].append(st.median([m[2] for m in v['mana'] if m[2]] or [0]))
    ps=v['pulls']
    for i,p in enumerate(ps):
     for b in bb:
        b['pulls']+=1
        for at,tg,sid,name,amt,ov,crit in p['heals']:
            fam=ranks.get(sid,(name,0,0))[0]
            if 'Penance' in name: fam='Penance'
            if 'Mending' in name: fam='Prayer of Mending'
            b['eff'][fam]+=amt-ov; b['over'][fam]+=ov
            if sid in ranks and fam not in ('Prayer of Mending',):
                r=ranks[sid][1]; t=top(fam,L); d=t-r
                b['rk'][fam]['r%d'%r]+=amt-ov
        mb,ma=p['mana_before'],p['mana_after']
        if mb and ma and mb[2] and ma[2]:
            b['manaStart'].append(mb[1]/mb[2]); b['manaEnd'].append(ma[1]/ma[2]); b['spent'].append((mb[1]-ma[1])/mb[2])
        if i+1<len(ps) and ma and ps[i+1]['mana_before'] and ma[2]:
            nb=ps[i+1]['mana_before']; g=p['gap_after'] or 0
            rise=(nb[1]-ma[1])/ma[2]; b['gaps']+=1; b['gapSecs']+=g
            if g>0: b['gapRate'].append(rise/g)
            if rise>0.3: b['bigRise']+=1; b['riseSecs']+=g
            if rise>0.15: b['midRise']=b.get('midRise',0)+1
def q(xs,p): xs=sorted(xs); return xs[int(p*(len(xs)-1))] if xs else float('nan')
for k in [x+y for x in ['H','D'] for y in ['10','20','30','40','50+']]:
    if k not in B: continue
    b=B[k]; tot=sum(b['eff'].values()); ov=sum(b['over'].values())
    print(f"== band {k}: {b['visits']} visits, {b['pulls']} pulls, healer lvl {min(b['levels'])}-{max(b['levels'])}, deaths {b['deaths']} ({b['deaths']/b['secs']*3600:.1f}/h of {b['secs']/3600:.1f} h), max mana med {st.median(b['maxmana']):.0f}")
    print('  mix: '+', '.join(f"{f} {100*x/tot:.0f}% (oh {100*b['over'][f]/(x+b['over'][f]):.0f}%)" for f,x in b['eff'].most_common() if x/tot>=0.01)+f"; overheal all {100*ov/(tot+ov):.0f}%")
    print('  healing by rank: '+'; '.join(f"{f}: "+' '.join(f"{kk} {100*c/sum(cc.values()):.0f}%" for kk,c in sorted(cc.items(),key=lambda t:-int(t[0][1:])) if c>=0.05*sum(cc.values())) for f,cc in b['rk'].items() if sum(cc.values())>=0.02*tot))
    print(f"  mana start of pull p25/med/p75 {q(b['manaStart'],.25):.2f}/{q(b['manaStart'],.5):.2f}/{q(b['manaStart'],.75):.2f}; end {q(b['manaEnd'],.25):.2f}/{q(b['manaEnd'],.5):.2f}/{q(b['manaEnd'],.75):.2f}; spent/pull med {q(b['spent'],.5):.2f} mean {st.mean(b['spent']):.2f}")
    print(f"  gaps {b['gaps']}, median gap {b['gapSecs']/max(1,b['gaps']):.0f}s mean; rise>15% in {b.get('midRise',0)}, >30% in {b['bigRise']} gaps ({100*b['bigRise']/max(1,b['gaps']):.0f}%), {b['riseSecs']/b['secs']*3600:.0f} s/h in those gaps; gap regen %/s med {100*q(b['gapRate'],.5):.2f} p75 {100*q(b['gapRate'],.75):.2f}")
