#!/usr/bin/env python3
"""tank_fairness: each variant (<preset>@<tag>) against its base preset at the same seed, six-boss mean,
at the preset's own setup. usage: paired.py <dir> [min_gain]   (dir holds bench.sh output of bases and variants)"""
import glob,os,re,sys
# a preset's setup, and tankbench's column of it (tankscore.Setups); '-' in a column its class has no setup for
W={'max_threat':'Max threat','balanced':'Balanced','max_survival':'Max survival','max_dps':'Max DPS'}
def table(f):
    """tankbench's rows by column name: the columns move when it gains one."""
    rows = [[x.strip() for x in l.strip().strip('|').split('|')] for l in open(f) if l.startswith('| ')]
    return [dict(zip(rows[0], r)) for r in rows[1:]] if rows else []
def num(s):
    m=re.match(r'\s*(-?[\d.]+)',s); return float(m.group(1)) if m else None
d=sys.argv[1]; mn=float(sys.argv[2]) if len(sys.argv)>2 else -1e9; S={}
for f in glob.glob(d+'/*__*.txt'):
    req,boss=os.path.basename(f)[:-4].rsplit('__',1)
    c=next(iter(table(f)),None)
    if not c: continue
    S.setdefault(req,{})[boss]=[num(c.get(k,'-')) for k in (*W.values(),'TPS','DTPS')]
out=[]
for req,bb in S.items():
    if '@' not in req: continue
    base,tag=req.split('@',1); B=S.get(base)
    if not B: continue
    k=next(k for k in W if k in base); i=list(W).index(k)
    bosses=[b for b in bb if b in B]
    if len(bosses)<6: continue
    g=sum(bb[b][i]-B[b][i] for b in bosses)/len(bosses)
    alls=[float('nan') if any(bb[b][j] is None or B[b][j] is None for b in bosses) else sum(bb[b][j]-B[b][j] for b in bosses)/len(bosses) for j in range(len(W)+2)]
    if g>=mn: out.append((base,g,tag,alls))
for base,g,tag,a in sorted(out,key=lambda x:(x[0],-x[1])):
    print('%-32s %-38s own %+7.1f | MT %+7.1f Bal %+7.1f MS %+7.1f MD %+7.1f TPS %+6.1f DTPS %+6.1f'%(base,tag,g,*a))
