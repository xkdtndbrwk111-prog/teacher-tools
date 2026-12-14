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
const {WebSocket}=createRequire(import.meta.url)(process.env.HOJA_TEST_WS);
const gameId='puzzle-bubble',stairs=gameId==='infinite-stairs',fish=gameId==='fish-bread',dance=gameId==='dance',coop=fish||dance,seats=Number(process.env.HOJA_TEST_SEATS||2),duration=stairs?40000:fish?120000:dance?63000:30000;assert.ok(stairs||coop||gameId==='puzzle-bubble');assert.ok(seats===2||fish&&seats===4);
let ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&x.address!==process.env.HOJA_REBIND_TEST_IP&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'p5-gate-b-')),token=()=>randomBytes(24).toString('hex'),secret=randomBytes(32),controlKey=randomBytes(32),admin=token(),server='game-1',network='isolated';
let id;let boardEP=ip+':28864';const boardID=token();let boardToken,activeBoardBoot;
let studentEP=ip+':28862',controlEP=ip+':28863',student='http://'+studentEP;const mainEP='127.0.0.1:28780';
const cert=join(dir,'cert.pem'),key=join(dir,'key.pem'),pool=join(dir,'pool.json'),control=join(dir,'control.json'),config=join(dir,'p5.json'),boardConfig=join(dir,'board.json'),state=join(dir,'p5-state.json'),resultDir=join(dir,'results');
execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-test','-addext','subjectAltName=IP:'+ip,'-keyout',key,'-out',cert],{stdio:'ignore'});
let ca=await readFile(cert),pin=createHash('sha256').update(new X509Certificate(ca).raw).digest('hex');
await writeFile(pool,JSON.stringify({id:server,network,secret:secret.toString('base64')}),{mode:0o600});
await writeFile(control,JSON.stringify({bind:controlEP,cert,key,controlSecret:controlKey.toString('base64'),receiptDir:join(dir,'receipts')}),{mode:0o600});
await writeFile(config,JSON.stringify({adminToken:admin,servers:{[server]:{secret:secret.toString('base64'),network,capacity:seats,qualified:true,games:{[gameId]:seats},externalUsed:0,controlEndpoint:controlEP,controlSecret:controlKey.toString('base64'),controlPin:pin}}}),{mode:0o600});
await writeFile(boardConfig,JSON.stringify({bind:boardEP,cert,key}),{mode:0o600});
const sleep=ms=>new Promise(r=>setTimeout(r,ms)),children=new Set(),peers=[];
async function until(fn,ms=15000){const end=Date.now()+ms;let last;while(Date.now()<end){try{const v=await fn();if(v)return v}catch(e){last=e}await sleep(100)}throw Error('timeout '+(last?.message??''))}
async function launch(bin,args,env,marker){const p=spawn(bin,args,{env:{...process.env,...env},stdio:['ignore','pipe','pipe']});children.add(p);let out='',err='';p.stdout.on('data',d=>out+=d);p.stderr.on('data',d=>err+=d);await until(()=>{if(p.exitCode!==null)throw Error('child exited '+marker+': '+err.slice(-400));return out.includes(marker+' ')},25000);return p}
async function stop(p){if(!p)return;if(p.exitCode===null&&p.signalCode===null){const done=new Promise(r=>p.once('exit',r));p.kill('SIGKILL');await done}children.delete(p)}
async function req(base,path,t,body){const r=await fetch(base+path,{method:body===undefined?'GET':'POST',headers:{...(t?{Authorization:'Bearer '+t}:{}),'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(7000),redirect:'error'});let data;try{data=await r.json()}catch{}return {status:r.status,data}}
const p5=(path,body)=>req('http://'+mainEP,'/v1/'+path,admin,body);
async function must(fn){const r=await fn();assert.equal(r.status,200,JSON.stringify(r.data));return r.data}
const snapshot=()=>must(()=>p5('snapshot'));
async function board(path,body,auth=true,boot=activeBoardBoot){const raw=body===undefined?'':JSON.stringify(body);return new Promise((resolve,reject)=>{const q=https.request('https://'+boardEP+'/board/v1/'+path,{method:body===undefined?'GET':'POST',ca,checkServerIdentity:(host,c)=>{if(createHash('sha256').update(c.raw).digest('hex')!==pin)return Error('pin mismatch');return checkServerIdentity(host,c)},headers:{...(boot?{'X-Hoja-P5-Boot':boot}:{}),...(auth?{Authorization:'Bearer '+boardToken,'X-Hoja-Board-ID':boardID}:{}),...(raw?{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)}:{})},timeout:8000},r=>{let buf='';r.on('data',d=>buf+=d);r.on('end',()=>{let data;try{data=JSON.parse(buf)}catch{}resolve({status:r.statusCode,data})})});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)})}
const gameOp=(op,payload)=>must(()=>p5('game/'+op,{id,...(payload?{payload}:{})}));
let main,game,renewTimer,renewPending,renewError;
async function renew(){await must(()=>p5('admission/renew',{}))}
async function startRenew(){await renew();renewTimer=setInterval(()=>{if(!renewPending)renewPending=renew().catch(e=>{renewError=e}).finally(()=>{renewPending=null})},750)}
async function stopRenew(){clearInterval(renewTimer);renewTimer=null;await renewPending;if(renewError)throw renewError}
async function startGame(){game=await launch(process.env.HOJA_GAME,['serve'],{HOJA_STUDENT_BIND:studentEP,HOJA_POOL_CONFIG:pool,HOJA_CONTROL_CONFIG:control,HOJA_RESULT_DIR:resultDir,HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:gameId,HOJA_EXTRA_POOL_CANDIDATE:gameId!=='puzzle-bubble'?'1':''},'GO_HOST_READY');return until(async()=>{const r=await req(student,'/pool/v1/hello');return r.status===200&&r.data?.boot?r.data.boot:null})}
async function startP5(){main=await launch(process.env.HOJA_P5,['-mode','main','-listen',mainEP,'-config',config,'-state',state,'-board-config',boardConfig,'-admission-lease'],{},'P5_READY')}
function connect(s){const peer={view:null,acks:new Map(),states:0,closed:false},ws=new WebSocket(student.replace('http:','ws:')+'/match',{origin:student});peer.ws=ws;peers.push(peer);ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));ws.on('message',d=>{const x=JSON.parse(d);if(x.view)peer.view=x.view;if(x.type==='state')peer.states++;if(x.type==='ack')peer.acks.set(x.requestId,x.accepted)});ws.on('error',()=>peer.closed=true);ws.on('close',()=>peer.closed=true);return peer}
async function fire(peer,requestId){await until(()=>peer.view?.phase==='playing'&&!peer.view?.field?.shot&&!peer.closed);const v=peer.view,cmd=stairs?{seq:(v.ack??-1)+1,action:{value:v.state.path[0]===v.state.dir?'forward':'turn'}}:{seq:v.field.nextInputSeq,action:'fire',angle:0};peer.ws.send(JSON.stringify({type:'input',requestId,round:1,...cmd}));await until(()=>peer.acks.has(requestId));assert.equal(peer.acks.get(requestId),true)}
// Read-only signed status calls exercise actual game-host time window without changing system time.
async function skew(boot,offset){const issuedAt=Date.now()+offset,expiresAt=issuedAt+4000,commandId=token(),nonce=token(),payload={},payloadSha256=createHash('sha256').update('{}').digest('hex'),action='status',reservationId=id;
 const mac=createHmac('sha256',controlKey).update(JSON.stringify(['hoja-pool-control-v1','POST','/pool/v1/control',1,server,boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payloadSha256])).digest('hex');
 const raw=JSON.stringify({schema:1,serverId:server,hostBoot:boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payload,payloadSha256,mac});
 return new Promise((resolve,reject)=>{const q=https.request('https://'+controlEP+'/pool/v1/control',{method:'POST',ca,headers:{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)},timeout:4000},r=>{r.resume();r.on('end',()=>resolve(r.statusCode))});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)})}
