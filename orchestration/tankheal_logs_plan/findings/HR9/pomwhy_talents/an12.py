import pickle,collections,math,datetime as D
R=lambda u:u['ref'][1]/u['ref'][0]
exec(open('an11.py').read().split("print('units'")[0]);R=lambda u:u['ref'][1]/u['ref'][0]
def per(units):
    n=sum(u['pom'][0] for u in units);c=sum(u['pom'][1] for u in units)
    r=sum(u['pom'][0]*R(u) for u in units)/n
    out=dict(n=n,obs=round(100*c/n,1),ref=round(100*r,1))
    se=100*math.sqrt((c/n)*(1-c/n)/n)
    out['se']=round(se,1)
    for nm,f in(('add9',lambda x:x+.09),('x1.65',lambda x:1.65*x),('x1.5',lambda x:1.5*x),('dbl',lambda x:1-(1-x)**2),('c.25',lambda x:.25)):
        out[nm]=round(100*sum(u['pom'][0]*f(R(u)) for u in units)/n,1)
    return out
dt=lambda u:D.date.fromisoformat(u['day']) if u['src']=='raw' else None
raw=[u for u in U if u['src']=='raw']
def d(u):
    m,dd,y=map(int,u['day'].split('-')[::-1]) if False else (0,0,0)
for name,f in (('Nov8-30',lambda u:u['src']=='raw' and u['day']<'2026-12-01'),('Dec1-9',lambda u:u['src']=='raw' and '2026-12-01'<=u['day']<='2026-12-09'),('Dec10-12',lambda u:u['src']=='raw' and u['day']>='2026-12-10'),('WCL Dec17-21',lambda u:u['src']=='wcl')):
    print(name,per([u for u in U if f(u)]))
