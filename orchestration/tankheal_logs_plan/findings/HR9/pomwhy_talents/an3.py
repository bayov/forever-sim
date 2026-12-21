import pickle,collections,math,numpy as np
pri=pickle.load(open('pri.pkl','rb'))
print(collections.Counter(s['crit'] for s in pri).most_common(40))
# also other fields: int and spell power? print fields variance
# binned by crit rating
bins=[(0,10),(10,20),(20,30),(30,45),(45,60),(60,200)]
for a,b in bins:
    g=[s for s in pri if a<=s['crit']<b]
    pn=sum(s['pom'][0] for s in g);pc=sum(s['pom'][1] for s in g);rn=sum(s['ref'][0] for s in g);rc=sum(s['ref'][1] for s in g)
    dn=sum(s['direct'][0] for s in g);dc=sum(s['direct'][1] for s in g);nn=sum(s['renew'][0] for s in g);nc=sum(s['renew'][1] for s in g)
    if pn: print((a,b),len(g),'pom',pn,round(100*pc/pn,1),'ref',rn,round(100*rc/rn,1),'direct',dn,round(100*dc/max(dn,1),1),'renew',nn,round(100*nc/max(nn,1),1),'gap',round(100*(pc/pn-rc/rn),1))
# weighted regression per segment
def wls(x,y,w):
    x=np.array(x,float);y=np.array(y,float);w=np.array(w,float)
    X=np.c_[np.ones_like(x),x];W=np.diag(w)
    cov=np.linalg.inv(X.T@W@X);b=cov@X.T@W@y
    r=y-X@b;s2=(w*r**2).sum()/(len(x)-2)
    return b, np.sqrt(np.diag(cov)*s2)
# per segment: crit rating vs rates (rating -> % : need conv). weights n
for key in ('pom','ref'):
    g=[s for s in pri if s[key][0]>=20]
    b,se=wls([s['crit'] for s in g],[100*s[key][1]/s[key][0] for s in g],[s[key][0] for s in g])
    print(key,'rate = %.2f + %.3f*rating se'%(b[0],b[1]),se.round(3),len(g))
# regress PoM on ref rate across priests (guid-level)
byg=collections.defaultdict(lambda:[0,0,0,0,[]])
for s in pri:
    k=s['pre'][0]
    byg[k][0]+=s['pom'][0];byg[k][1]+=s['pom'][1];byg[k][2]+=s['ref'][0];byg[k][3]+=s['ref'][1];byg[k][4].append(s['crit'])
g=[v for v in byg.values() if v[0]>=100 and v[2]>=200]
print('priests',len(byg),'with enough',len(g))
x=[v[3]/v[2]*100 for v in g];y=[v[1]/v[0]*100 for v in g];w=[1/(0.25/v[0]*1e4*0.0+ (v[1]/v[0]*(1-v[1]/v[0])/v[0]*1e4)+(v[3]/v[2]*(1-v[3]/v[2])/v[2]*1e4)) for v in g]
b,se=wls(x,y,[v[0] for v in g]);print('PoM% on priest ref% slope',b,se)
b,se=wls([np.mean(v[4]) for v in g],y,[v[0] for v in g]);print('PoM% on rating',b,se)
b,se=wls([np.mean(v[4]) for v in g],x,[v[2] for v in g]);print('ref% on rating',b,se)
