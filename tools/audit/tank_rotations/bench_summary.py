import glob,os,re,statistics as st
import os; B=os.environ.get('AUDIT_WORK','/tmp/audit-work')+'/tank_rotations/base/'
# a request's setup, and tankbench's column of it (tankscore.Setups)
W={'max_threat':'Max threat','balanced':'Balanced','max_survival':'Max survival','max_dps':'Max DPS'}
def table(f):
    """tankbench's rows by column name: the columns move when it gains one."""
    rows = [[x.strip() for x in l.strip().strip('|').split('|')] for l in open(f) if l.startswith('| ')]
    return [dict(zip(rows[0], r)) for r in rows[1:]] if rows else []
def num(s):
    m=re.match(r'\s*(-?[\d.]+)(?:\s*±\s*([\d.]+))?',s)
    return (float(m.group(1)),float(m.group(2)) if m.group(2) else None) if m else (None,None)
rows=[];bosses=[]
for f in sorted(glob.glob(B+'*.txt')):
    req,boss=os.path.basename(f)[:-4].split('__')
    c=next(r for r in table(f) if r['Build']==req)
    k=next((k for k in W if req.endswith(k)),None)
    w=k or 'balanced'; i=W[w]
    sc,err=num(c[i]) if c[i]!='none' else (None,None)
    sd=num(c['SafeDPS'])[0]; hn=num(c['Healing needed'])[0]; df=num(c['Death floor'])[0]
    rows.append(dict(request=req,boss=boss,setup=w+('' if k else '*'),score=sc,score_err=err,safe_dps=sd,tps=num(c['TPS'])[0],dtps=num(c['DTPS'])[0],healing_needed=hn,death_floor=df,tmi=num(c['TMI'])[0],death_pct=num(c['Death'])[0],biggest_hit=num(c['Biggest hit'])[0],dps=num(c['DPS'])[0]))
cols=['request','boss','setup','score','score_err','safe_dps','tps','dtps','healing_needed','death_floor','tmi','death_pct','biggest_hit','dps']
def fmt(v): return '' if v is None else (f'{v:.1f}' if isinstance(v,float) else str(v))
out=['# master '+os.environ.get('BENCH_MASTER','?')+', 1000 iterations, default seed, date '+os.environ.get('BENCH_DATE','?')+'. tankbench -iters 1000 -encounter tools/encounters/<boss>.json tools/tankbench/req/<request>.json','# setup = the one the request name ends in; score = tankbench\'s column of it, on the goals its class uses (tools/rotopt/phase0_specs.json), in points; * = legacy request, Balanced assumed. scoring_mean = mean of the scored bosses (all four Hyjal files since 2026-12-13; before, the 6 Classic bosses without ragnaros); "none" = no healing saves it.','\t'.join(cols)]
order=['gharalis','kathris','dusksong','anara','broodlord','chromaggus','golemagg','magmadar','onyxia','vaelastrasz','ragnaros']
for req in sorted({r['request'] for r in rows}):
    rr=sorted([r for r in rows if r['request']==req],key=lambda r:order.index(r['boss']) if r['boss'] in order else 9)
    for r in rr: out.append('\t'.join(fmt(r[c]) for c in cols))
    s=[r for r in rr if r['boss']!='ragnaros']; m=dict(rr[0]); m['boss']='scoring_mean'
    for c in cols[3:]:
        v=[r[c] for r in s if r[c] is not None]
        m[c]=sum(v)/len(v) if len(v)==len(s) or c=='score_err' else None
    if m['score_err'] is not None: m['score_err']=None
    out.append('\t'.join(fmt(m[c]) for c in cols))
open(os.environ.get('AUDIT_REPO','.')+'/orchestration/audit/ref/tank_bench/summary.tsv','w').write('\n'.join(out)+'\n')
