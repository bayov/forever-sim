import pickle,collections,math,pandas as pd,os
pri=pickle.load(open('pri.pkl','rb'))
D=os.path.expanduser('~/.cache/wow-data/wago/1.60.1.71346/')
isp=pd.read_csv(D+'ItemSparse.csv',low_memory=False)
print(list(isp.columns)[:12])
name=dict(zip(isp['ID'],isp['Display_lang']))
def gap(g):
    pn=sum(s['pom'][0] for s in g);pc=sum(s['pom'][1] for s in g);rn=sum(s['ref'][0] for s in g);rc=sum(s['ref'][1] for s in g)
    if pn<100 or rn<100: return None
    p=pc/pn;r=rc/rn;return pn,100*(p-r),196*math.sqrt(p*(1-p)/pn+r*(1-r)/rn)
items=collections.Counter()
for s in pri:
    for i in set(s['items']): items[i]+=1
res=[]
for i,c in items.items():
    if i==0: continue
    w=[s for s in pri if i in s['items']];wo=[s for s in pri if i not in s['items']]
    gw=len({s['pre'][0] for s in w});go=len({s['pre'][0] for s in wo})
    a=gap(w);b=gap(wo)
    if a and b and gw>=2 and go>=2:
        z=(a[1]-b[1])/math.sqrt((a[2]/1.96)**2+(b[2]/1.96)**2)
        res.append((z,i,name.get(i),gw,a[0],round(a[1],1),b[0],round(b[1],1)))
res.sort(reverse=True)
for r in res[:15]+res[-8:]: print(r)
pickle.dump(items,open('items.pkl','wb'))
