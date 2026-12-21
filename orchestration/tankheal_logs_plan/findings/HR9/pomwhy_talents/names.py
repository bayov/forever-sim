import pandas as pd,pickle,collections,json
D='/home/user/.cache/wow-data/wago/1.60.1.71346/'
import os
D=os.path.expanduser('~/.cache/wow-data/wago/1.60.1.71346/')
ent=pd.read_csv(D+'TraitNodeEntry.csv').set_index('ID')
df=pd.read_csv(D+'TraitDefinition.csv').set_index('ID')
sn=pd.read_csv(D+'SpellName.csv').set_index('ID')
def nm(e):
    try:
        sp=df.loc[ent.loc[e,'TraitDefinitionID'],'SpellID']; return sp,sn.loc[sp,'Name_lang']
    except Exception: return None,None
segs=pickle.load(open('segs.pkl','rb'))
c=collections.Counter()
for s in segs.values():
    if s['pom'][0]>0:
        for n,e,r in s['tal']: c[(n,e)]+=1
out={}
for (n,e),k in sorted(c.items(),key=lambda x:-x[1]):
    out[(n,e)]=nm(e)
    print(n,e,k,out[(n,e)], ent.loc[e,'MaxRanks'] if e in ent.index else None)
pickle.dump(out,open('names.pkl','wb'))