try{
 const first=await startGame();await startP5();
 await must(()=>p5('discover',{id:server,endpoint:studentEP}));
 const code=await must(()=>p5('board/pair/open',{classId:'class-1',classLabel:'시험'}));
 const claim=await must(()=>board('pair/request',{code:code.code,boardId:boardID},false));
 assert.equal((await board('pair/claim',claim,false)).status,403);
 await must(()=>p5('board/pair/approve',{requestId:claim.requestId,boardId:boardID,classId:'class-1'}));
 const binding=await must(()=>board('pair/claim',claim,false));boardToken=binding.token;
 const rooms=await must(()=>board('rooms'));const bootBefore=await must(()=>board('current'));assert.equal(bootBefore.admissionOpen,false);activeBoardBoot=bootBefore.p5Boot;const open={commandId:token(),expectedRevision:rooms.revision,game:gameId,mode:'individual',scope:'private',seats,durationMs:duration};
 assert.equal((await board('rooms/open',open)).status,409,'new process must start closed');
 await renew();assert.equal((await must(()=>board("current"))).admissionOpen,true);await sleep(4500);assert.equal((await must(()=>board("current"))).admissionOpen,false);open.expectedRevision=(await must(()=>board('rooms'))).revision;assert.equal((await board('rooms/open',open)).status,409,'expired lease must reject open');
 assert.equal((await must(()=>board('receipt',{commandId:open.commandId}))).state,'missing');
 await startRenew();assert.equal((await must(()=>board("current"))).admissionOpen,true);open.expectedRevision=(await must(()=>board('rooms'))).revision;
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
 for(let n=1;n<=seats;n++){connect(await must(()=>req(student,'/api/join',null,{entryToken:inv.entryToken,number:n,name:['가','나','다','라'][n-1]})));if(coop&&n<seats){await until(()=>peers.every(x=>x.view&&!x.closed));assert.equal((await must(()=>board('current'))).room.canStart,false);assert.equal((await board('rooms/start',await makeCommand())).status,409);}}
 await until(()=>peers.every(x=>x.view&&!x.closed));
 const start=await makeCommand();await must(()=>board('rooms/start',start));assert.equal((await must(()=>board('rooms/start',start))).roomId,id);assert.equal((await must(()=>board('receipt',{commandId:start.commandId}))).state,'committed');
 const rejoin=await must(()=>board('rooms/invitation',{roomId:id}));assert.equal(rejoin.rejoinOnly,true);assert.equal(rejoin.url,inv.url);assert.equal((await req(student,'/api/join',null,{entryToken:inv.entryToken,number:2,name:'다'})).status>=400,true);
 await until(()=>peers.every(x=>x.view?.phase==='playing'));const playing=await until(async()=>{const v=await must(()=>board('current'));return v.room.phase==='playing'&&v.room.liveStudents?.length===seats?v:null});assert.equal(playing.room.canStart,false);assert.deepEqual(playing.room.liveStudents.map(x=>x.number),Array.from({length:seats},(_,i)=>i+1));assert.ok(playing.room.liveStudents.every(x=>x.status===(stairs?'racing':coop?'cooperating':'alive')&&x.connected===true&&Number.isInteger(x.score)));assert.ok(Number.isInteger(playing.room.remainingMs));assert.ok(playing.room.liveStudents.every(x=>Object.keys(x).sort().join(',')==='connected,number,score,status'));console.log('PASS authenticated board setup, scoped invitation, ready and start; duplicate commands and early start rejected');
 if(!coop)await fire(peers[0],1);else if(fish){const p=peers[0];p.ws.send(JSON.stringify({type:'input',requestId:1,round:1,seq:0,action:{type:'prep',fill:0}}));await until(()=>p.acks.has(1));assert.equal(p.acks.get(1),true);await until(()=>peers.at(-1).view.state.raw.includes(0));}else{const ev=peers[0].view.state.event,p=peers[ev.owner];await until(()=>p.view.state.time>=ev.at-.035);p.ws.send(JSON.stringify({type:'input',requestId:1,round:1,seq:0,action:{type:'tap',event:p.view.state.next}}));await until(()=>p.acks.has(1));assert.equal(p.acks.get(1),true);}if(coop){assert.ok(playing.room.sharedMetrics);assert.ok(playing.room.liveStudents.every(x=>x.score===0));}
 await stopRenew();const rev1=(await snapshot()).revision;const before=peers.map(x=>x.states);await stop(main);main=null;await sleep(1000);assert.ok(peers.every((x,i)=>!x.closed&&x.states>before[i]));if(!coop)await fire(peers[1],1);
 await startP5();const rev2=(await snapshot()).revision;assert.equal((await must(()=>board('me'))).classId,'class-1');assert.equal((await must(()=>board('rooms'))).rooms[0].roomId,id);assert.notEqual((await must(()=>board('current'))).p5Boot,waiting.p5Boot);const resumedReceipt=await must(()=>board('receipt',{commandId:start.commandId}));assert.equal(resumedReceipt.state,'committed');assert.notEqual(resumedReceipt.p5Boot,openedReceipt.p5Boot);assert.ok(rev2>rev1);await until(async()=>{const s=await snapshot();return s.servers.some(x=>x.id===server&&x.online)});
 assert.equal((await snapshot()).rooms[0].active,true);
 activeBoardBoot=(await must(()=>board('current'))).p5Boot;
 assert.equal((await must(()=>board('rooms/start',start))).roomId,id,'committed start receipt available with closed lease');console.log('PASS P5 SIGKILL, monotonic revision and independent student packets');
 // Stop P5 BEFORE completion so it cannot ACK the result. Crash game AFTER durable result.
 await stop(main);main=null;
 const rid=created.sessionId+'-1',recordPath=join(resultDir,rid+'.json');
 const original=await until(async()=>{try{return await readFile(recordPath,'utf8')}catch{return null}},duration+20000);
 assert.equal(JSON.parse(original).resultId,rid);await stop(game);game=null;const second=await startGame();assert.notEqual(second,first);
 await startP5();const rev3=(await snapshot()).revision;assert.ok(rev3>rev2);
 const saved=await until(async()=>{const results=await must(()=>p5('results'));return results.length===1&&results[0].acked?results[0]:null},30000);
 assert.equal(saved.payload.recordJson,original);assert.equal(saved.gameDigest,JSON.parse(original).digest);assert.notEqual(saved.digest,saved.gameDigest);
 const settled=await until(async()=>{const s=await snapshot();return s.rooms[0].complete&&!s.rooms[0].quarantined&&!s.rooms[0].active&&s.servers.some(x=>x.id===server&&x.online&&x.eligible)?s:null});
 const ack=await readFile(join(resultDir,rid+'.ack'),'utf8');assert.equal(ack,saved.gameDigest);
 const done=await must(()=>board('current'));assert.equal(done.room.phase,'results');assert.equal(done.room.resultId,rid);assert.equal(done.room.joined,null);assert.equal(done.room.liveStudents,null);assert.equal(done.room.remainingMs,null);assert.ok(done.room.final);assert.deepEqual(done.room.final.students.map(x=>x.number),Array.from({length:seats},(_,i)=>i+1));if(coop){assert.equal(done.room.final.reason,'cooperative-complete');assert.equal(done.room.final.winnerNumber,null);assert.ok(done.room.final.students.every(x=>x.score===null&&x.rank===undefined&&x.status==='finished'));assert.deepEqual(done.room.final.sharedMetrics,JSON.parse(original).result.metrics);}else assert.ok(done.room.final.students.every(x=>Number.isInteger(x.score)));if(stairs){assert.equal(done.room.game,gameId);assert.equal(done.room.final.reason,'race-complete');assert.equal(done.room.final.winnerNumber,null);assert.ok(done.room.final.students.every(x=>x.status==='finished'&&x.rank===1&&x.score===1));}assert.equal((await board('rooms/invitation',{roomId:id})).status,409);
 await stop(main);main=null;await startP5();assert.ok((await snapshot()).revision>settled.revision);
 await sleep(6000);const restored=await must(()=>board('current'));assert.equal(restored.room.resultId,rid);assert.deepEqual(restored.room.final,done.room.final);assert.notEqual(restored.p5Boot,done.p5Boot);const results=await must(()=>p5('results'));assert.equal(results.length,1);assert.equal(results[0].payload.recordJson,original);assert.equal(results[0].acked,true);

 // Now migrate an already settled actual match to a second private IP in
 // the isolated runner. This exercises protocol continuity, not the Android
 // file transaction or the native Windows UI.
 const verified=await must(()=>board('current'));
 const review=await must(()=>board('result/review',{roomId:id}));
 assert.equal(review.deletionAuthorized,false);
 await must(()=>board('result/confirm',{roomId:id,resultId:rid,reviewDigest:review.reviewDigest,p5Boot:verified.p5Boot}));
 const reviewed=await must(()=>board('current'));assert.equal(reviewed.room.resultReviewed,true);
 const audit=await must(()=>p5('retention/audit'));assert.equal(audit.localReviewReady,true);assert.equal(audit.deletionAuthorized,false);
 await stop(main);main=null;await stop(game);game=null;
 const originalState=await readFile(state);
 const offline=JSON.parse(execFileSync(process.env.HOJA_P5,['-mode','offline-audit','-config',config,'-state',state],{encoding:'utf8'}));
 assert.equal(offline.stateValid,true);assert.equal(offline.retention.localReviewReady,true);assert.equal(offline.rebindAuthorized,false);assert.deepEqual(await readFile(state),originalState);
 const oldCA=ca,oldPin=pin,oldEP=boardEP,oldPool=await readFile(pool);
 const newIP=process.env.HOJA_REBIND_TEST_IP;assert.equal(newIP,'10.254.253.2');assert.notEqual(newIP,ip);
 ip=newIP;boardEP=ip+':28864';studentEP=ip+':28862';controlEP=ip+':28863';student='http://'+studentEP;
 const nextCert=join(dir,'renewed-cert.pem'),nextKey=join(dir,'renewed-key.pem');
 execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-renewal','-addext','subjectAltName=IP:'+ip,'-keyout',nextKey,'-out',nextCert],{stdio:'ignore'});
 ca=await readFile(nextCert);pin=createHash('sha256').update(new X509Certificate(ca).raw).digest('hex');assert.notEqual(pin,oldPin);
 const oldMain=JSON.parse(await readFile(config,'utf8')),oldControl=JSON.parse(await readFile(control,'utf8'));
 oldMain.servers[server].controlEndpoint=controlEP;oldMain.servers[server].controlPin=pin;
 await writeFile(config,JSON.stringify(oldMain),{mode:0o600});
 await writeFile(control,JSON.stringify({...oldControl,bind:controlEP,cert:nextCert,key:nextKey}),{mode:0o600});
 await writeFile(boardConfig,JSON.stringify({bind:boardEP,cert:nextCert,key:nextKey}),{mode:0o600});
 assert.deepEqual(await readFile(state),originalState);assert.deepEqual(await readFile(pool),oldPool);
 const third=await startGame();assert.notEqual(third,second);await startP5();
 // Old pin rejected at new address; old address no longer listening.
 const nextCA=ca,nextPin=pin,nextEP=boardEP;
 try{ca=oldCA;pin=oldPin;await assert.rejects(()=>board('me'));boardEP=oldEP;await assert.rejects(()=>board('me'))}finally{ca=nextCA;pin=nextPin;boardEP=nextEP}
 const me=await must(()=>board('me'));assert.equal(me.boardId,boardID);assert.equal(me.classId,'class-1');
 const migrated=await must(()=>board('current'));assert.equal(migrated.admissionOpen,false);assert.equal(migrated.room.resultReviewed,true);assert.equal(migrated.room.resultId,rid);assert.deepEqual(migrated.room.final,done.room.final);
 assert.notEqual(migrated.p5Boot,reviewed.p5Boot);assert.ok((await snapshot()).revision>settled.revision);
 await must(()=>p5('discover',{id:server,endpoint:studentEP}));
 await until(async()=>{const a=await snapshot();return a.servers.some(x=>x.id===server&&x.online&&x.eligible)});
 const finalResults=await must(()=>p5('results'));assert.equal(finalResults.length,1);assert.equal(finalResults[0].payload.recordJson,original);assert.equal(finalResults[0].acked,true);
 assert.equal(await readFile(recordPath,'utf8'),original);assert.equal(await readFile(join(resultDir,rid+'.ack'),'utf8'),ack);
 const oldReceipt=await must(()=>board('receipt',{commandId:start.commandId}));assert.equal(oldReceipt.state,'committed');assert.equal(oldReceipt.roomId,id);
 const finalAudit=await must(()=>p5('retention/audit'));assert.equal(finalAudit.localReviewReady,true);assert.equal(finalAudit.deletionAuthorized,false);

 // A successful identity check is insufficient: resume teaching by opening
 // a second actual two-seat match on the new endpoint with the SAME binding.
 for(const p of peers)p.ws.terminate();peers.length=0;
 activeBoardBoot=migrated.p5Boot;
 await startRenew();
 const nextOpen={commandId:token(),expectedRevision:(await must(()=>board('rooms'))).revision,game:gameId,mode:'individual',scope:'private',seats:2,durationMs:15000};
 const nextRoom=(await must(()=>board('rooms/open',nextOpen))).roomId;
 assert.notEqual(nextRoom,id);
 const nextCommand=async()=>({commandId:token(),expectedRevision:(await must(()=>board('rooms'))).revision,roomId:nextRoom});
 await must(async()=>board('rooms/setup',await nextCommand()));
 const nextInv=await must(()=>board('rooms/invitation',{roomId:nextRoom}));assert.equal(nextInv.studentEndpoint,student);assert.notEqual(nextInv.sessionId,created.sessionId);assert.equal(nextInv.classId,'class-1');
 await must(async()=>board('rooms/ready',await nextCommand()));
 for(let n=1;n<=2;n++)connect(await must(()=>req(student,'/api/join',null,{entryToken:nextInv.entryToken,number:n,name:['가','나'][n-1]})));
 await until(()=>peers.every(p=>p.view&&!p.closed));
 await must(async()=>board('rooms/start',await nextCommand()));
 await until(()=>peers.every(p=>p.view?.phase==='playing'));
 await fire(peers[0],1);await stopRenew();
 const nextRID=nextInv.sessionId+'-1';
 const both=await until(async()=>{const v=await must(()=>p5('results'));return v.length===2&&v.every(x=>x.acked)?v:null},45000);
 assert.equal(both.find(x=>x.id===rid)?.payload.recordJson,original);
 const nextRecord=await readFile(join(resultDir,nextRID+'.json'),'utf8');
 assert.equal(both.find(x=>x.id===nextRID)?.payload.recordJson,nextRecord);
 assert.equal(await readFile(join(resultDir,nextRID+'.ack'),'utf8'),both.find(x=>x.id===nextRID)?.gameDigest);
 const nextDone=await until(async()=>{const v=await must(()=>board('current'));return v.room?.resultId===nextRID&&v.room.phase==='results'&&v.room.reviewAvailable?v:null});
 const nextReview=await must(()=>board('result/review',{roomId:nextRoom}));
 await must(()=>board('result/confirm',{roomId:nextRoom,resultId:nextRID,reviewDigest:nextReview.reviewDigest,p5Boot:nextDone.p5Boot}));
 const bothReviewed=await must(()=>p5('retention/audit'));assert.equal(bothReviewed.rooms,2);assert.equal(bothReviewed.results,2);assert.equal(bothReviewed.localReviewReady,true);
 const originalReview=await must(()=>board('result/review',{roomId:id}));assert.equal(originalReview.reviewed,true);assert.equal(originalReview.reviewDigest,review.reviewDigest);
 assert.equal(await readFile(recordPath,'utf8'),original);assert.equal(await readFile(join(resultDir,rid+'.ack'),'utf8'),ack);
 console.log('CLASS22_POST_REBIND_MATCH_PASS actual second match, same board credential, two durable ACKs and reviews');
 console.log('CLASS22_ENDPOINT_CONTINUITY_PASS real P5 and Bubble host; changed private IP and TLS; original board identity, result, ACK, review and receipt; admission closed');
 console.log('CLASS22_ADMISSION_RECOVERY_PASS '+gameId+' actual game host + P5 + synthetic driver; clock skew; dual SIGKILL; original record exact; durable ACK; quarantine release; no duplicate');
}finally{clearInterval(renewTimer);await renewPending;for(const p of peers)p.ws.terminate();for(const p of [...children])await stop(p);await rm(dir,{recursive:true,force:true})}
