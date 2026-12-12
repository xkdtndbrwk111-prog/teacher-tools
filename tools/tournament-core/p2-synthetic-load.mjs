// Local synthetic HTTP room/load harness. Does not use real game rules or real student data.
import http from 'node:http';
import {performance} from 'node:perf_hooks';
import {Coordinator} from './coordinator.mjs';
import {CapacityPool} from './capacity-pool.mjs';
import {pathToFileURL} from 'node:url';
const sleep=ms=>new Promise(r=>setTimeout(r,Math.max(0,ms)));
const percentile=(sorted,p)=>sorted.length?sorted[Math.ceil(sorted.length*p)-1]:null;
function reply(res,status,body){res.writeHead(status,{'content-type':'application/json','cache-control':'no-store'});res.end(JSON.stringify(body));}
async function body(req){let n=0,chunks=[];for await(const b of req){n+=b.length;if(n>1024)throw Error('body limit');chunks.push(b);}return JSON.parse(Buffer.concat(chunks).toString());}
function roomServer(rooms){return http.createServer(async(req,res)=>{
 try{
  if(req.method!=='POST'||!['/join','/update'].includes(req.url))return reply(res,404,{});
  const q=await body(req),r=rooms.get(q.room);
  if(!r||!r.players.includes(q.player))return reply(res,403,{error:'wrong room'});
  if(req.url==='/join'){r.joined.add(q.player);return reply(res,200,{ok:true});}
  if(q.kind!==r.mode||!r.joined.has(q.player)||!Number.isInteger(q.seq)||q.seq<0||q.seq<=r.last.get(q.player))return reply(res,409,{error:'invalid state'});
  r.last.set(q.player,q.seq);r.count.set(q.player,r.count.get(q.player)+1);if(r.mode==='score')r.scores.set(q.player,q.seq);else r.states.set(q.player,q.seq);const peer=r.players.find(p=>p!==q.player),values=r.mode==='score'?r.scores:r.states;return reply(res,200,{ok:true,room:q.room,peer:{player:peer,value:values.get(peer)??null}});
 }catch{return reply(res,400,{error:'invalid request'});}
});}
function listen(s){return new Promise((resolve,reject)=>{s.once('error',reject);s.listen(0,'127.0.0.1',()=>resolve(s.address().port));});}
function close(s){return new Promise(resolve=>{s.close(resolve);s.closeAllConnections?.();});}
async function post(port,path,data){const ac=new AbortController(),timer=setTimeout(()=>ac.abort(),2000),t=performance.now();try{
 const res=await fetch(`http://127.0.0.1:${port}${path}`,{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(data),signal:ac.signal});
 const response=await res.json();return {status:res.status,ms:performance.now()-t,data:response};
 }catch(e){return {status:0,ms:performance.now()-t,error:e.name};}finally{clearTimeout(timer);}}
