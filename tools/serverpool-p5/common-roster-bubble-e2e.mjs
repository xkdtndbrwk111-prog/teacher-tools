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
const gameId='puzzle-bubble',seats=2,duration=10000;
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'p5-gate-b-')),token=()=>randomBytes(24).toString('hex'),secret=randomBytes(32),controlKey=randomBytes(32),admin=token(),server='game-1',network='isolated';
let id;const boardEP=ip+':28864';let boardID=token();let boardToken,activeBoardBoot;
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
async function startGame(){game=await launch(process.env.HOJA_GAME,['serve'],{HOJA_HOCKEY_CLASS_POOL_CANDIDATE:'',HOJA_STUDENT_BIND:studentEP,HOJA_POOL_CONFIG:pool,HOJA_CONTROL_CONFIG:control,HOJA_RESULT_DIR:resultDir,HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:gameId,HOJA_EXTRA_POOL_CANDIDATE:''},'GO_HOST_READY');return until(async()=>{const r=await req(student,'/pool/v1/hello');return r.status===200&&r.data?.boot?r.data.boot:null})}
async function startP5(){main=await launch(process.env.HOJA_P5,['-mode','main','-listen',mainEP,'-config',config,'-state',state,'-board-config',boardConfig],{},'P5_READY')}
function connect(s){const peer={view:null,acks:new Map(),states:0,closed:false},ws=new WebSocket(student.replace('http:','ws:')+'/match',{origin:student});peer.ws=ws;peers.push(peer);ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));ws.on('message',d=>{const x=JSON.parse(d);if(x.view)peer.view=x.view;if(x.type==='state')peer.states++;if(x.type==='ack')peer.acks.set(x.requestId,x.accepted)});ws.on('error',()=>peer.closed=true);ws.on('close',()=>peer.closed=true);return peer}
// Read-only signed status calls exercise actual game-host time window without changing system time.
async function skew(boot,offset){const issuedAt=Date.now()+offset,expiresAt=issuedAt+4000,commandId=token(),nonce=token(),payload={},payloadSha256=createHash('sha256').update('{}').digest('hex'),action='status',reservationId=id;
 const mac=createHmac('sha256',controlKey).update(JSON.stringify(['hoja-pool-control-v1','POST','/pool/v1/control',1,server,boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payloadSha256])).digest('hex');
 const raw=JSON.stringify({schema:1,serverId:server,hostBoot:boot,commandId,nonce,issuedAt,expiresAt,action,reservationId,payload,payloadSha256,mac});
 return new Promise((resolve,reject)=>{const q=https.request('https://'+controlEP+'/pool/v1/control',{method:'POST',ca,headers:{'Content-Type':'application/json','Content-Length':Buffer.byteLength(raw)},timeout:4000},r=>{r.resume();r.on('end',()=>resolve(r.statusCode))});q.on('error',reject);q.on('timeout',()=>q.destroy(Error('timeout')));q.end(raw)})}
