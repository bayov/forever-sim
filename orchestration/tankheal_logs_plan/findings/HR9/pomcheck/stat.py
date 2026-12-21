import json,collections,math
r=json.load(open('raw.json'))
pri=set(k[1] for k,v in r if k[2]=='pom')
def gap(a,b):
    p1=a[1]/a[0];p2=b[1]/b[0];se=math.sqrt(p1*(1-p1)/a[0]+p2*(1-p2)/b[0]);return p1,p2,100*(p1-p2),100*1.96*se
def agg(filt):
    g=collections.defaultdict(lambda:[0,0])
    for k,v in r:
        d,gu,c,ifu=k
        if gu not in pri or ifu or not filt(d): continue
        c2='ref' if c in('direct','renew') else c
        g[c2][0]+=v[0];g[c2][1]+=v[1]
        if c in ('direct','renew'): g[c][0]+=v[0];g[c][1]+=v[1]
    return g
for name,f in (('all',lambda d:True),('Dec10-12',lambda d:d.startswith('12/1') and int(d.split('/')[1])>=10),('Nov',lambda d:d.startswith('11/')),('Dec1-9',lambda d:d.startswith('12/') and int(d.split('/')[1])<10)):
    g=agg(f);print(name,'pom',g['pom'],'ref',g['ref'],'direct',g['direct'],'renew',g['renew'],[round(x,1) for x in gap(g['pom'],g['ref'])])
