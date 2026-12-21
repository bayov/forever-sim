import sys,json,datetime; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=25
U=datetime.timezone.utc
out=[]
for day in (17,18,19,20,21):
  for (a,b) in ((0,24),) if day<21 else ((0,8),(8,16),(16,24)):
    t0=int(datetime.datetime(2026,12,day,a,tzinfo=U).timestamp()*1000)
    t1=t0+(b-a)*3600000
    d=wcl.query('''query($s:Float,$e:Float){reportData{reports(zoneID:3002,startTime:$s,endTime:$e,limit:50,page:1){has_more_pages total data{code startTime endTime title}}}}''',{'s':t0,'e':t1},ttl=86400)
    r=d['reportData']['reports']; print(day,a,b,r['total'],len(r['data']),r['has_more_pages'])
    out+=[dict(x,day=day) for x in r['data']]
json.dump(out,open('reports2.json','w'))
print(wcl.summary())
