// Three independent processes: real Go game host, P5, synthetic board/student driver.
// No Windows native bridge, physical phones, or operating credentials.
import assert from 'node:assert/strict';
import {spawn,execFileSync} from 'node:child_process';
import {mkdtemp,writeFile,readFile,rm} from 'node:fs/promises';
import {tmpdir,networkInterfaces} from 'node:os';
import {join} from 'node:path';
import {randomBytes,createHash,createHmac,X509Certificate} from 'node:crypto';
import {createRequire} from 'node:module';
import https from 'node:https';
import {checkServerIdentity} from 'node:tls';
// No students or WebSocket connections in the idle resource rehearsal.
const seats=2,network='isolated'; // first five-host topology gate; not max capacity
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'p5-dual-game-')),token=()=>randomBytes(24).toString('hex'),admin=token();
let id;const boardEP=ip+':28864',boardID=token();let boardToken,activeBoardBoot;
const mainEP='127.0.0.1:28780';
const cert=join(dir,'cert.pem'),key=join(dir,'key.pem'),config=join(dir,'p5.json'),boardConfig=join(dir,'board.json'),state=join(dir,'p5-state.json');
execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-test','-addext','subjectAltName=IP:'+ip,'-keyout',key,'-out',cert],{stdio:'ignore'});
const ca=await readFile(cert),pin=createHash('sha256').update(new X509Certificate(ca).raw).digest('hex');
const hosts={},enroll={};
for(const [gameId,server,port,ctl,duration] of [['puzzle-bubble','bubble-host',28862,28863,20000],['air-hockey','hockey-host',28865,28866,90000],['infinite-stairs','stairs-host',28870,28871,40000],['fish-bread','fish-host',28872,28873,120000],['dance','dance-host',28874,28875,63000]]){
 const secret=randomBytes(32).toString('base64'),controlSecret=randomBytes(32).toString('base64'),studentEP=ip+':'+port,controlEP=ip+':'+ctl;
 const pool=join(dir,server+'-pool.json'),control=join(dir,server+'-control.json'),resultDir=join(dir,server+'-results');
 await writeFile(pool,JSON.stringify({id:server,network,secret}),{mode:0o600});
 await writeFile(control,JSON.stringify({bind:controlEP,cert,key,controlSecret,receiptDir:join(dir,server+'-receipts')}),{mode:0o600});
 hosts[gameId]={gameId,server,studentEP,student:'http://'+studentEP,controlEP,pool,control,resultDir,duration};
 enroll[server]={secret,network,capacity:seats,qualified:true,games:{[gameId]:seats},externalUsed:0,deviceGroup:'same-phone',controlEndpoint:controlEP,controlSecret,controlPin:pin};
}
await writeFile(config,JSON.stringify({adminToken:admin,servers:enroll}),{mode:0o600});
await writeFile(boardConfig,JSON.stringify({bind:boardEP,cert,key}),{mode:0o600});
const sleep=ms=>new Promise(r=>setTimeout(r,ms)),children=new Set(),peers=[];
async function until(fn,ms=15000){const end=Date.now()+ms;let last;while(Date.now()<end){try{const v=await fn();if(v)return v}catch(e){last=e}await sleep(100)}throw Error('timeout '+(last?.message??''))}
async function launch(bin,args,env,marker){const p=spawn(bin,args,{env:{...process.env,...env},stdio:['ignore','pipe','pipe']});children.add(p);let out='',err='';p.stdout.on('data',d=>out+=d);p.stderr.on('data',d=>err+=d);await until(()=>{if(p.exitCode!==null||p.signalCode!==null)throw Error('child exited '+marker+': '+err.slice(-400));return out.includes(marker+' ')},25000);return p}
async function stop(p){if(!p)return;if(p.exitCode===null&&p.signalCode===null){const done=new Promise(r=>p.once('exit',r));p.kill('SIGKILL');await done}children.delete(p)}
async function req(base,path,t,body){const r=await fetch(base+path,{method:body===undefined?'GET':'POST',headers:{...(t?{Authorization:'Bearer '+t}:{}),'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(7000),redirect:'error'});let data;try{data=await r.json()}catch{}return {status:r.status,data}}
const p5=(path,body)=>req('http://'+mainEP,'/v1/'+path,admin,body);
async function must(fn){const r=await fn();assert.equal(r.status,200,JSON.stringify(r.data));return r.data}
const snapshot=()=>must(()=>p5('snapshot'));
async function board(path,body,auth=true,boot=activeBoardBoot){const raw=body===undefined?'':JSON.stringify(body);return new Promise((resolve,reject)=>{const q=https.request('https://'+boardEP+'/board/v1/'+path,{method:body===undefined?'GET':'POST',ca,checkServerIdentity:(host,c)=>{if(createHash('sha256').update(c.raw).digest('hex')!==pin)return Error('pin mismatch');return checkServerIdentity(host,c)},headers:{...(boot?{'X-Hoja-P5-Boot':boot}:{}),...(auth?{Authorization:'Bearer '+boardToken,'X-Hoja-Board-ID':boardID}:{}),...(raw?{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)}:{})},timeout:8000},r=>{const chunks=[];r.on('data',d=>chunks.push(d));r.on('end',()=>{let data;try{data=JSON.parse(Buffer.concat(chunks).toString('utf8'))}catch{}resolve({status:r.statusCode,data})})});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)})}
async function startP5(){return launch(process.env.HOJA_P5,['-mode','main','-listen',mainEP,'-config',config,'-state',state,'-board-config',boardConfig],{},'P5_READY')}
async function startHost(h){
 const hockey=h.gameId==='air-hockey';
 h.process=await launch(process.env.HOJA_GAME,[hockey?'serve-hockey-class-pool':'serve'],{HOJA_HOCKEY_CLASS_POOL_CANDIDATE:hockey?'1':'',HOJA_HOCKEY_EMBEDDED_STUDENT_CANDIDATE:hockey?'1':'',HOJA_REUSABLE_HOST_CANDIDATE:'1',HOJA_STUDENT_BIND:h.studentEP,HOJA_POOL_CONFIG:h.pool,HOJA_CONTROL_CONFIG:h.control,HOJA_RESULT_DIR:h.resultDir,HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:h.gameId,HOJA_EXTRA_POOL_CANDIDATE:!hockey&&h.gameId!=='puzzle-bubble'?'1':'',HOJA_HOST_DURATION_MS:String(h.duration)},'GO_HOST_READY');
 h.boot=(await must(()=>req(h.student,'/pool/v1/hello'))).boot;
}

const hz=Number(execFileSync('getconf',['CLK_TCK'],{encoding:'utf8'}).trim());assert.ok(hz>0);
async function counters(p){
 const [stat,smaps]=await Promise.all([readFile('/proc/'+p.pid+'/stat','utf8'),readFile('/proc/'+p.pid+'/smaps_rollup','utf8')]);
 const fields=stat.slice(stat.lastIndexOf(')')+2).trim().split(/\s+/);
 const get=k=>Number(smaps.match(new RegExp('^'+k+':\\s+(\\d+) kB','m'))?.[1]);
 const pssKiB=get('Pss'),rssKiB=get('Rss'),ticks=Number(fields[11])+Number(fields[12]);
 assert.ok(Number.isFinite(ticks)&&pssKiB>0&&rssKiB>=pssKiB);
 return {pssKiB,rssKiB,ticks};
}
const report={kind:'linux-idle-budget-not-android',clockTicksPerSecond:hz,stages:[]};
async function measure(label,main){
 const live=[['p5',main],...Object.values(hosts).filter(h=>h.process).map(h=>[h.gameId,h.process])];
 // Wait for startup and discovery spikes to settle, then three independent windows.
 await sleep(5000);
 const windows=[];
 for(let i=0;i<3;i++){
  const begin=await Promise.all(live.map(([,p])=>counters(p))),t=performance.now();
  await sleep(10000);
  const end=await Promise.all(live.map(([,p])=>counters(p))),elapsed=(performance.now()-t)/1000;
  const rows=live.map(([name],i)=>({name,pssKiB:Math.round((begin[i].pssKiB+end[i].pssKiB)/2),rssKiB:Math.round((begin[i].rssKiB+end[i].rssKiB)/2),cpuOneCorePct:Math.round(10000*(end[i].ticks-begin[i].ticks)/hz/elapsed)/100}));
  assert.ok(rows.every(x=>x.cpuOneCorePct>=0));
  windows.push({elapsedSec:Math.round(elapsed*100)/100,rows,totalPssKiB:rows.reduce((a,b)=>a+b.pssKiB,0),totalCpuOneCorePct:Math.round(rows.reduce((a,b)=>a+b.cpuOneCorePct,0)*100)/100});
 }
 const snap=await snapshot();const eligible=Object.values(hosts).filter(h=>h.process).map(h=>h.server);
 assert.ok(eligible.every(id=>snap.servers.some(x=>x.id===id&&x.online&&x.eligible)));
 report.stages.push({label,activeHosts:eligible.length,windows});
 console.log('IDLE_BUDGET_STAGE '+JSON.stringify(report.stages.at(-1)));
}
try{
 const main=await startP5();
 await measure('P5-only',main);
 for(const [label,games] of [['one-host',['puzzle-bubble']],['two-hosts',['air-hockey']],['five-hosts',['infinite-stairs','fish-bread','dance']]]){
  for(const game of games){
   const h=hosts[game],t=performance.now();await startHost(h);await must(()=>p5('discover',{id:h.server,endpoint:h.studentEP}));
   console.log('HOST_READY '+JSON.stringify({game,readyMs:Math.round(performance.now()-t)}));
  }
  await measure(label,main);
 }
 assert.equal(report.stages.length,4);
 await writeFile(process.env.HOJA_RESOURCE_REPORT,JSON.stringify(report,null,2),{mode:0o600});
 console.log('IDLE_BUDGET_PASS 4 stages, 12 timed windows; Linux PSS and CPU ticks only');
}finally{for(const p of [...children])await stop(p);await rm(dir,{recursive:true,force:true})}
