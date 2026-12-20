// G5 pinned test-only derivative of tools/serverpool-p5/common-roster-hockey-e2e.mjs (bc6bf3b5).
// Three independent processes: real Go game host, P5, synthetic board/student driver.
// No new bot wire: legacy refusals are expected. The 22-human case is not a 21+bot success.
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
const {WebSocket}=createRequire(import.meta.url)(process.env.HOJA_TEST_WS);
const gameId='air-hockey',seats=22,duration=90000;
const numbers=Array.from({length:seats},(_,i)=>i*3+3),roster={classId:'class-1',students:numbers.map((number,i)=>({number,name:i%2?'가상나':'가상가'}))};
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'p5-gate-b-')),token=()=>randomBytes(24).toString('hex'),secret=randomBytes(32),controlKey=randomBytes(32),admin=token(),server='game-1',network='isolated';
let id;const boardEP=ip+':28864',boardID=token();let boardToken,activeBoardBoot;
const studentEP=ip+':28862',controlEP=ip+':28863',student='http://'+studentEP,mainEP='127.0.0.1:28780';
const cert=join(dir,'cert.pem'),key=join(dir,'key.pem'),pool=join(dir,'pool.json'),control=join(dir,'control.json'),config=join(dir,'p5.json'),boardConfig=join(dir,'board.json'),state=join(dir,'p5-state.json'),resultDir=join(dir,'results');
execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-test','-addext','subjectAltName=IP:'+ip,'-keyout',key,'-out',cert],{stdio:'ignore'});
const ca=await readFile(cert),pin=createHash('sha256').update(new X509Certificate(ca).raw).digest('hex');
await writeFile(pool,JSON.stringify({id:server,network,secret:secret.toString('base64')}),{mode:0o600});
await writeFile(control,JSON.stringify({bind:controlEP,cert,key,controlSecret:controlKey.toString('base64'),receiptDir:join(dir,'receipts')}),{mode:0o600});
await writeFile(config,JSON.stringify({adminToken:admin,servers:{[server]:{secret:secret.toString('base64'),network,capacity:seats,qualified:true,games:{[gameId]:seats},externalUsed:0,controlEndpoint:controlEP,controlSecret:controlKey.toString('base64'),controlPin:pin}}}),{mode:0o600});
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
const gameOp=(op,payload)=>must(()=>p5('game/'+op,{id,...(payload?{payload}:{})}));
let main,game;
async function startGame(){game=await launch(process.env.HOJA_GAME,['serve-hockey-class-pool'],{HOJA_HOCKEY_CLASS_POOL_CANDIDATE:'1',HOJA_STUDENT_BIND:studentEP,HOJA_POOL_CONFIG:pool,HOJA_CONTROL_CONFIG:control,HOJA_RESULT_DIR:resultDir,HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:gameId,HOJA_EXTRA_POOL_CANDIDATE:gameId!=='puzzle-bubble'?'1':''},'GO_HOST_READY');return until(async()=>{const r=await req(student,'/pool/v1/hello');return r.status===200&&r.data?.boot?r.data.boot:null})}
async function startP5(){main=await launch(process.env.HOJA_P5,['-mode','main','-listen',mainEP,'-config',config,'-state',state,'-board-config',boardConfig],{},'P5_READY')}
function connect(s){const peer={view:null,acks:new Map(),states:0,closed:false},ws=new WebSocket(student.replace('http:','ws:')+'/match',{origin:student});peer.ws=ws;peers.push(peer);ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));ws.on('message',d=>{const x=JSON.parse(d);if(x.view)peer.view=x.view;if(x.type==='state')peer.states++;if(x.type==='ack')peer.acks.set(x.requestId,x.accepted)});ws.on('error',()=>peer.closed=true);ws.on('close',()=>peer.closed=true);return peer}
// Read-only signed status calls exercise actual game-host time window without changing system time.
async function skew(boot,offset){const issuedAt=Date.now()+offset,expiresAt=issuedAt+4000,commandId=token(),nonce=token(),payload={},payloadSha256=createHash('sha256').update('{}').digest('hex'),action='status',reservationId=id;
 const mac=createHmac('sha256',controlKey).update(JSON.stringify(['hoja-pool-control-v1','POST','/pool/v1/control',1,server,boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payloadSha256])).digest('hex');
 const raw=JSON.stringify({schema:1,serverId:server,hostBoot:boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payload,payloadSha256,mac});
 return new Promise((resolve,reject)=>{const q=https.request('https://'+controlEP+'/pool/v1/control',{method:'POST',ca,headers:{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)},timeout:4000},r=>{r.resume();r.on('end',()=>resolve(r.statusCode))});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)})}
