import pickle,collections,math
res=pickle.load(open('spells.pkl','rb'));segs=pickle.load(open('segs.pkl','rb'))
names=pickle.load(open('names.pkl','rb'));nm={e:v[1] for (n,e),v in names.items()}
info={}
for k,s in segs.items():
    if s['pom'][0]==0: continue
    t={nm.get(e,e):r for n,e,r in s['tal']}
    info[k]=dict(int=int(s['pre'][5]),rat=int(s['pre'][10]),hs=t.get('Holy Specialization',0),dt=s['date'])
for name in ('Flash Heal','Greater Heal','Heal','Lesser Heal','Prayer of Healing','Prayer of Mending','Holy Nova'):
  for variant in ('base+rat','base+rat+HS'):
    n=c=0;pred=0
    for (seg,sp,iff,slf),v in res.items():
        if sp!=name or seg not in info or iff: continue
        i=info[seg];p=i['int']/59.5+i['rat']/7+(i['hs'] if 'HS' in variant else 0)
        n+=v[0];c+=v[1];pred+=v[0]*p
    if n: print(name,variant,'n',n,'obs %.1f'%(100*c/n),'pred %.1f'%(pred/n),'diff %.1f'%(100*c/n-pred/n))
# check intellect values
print(sorted({i['int'] for i in info.values()})[:20])