export async function runScenario({students,mode,seconds=60}){
 if(![10,30,60,100].includes(students)||!['score','realtime'].includes(mode)||!Number.isInteger(seconds)||seconds<1||seconds>600)throw Error('invalid scenario');
 const rate=mode==='score'?1:5,now=Date.now(),players=Array.from({length:students},(_,i)=>`synthetic-${i+1}`);
 const profiles=Array.from({length:4},(_,i)=>({id:`virtual-${i+1}`,capacity:30,used:0,p95:5,p99:10,loss:0,jitter:1,authorized:true,measuredAt:now}));
 const pool=new CapacityPool({profiles:()=>profiles}),teacher={role:'teacher',id:'synthetic-teacher'};
 const coordinator=new Coordinator({id:`synthetic-${mode}-${students}`,owner:teacher.id,players,profiles:()=>profiles,pool,clock:()=>now,randomize:x=>x,policy:{maxAgeMs:600000,p95:30,p99:50,loss:.001,jitter:10}});
 coordinator.execute(teacher,{id:'allocate',tournament:`synthetic-${mode}-${students}`,revision:0,type:'allocate'});
 const matches=coordinator.snapshot(teacher).matches;const maps=new Map(profiles.map(p=>[p.id,new Map()])),port=new Map(),servers=[];
 for(const m of matches)maps.get(m.server).set(m.id,{players:m.players,mode,joined:new Set(),last:new Map(m.players.map(p=>[p,-1])),count:new Map(m.players.map(p=>[p,0])),scores:new Map(),states:new Map()});
 try{
  for(const [id,rooms] of maps){const s=roomServer(rooms);servers.push(s);port.set(id,await listen(s));}
  let joined=0;for(const m of matches)for(const p of m.players){const r=await post(port.get(m.server),'/join',{room:m.id,player:p});if(r.status!==200)throw Error('join failed');joined++;}
  let isolation='not_applicable';
  if(matches.length>1){for(let i=0;i<matches.length;i++){const a=matches[i],b=matches[(i+1)%matches.length];const r=await post(port.get(b.server),'/update',{room:b.id,player:a.players[0],seq:0,kind:mode});if(r.status!==403)throw Error('cross-room accepted');}isolation='pass';}
  const expected=new Map(players.map(p=>[p,{count:0,last:-1}]));
  const stats={planned:students*rate*seconds,sent:0,ok:0,http_error:0,network_error:0,not_sent:0,max_jitter_ms:0,latencies:[]};
  const cpu0=process.cpuUsage(),mem0=process.memoryUsage().rss,base=performance.now()+200,period=1000/rate;
  await Promise.all(matches.flatMap((m,mi)=>m.players.map((player,pi)=>(async()=>{
   const phase=((mi*2+pi)/students)*period;
   for(let i=0;i<seconds*rate;i++){
    const target=base+phase+i*period;await sleep(target-performance.now());const actual=performance.now();
    if(actual>=base+seconds*1000||actual>=target+period){stats.not_sent++;continue;}
    stats.max_jitter_ms=Math.max(stats.max_jitter_ms,actual-target);stats.sent++;
    const r=await post(port.get(m.server),'/update',{room:m.id,player,seq:i,kind:mode});
    if(r.status===200&&r.data?.room===m.id&&r.data?.peer?.player===m.players.find(p=>p!==player)){stats.ok++;stats.latencies.push(r.ms);const e=expected.get(player);e.count++;e.last=i;}else if(r.status===0)stats.network_error++;else stats.http_error++;
   }
  })())));
  const cpu=process.cpuUsage(cpu0),sorted=stats.latencies.sort((a,b)=>a-b),counts=[...maps.values()].flatMap(m=>[...m.values()]).reduce((n,r)=>n+[...r.count.values()].reduce((a,b)=>a+b,0),0);
  if(counts!==stats.ok||stats.sent+stats.not_sent!==stats.planned)throw Error('accounting mismatch');
  for(const rs of maps.values())for(const room of rs.values())for(const player of room.players){const e=expected.get(player);if(room.count.get(player)!==e.count||(e.count&&((mode==='score'?room.scores:room.states).get(player)!==e.last)))throw Error('room state mismatch');}
  return {students,mode,seconds,rate_per_student:rate,virtual_servers:4,rooms:matches.length,joined,room_isolation:isolation,planned:stats.planned,sent:stats.sent,ok:stats.ok,not_sent:stats.not_sent,http_error:stats.http_error,network_error:stats.network_error,response_rate_planned:stats.ok/stats.planned,mean_ms:sorted.length?sorted.reduce((a,b)=>a+b,0)/sorted.length:null,p50_ms:percentile(sorted,.5),p95_ms:percentile(sorted,.95),p99_ms:percentile(sorted,.99),max_ms:sorted.at(-1)??null,max_send_jitter_ms:stats.max_jitter_ms,client_and_server_cpu_ms:(cpu.user+cpu.system)/1000,client_and_server_rss_start_bytes:mem0,client_and_server_rss_end_bytes:process.memoryUsage().rss,source:'synthetic loopback; one Node process; not Android or actual game'};
 }finally{await Promise.all(servers.map(close));}
}
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href){
 const seconds=Number(process.argv[2]||60);
 for(const students of [10,30,60,100])for(const mode of ['score','realtime']){console.log(JSON.stringify(await runScenario({students,mode,seconds})));}
}