// The existing HMAC envelope; check response authentication too. Test-generated credentials only.
async function signed(boot,reservationId,action,payload,want,commandId=token()){
 const issuedAt=Date.now(),expiresAt=issuedAt+4000,nonce=token(),hash=s=>createHash('sha256').update(s).digest('hex'),payloadSha256=hash(JSON.stringify(payload));
 const mac=createHmac('sha256',controlKey).update(JSON.stringify(['hoja-pool-control-v1','POST','/pool/v1/control',1,server,boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payloadSha256])).digest('hex');
 const raw=JSON.stringify({schema:1,serverId:server,hostBoot:boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payload,payloadSha256,mac});
 const r=await new Promise((resolve,reject)=>{const q=https.request('https://'+controlEP+'/pool/v1/control',{method:'POST',ca,headers:{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)},timeout:4000},r=>{const chunks=[];r.on('data',d=>chunks.push(d));r.on('end',()=>resolve({status:r.statusCode,body:Buffer.concat(chunks).toString('utf8')}))});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)});
 assert.equal(r.status,200,action);const out=JSON.parse(r.body);assert.equal(out.schema,1);assert.equal(out.serverId,server);assert.equal(out.hostBoot,boot);assert.equal(out.commandId,commandId);assert.equal(out.requestMac,mac);assert.equal(out.status,want,action);assert.equal(out.payloadSha256,hash(JSON.stringify(out.payload)));assert.equal(out.mac,createHmac('sha256',controlKey).update(JSON.stringify(['hoja-pool-control-response-v1',1,server,boot,commandId,want,out.payloadSha256,mac])).digest('hex'));return out.payload;
}
try{
 const first=await startGame();await startP5();
 await must(()=>p5('discover',{id:server,endpoint:studentEP}));
 const code=await must(()=>p5('board/pair/open',{classId:'class-1',classLabel:'시험'}));
 const claim=await must(()=>board('pair/request',{code:code.code,boardId:boardID},false));
 assert.equal((await board('pair/claim',claim,false)).status,403);
 await must(()=>p5('board/pair/approve',{requestId:claim.requestId,boardId:boardID,classId:'class-1'}));
 const binding=await must(()=>board('pair/claim',claim,false));boardToken=binding.token;
 const rooms=await must(()=>board('rooms'));const bootBefore=await must(()=>board('current'));activeBoardBoot=bootBefore.p5Boot;const open={commandId:token(),expectedRevision:rooms.revision,game:gameId,mode:'individual',scope:'private',seats,durationMs:duration,roster};
 // A real board request with 21 humans must not create any room or receipt on the old P5.
 const odd={...open,commandId:token(),seats:21,roster:{...roster,students:roster.students.slice(0,21)}};
 const oddReply=await board('rooms/open',odd);assert.equal(oddReply.status,409);assert.equal((await must(()=>board('receipt',{commandId:odd.commandId}))).state,'missing');assert.deepEqual((await must(()=>board('rooms'))).rooms,rooms.rooms);
 // Independently exercise the old host's *signed* setup boundary, not only P5's parser.
 const trial=token(),caps=await signed(first,trial,'capabilities',{},'ok');assert.equal(caps.schema,1);assert.equal(caps.maxSeats,22);
 const pre=await signed(first,trial,'status',{},'ok');assert.equal(pre.reservation,null);assert.equal(pre.joined,0);
 const oldSetup={sessionId:pre.sessionId,reservationId:trial,gameId:'air-hockey',mode:'individual',classes:[{label:'test',capacity:21,roster:odd.roster.students}],durationMs:90000,expected:21};
 await signed(first,trial,'setup',oldSetup,'rejected');
 // This deliberately unsupported marker is a negative probe, NOT a proposed production wire.
 await signed(first,trial,'setup',{...oldSetup,bot:{kind:'bot'}},'rejected');
 await signed(first,trial,'setup',{...oldSetup,classes:[{label:'test',capacity:22,roster:[...odd.roster.students,{kind:'bot',number:999,name:'bot'}]}],expected:22},'rejected');
 const unchanged=await signed(first,trial,'status',{},'ok');assert.equal(unchanged.sessionId,pre.sessionId);assert.equal(unchanged.reservation,null);assert.equal(unchanged.joined,0);assert.equal(unchanged.connected,0);
 console.log('G5_LEGACY_MIXED_REFUSAL_PASS P5 21 rejected without receipt; signed host odd/unknown/fake-human bot rejected before reserve');
 assert.equal((await board('rooms/open',open,true,null)).status,409);assert.equal((await board('rooms/open',open,true,token())).status,409);id=(await must(()=>board('rooms/open',open,true,bootBefore.p5Boot))).roomId;assert.ok(id);assert.equal((await must(()=>board('rooms/open',open))).roomId,id);const openedReceipt=await must(()=>board('receipt',{commandId:open.commandId}));assert.equal(openedReceipt.state,'committed');assert.equal(openedReceipt.roomId,id);assert.equal(openedReceipt.action,'open');assert.equal((await must(()=>board('receipt',{commandId:token()}))).state,'missing');
 assert.equal((await must(()=>board('rooms'))).rooms.length,1);
 const stale={...open,commandId:token()};assert.equal((await board('rooms/open',stale)).status,409);await must(()=>board('receipt/abandon',{commandId:stale.commandId,p5Boot:activeBoardBoot}));assert.equal((await must(()=>board('receipt',{commandId:stale.commandId}))).state,'abandoned');assert.equal((await board('rooms/open',{...stale,expectedRevision:(await must(()=>board('rooms'))).revision})).status,409);assert.equal((await board('receipt/abandon',{commandId:open.commandId,p5Boot:activeBoardBoot})).status,409);
 console.log('PASS real private-IP board TLS pairing and durable board room reservation');
 for(const offset of [-1000,1000])assert.equal(await skew(first,offset),200);
 for(const offset of [-6000,6000])assert.equal(await skew(first,offset),403);
 const makeCommand=async()=>({commandId:token(),expectedRevision:(await must(()=>board('rooms'))).revision,roomId:id});
 const setup=await makeCommand();assert.equal((await must(()=>board('rooms/setup',setup))).roomId,id);assert.equal((await must(()=>board('rooms/setup',setup))).roomId,id);
 const inv=await must(()=>board('rooms/invitation',{roomId:id}));assert.equal(inv.classId,'class-1');assert.equal(inv.studentEndpoint,student);assert.equal(inv.roomId,id);assert.equal(inv.classes,undefined);assert.equal(inv.url,student+'/#entry='+inv.entryToken);const waiting=await must(()=>board('current'));assert.equal(waiting.room.phase,'waiting');assert.equal(waiting.room.canStart,false);assert.equal(waiting.p5Boot,inv.p5Boot);
 const created={sessionId:inv.sessionId};
 const premature=await makeCommand();assert.equal((await board('rooms/start',premature)).status,409);
 const ready=await makeCommand();await must(()=>board('rooms/ready',ready));assert.equal((await board('rooms/start',await makeCommand())).status,409);
 const listed=await must(()=>req(student,'/api/invitation',null,{entryToken:inv.entryToken}));assert.equal(listed.linked,true);assert.deepEqual(listed.numbers.map(({number,name})=>({number,name})),roster.students);assert.deepEqual(waiting.room.roster,roster);
 for(let n=1;n<=seats;n++){const seat=await must(()=>req(student,'/api/join',null,{entryToken:inv.entryToken,number:numbers[n-1],name:'위조'}));assert.equal(seat.name,roster.students[n-1].name);connect(seat);if(n<seats){await until(()=>peers.every(x=>x.view&&!x.closed));assert.equal((await must(()=>board('current'))).room.canStart,false);assert.equal((await board('rooms/start',await makeCommand())).status,409);}}
 await until(()=>peers.every(x=>x.view&&!x.closed));assert.equal(new Set(peers.map(x=>x.view.sessionId??x.view.selfId)).size>=seats/2,true);
 for(const p of peers)p.ws.send(JSON.stringify({type:'choice',requestId:10,round:1,character:'HOJA'}));
 await until(()=>peers.every(x=>x.acks.get(10)===true));
 const start=await makeCommand();await must(()=>board('rooms/start',start));assert.equal((await must(()=>board('rooms/start',start))).roomId,id);
 await until(()=>peers.every(x=>x.view?.phase==='playing'));
 const playing=await until(async()=>{const v=await must(()=>board('current'));return v.room.phase==='playing'&&v.room.hockeyMatches?.length===seats/2?v:null});
 assert.deepEqual(playing.room.roster,roster);assert.equal(playing.room.canStart,false);assert.deepEqual(playing.room.liveStudents.map(x=>x.number),numbers);assert.ok(playing.room.liveStudents.every(x=>x.connected&&x.status==='playing'));assert.ok(playing.room.hockeyMatches.every(x=>x.state==='live'&&x.students.length===2));
 for(let i=0;i<seats;i++)peers[i].ws.send(JSON.stringify({type:'input',requestId:11,round:1,input:{seq:0,s:[[performance.now(),i%2?1200:200,200+i*10]]}}));
 await until(()=>peers.every(x=>x.acks.get(11)===true));
 const rev1=(await snapshot()).revision,before=peers.map(x=>x.states);await stop(main);main=null;await sleep(1000);assert.ok(peers.every((x,i)=>!x.closed&&x.states>before[i]));
 await startP5();assert.ok((await snapshot()).revision>rev1);await until(async()=>{const v=await snapshot();return v.servers.some(x=>x.id===server&&x.online)});
 // Disconnect only one seat per pair. Verify one match paused, other ten live.
 peers[seats-1].ws.terminate();await until(()=>peers[seats-2].view?.field?.state?.st==='paused');
 const paused=await until(async()=>{const v=await must(()=>board('current'));return v.room.hockeyMatches?.[seats/2-1]?.state==='paused'?v:null});assert.ok(paused.room.hockeyMatches.slice(0,-1).every(m=>m.state==='live'));
 await stop(main);main=null;
 for(let i=1;i<seats-2;i+=2)peers[i].ws.terminate();
 const rid=created.sessionId+'-1',recordPath=join(resultDir,created.sessionId+'.class-result.json');
 console.log('PASS actual P5 start, 22 WS, signed live score projection, P5 restart and independent pause');
 // Aggregate is assembled by authenticated results poll. After all eleven durable
 // constituent records exist, restart game and P5, recover exact aggregate.
 await until(async()=>{const {readdir}=await import('node:fs/promises');return (await readdir(resultDir)).filter(x=>/^[a-f0-9]{48}-1\.json$/.test(x)).length===seats/2},45000);
 console.log('PASS eleven constituent result files durable');
 await stop(game);game=null;const second=await startGame();assert.notEqual(first,second);await startP5();
 const saved=await until(async()=>{const v=await must(()=>p5('results'));return v.length===1&&v[0].acked?v[0]:null},35000);
 const original=await readFile(recordPath,'utf8');assert.equal(saved.payload.recordJson,original);assert.equal(saved.gameDigest,JSON.parse(original).digest);
 const done=await until(async()=>{const v=await must(()=>board('current'));return v.room.phase==='results'?v:null});
 assert.deepEqual(done.room.roster,roster);assert.equal(done.room.resultId,rid);assert.equal(done.room.final.hockey.matches.length,seats/2);assert.equal(done.room.final.hockey.pending,seats/2);assert.equal(done.room.final.winnerNumber,null);assert.deepEqual(done.room.final.students.map(x=>x.number),numbers);assert.ok(done.room.final.students.every(x=>x.status==='undecided'));
 assert.equal(await readFile(join(resultDir,created.sessionId+'.class-ack.json'),'utf8'),saved.gameDigest);
 const originalRecord=JSON.parse(original);assert.equal(originalRecord.result.rows.length,seats);assert.equal(originalRecord.result.matches.length,seats/2);assert.deepEqual(originalRecord.result.rows.map(r=>r.number),numbers);assert.ok(originalRecord.result.matches.every(m=>m.result.rows.length===2&&m.result.rewards.coins===false&&m.result.rewards.hallOfFame===false));
 assert.equal(new Set(originalRecord.result.rows.map(r=>r.id)).size,seats);for(const m of originalRecord.result.matches){assert.equal(await readFile(join(resultDir,m.resultId+'.ack'),'utf8'),m.digest)}
 // Recovery after host replacement: wrong digest remains rejected; exact retry is idempotent.
 const wrongDigest=(saved.gameDigest[0]==='0'?'1':'0')+saved.gameDigest.slice(1);await signed(second,id,'resultAck',{resultId:rid,digest:wrongDigest},'rejected');
 const ackCommand=token(),ackBody={resultId:rid,digest:saved.gameDigest};const firstAck=await signed(second,id,'resultAck',ackBody,'ok',ackCommand);assert.equal(firstAck.accepted,true);assert.deepEqual(await signed(second,id,'resultAck',ackBody,'ok',ackCommand),firstAck);assert.equal(await readFile(recordPath,'utf8'),original);assert.equal(await readFile(join(resultDir,created.sessionId+'.class-ack.json'),'utf8'),saved.gameDigest);
 await stop(main);main=null;await startP5();const restored=await must(()=>board('current'));assert.deepEqual(restored.room.final,done.room.final);assert.deepEqual(restored.room.roster,roster);
 console.log('G5_PINNED_22_HUMANS_PASS actual P5 + enrolled host, board TLS, 22 WS, eleven duels, human-only pending aggregate, dual crash and durable ACK replay; 21 + bot remains HOLD');
}finally{for(const p of peers)p.ws.terminate();for(const p of [...children])await stop(p);await rm(dir,{recursive:true,force:true})}

