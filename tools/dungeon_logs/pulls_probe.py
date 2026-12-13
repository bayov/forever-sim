"""Probe: cut a dungeon visit of a Forever combat log into pulls (no hostile damage on the party
for GAP seconds ends a pull) and print incoming damage, heals and mobs per pull.

Written to check the data for docs/dungeon_healing_design.md. Phase 0 replaces it with the real
extractor. Field offsets are past the 19-field advanced block (see the doc).

usage: python3 pulls_probe.py LOGFILE "M/D/YYYY HH:MM:SS" "M/D/YYYY HH:MM:SS" OUT.json [GAP=10]
LOGFILE is a name in ~/wow-combat-logs/forever/ (an .xz file)."""
import lzma,os,collections,sys,json
from clog import split,parse_ts
f,sa,sb,out=sys.argv[1:5]; GAP=float(sys.argv[5]) if len(sys.argv)>5 else 10
a=parse_ts(sa); b=parse_ts(sb)
def secs(ts): 
    d=parse_ts(ts); return d.timestamp()+float('0.'+ts.split('.')[1]) if '.' in ts else d.timestamp()
party={}   # guid->name
ev=[]      # (t, kind, ...)
mobs={}    # guid->(name,lvl,hp)
heal=[]; deaths=[]; mana={}
def toi(x):
    try: return int(x)
    except: return 0
with lzma.open(os.path.expanduser('~/wow-combat-logs/forever/'+f),'rt',errors='replace') as fh:
    for line in fh:
        sp=line.find('  ')
        try: t=parse_ts(line[:sp])
        except: continue
        if t<a: continue
        if t>b: break
        r=line[sp+2:]
        e=r[:r.index(',')]
        if not e.startswith(('SWING_DAMAGE','SPELL','RANGE','UNIT_DIED','DAMAGE_SHIELD','ENVIRONMENTAL')): continue
        if e=='SWING_DAMAGE_LANDED': continue
        p=split(r.rstrip('\n')); T=secs(line[:sp])
        if e=='UNIT_DIED':
            if p[5].startswith('Player-'): deaths.append((T,p[6].strip('"')))
            elif p[5].startswith('Creature-'): ev.append((T,'mobdie',p[5],p[6].strip('"')))
            continue
        if len(p)<9: continue
        sg,dg=p[1],p[5]
        try: sf=int(p[3],16); df=int(p[7],16)
        except: continue
        if sg.startswith('Player-') and sf&7 in(1,2): party[sg]=p[2].strip('"')
        if dg.startswith('Player-') and df&7 in(1,2): party[dg]=p[6].strip('"')
        base=9 if e.startswith('SWING') else 12
        if e=='ENVIRONMENTAL_DAMAGE': continue
        if e.startswith('SPELL') and not e.endswith(('DAMAGE','HEAL')): 
            # casts, auras: capture mob level and healer mana from advanced block
            if e in('SPELL_CAST_SUCCESS','SPELL_CAST_START') and len(p)>base+18 and p[base]==sg and sg.startswith('Player-'):
                mana[sg]=(T,toi(p[base+11]),toi(p[base+12]),p[base+10])
            continue
        if len(p)<base+20: continue
        ig=p[base]
        if ig.startswith('Creature-'):
            mobs[ig]=(p[base+0 and 2 if False else (2 if ig==sg else 6)].strip('"'),toi(p[base+18]),toi(p[base+3]))
        if e.endswith('_HEAL'):
            if sg in party or sg.startswith('Player-'):
                heal.append((T,sg,toi(p[base+19]),toi(p[base+21]),toi(p[base+22]) if len(p)>base+22 else 0))
                if ig==sg: mana[sg]=(T,toi(p[base+11]),toi(p[base+12]),p[base+10])
            continue
        if not e.endswith('DAMAGE'): continue
        amt=toi(p[base+19]); pre=toi(p[base+20]); ok=toi(p[base+21]); res=toi(p[base+23]); blk=toi(p[base+24]); ab=toi(p[base+25])
        sP=sg.startswith('Player-') and sf&7 in(1,2); dP=dg.startswith('Player-') and df&7 in(1,2)
        hostile_s = sg.startswith('Creature-') and not (sf&0x100) and not sP
        if dP and hostile_s:
            ev.append((T,'in',sg,p[2].strip('"'),dg,e,amt,pre,ok,res,blk,ab))
        elif sP and dg.startswith('Creature-') and not (df&0x100):
            ev.append((T,'out',dg,p[6].strip('"'),sg,e,amt))
            mobs.setdefault(dg,(p[6].strip('"'),0,0))
ev.sort(key=lambda x:x[0])
pulls=[];cur=None
for x in ev:
    if x[1]=='mobdie': continue
    if cur is None or x[0]-cur['last']>GAP:
        cur={'start':x[0],'last':x[0],'ev':[]}; pulls.append(cur)
    cur['last']=x[0]; cur['ev'].append(x)
nm=lambda g: party.get(g,g)
res=[]
for pu in pulls:
    inn=[x for x in pu['ev'] if x[1]=='in']; outd=[x for x in pu['ev'] if x[1]=='out']
    dur=max(pu['last']-pu['start'],1.0)
    dmg=collections.Counter(); sw=collections.Counter(); raw=collections.Counter(); mit=collections.Counter()
    for x in inn:
        dmg[nm(x[4])]+=x[6]; raw[nm(x[4])]+=x[7]; mit[nm(x[4])]+=x[9]+x[10]+x[11]
        if x[5]=='SWING_DAMAGE': sw[nm(x[4])]+=x[6]
    tank=sw.most_common(1)[0][0] if sw else None
    mg=set(x[2] for x in pu['ev'] if x[1]=='in')|set(x[2] for x in pu['ev'] if x[1]=='out')
    names=collections.Counter(mobs.get(g,(g,0,0))[0] for g in mg)
    lv=[mobs[g][1] for g in mg if g in mobs and mobs[g][1]]
    h=[x for x in heal if pu['start']-1<=x[0]<=pu['last']+1]
    hh=collections.Counter(); oh=collections.Counter()
    for x in h: hh[nm(x[1])]+=x[2]-x[3]; oh[nm(x[1])]+=x[3]
    res.append({'start':pu['start'],'dur':round(dur,1),'mobs':dict(names),'nmobs':len(mg),'mob_lvls':[min(lv),max(lv)] if lv else None,
      'taken':dict(dmg),'raw_pre_mitigation':dict(raw),'mitigated_fields':dict(mit),'melee_taken':dict(sw),'tank':tank,
      'tank_dtps':round(dmg[tank]/dur,1) if tank else 0,
      'other_dtps':round(sum(v for k,v in dmg.items() if k!=tank)/dur,1),
      'eff_heal':dict(hh),'overheal':dict(oh),'ours_out':sum(x[6] for x in outd)})
json.dump({'party':list(party.values()),'pulls':res,'deaths':[(round(t,1),n) for t,n in deaths],'mana_last':{nm(g):v for g,v in mana.items()}},open(out,'w'),indent=0)
print('party',party.values(),'pulls',len(res),'deaths',deaths)
