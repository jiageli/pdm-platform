#!/usr/bin/env bash
# 演示数据灌入（幂等）：设备/参数/传感器/测点/阈值/24h时序/故障/隐患/工单/知识库/问答
# 用法: PDM_SEED_PASSWORD=xxx bash scripts/seed-demo.sh [--base http://127.0.0.1:30030]
set -uo pipefail
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
OUT="artifacts/ui"
while [ $# -gt 0 ]; do case "$1" in --base) BASE="$2"; shift 2;; --out) OUT="$2"; shift 2;; *) shift;; esac; done
mkdir -p "$OUT"
PW="${PDM_SEED_PASSWORD:-}"
if [ -z "$PW" ]; then echo "缺 PDM_SEED_PASSWORD" | tee "$OUT/u13.log"; echo 1 > "$OUT/u13.exit"; exit 1; fi
python3 - "$BASE" "$PW" <<'PY' 2>&1 | tee "$OUT/u13.log"
import json,sys,urllib.request,urllib.error,datetime,math,random,uuid
BASE,PW=sys.argv[1],sys.argv[2]
def call(m,p,b=None,t=None,timeout=40):
    req=urllib.request.Request(BASE+p,method=m); req.add_header('Content-Type','application/json')
    if t: req.add_header('Authorization','Bearer '+t)
    d=json.dumps(b).encode() if b is not None else None
    try:
        with urllib.request.urlopen(req,d,timeout=timeout) as r: return r.status,json.loads(r.read().decode() or '{}')
    except urllib.error.HTTPError as e:
        try: return e.code,json.loads(e.read().decode() or '{}')
        except Exception: return e.code,{}
st,d=call('POST','/api/v1/auth/login',{'username':'admin','password':PW})
if st!=200: print('登录失败',st); sys.exit(1)
T=d['token']
devs=[('DEMO-PUMP-001','演示1号冷却水泵','PUMP','1',75,1480,'RUNNING'),
      ('DEMO-FAN-002','演示2号引风机','FAN','1',45,980,'RUNNING'),
      ('DEMO-MOTOR-003','演示3号输送电机','MOTOR','1',15,1470,'RUNNING')]
st,eq=call('GET','/api/v1/equipments?page=1&size=100',None,T); by={e['code']:e['id'] for e in eq.get('items',[])}
for code,name,typ,org,p,rpm,status in devs:
    if code in by: continue
    st,r=call('POST','/api/v1/equipments',{'code':code,'name':name,'type':typ,'orgId':org,'status':status,'ratedPowerKw':p,'ratedSpeedRpm':rpm,'manufacturer':'演示制造','model':typ+'-DEMO'},T)
    if st in (200,201): by[code]=r['id']
print('设备:',len(by))
params=[('DEMO_VIB','演示振动','mm/s',0,50),('DEMO_TEMP','演示温度','℃',-20,200),('DEMO_CUR','演示电流','A',0,500)]
for code,name,unit,lo,hi in params:
    call('POST','/api/v1/parameters',{'paramCode':code,'name':name,'unit':unit,'valueType':'FLOAT','rangeMin':lo,'rangeMax':hi},T)
plan=[('DEMO-PUMP-001','DEMO_VIB','P-DVIB-001','泵振动',1.0,3.0,4.5,7.1,11.2,18.0,0),
      ('DEMO-FAN-002','DEMO_VIB','P-DVIB-002','风机振动',0.5,2.5,3.5,5.6,9.0,14.0,1),
      ('DEMO-MOTOR-003','DEMO_CUR','P-DCUR-003','电机电流',0.5,10,18,24,30,38,2)]
st,pts=call('GET','/api/v1/points?page=1&size=100',None,T); have={p['pointCode'] for p in pts.get('items',[])}
for code,pcode,pid_code,pname,hz,w,warn,alarm,crit,stop,_ in plan:
    dev=by.get(code)
    if not dev or pid_code in have: continue
    st,sr=call('POST','/api/v1/sensors',{'sensorSn':'SN-'+pid_code,'type':'VIBRATION' if 'VIB' in pcode or 'VIB' in pid_code else ('CURRENT' if 'CUR' in pcode else 'TEMPERATURE'),'manufacturer':'演示传感','model':'DEMO-S','equipmentId':dev,'paramCodes':[pcode],'installPosition':'驱动端'},T)
    sid=sr.get('id') if st in (200,201) else None
    st,pt=call('POST','/api/v1/points',{'equipmentId':dev,'pointCode':pid_code,'name':pname,'sensorId':sid,'paramCode':pcode,'unit':'','speedHz':30},T)
    if st in (200,201):
        pid=pt['id']
        call('PUT',f'/api/v1/points/{pid}/thresholds',{'version':1,'levels':[
          {'level':'WARNING','direction':'HIGH','op':'GT','value':warn,'durationPoints':3},
          {'level':'ALARM','direction':'HIGH','op':'GT','value':alarm,'durationPoints':3},
          {'level':'CRITICAL','direction':'HIGH','op':'GT','value':crit,'durationPoints':2},
          {'level':'STOP','direction':'HIGH','op':'GT','value':stop,'durationPoints':1}]},T)
st,pts=call('GET','/api/v1/points?page=1&size=100',None,T)
pts=[p for p in pts.get('items',[]) if p['pointCode'].startswith('P-D')]
now=datetime.datetime.now(datetime.timezone.utc).replace(second=0,microsecond=0)
base={1001:3.0}
for idx,p in enumerate(pts):
    seq='seed-demo-%s'%p['pointCode']
    vals=[]
    for i in range(24*60+1):
        t=now-datetime.timedelta(minutes=24*60-i)
        h=t.hour+t.minute/60
        load=0.6 if (h<6 or h>=22) else 0.9+0.1*math.sin((h-8)/24*2*math.pi)
        v=(3.0 if 'VIB' in p['pointCode'] else (100.0 if 'TEMP' in p['pointCode'] else 15.0))*(0.7+0.5*load)+random.uniform(-0.2,0.2)
        if 14<=h<18 and 'VIB' in p['pointCode']:
            frac=(h-14)/4; v=3.0+4.5*frac+random.uniform(-0.2,0.2)
            if 16<=h<17: v=8.6+random.uniform(-0.2,0.2)
        vals.append({'pointId':p['id'],'ts':t.strftime('%Y-%m-%dT%H:%M:%SZ'),'value':round(v,3),'quality':'GOOD'})
    for k in range(0,len(vals),1000):
        call('POST','/api/v1/telemetry/points',{'batchId':seq+'-%d'%k,'deviceId':p['equipmentId'],'points':vals[k:k+1000]},T,timeout=60)
print('时序已灌:',len(pts),'个测点 x 1441 点')
# 故障/隐患/工单
st,fl=call('GET','/api/v1/faults?page=1&size=50',None,T)
if len(fl.get('items',[]))==0:
    for code,fc,sev,desc in [('DEMO-PUMP-001','DEMO-FLT-VIB','HIGH','演示：振动超限'),('DEMO-MOTOR-003','DEMO-FLT-CUR','MEDIUM','演示：电流偏高')]:
        dev=by.get(code)
        if dev: call('POST','/api/v1/faults',{'equipmentId':dev,'faultCode':fc,'severity':sev,'description':desc},T)
st,hz=call('GET','/api/v1/hazards?page=1&size=50',None,T)
if len(hz.get('items',[]))==0:
    dev=by.get('DEMO-FAN-002')
    if dev:
        st,r=call('POST','/api/v1/hazards',{'equipmentId':dev,'title':'演示：皮带老化','description':'运行观察'},T)
        if st in (200,201): call('POST','/api/v1/workorders',{'title':'演示：处理皮带老化','hazardId':r['id']},T)
# 知识库
st,kb=call('GET','/api/v1/knowledge-bases?page=1&size=50',None,T)
codes={k.get('code') for k in kb.get('items',[])}
if 'DEMO-KB' not in codes:
    st,r=call('POST','/api/v1/knowledge-bases',{'code':'DEMO-KB','name':'演示知识库','description':'演示用'},T)
    if st in (200,201):
        kid=r['id']
        for i,(src,title,content) in enumerate([('DEMO-KB-001','轴承温度高处置','超过85℃降负荷，超过95℃停机检查润滑与冷却。'),('DEMO-KB-002','振动超限处置','1×转频突出多为不平衡，检查叶轮与对中。')]):
            call('POST',f'/api/v1/knowledge-bases/{kid}/documents',{'sourceId':src,'title':title,'content':content},T)
print('演示数据完成')
PY
rc=$?
[ $rc -eq 0 ] && echo 0 > "$OUT/u13.exit" || echo 1 > "$OUT/u13.exit"
echo "u13.exit=$(cat "$OUT/u13.exit")"
