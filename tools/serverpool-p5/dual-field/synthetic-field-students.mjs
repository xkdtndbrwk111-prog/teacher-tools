// Isolated synthetic student driver. Teacher alone opens/prepares/starts.
import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import {createInterface} from 'node:readline/promises';
import {open} from 'node:fs/promises';
import {performance} from 'node:perf_hooks';
import {pathToFileURL} from 'node:url';
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
export function validateQR(raw,game){
 const u=new URL(raw),ip=u.hostname.split('.').map(Number);
 assert.ok(u.protocol==='http:'&&!u.username&&!u.password&&u.pathname==='/'&&!u.search&&/^#entry=[a-f0-9]{48}$/.test(u.hash));
 assert.ok(ip.length===4&&ip.every((v,i)=>Number.isInteger(v)&&v>=0&&v<=255&&String(v)===u.hostname.split('.')[i]));
 assert.ok(ip[0]===10||ip[0]===192&&ip[1]===168||ip[0]===172&&ip[1]>=16&&ip[1]<=31);
 assert.equal(u.port,game==='air-hockey'?'28865':'28862');
 return {origin:u.origin,entryToken:u.hash.slice(7)};
}
export function roster(v,seats){
 assert.ok(v?.linked===true&&v.closed===false&&v.classLabel==='시험 학급'&&Array.isArray(v.numbers)&&v.numbers.length===seats,'not a fresh synthetic field lobby');
 const seen=new Set();
 for(const n of v.numbers){
  assert.ok(Number.isInteger(n.number)&&n.number>=3&&n.number<=75&&n.number%3===0&&!seen.has(n.number)&&n.occupied===false);
  assert.equal(n.name,(n.number/3)%2?'가상학생가':'가상학생나');seen.add(n.number);
 }
 return v.numbers.map(n=>({number:n.number,name:n.name}));
}
export function stats(values){
 const x=values.filter(Number.isFinite).sort((a,b)=>a-b);
 return {count:x.length,p50Ms:x.length?Math.round(x[Math.ceil(x.length*.5)-1]):null,p95Ms:x.length?Math.round(x[Math.ceil(x.length*.95)-1]):null,maxMs:x.length?Math.round(x.at(-1)):null};
}
async function until(f,ms,stage){const end=performance.now()+ms;while(performance.now()<end){if(f())return;await sleep(100)}throw Error(stage+' timeout')}
async function run(){
 const opt=Object.fromEntries(process.argv.slice(2).map(s=>{const i=s.indexOf('=');assert.ok(i>0);return [s.slice(0,i),s.slice(i+1)]}));
 for(const k of Object.keys(opt))assert.ok(['game','seats','out','wsModule','seconds'].includes(k));
 const {game}=opt,seats=Number(opt.seats??22),seconds=Number(opt.seconds??240);
 assert.ok(['puzzle-bubble','air-hockey'].includes(game)&&(game==='air-hockey'?[2,20,22]:[2,20,21,22]).includes(seats)&&Number.isInteger(seconds)&&seconds>=30&&seconds<=300&&opt.out);
 const {WebSocket}=createRequire(import.meta.url)(opt.wsModule??'ws');
 const rl=createInterface({input:process.stdin,output:process.stdout});let fh,all=[],peers=[],phase='initial',accepted=0,rejected=0,missing=0,latencies=[],reconnected=false;
 const log=async(data)=>{await fh.writeFile(JSON.stringify(data)+'\n');console.log(JSON.stringify(data))};
 try{
  assert.equal((await rl.question('Only approved isolated field devices, fresh synthetic room, no real students. Type SYNTHETIC: ')).trim(),'SYNTHETIC');
  const {origin,entryToken}=validateQR((await rl.question('Paste private teacher QR URL (do not share terminal recording): ')).trim(),game);
  async function post(path,body){const r=await fetch(origin+'/api/'+path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),redirect:'error',signal:AbortSignal.timeout(8000)});if(!r.ok)throw Error('student '+path+' rejected');return r.json()}
  const rows=roster(await post('invitation',{entryToken}),seats);
  fh=await open(opt.out,'wx',0o600);
  await log({kind:'hoja-synthetic-field-load-v1',game,seats,deadlineSec:seconds});
  function connect(c){
   const p={ws:null,view:null,closed:false,error:false,seq:0,id:0,pending:new Map(),inputAck:0},ws=new WebSocket(origin.replace('http:','ws:')+'/match',{origin,handshakeTimeout:8000,maxPayload:1024*1024});p.ws=ws;all.push(p);
   ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:c.sessionId,playerToken:c.playerToken})));
   ws.on('message',data=>{try{const m=JSON.parse(data);if(m.view)p.view=m.view;if(m.type==='ack'&&p.pending.has(m.requestId)){const start=p.pending.get(m.requestId);p.pending.delete(m.requestId);if(m.accepted===true){accepted++;p.inputAck++;latencies.push(performance.now()-start)}else rejected++}}catch{p.error=true}});
   ws.on('error',()=>p.error=true);ws.on('close',()=>p.closed=true);return p;
  }
  function send(p,type,payload){if(p.closed||p.error||p.ws.readyState!==WebSocket.OPEN||p.pending.size>=1)return false;const requestId=++p.id;p.pending.set(requestId,performance.now());p.ws.send(JSON.stringify({type,requestId,round:1,...payload}));return true}
  const claims=[];
  phase='join';
  for(const row of rows){const c=await post('join',{entryToken,number:row.number,name:row.name});assert.equal(c.number,row.number);assert.equal(c.name,row.name);claims.push(c);peers.push(connect(c))}
  await until(()=>peers.every(p=>p.view?.phase==='waiting'&&!p.error&&!p.closed),30000,'waiting');
  if(game==='air-hockey'){for(const p of peers)assert.ok(send(p,'choice',{character:'HOJA'}));await until(()=>peers.every(p=>p.inputAck===1),15000,'choice ACK')}
  await log({event:'allJoined',count:peers.length});
  console.log('Use teacher board to ready and start. Driver has no teacher/admin commands.');
  phase='playing';await until(()=>peers.every(p=>p.view?.phase==='playing'),90000,'teacher start');
  const start=performance.now();let last=0,disconnected=false;
  while(performance.now()-start<seconds*1000){
   if(peers.some(p=>p.error||p.closed))throw Error('unexpected student disconnect');
   if(peers.every(p=>p.view?.phase==='finished'))break;
   for(const p of peers){
    if(p.pending.size&&performance.now()-p.pending.values().next().value>5000){missing++;throw Error('input ACK timeout')}
    const v=p.view;if(v?.phase!=='playing')continue;
    if(game==='puzzle-bubble'){if(v.field&&!v.field.shot&&Number.isSafeInteger(v.field.nextInputSeq))send(p,'input',{seq:v.field.nextInputSeq,action:'fire',angle:0});}
    else {const st=v.field?.state,w=v.meta?.w,h=v.meta?.h;if(st?.st!=='live'||!Array.isArray(st.p)||!Number.isFinite(w)||!Number.isFinite(h))continue;const [x,y]=st.p,attack=v.side===0;if(!Number.isFinite(x)||!Number.isFinite(y))continue;const tx=attack?Math.max(80,Math.min(w/2-70,x-55)):w-160,ty=attack?Math.max(90,Math.min(h-90,y)):Math.max(90,Math.min(h-90,y>h/2?100:h-100));if(send(p,'input',{input:{seq:p.seq,s:[[performance.now(),tx,ty]]}}))p.seq++;}
   }
   if(!disconnected&&performance.now()-start>5000&&peers.every(p=>p.inputAck>(game==='air-hockey'?1:0))&&peers.at(-1).pending.size===0&&peers.at(-1).view?.phase==='playing'){
    disconnected=true;const i=peers.length-1,p=peers[i],c=claims[i];p.ws.terminate();await until(()=>p.closed,3000,'disconnect');
    const self=await post('self',{sessionId:c.sessionId,playerToken:c.playerToken});assert.equal(self.number,rows[i].number);assert.equal(self.name,rows[i].name);
    peers[i]=connect(c);await until(()=>peers[i].view?.phase==='playing'&&!peers[i].closed,8000,'reconnect');reconnected=true;
    await log({event:'reconnect',count:1});
   }
   if(performance.now()-last>=15000){last=performance.now();await log({event:'progress',elapsedSec:Math.round((last-start)/1000),finished:peers.filter(p=>p.view?.phase==='finished').length,accepted,rejected,missing,ack:stats(latencies)})}
   await sleep(250);
  }
  phase='result';const finished=peers.filter(p=>p.view?.phase==='finished').length;
  assert.equal(finished,seats,'actual game deadline exceeded');assert.ok(reconnected,'reconnect not exercised');
  assert.ok(all.filter(p=>p.view?.phase==='finished'||p.closed).length>=seats);
  assert.ok(peers.every(p=>p.view?.final),'student final evidence absent');
  if(game==='air-hockey')assert.ok(peers.every(p=>p.view.final.decision==='final'),'unresolved duel');
  await log({event:'studentFinal',finished,reconnected,accepted,rejected,missing,ack:stats(latencies),teacherResultAck:'NOT_CHECKED'});
  console.log('Student path PASS. Teacher verifies exact durable P5 results separately; no field approval implied.');
 }catch(e){if(fh)await log({event:'FAIL',stage:phase,accepted,rejected,missing,finished:peers.filter(p=>p.view?.phase==='finished').length});throw e}
 finally{for(const p of all)p.ws.terminate();if(fh)await fh.close();rl.close()}
}
if(process.argv[1]&&pathToFileURL(process.argv[1]).href===import.meta.url)run().catch(()=>{console.error('Synthetic student test stopped. Check the board; do not reuse or restart a room automatically.');process.exitCode=1});
