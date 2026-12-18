// Actual independent P5 + game processes + loopback bridge + LAN student WS, no classroom devices.
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {mkdtemp,writeFile,rm} from 'node:fs/promises';
import {tmpdir,networkInterfaces} from 'node:os';
import {join} from 'node:path';
import {randomBytes} from 'node:crypto';
import {createRequire} from 'node:module';
const {WebSocket}=createRequire(import.meta.url)(process.env.HOJA_TEST_WS);
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&(/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address)))?.address;
assert.ok(ip,'runner private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'p6-binding-e2e-')),secret=randomBytes(32).toString('base64'),token=()=>randomBytes(24).toString('hex'),p5Token=token(),boardToken=token(),id=token(),serverId='test-game',network='isolated';
const studentEndpoint=ip+':28862',student='http://'+studentEndpoint,p5Endpoint='127.0.0.1:28780',bridgeEndpoint='127.0.0.1:28781';
const p5Config=join(dir,'p5.json'),gameConfig=join(dir,'game.json'),bridgeConfig=join(dir,'bridge.json'),state=join(dir,'p5-state.json');
await writeFile(p5Config,JSON.stringify({adminToken:p5Token,servers:{[serverId]:{secret,network,capacity:2,qualified:true,games:{'puzzle-bubble':2},externalUsed:0}}}),{mode:0o600});
await writeFile(gameConfig,JSON.stringify({id:serverId,network,secret}),{mode:0o600});
const sleep=ms=>new Promise(r=>setTimeout(r,ms)),children=new Set(),peers=[];
async function launch(bin,args,env,marker){const p=spawn(bin,args,{env:{...process.env,...env},stdio:['ignore','pipe','pipe']});children.add(p);let out='';p.stdout.on('data',d=>out+=d);p.stderr.on('data',()=>{});let result;
 for(let i=0;i<200;i++){if(p.exitCode!==null)throw Error('child exited before '+marker);result=out.match(new RegExp(marker+' ([^\\n]+)\\n'));if(result)return [p,result[1].trim()];await sleep(50)}throw Error('startup timeout '+marker);}
async function stop(p,signal='SIGTERM'){if(!p)return;if(p.exitCode===null&&p.signalCode===null){const done=new Promise(r=>p.once('exit',r));p.kill(signal);await done;}children.delete(p);}
async function req(base,path,t,body){const r=await fetch(base+path,{method:body===undefined?'GET':'POST',headers:{...(t?{Authorization:'Bearer '+t}:{}),'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(6000),redirect:'error'});let j;try{j=await r.json()}catch{}return {status:r.status,data:j};}
const p5=(path,body)=>req('http://'+p5Endpoint,'/v1/'+path,p5Token,body);
const board=(path,body={})=>req('http://'+bridgeEndpoint,'/api/admin/'+path,boardToken,body);
async function must(fn){const r=await fn();assert.equal(r.status,200);return r.data}
async function until(fn,ms=10000){const end=Date.now()+ms;let last;while(Date.now()<end){try{const v=await fn();if(v)return v}catch(e){last=e}await sleep(100)}throw Error('condition timeout'+(last?' '+last.message:''));}
let game,main,bridge;
async function startP5(){[main]=await launch(process.env.HOJA_P5,['-mode','main','-listen',p5Endpoint,'-config',p5Config,'-state',state],{},'P5_READY');}
async function startBridge(){[bridge]=await launch(process.env.HOJA_P6_BRIDGE,['-listen',bridgeEndpoint,'-config',bridgeConfig],{},'P6_BRIDGE_READY');}
function connect(s){const peer={view:null,acks:new Map(),states:0,closed:false},ws=new WebSocket(student.replace('http:','ws:')+'/match',{origin:student});peer.ws=ws;peers.push(peer);ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));ws.on('message',d=>{const x=JSON.parse(d);if(x.view)peer.view=x.view;if(x.type==='state')peer.states++;if(x.type==='ack')peer.acks.set(x.requestId,x.accepted)});ws.on('error',()=>peer.closed=true);ws.on('close',()=>peer.closed=true);return peer}
async function fire(peer,requestId){await until(()=>peer.view?.phase==='playing'&&!peer.view?.field?.shot&&!peer.closed);peer.ws.send(JSON.stringify({type:'input',requestId,round:1,seq:peer.view.field.nextInputSeq,action:'fire',angle:0}));await until(()=>peer.acks.has(requestId));assert.equal(peer.acks.get(requestId),true)}
try{
 let ready;[game,ready]=await launch(process.env.HOJA_GAME,['serve'],{HOJA_STUDENT_BIND:studentEndpoint,HOJA_POOL_CONFIG:gameConfig,HOJA_RESULT_DIR:join(dir,'results'),HOJA_HOST_SEATS:'2'},'GO_HOST_READY');const [gameEndpoint,gameToken]=ready.split(' ');assert.ok(/^[a-f0-9]{48}$/.test(gameToken));
 await writeFile(bridgeConfig,JSON.stringify({p5Endpoint,p5Token,gameEndpoint,gameToken,studentEndpoint,boardToken,serverId,reservationId:id}),{mode:0o600});await startP5();await startBridge();
 assert.equal((await fetch(student+'/')).status,200);assert.equal((await fetch(student+'/teacher.html')).status,404);assert.equal((await req(student,'/api/admin/status',gameToken,{})).status,403);
 const initial=await until(async()=>{const r=await board('teacher-status');return r.status===200?r.data:null});
 const setup={sessionId:initial.sessionId,mode:'individual',classes:[{label:'시험',capacity:2}],durationMs:30000,expected:2};
 const created=await must(()=>board('setup',setup));assert.notEqual(created.sessionId,initial.sessionId);assert.notEqual(created.sessionId,id);
 await stop(bridge);bridge=null;await startBridge();const repeated=await until(async()=>{const r=await board('setup',setup);return r.status===200?r.data:null});assert.equal(repeated.sessionId,created.sessionId);
 const snap=await must(()=>p5('snapshot'));assert.equal(snap.rooms.length,1);assert.equal(snap.rooms[0].binding.gameSessionId,created.sessionId);assert.equal(snap.rooms[0].serverBoot,initial.hostBoot);
 const inv=await until(async()=>{const r=await board('invitations');return r.status===200?r.data:null});const entryToken=inv.classes[0].entryToken;
 for(let n=1;n<=2;n++){const s=await must(()=>req(student,'/api/join',null,{entryToken,number:n,name:n===1?'가':'나'}));connect(s)}
 await until(()=>peers.every(x=>x.view&&!x.closed));const start=await until(async()=>{const r=await board('prepare',{sessionId:created.sessionId,delayMs:3000});return r.status===200?r.data:null});assert.ok(start.startAt!==null||start.phase==='playing');await until(()=>peers.every(x=>x.view?.phase==='playing'));
 await fire(peers[0],1);
 let before=peers.map(x=>x.states);await stop(main);main=null;await sleep(1400);assert.ok(peers.every((x,i)=>!x.closed&&x.states>before[i]));await fire(peers[0],2);
 await startP5();await until(async()=>{const r=await p5('snapshot');return r.status===200&&r.data.rooms[0].score!==null});assert.equal((await must(()=>p5('snapshot'))).rooms[0].active,true);
 before=peers.map(x=>x.states);await stop(main,'SIGKILL');main=null;await sleep(1400);assert.ok(peers.every((x,i)=>!x.closed&&x.states>before[i]));await fire(peers[1],1);await startP5();
 await until(()=>peers.every(x=>x.view?.phase==='finished'),40000);
 const saved=await until(async()=>{const r=await p5('results');return r.status===200&&r.data.length===1?r.data[0]:null},15000);
 const actual=await until(async()=>{const r=await board('results');return r.status===200?r.data.results.find(x=>x.sessionId===created.sessionId):null});
 const record=JSON.parse(saved.payload.recordJson);assert.equal(record.resultId,actual.resultId);assert.equal(record.digest,actual.digest);assert.equal(record.sessionId,created.sessionId);assert.notEqual(saved.digest,actual.digest);assert.equal(actual.acked,false);
 await stop(main);main=null;await startP5();await sleep(1600);assert.equal((await must(()=>p5('results'))).length,1);
 console.log('P6_BINDING_E2E_PASS actual P5 + authenticated real game boot + separate LAN student WS, setup retry after bridge restart, normal/SIGKILL main survival, exact original result and separate P5 digest, no duplicate');
}finally{for(const p of peers)p.ws.terminate();for(const p of [...children])await stop(p,'SIGKILL');await rm(dir,{recursive:true,force:true})}
