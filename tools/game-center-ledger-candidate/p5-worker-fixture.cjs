'use strict';
// Test-only worker: no live board path, no external listener. One synthetic file root
// per case, single caller. Use the pinned canonical TTCoins adapter unchanged.
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto');
const A=require('./adapter.cjs'),C=require('../../runtime-src/system/coins.js');
const inq=JSON.parse(fs.readFileSync(0,'utf8')),dir=inq.dir;
const slot=inq.slot??'first';if(!['first','second'].includes(slot))throw Error('bad fixture slot');
const file=path.join(dir,'synthetic.jsonl'),intentFile=path.join(dir,slot==='first'?'intent.json':'intent-second.json'),marker=path.join(dir,slot==='first'?'dispatched':'dispatched-second');
const rev='a'.repeat(64),cls='fixture-class',at='2026-12-16T00:00:00.000Z';
const hash=s=>crypto.createHash('sha256').update(s).digest('hex');
function save(file,raw){const tmp=file+'.'+crypto.randomUUID()+'.tmp';const fd=fs.openSync(tmp,'wx',0o600);try{fs.writeFileSync(fd,raw);fs.fsyncSync(fd)}finally{fs.closeSync(fd)}fs.renameSync(tmp,file);const d=fs.openSync(dir,'r');try{fs.fsyncSync(d)}finally{fs.closeSync(d)}}
const encode=events=>events.map(e=>JSON.stringify(C.encodeEvent(e))).join('\n')+'\n';
async function main(){
 if(inq.op==='init'){
  if(slot!=='first'||fs.existsSync(file)||fs.existsSync(intentFile))throw Error('already initialized');
  if(!Number.isSafeInteger(inq.n)||inq.n<2||inq.n>22||!Number.isSafeInteger(inq.fee)||inq.fee<0)throw Error('bad fixture');
  const students=Array.from({length:inq.n},(_,i)=>({id:'s'+(i+1),name:'가상'+(i+1),number:i+1}));
  if(inq.txId!==undefined&&!C.validCharge(inq.txId))throw Error('bad fixture tx');
  if(inq.policyRevision!==undefined&&!/^[a-f0-9]{64}$/.test(inq.policyRevision))throw Error('bad fixture policy revision');
  const gameId=inq.gameId??'puzzle-bubble';if(!['puzzle-bubble','air-hockey',...(process.env.HOJA_TEST_EXTRA_SCOPE==='1'?['infinite-stairs','fish-bread','dance']:[])].includes(gameId))throw Error('unqualified fixture game');
  const q={txId:inq.txId??crypto.randomUUID(),matchId:inq.matchId,cls,gameId,mode:'friends',rosterRevision:rev,policyRevision:inq.policyRevision??'policy1',ids:students.map(s=>s.id)};
  save(file,encode([{at,cls,type:'setting',enabled:true},...students.map((s,i)=>({at,cls,type:'grant',id:s.id,name:s.name,amount:inq.poor&&i===students.length-1?-6:40}))]));
  save(intentFile,JSON.stringify({q,students,fee:inq.fee}));return {ok:true};
 }
 if(inq.op==='next'){
  if(slot!=='second'||fs.existsSync(intentFile)||fs.existsSync(marker)||!C.validCharge(inq.txId)||!inq.matchId)throw Error('bad successor fixture');
  const prev=JSON.parse(fs.readFileSync(path.join(dir,'intent.json'),'utf8'));
  if(prev.q.txId===inq.txId||prev.q.matchId===inq.matchId||prev.students.length!==inq.n||prev.fee!==inq.fee||prev.q.policyRevision!==inq.policyRevision)throw Error('successor identity mismatch');
  const raw=fs.readFileSync(file,'utf8'),events=A.parseStrict(raw);
  const state=A.plan({raw,revision:hash(raw),seatRevision:rev,roster:{cls,students:prev.students},events},prev.q,'charge',{verified:true,cls,txId:prev.q.txId,matchId:prev.q.matchId,intent:A.fingerprint(prev.q),nowMs:inq.now,allowed:false,policyRevision:prev.q.policyRevision,warningAt:inq.now+60000,fee:prev.fee,floor:C.FLOOR});
  if(state.state!=='refunded'||state.events.length!==0)throw Error('prior transaction not refunded');
  save(intentFile,JSON.stringify({q:{...prev.q,txId:inq.txId,matchId:inq.matchId},students:prev.students,fee:prev.fee}));return {ok:true};
 }
 const {q,students,fee}=JSON.parse(fs.readFileSync(intentFile,'utf8'));
 const read=()=>{const raw=fs.readFileSync(file,'utf8');return {raw,revision:hash(raw),seatRevision:rev,roster:{cls,students}}};
 const store={read:async()=>read(),commit:async b=>{const s=read();if(b.revision!==s.revision||b.seatRevision!==s.seatRevision)return false;save(file,s.raw+b.raw);return true}};
 const authority={verified:true,cls,txId:q.txId,matchId:q.matchId,intent:A.fingerprint(q),nowMs:inq.now,allowed:true,policyRevision:q.policyRevision,warningAt:inq.now+60000,fee,floor:C.FLOOR,outcome:inq.outcome};
 let v;
 if(inq.op==='balance'){const e=A.parseStrict(read().raw);return {balances:students.map(s=>C.balanceOf(C.stateOf(e,cls),s.id)),debits:e.filter(x=>x.type==='gc-v1-debit').length,credits:e.filter(x=>x.type==='gc-v1-credit').length}}
 if(inq.op==='charge'){
  // A lost request is ambiguous: never issue a second debit. Reopen/query only.
  if(inq.readOnly===true||fs.existsSync(marker)){const s=read();v=A.plan({...s,events:A.parseStrict(s.raw)},q,'charge',{...authority,allowed:false});if(v.events.length)v={state:'pending'}}
  else{save(marker,'1');if(inq.drop)return {state:'pending'};v=await A.transact(store,q,'charge',authority)}
 }else if(inq.op==='settle')v=await A.transact(store,q,'settle',authority);else throw Error('bad operation');
 return {state:v.state,receiptId:v.receiptId||'',txId:v.txId||'',matchId:v.matchId||'',rosterDigest:hash(JSON.stringify([...q.ids].sort())),policyRevision:q.policyRevision,participants:students.length,fee};
}
main().then(v=>process.stdout.write(JSON.stringify(v))).catch(()=>{console.error('synthetic worker failed');process.exitCode=1});
