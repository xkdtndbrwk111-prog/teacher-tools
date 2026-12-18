// Test-only control over ADB and Wi-Fi. Credentials never enter output records.
import {execFileSync} from 'node:child_process';
import {randomBytes} from 'node:crypto';
import {mkdtempSync,writeFileSync,readFileSync,appendFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join} from 'node:path';
import {performance} from 'node:perf_hooks';
import {ServerRegistry} from '../tournament-core/server-registry.mjs';
import {connectServer} from '../tournament-core/lan-client.mjs';
const o=Object.fromEntries(process.argv.slice(2).map(x=>{let i=x.indexOf('=');return [x.slice(0,i),x.slice(i+1)];}));
const pkg='kr.hoja.serverpool.p3',sleep=ms=>new Promise(r=>setTimeout(r,Math.max(0,ms)));
const event=(type,data={})=>{const x={at:new Date().toISOString(),type,...data};appendFileSync(o.out,JSON.stringify(x)+'\n');if(type!=='request')console.log(JSON.stringify(x));};
const adb=(...a)=>execFileSync(o.adb,['-s',o.serial,...a],{encoding:'utf8',timeout:15000,stdio:['ignore','pipe','pipe']}).trim();
const shell=s=>adb('shell',s);
let cfg;
async function post(body){const start=performance.now(),controller=new AbortController(),t=setTimeout(()=>controller.abort(),3000);try{const res=await fetch(`http://${cfg.ip}:28773/p3`,{method:'POST',headers:{'Content-Type':'application/json','X-P3-Key':cfg.secret},body:JSON.stringify(body),signal:controller.signal});return {status:res.status,data:await res.json(),ms:performance.now()-start};}catch(e){return {status:0,error:e.name,ms:performance.now()-start};}finally{clearTimeout(t);}}
async function setup(n,joinMode,mode='live'){
 const reset=await post({op:'reset',count:n});if(reset.status!==200)throw Error('reset failed');
 const clients=Array.from({length:n},(_,i)=>({room:Math.floor(i/30),number:i%30+1}));
 const joinOne=async c=>{const x=await post({op:'join',room:c.room,number:c.number});if(x.status===200)c.token=x.data.reply.token;return x;};
 const t=performance.now();let joins=[];if(joinMode==='concurrent')joins=await Promise.all(clients.map(joinOne));else for(const c of clients)joins.push(await joinOne(c));const joinMs=performance.now()-t;
 const overflow=await post({op:'join',room:0,number:31});if(overflow.status!==400)throw Error('single-room limit not enforced');
 for(let room=0;room<Math.ceil(n/30);room++){const x=await post({op:'start',room});if(x.status!==200)throw Error('start failed');if(mode==='legacy'&&(await post({op:'legacy-start',room})).status!==200)throw Error('legacy start failed');}
 let isolation='not_applicable';if(n>30&&clients[0]?.token){const x=await post({op:'state',room:1,token:clients[0].token});if(x.status!==403)throw Error('cross-room token accepted');isolation='pass';}
 return {clients:clients.filter(c=>c.token),joined:clients.filter(c=>c.token).length,join_ms:joinMs,join_failed:joins.filter(x=>x.status!==200).length,overflow_rejected:true,isolation};
}
const quantile=(s,p)=>s.length?s[Math.ceil(s.length*p)-1]:null;
async function benchmark(n,mode,joinMode,seconds){
 const startedAt=new Date().toISOString(),setupInfo=await setup(n,joinMode,mode),rate=mode==='counter'?1:5,stats={planned:n*rate*seconds,sent:0,ok:0,http_error:0,network_error:0,not_sent:(n-setupInfo.joined)*rate*seconds,ms:[],motion:false,max_send_lag_ms:0};
 const base=performance.now()+300,period=1000/rate;
 await Promise.all(setupInfo.clients.map((c,index)=>(async()=>{let firstX=null,expected=0;for(let i=0;i<seconds*rate;i++){
  const target=base+(index/n)*period+i*period;await sleep(target-performance.now());const lag=performance.now()-target;stats.max_send_lag_ms=Math.max(stats.max_send_lag_ms,lag);if(lag>=period||performance.now()>=base+seconds*1000){stats.not_sent++;event('not_sent',{phase:'load',students:n,mode,join_mode:joinMode,room:c.room,client:c.number,sequence:i,schedule_lag_ms:lag});continue;}
  stats.sent++;const x=await post(mode==='counter'?{op:'counter',room:c.room,number:c.number}:mode==='legacy'?{op:'legacy-input',room:c.room,number:c.number,token:c.token}:{op:'state',room:c.room,token:c.token,state:{seed:12345,stage:1,progress:0.5,score:i,correct:0,answered:0}});
  if(x.status===200&&mode==='counter'&&x.data?.count!==++expected)throw Error('synthetic counter isolation failed');
  if(x.status===200&&mode==='live'&&!x.data?.control?.peers?.some(p=>p.slot===c.number&&p.score===i))throw Error('LIVE state not reflected');
  if(x.status===200&&mode==='legacy'){if(typeof x.data?.x!=='number')throw Error('legacy state missing');if(firstX===null)firstX=x.data.x;else if(Math.abs(x.data.x-firstX)>.1)stats.motion=true;}
  if(x.status===200){stats.ok++;stats.ms.push(x.ms);}else if(x.status===0)stats.network_error++;else stats.http_error++;
  event('request',{phase:'load',students:n,mode,join_mode:joinMode,room:c.room,client:c.number,sequence:i,status:x.status,latency_ms:x.ms,schedule_lag_ms:lag});
 }})()));
 if(stats.sent+stats.not_sent!==stats.planned)throw Error('planned request accounting mismatch');if(mode==='legacy'&&stats.ok&&!stats.motion)throw Error('legacy physics did not move');const ms=stats.ms.sort((a,b)=>a-b);
 event('scenario',{started_at:startedAt,students:n,mode,join_mode:joinMode,seconds,rate_per_student:rate,rooms:Math.ceil(n/30),joined:setupInfo.joined,join_failed:setupInfo.join_failed,join_ms:setupInfo.join_ms,overflow_rejected:true,room_isolation:setupInfo.isolation,engine_motion_observed:mode==='legacy'?stats.motion:null,planned:stats.planned,sent:stats.sent,ok:stats.ok,not_sent:stats.not_sent,http_error:stats.http_error,network_error:stats.network_error,response_rate:stats.ok/stats.planned,max_send_lag_ms:stats.max_send_lag_ms,mean_ms:ms.length?ms.reduce((a,b)=>a+b,0)/ms.length:null,p50_ms:quantile(ms,.5),p95_ms:quantile(ms,.95),p99_ms:quantile(ms,.99),max_ms:ms.at(-1)??null});
}
async function authenticate(registry){let t=performance.now();await connectServer(registry,{ip:cfg.ip,port:28773},{expectedNetwork:cfg.network,expectedId:cfg.id});return performance.now()-t;}
if(!o.action||!o.out)throw Error('action and out required');
if(o.action==='start'){
 if(!o.adb||!o.serial||!o.ip)throw Error('device arguments required');const secret=randomBytes(32);cfg={ip:o.ip,secret:secret.toString('base64'),id:'s25-p3',network:'p3-test-lan',build:'p3-candidate'};
 const dir=mkdtempSync(join(tmpdir(),'hoja-p3-'));writeFileSync(join(dir,'controller.json'),JSON.stringify(cfg),{mode:0o600});
 shell(`run-as ${pkg} mkdir -p files`);execFileSync(o.adb,['-s',o.serial,'exec-in','run-as',pkg,'tee','files/serverpool-test-config.json'],{input:JSON.stringify(cfg),stdio:['pipe','ignore','pipe'],timeout:15000});
 shell(`run-as ${pkg} chmod 600 files/serverpool-test-config.json`);shell(`run-as ${pkg} rm -f files/p3-telemetry.jsonl`);shell('input keyevent 224');shell(`am start -n ${pkg}/.TestActivity -a ${pkg}.START --es ip ${cfg.ip}`);await sleep(3000);
 const reg=new ServerRegistry();reg.enroll({id:cfg.id,secret,capacityLimit:30});const auth=await authenticate(reg);event('started',{auth_ms:auth,controller_dir:dir,foreground:/isForeground=true/.test(shell(`dumpsys activity services ${pkg}`))});
}else{
 if(!o.dir)throw Error('controller dir required');cfg=JSON.parse(readFileSync(join(o.dir,'controller.json'),'utf8'));
 if(o.action==='bench'){
  const seconds=Number(o.seconds||30);if(!Number.isInteger(seconds)||seconds<5||seconds>600)throw Error('invalid seconds');
  const modes=o.modes?o.modes.split(','):['counter','live'];if(modes.some(m=>!['counter','live','legacy'].includes(m)))throw Error('invalid mode');
  for(const n of [10,20,30,40,60])for(const mode of modes)for(const joinMode of ['sequential','concurrent'])await benchmark(n,mode,joinMode,seconds);
  event('benchmark_complete');
 }else if(o.action==='power'){
  const x=await post({op:'power'});event('power_check',{status:x.status,power:x.data});if(x.status!==200)process.exitCode=1;
 }else if(o.action==='soak'){
  const seconds=Number(o.seconds||3600);if(!Number.isInteger(seconds)||seconds<60||seconds>7200)throw Error('invalid seconds');
  if(!['battery','charging'].includes(o.label))throw Error('battery or charging label required');
  const validPower=p=>p&&Math.abs(Date.now()-p.epoch_ms)<20000&&p.interactive===false&&p.wake_lock_held===true&&(o.label==='battery'?p.plugged===0&&p.battery_status===3:p.plugged!==0&&p.battery_status===2);
  let p=await post({op:'power'});event('power_probe',{label:o.label,status:p.status,power:p.data,valid:p.status===200&&validPower(p.data)});if(p.status!==200||!validPower(p.data))throw Error('required power/screen state not confirmed');
  const setupInfo=await setup(2,'sequential'),c=setupInfo.clients[0],registry=new ServerRegistry();registry.enroll({id:cfg.id,secret:Buffer.from(cfg.secret,'base64'),capacityLimit:30});
  let end=performance.now()+seconds*1000,seq=0,ok=0,failed=0,authOK=0,authFailed=0,powerInvalid=0;event('soak_begin',{label:o.label,seconds});
  while(performance.now()<end){let target=performance.now()+1000;const x=await post({op:'state',room:c.room,token:c.token,state:{seed:12345,stage:1,progress:.5,score:seq++,correct:0,answered:0}});if(x.status===200)ok++;else failed++;event('request',{phase:'soak',label:o.label||'unspecified',status:x.status,latency_ms:x.ms});
   if(seq%10===1){try{const ms=await authenticate(registry);authOK++;event('auth_probe',{label:o.label||'unspecified',latency_ms:ms,status:'ok'});}catch(e){authFailed++;event('auth_probe',{label:o.label||'unspecified',status:'error',error:e.name});}}
   if(seq%60===1){p=await post({op:'power'});const valid=p.status===200&&validPower(p.data);if(!valid)powerInvalid++;event('power_probe',{label:o.label,status:p.status,power:p.data,valid});}
   await sleep(Math.min(Math.max(0,target-performance.now()),Math.max(0,end-performance.now())));
  }
  event('soak_complete',{label:o.label,seconds,game_ok:ok,game_failed:failed,auth_ok:authOK,auth_failed:authFailed,invalid_power_samples:powerInvalid});
 }else if(o.action==='fault'){
  const r=new ServerRegistry();r.enroll({id:cfg.id,secret:Buffer.from(cfg.secret,'base64'),capacityLimit:30});await authenticate(r);const first=r.session(cfg.id).boot;
  const state=await setup(2,'sequential');if((await post({op:'durable',room:0})).status!==200)throw Error('durable store setup failed');
  const final=await post({op:'state',room:0,token:state.clients[0].token,state:{seed:12345,stage:1,progress:.5,score:123,correct:1,answered:1,done:true}});if(final.status!==200||!final.data.control.finalStored)throw Error('result not durably acknowledged');
  shell(`am force-stop ${pkg}`);await sleep(16000);if(r.status()[0].status!=='offline')throw Error('offline detection failed');
  shell('input keyevent 224');shell(`am start -n ${pkg}/.TestActivity -a ${pkg}.START --es ip ${cfg.ip}`);await sleep(3000);await authenticate(r);if(first===r.session(cfg.id).boot)throw Error('boot did not change');
  const recovered=await post({op:'recover'});if(recovered.status!==200||!recovered.data.interrupted||recovered.data.results.length!==1||recovered.data.results[0].score!==123)throw Error('durable recovery failed');
  event('fault_recovery',{offline_after_ms:16000,new_boot:true,interrupted:true,completed_results:1,pending_player_results:0,score_preserved:true,source:'isolated test app; existing LIVE store'});
 }else if(o.action==='cleanup'){
  shell(`am force-stop ${pkg}`);shell(`run-as ${pkg} rm -f files/serverpool-test-config.json files/p3-durable.json`);rmSync(o.dir,{recursive:true,force:true});event('cleanup_complete');
 }else throw Error('unknown action');
}
