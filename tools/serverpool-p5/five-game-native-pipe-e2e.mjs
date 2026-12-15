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
import {createInterface} from 'node:readline';
import {checkServerIdentity} from 'node:tls';
const {WebSocket}=createRequire(import.meta.url)(process.env.HOJA_TEST_WS);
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
await writeFile(boardConfig,JSON.stringify({bind:boardEP,cert,key,usbLoopback:true,dualTransport:true}),{mode:0o600});
const sleep=ms=>new Promise(r=>setTimeout(r,ms)),children=new Set(),peers=[];
async function until(fn,ms=15000){const end=Date.now()+ms;let last;while(Date.now()<end){try{const v=await fn();if(v)return v}catch(e){last=e}await sleep(100)}throw Error('timeout '+(last?.message??''))}
async function launch(bin,args,env,marker){const p=spawn(bin,args,{env:{...process.env,...env},stdio:['ignore','pipe','pipe']});children.add(p);let out='',err='';p.stdout.on('data',d=>out+=d);p.stderr.on('data',d=>err+=d);await until(()=>{if(p.exitCode!==null||p.signalCode!==null)throw Error('child exited '+marker+': '+err.slice(-400));return out.includes(marker+' ')},25000);return p}
async function stop(p){if(!p)return;if(p.exitCode===null&&p.signalCode===null){const done=new Promise(r=>p.once('exit',r));p.kill('SIGKILL');await done}children.delete(p)}
async function req(base,path,t,body){const r=await fetch(base+path,{method:body===undefined?'GET':'POST',headers:{...(t?{Authorization:'Bearer '+t}:{}),'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(7000),redirect:'error'});let data;try{data=await r.json()}catch{}return {status:r.status,data}}
const p5=(path,body)=>req('http://'+mainEP,'/v1/'+path,admin,body);
async function must(fn){const r=await fn();assert.equal(r.status,200,JSON.stringify(r.data));return r.data}
const snapshot=()=>must(()=>p5('snapshot'));
async function board(path,body,auth=true,boot=activeBoardBoot){const raw=body===undefined?'':JSON.stringify(body);return new Promise((resolve,reject)=>{const q=https.request({hostname:'127.0.0.1',port:28866,servername:ip,path:'/board/v1/'+path,method:body===undefined?'GET':'POST',ca,checkServerIdentity:(host,c)=>{if(createHash('sha256').update(c.raw).digest('hex')!==pin)return Error('pin mismatch');return checkServerIdentity(ip,c)},headers:{Host:boardEP,...(boot?{'X-Hoja-P5-Boot':boot}:{}),...(auth?{Authorization:'Bearer '+boardToken,'X-Hoja-Board-ID':boardID}:{}),...(raw?{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)}:{})},timeout:8000},r=>{const chunks=[];r.on('data',d=>chunks.push(d));r.on('end',()=>{let data;try{data=JSON.parse(Buffer.concat(chunks).toString('utf8'))}catch{}resolve({status:r.statusCode,data})})});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)})}
let native,pipeSeq=0,waiter=null;
async function pipe(op,args={}){assert.ok(native&&!waiter);const id=++pipeSeq;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{waiter=null;reject(Error('native pipe timeout '+op))},45000);waiter={id,resolve:v=>{clearTimeout(timer);resolve(v)},reject:e=>{clearTimeout(timer);reject(e)}};native.stdin.write(JSON.stringify({id,op,args})+'\n');});}
async function good(op,args={}){const v=await pipe(op,args);assert.equal(v.ok,true,'native '+op+' denied');assert.ok(!JSON.stringify(v).includes(boardToken),'native secret leak');return v.data}
async function startNative(){const credential=join(dir,'native-credential.json');await writeFile(credential,JSON.stringify({endpoint:boardEP,pin,boardId:boardID,token:boardToken,classId:'class-1',classLabel:'가상학급'}),{mode:0o600});native=spawn(process.env.HOJA_NATIVE_TEST,['-test.run=^TestFiveGameNativePipePeerreturn launch(process.env.HOJA_P5,['-mode','main','-listen',mainEP,'-config',config,'-state',state,'-board-config',boardConfig],{},'P5_READY')}
async function startHost(h){
 const hockey=h.gameId==='air-hockey';
 h.process=await launch(process.env.HOJA_GAME,[hockey?'serve-hockey-class-pool':'serve'],{HOJA_HOCKEY_CLASS_POOL_CANDIDATE:hockey?'1':'',HOJA_HOCKEY_EMBEDDED_STUDENT_CANDIDATE:hockey?'1':'',HOJA_REUSABLE_HOST_CANDIDATE:'1',HOJA_STUDENT_BIND:h.studentEP,HOJA_POOL_CONFIG:h.pool,HOJA_CONTROL_CONFIG:h.control,HOJA_RESULT_DIR:h.resultDir,HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:h.gameId,HOJA_EXTRA_POOL_CANDIDATE:!hockey&&h.gameId!=='puzzle-bubble'?'1':'',HOJA_HOST_DURATION_MS:String(h.duration)},'GO_HOST_READY');
 h.boot=(await must(()=>req(h.student,'/pool/v1/hello'))).boot;
}
function connect(h,s){const peer={view:null,acks:new Map(),closed:false},ws=new WebSocket(h.student.replace('http:','ws:')+'/match',{origin:h.student});peer.ws=ws;peers.push(peer);ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));ws.on('message',d=>{const x=JSON.parse(d);if(x.view)peer.view=x.view;if(x.type==='ack')peer.acks.set(x.requestId,x.accepted)});ws.on('error',()=>peer.closed=true);ws.on('close',()=>peer.closed=true);return peer}
const saved=new Map(),prior=new Map();
// Linux process RSS is exploratory only: not Android PSS, not additive physical RAM.
let samples=[],sampling=null;async function sample(main,phase){const rows=[];for(const [name,p] of [['p5',main],...Object.values(hosts).map(h=>[h.gameId,h.process])]){if(!p?.pid)continue;const raw=await readFile('/proc/'+p.pid+'/status','utf8');const rss=Number(raw.match(/^VmRSS:\s+(\d+) kB/m)?.[1]);assert.ok(rss>0);rows.push({name,rssKiB:rss});}samples.push({phase,rows});}
try{
 for(const h of Object.values(hosts))await startHost(h);
 const main=await startP5();
 for(const h of Object.values(hosts))await must(()=>p5('discover',{id:h.server,endpoint:h.studentEP}));
 const code=await must(()=>p5('board/pair/open',{classId:'class-1',classLabel:'가상학급'}));
 const claim=await must(()=>board('pair/request',{code:code.code,boardId:boardID},false));
 await must(()=>p5('board/pair/approve',{requestId:claim.requestId,boardId:boardID,classId:'class-1'}));
 boardToken=(await must(()=>board('pair/claim',claim,false))).token;
 await startNative();const identity=await good('identity');assert.equal(identity.extraRosterTrial,true);assert.equal(identity.classId,'class-1');activeBoardBoot=(await good('current')).p5Boot;assert.equal((await good('transport-status')).mode,'usb');
 let seq=0;
 await sleep(10000);await sample(main,'all-idle');
 for(const gameId of ['puzzle-bubble','infinite-stairs','fish-bread','dance','air-hockey','infinite-stairs']){
  seq++;
  const h=hosts[gameId],others=Object.values(hosts).filter(x=>x!==h);
  const count=seats;
  const students=Array.from({length:count},(_,i)=>({number:3*(i+1),name:'가상학생'+seq+(i%2?'나':'가')})),roster={classId:'class-1',students};
  assert.equal((await pipe('open-linked',{game:gameId,seats:count,durationMs:h.duration,roster:{...roster,classId:'foreign'}})).ok,false);
  id=(await good('open-linked',{game:gameId,seats:count,durationMs:h.duration,roster})).room.roomId;
  for(const other of others)assert.notEqual((await p5('reserve',{id:token(),server:other.server,game:other.gameId,seats})).status,200,'shared device accepted concurrent reserve '+other.gameId);
  await good('setup',{roomId:id});
  const safeInv=await good('invitation',{roomId:id,p5Boot:activeBoardBoot});assert.equal(safeInv.classId,'class-1');
  const qr=new URL(safeInv.url);assert.equal(qr.origin,h.student);const inv={entryToken:qr.hash.slice('#entry='.length)};assert.match(inv.entryToken,/^[a-f0-9]{48}$/);
  const old=prior.get(gameId);
  if(old){
   assert.notEqual(inv.entryToken,old.inv.entryToken);
   assert.notEqual((await req(h.student,'/api/join',null,{entryToken:old.inv.entryToken,number:3,name:'Old'})).status,200);
   assert.notEqual((await req(h.student,'/api/self',null,{sessionId:old.claims[0].sessionId,playerToken:old.claims[0].playerToken})).status,200);
   await until(()=>old.peers.every(p=>p.closed),15000);
  }
  const invitation=await must(()=>req(h.student,'/api/invitation',null,{entryToken:inv.entryToken}));
  assert.equal(invitation.linked,true);assert.deepEqual(invitation.numbers.map(({number,name})=>({number,name})),students);
  assert.notEqual((await req(h.student,'/api/join',null,{entryToken:inv.entryToken,number:1,name:'Wrong'})).status,200);
  const claims=[],roundPeers=[];
  for(const row of students){const seat=await must(()=>req(h.student,'/api/join',null,{entryToken:inv.entryToken,number:row.number,name:'Wrong'}));assert.equal(seat.name,row.name);assert.equal(seat.number,row.number);claims.push(seat);roundPeers.push(connect(h,seat))}
  await until(()=>roundPeers.every(p=>p.view&&!p.closed));
  if(gameId==='air-hockey'){
   for(const p of roundPeers)p.ws.send(JSON.stringify({type:'choice',requestId:10,round:1,character:'HOJA'}));
   await until(()=>roundPeers.every(p=>p.acks.get(10)===true));
  }
  await good('ready',{roomId:id});await good('start',{roomId:id});
  await until(()=>roundPeers.every(p=>p.view?.phase==='playing'));
  const live=await until(async()=>{const v=await good('current');return v.room?.phase==='playing'&&v.room.liveStudents?.length===count?v:null});
  assert.equal(live.room.game,gameId);assert.deepEqual(live.room.roster,roster);
  if(gameId==='air-hockey'){
   assert.equal(live.room.hockeyMatches.length,seats/2);
   for(let i=0;i<seats;i++)roundPeers[i].ws.send(JSON.stringify({type:'input',requestId:11,round:1,input:{seq:0,s:[[performance.now(),i%2?1200:200,240]]}}));
   await until(()=>roundPeers.every(p=>p.acks.get(11)===true));
  }else if(gameId==='puzzle-bubble'){
   await until(()=>roundPeers.every(p=>p.view?.field&&!p.view.field.shot));
   for(const p of roundPeers)p.ws.send(JSON.stringify({type:'input',requestId:11,round:1,seq:p.view.field.nextInputSeq,action:'fire',angle:0}));
   await until(()=>roundPeers.every(p=>p.acks.get(11)===true),20000);
  }else{
   let actor=roundPeers[0],action;
   if(gameId==='infinite-stairs'){const v=actor.view.state;action={value:v.path[0]===v.dir?'forward':'turn'};}
   else if(gameId==='fish-bread')action={type:'prep',fill:0};
   else{const event=actor.view.state.event;actor=roundPeers[event.owner];await until(()=>actor.view?.state?.time>=event.at-.035,15000);action={type:'tap',event:actor.view.state.next};}
   actor.ws.send(JSON.stringify({type:'input',round:1,seq:0,requestId:11,action,score:99999}));await until(()=>actor.acks.get(11)===true);
  }
  await sample(main,gameId+'-playing');
  // Both games: exercise one disconnect and authenticated return to the same seat.
  const index=count-1,oldPeer=roundPeers[index],cred=claims[index];
  oldPeer.ws.terminate();await until(()=>oldPeer.closed);
  const restored=await must(()=>req(h.student,'/api/self',null,{sessionId:cred.sessionId,playerToken:cred.playerToken}));
  assert.equal(restored.number,students[index].number);
  assert.equal(restored.name,students[index].name);
  roundPeers[index]=connect(h,cred);
  await until(()=>roundPeers[index].view?.phase==='playing'&&!roundPeers[index].closed);
  // Hockey's canonical clock stops for serves/goals, and a tie goes to
  // golden goal. Keep the real student inputs active; no score/timer injection.
  const end=Date.now()+(gameId==='air-hockey'?240000:h.duration+35000);
  let done=null,lastDiagnostic=0,nextPoll=0;
  const seqs=new Map(roundPeers.map((p,i)=>[p,i===index?0:1]));
  const requestIDs=new Map(roundPeers.map(p=>[p,12]));
  while(Date.now()<end){
   const now=Date.now();
   if(gameId==='air-hockey'){
    for(const [i,p] of roundPeers.entries()){
     const v=p.view,st=v?.field?.state;
     if(p.closed||v?.phase!=='playing'||st?.st!=='live'||!Array.isArray(st.p)||!Array.isArray(st.m)||!v.meta||p.ws.readyState!==WebSocket.OPEN)continue;
     const side=v.side,w=v.meta.w,ht=v.meta.h;
     if(![0,1].includes(side)||!Number.isFinite(w)||!Number.isFinite(ht))continue;
     const [x,y,vx]=st.p;
     if(![x,y,vx].every(Number.isFinite))continue;
     // One ordinary attacking player tracks the puck, the other moves off the goal line.
     // All movement is authorized through the same normal student WS command.
     const attack=side===0;
     const tx=attack?Math.max(80,Math.min(w/2-70,x-55)):w-160;
     const ty=attack?Math.max(90,Math.min(ht-90,y)):Math.max(90,Math.min(ht-90,y>ht/2?100:ht-100));
     const requestId=requestIDs.get(p),inputSeq=seqs.get(p);
     p.ws.send(JSON.stringify({type:'input',requestId,round:1,input:{seq:inputSeq,s:[[performance.now(),tx,ty]]}}));
     requestIDs.set(p,requestId+1);seqs.set(p,inputSeq+1);
    }
   }
   if(now>=nextPoll){
    nextPoll=now+750;
    const v=await good('current');
    if(v.room?.phase==='results'&&v.room.roomId===id){done=v;break;}
    if(now-lastDiagnostic>=15000){
     lastDiagnostic=now;
     const states=gameId==='air-hockey'?roundPeers.filter(p=>p.view?.side===0).map(p=>{const st=p.view?.field?.state;return {phase:p.view?.phase??null,state:st?.st??null,clock:st?.cl??null,golden:st?.gg??null,tick:st?.t??null,score:st?.sc??null};}):[];
     console.log('ROUND_PROGRESS '+JSON.stringify({round:seq,game:gameId,boardPhase:v.room?.phase??null,states}));
    }
   }
   await sleep(250);
  }
  assert.ok(done,'actual result deadline exceeded (see ROUND_PROGRESS)');
  if(gameId==='air-hockey')assert.ok(done.room.final.hockey.matches.every(m=>m.decision==='final'),'no unresolved duel may count as a completed play test');
  assert.deepEqual(done.room.roster,roster);if(gameId!=='air-hockey')assert.deepEqual(done.room.final.students.map(x=>x.number).sort((a,b)=>a-b),students.map(x=>x.number));
  const results=await must(()=>p5('results'));assert.equal(results.length,seq);
  for(const row of results){assert.equal(row.acked,true);if(saved.has(row.id))assert.equal(row.gameDigest,saved.get(row.id));else saved.set(row.id,row.gameDigest)}
  assert.equal(saved.size,seq);
  prior.set(gameId,{inv,claims,peers:roundPeers});
  assert.equal(main.exitCode,null);assert.equal(main.signalCode,null);
  assert.equal((await good('current')).p5Boot,activeBoardBoot);
  for(const x of Object.values(hosts)){assert.equal(x.process.exitCode,null);assert.equal(x.process.signalCode,null);assert.equal((await must(()=>req(x.student,'/pool/v1/hello'))).boot,x.boot)}
  console.log('PASS sequential round '+seq+' '+gameId+' '+count+' seats; input ACK, reconnect, result ACK, unchanged process boots');
 }
 await sample(main,'all-finished');
 native.stdin.end();await until(()=>native.exitCode!==null);assert.equal(native.exitCode,0);
 console.log('FIVE_GAME_NATIVE_PIPE_PASS six actual rounds; all five hosts alive; one shared device reservation at a time; distinct durable results');
 console.log('LINUX_RSS_KIB_NOT_PHONE_PSS '+JSON.stringify(samples));
}finally{for(const p of peers)p.ws.terminate();for(const p of [...children])await stop(p);await rm(dir,{recursive:true,force:true})}
],{env:{...process.env,HOJA_NATIVE_FIXTURE:credential},stdio:['pipe','pipe','pipe']});children.add(native);let ready=false;createInterface({input:native.stdout}).on('line',line=>{if(line==='NATIVE_PIPE_READY'){ready=true;return}if(!line.startsWith('{'))return;const v=JSON.parse(line);if(waiter&&v.id===waiter.id){const w=waiter;waiter=null;w.resolve(v)}});native.stderr.resume();native.on('exit',()=>{if(waiter){const w=waiter;waiter=null;w.reject(Error('native fixture exited'))}});await until(()=>{assert.equal(native.exitCode,null);return ready},20000);await rm(credential);}
async function startP5(){return launch(process.env.HOJA_P5,['-mode','main','-listen',mainEP,'-config',config,'-state',state,'-board-config',boardConfig],{},'P5_READY')}
async function startHost(h){
 const hockey=h.gameId==='air-hockey';
 h.process=await launch(process.env.HOJA_GAME,[hockey?'serve-hockey-class-pool':'serve'],{HOJA_HOCKEY_CLASS_POOL_CANDIDATE:hockey?'1':'',HOJA_HOCKEY_EMBEDDED_STUDENT_CANDIDATE:hockey?'1':'',HOJA_REUSABLE_HOST_CANDIDATE:'1',HOJA_STUDENT_BIND:h.studentEP,HOJA_POOL_CONFIG:h.pool,HOJA_CONTROL_CONFIG:h.control,HOJA_RESULT_DIR:h.resultDir,HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:h.gameId,HOJA_EXTRA_POOL_CANDIDATE:!hockey&&h.gameId!=='puzzle-bubble'?'1':'',HOJA_HOST_DURATION_MS:String(h.duration)},'GO_HOST_READY');
 h.boot=(await must(()=>req(h.student,'/pool/v1/hello'))).boot;
}
function connect(h,s){const peer={view:null,acks:new Map(),closed:false},ws=new WebSocket(h.student.replace('http:','ws:')+'/match',{origin:h.student});peer.ws=ws;peers.push(peer);ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));ws.on('message',d=>{const x=JSON.parse(d);if(x.view)peer.view=x.view;if(x.type==='ack')peer.acks.set(x.requestId,x.accepted)});ws.on('error',()=>peer.closed=true);ws.on('close',()=>peer.closed=true);return peer}
const saved=new Map(),prior=new Map();
// Linux process RSS is exploratory only: not Android PSS, not additive physical RAM.
let samples=[],sampling=null;async function sample(main,phase){const rows=[];for(const [name,p] of [['p5',main],...Object.values(hosts).map(h=>[h.gameId,h.process])]){if(!p?.pid)continue;const raw=await readFile('/proc/'+p.pid+'/status','utf8');const rss=Number(raw.match(/^VmRSS:\s+(\d+) kB/m)?.[1]);assert.ok(rss>0);rows.push({name,rssKiB:rss});}samples.push({phase,rows});}
try{
 for(const h of Object.values(hosts))await startHost(h);
 const main=await startP5();
 for(const h of Object.values(hosts))await must(()=>p5('discover',{id:h.server,endpoint:h.studentEP}));
 const code=await must(()=>p5('board/pair/open',{classId:'class-1',classLabel:'가상학급'}));
 const claim=await must(()=>board('pair/request',{code:code.code,boardId:boardID},false));
 await must(()=>p5('board/pair/approve',{requestId:claim.requestId,boardId:boardID,classId:'class-1'}));
 boardToken=(await must(()=>board('pair/claim',claim,false))).token;
 activeBoardBoot=(await good('current')).p5Boot;
 let seq=0;
 await sleep(10000);await sample(main,'all-idle');
 for(const gameId of ['puzzle-bubble','infinite-stairs','fish-bread','dance','air-hockey','infinite-stairs']){
  seq++;
  const h=hosts[gameId],others=Object.values(hosts).filter(x=>x!==h);
  const count=seats;
  const students=Array.from({length:count},(_,i)=>({number:3*(i+1),name:'가상학생'+seq+(i%2?'나':'가')})),roster={classId:'class-1',students};
  const current=await good('current');
  id=(await must(()=>board('rooms/open',{commandId:token(),expectedRevision:current.expectedRevision,game:gameId,mode:'individual',scope:'private',seats:count,durationMs:h.duration,roster}))).roomId;
  for(const other of others)assert.notEqual((await p5('reserve',{id:token(),server:other.server,game:other.gameId,seats})).status,200,'shared device accepted concurrent reserve '+other.gameId);
  const cmd=async()=>({commandId:token(),expectedRevision:(await must(()=>board('rooms'))).revision,roomId:id});
  await must(async()=>board('rooms/setup',await cmd()));
  const inv=await must(()=>board('rooms/invitation',{roomId:id}));
  assert.equal(inv.studentEndpoint,h.student);
  const old=prior.get(gameId);
  if(old){
   assert.notEqual(inv.sessionId,old.inv.sessionId);assert.notEqual(inv.entryToken,old.inv.entryToken);
   assert.notEqual((await req(h.student,'/api/join',null,{entryToken:old.inv.entryToken,number:3,name:'Old'})).status,200);
   assert.notEqual((await req(h.student,'/api/self',null,{sessionId:old.claims[0].sessionId,playerToken:old.claims[0].playerToken})).status,200);
   await until(()=>old.peers.every(p=>p.closed),15000);
  }
  const invitation=await must(()=>req(h.student,'/api/invitation',null,{entryToken:inv.entryToken}));
  assert.equal(invitation.linked,true);assert.deepEqual(invitation.numbers.map(({number,name})=>({number,name})),students);
  assert.notEqual((await req(h.student,'/api/join',null,{entryToken:inv.entryToken,number:1,name:'Wrong'})).status,200);
  const claims=[],roundPeers=[];
  for(const row of students){const seat=await must(()=>req(h.student,'/api/join',null,{entryToken:inv.entryToken,number:row.number,name:'Wrong'}));assert.equal(seat.name,row.name);assert.equal(seat.number,row.number);claims.push(seat);roundPeers.push(connect(h,seat))}
  await until(()=>roundPeers.every(p=>p.view&&!p.closed));
  if(gameId==='air-hockey'){
   for(const p of roundPeers)p.ws.send(JSON.stringify({type:'choice',requestId:10,round:1,character:'HOJA'}));
   await until(()=>roundPeers.every(p=>p.acks.get(10)===true));
  }
  await must(async()=>board('rooms/ready',await cmd()));await must(async()=>board('rooms/start',await cmd()));
  await until(()=>roundPeers.every(p=>p.view?.phase==='playing'));
  const live=await until(async()=>{const v=await good('current');return v.room?.phase==='playing'&&v.room.liveStudents?.length===count?v:null});
  assert.equal(live.room.game,gameId);assert.deepEqual(live.room.roster,roster);
  if(gameId==='air-hockey'){
   assert.equal(live.room.hockeyMatches.length,seats/2);
   for(let i=0;i<seats;i++)roundPeers[i].ws.send(JSON.stringify({type:'input',requestId:11,round:1,input:{seq:0,s:[[performance.now(),i%2?1200:200,240]]}}));
   await until(()=>roundPeers.every(p=>p.acks.get(11)===true));
  }else if(gameId==='puzzle-bubble'){
   await until(()=>roundPeers.every(p=>p.view?.field&&!p.view.field.shot));
   for(const p of roundPeers)p.ws.send(JSON.stringify({type:'input',requestId:11,round:1,seq:p.view.field.nextInputSeq,action:'fire',angle:0}));
   await until(()=>roundPeers.every(p=>p.acks.get(11)===true),20000);
  }else{
   let actor=roundPeers[0],action;
   if(gameId==='infinite-stairs'){const v=actor.view.state;action={value:v.path[0]===v.dir?'forward':'turn'};}
   else if(gameId==='fish-bread')action={type:'prep',fill:0};
   else{const event=actor.view.state.event;actor=roundPeers[event.owner];await until(()=>actor.view?.state?.time>=event.at-.035,15000);action={type:'tap',event:actor.view.state.next};}
   actor.ws.send(JSON.stringify({type:'input',round:1,seq:0,requestId:11,action,score:99999}));await until(()=>actor.acks.get(11)===true);
  }
  await sample(main,gameId+'-playing');
  // Both games: exercise one disconnect and authenticated return to the same seat.
  const index=count-1,oldPeer=roundPeers[index],cred=claims[index];
  oldPeer.ws.terminate();await until(()=>oldPeer.closed);
  const restored=await must(()=>req(h.student,'/api/self',null,{sessionId:cred.sessionId,playerToken:cred.playerToken}));
  assert.equal(restored.number,students[index].number);
  assert.equal(restored.name,students[index].name);
  roundPeers[index]=connect(h,cred);
  await until(()=>roundPeers[index].view?.phase==='playing'&&!roundPeers[index].closed);
  // Hockey's canonical clock stops for serves/goals, and a tie goes to
  // golden goal. Keep the real student inputs active; no score/timer injection.
  const end=Date.now()+(gameId==='air-hockey'?240000:h.duration+35000);
  let done=null,lastDiagnostic=0,nextPoll=0;
  const seqs=new Map(roundPeers.map((p,i)=>[p,i===index?0:1]));
  const requestIDs=new Map(roundPeers.map(p=>[p,12]));
  while(Date.now()<end){
   const now=Date.now();
   if(gameId==='air-hockey'){
    for(const [i,p] of roundPeers.entries()){
     const v=p.view,st=v?.field?.state;
     if(p.closed||v?.phase!=='playing'||st?.st!=='live'||!Array.isArray(st.p)||!Array.isArray(st.m)||!v.meta||p.ws.readyState!==WebSocket.OPEN)continue;
     const side=v.side,w=v.meta.w,ht=v.meta.h;
     if(![0,1].includes(side)||!Number.isFinite(w)||!Number.isFinite(ht))continue;
     const [x,y,vx]=st.p;
     if(![x,y,vx].every(Number.isFinite))continue;
     // One ordinary attacking player tracks the puck, the other moves off the goal line.
     // All movement is authorized through the same normal student WS command.
     const attack=side===0;
     const tx=attack?Math.max(80,Math.min(w/2-70,x-55)):w-160;
     const ty=attack?Math.max(90,Math.min(ht-90,y)):Math.max(90,Math.min(ht-90,y>ht/2?100:ht-100));
     const requestId=requestIDs.get(p),inputSeq=seqs.get(p);
     p.ws.send(JSON.stringify({type:'input',requestId,round:1,input:{seq:inputSeq,s:[[performance.now(),tx,ty]]}}));
     requestIDs.set(p,requestId+1);seqs.set(p,inputSeq+1);
    }
   }
   if(now>=nextPoll){
    nextPoll=now+750;
    const v=await good('current');
    if(v.room?.phase==='results'&&v.room.roomId===id){done=v;break;}
    if(now-lastDiagnostic>=15000){
     lastDiagnostic=now;
     const states=gameId==='air-hockey'?roundPeers.filter(p=>p.view?.side===0).map(p=>{const st=p.view?.field?.state;return {phase:p.view?.phase??null,state:st?.st??null,clock:st?.cl??null,golden:st?.gg??null,tick:st?.t??null,score:st?.sc??null};}):[];
     console.log('ROUND_PROGRESS '+JSON.stringify({round:seq,game:gameId,boardPhase:v.room?.phase??null,states}));
    }
   }
   await sleep(250);
  }
  assert.ok(done,'actual result deadline exceeded (see ROUND_PROGRESS)');
  if(gameId==='air-hockey')assert.ok(done.room.final.hockey.matches.every(m=>m.decision==='final'),'no unresolved duel may count as a completed play test');
  assert.deepEqual(done.room.roster,roster);assert.deepEqual(done.room.final.students.map(x=>x.number).sort((a,b)=>a-b),students.map(x=>x.number));
  const results=await must(()=>p5('results'));assert.equal(results.length,seq);
  for(const row of results){assert.equal(row.acked,true);if(saved.has(row.id))assert.equal(row.gameDigest,saved.get(row.id));else saved.set(row.id,row.gameDigest)}
  assert.equal(saved.size,seq);
  prior.set(gameId,{inv,claims,peers:roundPeers});
  assert.equal(main.exitCode,null);assert.equal(main.signalCode,null);
  assert.equal((await good('current')).p5Boot,activeBoardBoot);
  for(const x of Object.values(hosts)){assert.equal(x.process.exitCode,null);assert.equal(x.process.signalCode,null);assert.equal((await must(()=>req(x.student,'/pool/v1/hello'))).boot,x.boot)}
  console.log('PASS sequential round '+seq+' '+gameId+' '+count+' seats; input ACK, reconnect, result ACK, unchanged process boots');
 }
 await sample(main,'all-finished');
 console.log('FIVE_HOST_ONE_DEVICE_PASS six actual rounds; all five hosts alive; one shared device reservation at a time; distinct durable results');
 console.log('LINUX_RSS_KIB_NOT_PHONE_PSS '+JSON.stringify(samples));
}finally{for(const p of peers)p.ws.terminate();for(const p of [...children])await stop(p);await rm(dir,{recursive:true,force:true})}
