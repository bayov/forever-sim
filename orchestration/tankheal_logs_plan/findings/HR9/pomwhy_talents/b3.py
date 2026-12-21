import pickle,collections,math,numpy as np
res=pickle.load(open('spells.pkl','rb'));segs=pickle.load(open('segs.pkl','rb'))
names=pickle.load(open('names.pkl','rb'));nm={e:v[1] for (n,e),v in names.items()}
info={}
for k,s in segs.items():
    if s['pom'][0]==0: continue
    t={nm.get(e,e):r for n,e,r in s['tal']}
    info[k]=100*0+(int(s['pre'][5])/59.5+int(s['pre'][10])/7+t.get('Holy Specialization',0))/100
D={'Flash Heal','Greater Heal','Heal','Lesser Heal'}
# delta from direct
n=c=pr=0
for (seg,sp,iff,slf),v in res.items():
    if sp in D and seg in info and not iff: n+=v[0];c+=v[1];pr+=v[0]*info[seg]
delta=(c-pr)/n;print('direct n',n,'obs',c/n,'sheet',pr/n,'delta',delta)
# direct by self/other, and by spell
for sl in (True,False):
    n=c=pr=0
    for (seg,sp,iff,slf),v in res.items():
        if sp in D and seg in info and not iff and slf==sl: n+=v[0];c+=v[1];pr+=v[0]*info[seg]
    print('self' if sl else 'other',n,round(100*c/max(n,1),1),round(100*pr/max(n,1),1))
# IF direct
n=c=0
for (seg,sp,iff,slf),v in res.items():
    if sp in D and seg in info and iff: n+=v[0];c+=v[1]
print('direct with IF',n,c)
# pooled PoM+PoH
rows=[]
for (seg,sp,iff,slf),v in res.items():
    if sp in('Prayer of Mending','Prayer of Healing') and seg in info: rows.append((info[seg]+delta,iff,v[0],v[1],sp))
print('IF rows',sum(r[2] for r in rows if r[1]),sum(r[3] for r in rows if r[1]),'by spell',{s:(sum(r[2] for r in rows if r[1] and r[4]==s),sum(r[3] for r in rows if r[1] and r[4]==s)) for s in('Prayer of Mending','Prayer of Healing')})
def LL(f,sel):
    t=0
    for b,iff,n,c,sp in rows:
        if not sel(iff):continue
        p=min(max(f(b,iff),1e-4),.999);t+=c*math.log(p)+(n-c)*math.log(1-p)
    return t
models={
 'flat':(lambda k:(lambda b,i:b+k+.25*i),np.arange(0,.2,.005)),
 'mult(IF after)':(lambda k:(lambda b,i:k*b+.25*i),np.arange(1,3,.025)),
 'mult(IF inside)':(lambda k:(lambda b,i:k*(b+.25*i)),np.arange(1,3,.025)),
 'double(IF in both)':(lambda k:(lambda b,i:1-(1-b-.25*i)**2),[0]),
 'double(IF after)':(lambda k:(lambda b,i:1-(1-b)**2+.25*i),[0]),
}
for nme,(mk,ks) in models.items():
    best=max((LL(mk(k),lambda i:not i),k) for k in ks)
    f=mk(best[1])
    nI=sum(r[2] for r in rows if r[1]);cI=sum(r[3] for r in rows if r[1])
    predI=sum(r[2]*f(r[0],1) for r in rows if r[1])/nI
    print(nme,'k=%.3f'%best[1],'LL(noIF) %.1f'%best[0],'IF pred %.1f%% obs %.1f%% (n=%d)'%(100*predI,100*cI/nI,nI),'LL(IF rows) %.1f'%LL(f,lambda i:i))
nI=sum(r[2] for r in rows if not r[1]);print('noIF n',nI)
# separately PoM and PoH noIF obs vs predicted by sheet
for sp in('Prayer of Mending','Prayer of Healing'):
    n=sum(r[2] for r in rows if r[4]==sp and not r[1]);c=sum(r[3] for r in rows if r[4]==sp and not r[1]);b=sum(r[0]*r[2] for r in rows if r[4]==sp and not r[1])/n
    print(sp,n,round(100*c/n,1),'baseline',round(100*b,1))
