'use strict';
// Isolated temp-file rehearsal. Never load this store into a listener or an actual board.
// Processes are run serially; this is not a cross-process locking implementation.
const fs=require('node:fs'), os=require('node:os'), path=require('node:path'), crypto=require('node:crypto');
const {spawnSync}=require('node:child_process');
const A=require('./adapter.cjs'), C=require('../../runtime-src/system/coins.js');
const at='2026-12-16T00:00:00.000Z', nowMs=Date.parse(at);
const cls='synthetic-class', roster={cls,students:Array.from({length:22},(_,i)=>({id:'seat-'+(i+1),name:'synthetic',number:i+1}))};
const hash=x=>crypto.createHash('sha256').update(x).digest('hex');
const rosterRevision=hash(JSON.stringify(roster));
const encode=rows=>rows.map(r=>JSON.stringify(C.encodeEvent(r))).join('\n')+'\n';
function durableWrite(file,raw){
 const temporary=file+'.'+crypto.randomUUID()+'.tmp';
 const fd=fs.openSync(temporary,'wx',0o600);
 try{fs.writeFileSync(fd,raw);fs.fsyncSync(fd)}finally{fs.closeSync(fd)}
 try{fs.renameSync(temporary,file);const dir=fs.openSync(path.dirname(file),'r');try{fs.fsyncSync(dir)}finally{fs.closeSync(dir)}}finally{if(fs.existsSync(temporary))fs.unlinkSync(temporary)}
}
async function worker(){
 const x=JSON.parse(fs.readFileSync(0,'utf8'));
 // Paths supplied by parent test from mkdtemp only; no board paths or credentials.
 const file=path.join(x.dir,'ledger.jsonl'), rosterFile=path.join(x.dir,'roster.json');
 const read=()=>{const raw=fs.readFileSync(file,'utf8'),seatRaw=fs.readFileSync(rosterFile,'utf8');return {raw,revision:hash(raw),seatRevision:hash(seatRaw),roster:JSON.parse(seatRaw)}};
 const store={read,commit:batch=>{
   const current=read();
   if(current.revision!==batch.revision||current.seatRevision!==batch.seatRevision)return false;
   durableWrite(file,current.raw+batch.raw);
   if(x.interruptAfterWrite)process.exit(72);
   return true;
 }};
 const q=x.q,a={verified:true,cls:q.cls,txId:q.txId,matchId:q.matchId,intent:A.fingerprint(q),nowMs,allowed:true,policyRevision:q.policyRevision,warningAt:nowMs+60000,fee:x.fee,floor:C.FLOOR,outcome:x.outcome};
 console.log(JSON.stringify(await A.transact(store,q,x.action,a)));
}
if(process.argv[2]==='--temporary-fixture-worker')worker().catch(()=>process.exit(73));
else{
 const assert=require('node:assert/strict'),{test}=require('node:test');
 function fixture(t,balance=40){
  const dir=fs.mkdtempSync(path.join(os.tmpdir(),'hoja-ledger-rehearsal-'));
  t.after(()=>fs.rmSync(dir,{recursive:true,force:true}));
  const file=path.join(dir,'ledger.jsonl');
  durableWrite(file,encode([{at,cls,type:'setting',enabled:true},...roster.students.map(s=>({at,cls,type:'grant',id:s.id,amount:balance,source:'fixture'}))]));
  durableWrite(path.join(dir,'roster.json'),JSON.stringify(roster));
  const req=(n=1)=>({txId:crypto.randomUUID(),matchId:crypto.randomUUID(),cls,gameId:'hockey',mode:n===1?'solo':'friends',rosterRevision,policyRevision:'test-policy',ids:roster.students.slice(0,n).map(s=>s.id)});
  const raw=()=>fs.readFileSync(file,'utf8');
  const run=(q,action='charge',extra={})=>{
   const r=spawnSync(process.execPath,[__filename,'--temporary-fixture-worker'],{input:JSON.stringify({dir,q,action,fee:3,...extra}),encoding:'utf8',timeout:10000});
   if(extra.interruptAfterWrite){assert.equal(r.status,72,r.stderr);assert.equal(r.stdout,'');return;}
   assert.equal(r.status,0,r.stderr);return JSON.parse(r.stdout);
  };
  return {req,raw,run,balance:id=>C.balanceOf(C.stateOf(C.parse(raw()),cls),id),append:rs=>durableWrite(file,raw()+encode(rs))};
 }
 for(const n of [21,22])test(n+' humans: hard process exit after charge and terminal write; fresh process recovers exactly once',t=>{
  const s=fixture(t),q=s.req(n);
  s.run(q,'charge',{interruptAfterWrite:true});
  const committed=s.run(q);assert.equal(committed.state,'committed');
  assert.equal(s.run(q).receiptId,committed.receiptId);
  assert.equal(C.parse(s.raw()).filter(r=>r.type==='gc-v1-debit').length,n);
  for(const id of q.ids)assert.equal(s.balance(id),37);
  if(n===21)assert.equal(s.balance('seat-22'),40);
  const outcome=n===21?'confirmed-fault':'normal';
  s.run(q,'settle',{outcome,interruptAfterWrite:true});
  const completed=s.run(q,'settle',{outcome});
  assert.equal(completed.state,n===21?'refunded':'settled');
  const opposite=outcome==='normal'?'confirmed-fault':'normal';
  assert.equal(s.run(q,'settle',{outcome:opposite}).receiptId,completed.receiptId);
  assert.equal(C.parse(s.raw()).filter(r=>r.type==='gc-v1-terminal').length,1);
  assert.equal(C.parse(s.raw()).filter(r=>r.type==='gc-v1-credit').length,n===21?n:0);
  for(const id of q.ids)assert.equal(s.balance(id),n===21?40:37);
 });
 test('zero fee survives fresh process and cannot be replayed for a different price',t=>{
  const s=fixture(t),q=s.req();
  s.run(q,'charge',{fee:0,interruptAfterWrite:true});
  const zero=s.run(q,'charge',{fee:0});assert.equal(zero.state,'committed');
  assert.equal(s.run(q,'charge',{fee:3}).code,'FEE_MISMATCH');
  assert.equal(s.run(q,'settle',{fee:0,outcome:'normal'}).state,'settled');
  assert.equal(s.balance(q.ids[0]),40);
  assert.equal(C.parse(s.raw()).filter(r=>r.type==='gc-v1-debit').length,0);
 });
 test('orphan reserved credit in persisted ledger blocks fresh transaction; no phantom authorization',t=>{
  const s=fixture(t, C.FLOOR),q=s.req();
  s.append([{at,cls,type:'gc-v1-credit',gcTx:crypto.randomUUID(),matchId:'foreign-match',id:q.ids[0],amount:100,source:'refund',game:q.gameId}]);
  const before=s.raw(),r=s.run(q);
  assert.equal(r.state,'pending');assert.equal(s.raw(),before);
 });
 test('dangling foreign refund after valid charge blocks fresh transaction',t=>{
  const s=fixture(t),q=s.req(2);
  assert.equal(s.run(q).state,'committed');
  s.append([{at,cls,type:'gc-v1-credit',gcTx:q.txId,matchId:q.matchId,id:q.ids[0],amount:3,source:'refund',game:q.gameId}]);
  const before=s.raw(),r=s.run(s.req());
  assert.equal(r.state,'pending');assert.equal(s.raw(),before);
 });
 test('reserved debit missing transaction ID blocks a fresh transaction',t=>{
  const s=fixture(t),q=s.req();
  s.append([{at,cls,type:'gc-v1-debit',matchId:'foreign-match',id:q.ids[0],amount:-3,source:'game',game:q.gameId}]);
  const before=s.raw(),r=s.run(q);
  assert.equal(r.state,'pending');assert.equal(s.raw(),before);
 });
 test('reserved marker cannot mint balance or lie about scope; duplicate debit also holds',t=>{
  for(const mutate of [
   (rows,q)=>[{...rows[0],id:q.ids[0],amount:100},...rows.slice(1)],
   rows=>[rows[0],{...rows[1],cls:'other-class'},...rows.slice(2)],
   rows=>[...rows,rows[1]],
  ]){
   const s=fixture(t),q=s.req(2),r=s.run(q);
   assert.equal(r.state,'committed');
   const gc=C.parse(s.raw()).filter(e=>e.gcTx);
   // Append a differently identified corrupted transaction. Even a fresh q must hold.
   const wrong=mutate(gc,q).map(e=>({...e,gcTx:'11111111-2222-4333-8444-555555555555'}));
   s.append(wrong);
   const before=s.raw();
   assert.equal(s.run(s.req()).state,'pending');assert.equal(s.raw(),before);
  }
 });

}