try{
 await startGame();await startP5();
 await must(()=>p5('discover',{id:server,endpoint:studentEP}));
 const code=await must(()=>p5('board/pair/open',{classId:'class-1',classLabel:'가상학급'}));
 const claim=await must(()=>board('pair/request',{code:code.code,boardId:boardID},false));
 await must(()=>p5('board/pair/approve',{requestId:claim.requestId,boardId:boardID,classId:'class-1'}));
 boardToken=(await must(()=>board('pair/claim',claim,false))).token;
 const current=await must(()=>board('current'));activeBoardBoot=current.p5Boot;
 const students=[{number:3,name:'가상학생'},{number:25,name:'가상학생'}];
 const roster={classId:'class-1',students};
 const open={commandId:token(),expectedRevision:current.expectedRevision,game:gameId,mode:'individual',scope:'private',seats,durationMs:duration,roster:{...roster,students:[...students].reverse()}};
 assert.equal((await board('rooms/open',{...open,roster:null})).status,400);
 assert.equal((await board('rooms/open',{...open,roster:{...roster,classId:'other-class'}})).status,409);
 id=(await must(()=>board('rooms/open',open))).roomId;
 assert.equal((await must(()=>board('rooms/open',{...open,roster}))).roomId,id);
 assert.equal((await board('rooms/open',{...open,roster:{...roster,students:[{number:3,name:'다른이름'},students[1]]}})).status,409);
 assert.ok(!JSON.stringify(await snapshot()).includes('가상학생'));
 await stop(main);main=null;await startP5();
 await until(async()=>{const x=await snapshot();return x.servers.some(s=>s.id===server&&s.online)});
 activeBoardBoot=(await must(()=>board('current'))).p5Boot;
 const cmd=async()=>({commandId:token(),expectedRevision:(await must(()=>board('rooms'))).revision,roomId:id});
 const setup=await cmd();await must(()=>board('rooms/setup',setup));await must(()=>board('rooms/setup',setup));
 const inv=await must(()=>board('rooms/invitation',{roomId:id}));
 const invitation=await must(()=>req(student,'/api/invitation',null,{entryToken:inv.entryToken}));
 assert.equal(invitation.linked,true);assert.deepEqual(invitation.numbers.map(({number,name})=>({number,name})),students);
 assert.deepEqual((await must(()=>board('current'))).room.roster,roster);
 assert.equal((await req(student,'/api/join',null,{entryToken:inv.entryToken,number:1,name:'위조'})).status,400);
 const claims=[];
 for(const row of students){const seat=await must(()=>req(student,'/api/join',null,{entryToken:inv.entryToken,number:row.number,name:'위조'}));assert.equal(seat.name,row.name);assert.equal(seat.number,row.number);claims.push(seat);connect(seat)}
 assert.notEqual(claims[0].id,claims[1].id);
 assert.equal((await req(student,'/api/join',null,{entryToken:inv.entryToken,number:3,name:'중복'})).status,400);
 const self=await must(()=>req(student,'/api/self',null,{sessionId:claims[0].sessionId,playerToken:claims[0].playerToken}));assert.equal(self.name,students[0].name);
 await until(()=>peers.every(x=>x.view&&!x.closed));
 const ready=await cmd();await must(()=>board('rooms/ready',ready));const start=await cmd();await must(()=>board('rooms/start',start));
 await until(()=>peers.every(p=>p.view?.phase==='playing'));
 const playing=await until(async()=>{const v=await must(()=>board('current'));return v.room.phase==='playing'&&v.room.liveStudents?.length===2?v:null});
 assert.deepEqual(playing.room.roster,roster);assert.deepEqual(playing.room.liveStudents.map(x=>x.number),[3,25]);
 assert.ok(!JSON.stringify(await snapshot()).includes('가상학생'));
 const final=await until(async()=>{const v=await must(()=>board('current'));return v.room.phase==='results'?v:null},40000);
 assert.deepEqual(final.room.roster,roster);assert.deepEqual(final.room.final.students.map(x=>x.number),[3,25]);
 await stop(main);main=null;await startP5();const restored=await must(()=>board('current'));assert.deepEqual(restored.room.roster,roster);assert.deepEqual(restored.room.final,final.room.final);
 // Teacher board replace (phone "기존 호자보드를 교체"): refused while the result is unreviewed, then allowed.
 activeBoardBoot=restored.p5Boot;
 const unsettled=await p5('board/pair/open',{classId:'class-1',classLabel:'가상학급',replace:true});
 assert.equal(unsettled.status,409);assert.deepEqual(unsettled.data,{error:'existing board history or unsettled room'});
 assert.equal((await board('current')).status,200,'refused replace must keep the old board');
 const review=await must(()=>board('result/review',{roomId:id}));
 await must(()=>board('result/confirm',{roomId:id,resultId:restored.room.resultId,reviewDigest:review.reviewDigest,p5Boot:activeBoardBoot}));
 const oldID=boardID,oldToken=boardToken;
 const rcode=await must(()=>p5('board/pair/open',{classId:'class-1',classLabel:'가상학급',replace:true}));
 assert.equal((await board('current')).status,403,'replaced board token must be revoked');
 boardID=token();const rclaim=await must(()=>board('pair/request',{code:rcode.code,boardId:boardID},false));
 await must(()=>p5('board/pair/approve',{requestId:rclaim.requestId,boardId:boardID,classId:'class-1'}));
 boardToken=(await must(()=>board('pair/claim',rclaim,false))).token;assert.notEqual(boardToken,oldToken);assert.notEqual(boardID,oldID);
 assert.equal((await must(()=>board('current'))).p5Boot,activeBoardBoot);
 console.log('P5_LINKED_BUBBLE_PASS authenticated board roster, canonical command retry, restart, sparse names, forged nickname ignored, two real WS, signed display, result ACK and restore, board replace after review');
}finally{for(const p of peers)p.ws.terminate();for(const p of [...children])await stop(p);await rm(dir,{recursive:true,force:true})}
