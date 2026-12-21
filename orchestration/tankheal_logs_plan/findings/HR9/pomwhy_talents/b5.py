import pandas as pd,os,pickle,json,collections,re
D=os.path.expanduser('~/.cache/wow-data/wago/1.60.1.71346/')
items=pickle.load(open('items.pkl','rb')) # Counter itemid->segments
ci=json.load(open('ci.json'))
worn=set(items)|{g for x in ci for g in x['gear']}
ix=pd.read_csv(D+'ItemXItemEffect.csv');ie=pd.read_csv(D+'ItemEffect.csv').set_index('ID')
sp=pd.read_csv(D+'Spell.csv',low_memory=False)
print(sp.columns.tolist()[:6])
desc=dict(zip(sp.ID,sp.Description_lang.fillna('')))
sn=pd.read_csv(D+'SpellName.csv').set_index('ID')['Name_lang']
isp=pd.read_csv(D+'ItemSparse.csv',low_memory=False);iname=dict(zip(isp.ID,isp.Display_lang))
hit=[]
for _,r in ix[ix.ItemID.isin(worn)].iterrows():
    e=ie.loc[r.ItemEffectID] if r.ItemEffectID in ie.index else None
    if e is None: continue
    s=int(e.SpellID);d=str(desc.get(s,''))
    if re.search(r'crit|Prayer|Holy spell|healing spell',d,re.I): hit.append((r.ItemID,iname.get(r.ItemID),s,sn.get(s),d[:140]))
for h in hit: print(h)
print(len(worn),'worn items;',len(hit),'with crit/prayer text')
pickle.dump(hit,open('hit.pkl','wb'))
# also spells whose text mentions Prayer of Healing crit among ALL item effects
allh=[]
for _,r in ix.iterrows():
    e=ie.loc[r.ItemEffectID] if r.ItemEffectID in ie.index else None
    if e is None: continue
    d=str(desc.get(int(e.SpellID),''))
    if re.search(r'Prayer of (Healing|Mending)',d,re.I) or re.search(r'critical strike chance of (your )?(Holy|healing)',d,re.I): allh.append((r.ItemID,iname.get(r.ItemID),d[:120]))
print('ALL items with Prayer/Holy-crit text',len(allh));[print(a) for a in allh[:15]]
