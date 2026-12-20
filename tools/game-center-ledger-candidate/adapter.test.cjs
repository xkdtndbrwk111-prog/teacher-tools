'use strict';
const {test}=require('node:test'), assert=require('node:assert/strict'), crypto=require('node:crypto');
const C=require('../../runtime-src/system/coins.js');
const A=require('./adapter.cjs');
const at='2026-12-16T00:00:00.000Z', now=Date.parse(at), rev='a'.repeat(64);
const hash=s=>crypto.createHash('sha256').update(s).digest('hex');
const encode=events=>events.map(e=>JSON.stringify(C.encodeEvent(e))).join('\n')+'\n';
const roster={cls:'fixture-class',students:Array.from({length:22},(_,i)=>({id:'s'+(i+1),name:'가상학생'+(i+1),number:i+1}))};
function store({balance=40,enabled=true}={}){
 let raw=encode([{at,cls:roster.cls,type:'setting',enabled},...roster.students.map(s=>({at,cls:roster.cls,type:'grant',id:s.id,name:s.name,amount:balance,source:'fixture'}))]);
 let seatRevision=rev, currentRoster=structuredClone(roster), fault=null,writes=0;
 return {read:async()=>({raw,revision:hash(raw),seatRevision,roster:structuredClone(currentRoster)}),
  commit:async batch=>{if(fault==='race'){fault=null;raw+=encode([{at,cls:roster.cls,type:'grant',id:'s1',amount:1}]);return false}
   if(fault==='seat-race'){fault=null;seatRevision='b'.repeat(64);return false}
   if(batch.revision!==hash(raw)||batch.seatRevision!==seatRevision)return false;
   raw+=batch.raw;writes++;if(fault==='lost'){fault=null;throw Error('lost reply')}return true;},
  get writes(){return writes},get raw(){return raw}, fault:x=>{fault=x}, append:events=>{raw+=encode(events)}, corrupt:()=>{raw+='invalid\n'}, changeRoster:()=>{currentRoster.students[0].excluded=true;seatRevision='b'.repeat(64)}};
}
const req=(ids=['s1'],extra={})=>({txId:crypto.randomUUID(),matchId:'match-1',cls:roster.cls,gameId:'bubble',mode:ids.length===1?'solo':'friends',rosterRevision:rev,policyRevision:'policy-1',ids,...extra});
const auth=(q,extra={})=>({verified:true,cls:q.cls,txId:q.txId,matchId:q.matchId,intent:A.fingerprint(q),nowMs:now,allowed:true,policyRevision:q.policyRevision,warningAt:now+60000,fee:3,floor:C.FLOOR,...extra});
const charge=(s,q,a={})=>A.transact(s,q,'charge',auth(q,a));
const settle=(s,q,outcome)=>A.transact(s,q,'settle',auth(q,{outcome}));
const balance=(s,id='s1')=>C.balanceOf(C.stateOf(C.parse(s.raw),roster.cls),id);
test('22 seats atomic, original TTCoins projects same integer balances and disk half units',async()=>{
 const s=store(),q=req(roster.students.map(x=>x.id));assert.equal((await charge(s,q)).state,'committed');
 assert.equal(s.writes,1);for(const p of roster.students)assert.equal(balance(s,p.id),37);
 assert.equal(s.raw.split('\n').map(x=>x&&JSON.parse(x)).find(e=>e?.type==='gc-v1-debit').amount,-1.5);
 assert.equal((await settle(s,q,'normal')).state,'settled');assert.equal(balance(s),37);
});
test('same UUID replay returns same receipt, including reordered seats',async()=>{
 const s=store(),q=req(['s1','s2']);const a=await charge(s,q),b=await charge(s,{...q,ids:['s2','s1']});
 assert.equal(a.receiptId,b.receiptId);assert.equal(b.duplicate,true);assert.equal(s.writes,1);assert.equal(balance(s),37);
});
test('same UUID different intent fails closed',async()=>{
 const s=store(),q=req();await charge(s,q);assert.equal((await charge(s,{...q,gameId:'hockey'})).code,'TX_COLLISION');assert.equal(s.writes,1);
});
test('0 fee still durable and idempotent',async()=>{
 const s=store(),q=req();const a=await charge(s,q,{fee:0});assert.equal(a.state,'committed');assert.equal(s.writes,1);assert.equal(balance(s),40);
 assert.equal((await charge(s,q,{fee:0})).receiptId,a.receiptId);assert.equal((await settle(s,q,'normal')).state,'settled');
});
test('one insufficient student blocks whole batch',async()=>{
 const s=store({balance:0}),q=req(['s1','s2']);s.append([{at,cls:roster.cls,type:'grant',id:'s2',amount:-5}]);
 assert.equal((await charge(s,q)).code,'INSUFFICIENT_BALANCE');assert.equal(balance(s),0);assert.equal(s.writes,0);
});
test('refund idempotence; late normal cannot undo terminal refund',async()=>{
 const s=store(),q=req(['s1','s2']);await charge(s,q);const a=await settle(s,q,'confirmed-fault'),b=await settle(s,q,'normal');
 assert.equal(a.state,'refunded');assert.equal(b.receiptId,a.receiptId);assert.equal(balance(s),40);assert.equal(s.writes,2);
});
test('settled normal cannot become refund',async()=>{
 const s=store(),q=req();await charge(s,q);const a=await settle(s,q,'normal');assert.equal((await settle(s,q,'confirmed-fault')).receiptId,a.receiptId);assert.equal(balance(s),37);
});
test('cancel before charge creates durable terminal fence',async()=>{
 const s=store(),q=req();const a=await settle(s,q,'confirmed-not-started');assert.equal(a.state,'not-charged');assert.equal((await charge(s,q)).receiptId,a.receiptId);assert.equal(balance(s),40);
});
test('lost charge response is pending, same UUID recovers',async()=>{
 const s=store(),q=req();s.fault('lost');assert.equal((await charge(s,q)).state,'pending');assert.equal(balance(s),37);assert.equal((await charge(s,q)).state,'committed');assert.equal(s.writes,1);
});
test('lost refund response is pending, same UUID recovers',async()=>{
 const s=store(),q=req();await charge(s,q);s.fault('lost');assert.equal((await settle(s,q,'confirmed-fault')).state,'pending');assert.equal((await settle(s,q,'confirmed-fault')).state,'refunded');assert.equal(balance(s),40);assert.equal(s.writes,2);
});
test('coin revision race re-reads teacher adjustment without overwriting',async()=>{
 const s=store(),q=req();s.fault('race');assert.equal((await charge(s,q)).state,'pending');assert.equal((await charge(s,q)).state,'committed');assert.equal(balance(s),38);
});
test('seating revision race blocks stale roster',async()=>{
 const s=store(),q=req();s.fault('seat-race');assert.equal((await charge(s,q)).state,'pending');assert.equal((await charge(s,q)).code,'ROSTER_CHANGED');assert.equal(s.writes,0);
});
test('class reset blocks re-charge and compensation',async()=>{
 const s=store(),q=req();await charge(s,q);s.append([{at,cls:roster.cls,type:'reset'}]);
 assert.equal((await charge(s,q)).code,'CLASS_RESET');assert.equal((await settle(s,q,'confirmed-fault')).code,'CLASS_RESET');assert.equal(balance(s),0);assert.equal(s.writes,1);
});
test('unverified authority, expired and disabled even zero fee',async()=>{
 const q=req(),s=store();assert.equal((await charge(s,q,{verified:false})).code,'AUTHORITY_REQUIRED');assert.equal((await charge(s,q,{warningAt:now})).code,'POLICY_LOCKED');
 assert.equal((await charge(store({enabled:false}),q,{fee:0})).code,'COINS_DISABLED');assert.equal(s.writes,0);
});
test('unknown end is pending; normal without charge stays pending',async()=>{
 const s=store(),q=req();assert.equal((await settle(s,q,'voluntary')).code,'OUTCOME_UNCONFIRMED');assert.equal((await settle(s,q,'normal')).code,'CHARGE_UNCONFIRMED');assert.equal(s.writes,0);
});
test('malformed ledger blocks writes; old parser not used for plan',async()=>{
 const s=store(),q=req();s.corrupt();assert.equal((await charge(s,q)).state,'pending');assert.equal(s.writes,0);
});
test('legacy UUID conflict and old refund API cannot touch game center transaction',async()=>{
 const s=store(),q=req();s.append([{at,cls:roster.cls,type:'spend',id:'s1',amount:-2,game:'old',charge:q.txId}]);assert.equal((await charge(s,q)).code,'LEGACY_TX_COLLISION');
 const q2=req();await charge(s,q2);assert.equal(C.originalRefund(C.parse(s.raw),q2.txId,at).ok,false);
});
test('invalid duplicate or inherited ID and changed class do not charge',async()=>{
 const s=store();assert.equal((await charge(s,req(['s1','s1']))).code,'BAD_REQUEST');assert.equal((await charge(s,req(['constructor']))).code,'BAD_REQUEST');
 assert.equal((await charge(s,req(['s1'],{cls:'another-class'}))).code,'ROSTER_CHANGED');assert.equal(s.writes,0);
});

test('21 humans only: synthetic bot is not a ledger participant; full 22 roster remains separate',async()=>{
 const s=store(),ids=roster.students.slice(0,21).map(p=>p.id);
 const invalid=req([...ids,'synthetic-bot']);
 assert.equal((await charge(s,invalid)).code,'ROSTER_CHANGED');
 assert.equal(s.writes,0);
 const q=req(ids);assert.equal((await charge(s,q)).state,'committed');
 for(const id of ids)assert.equal(balance(s,id),37);
 assert.equal(balance(s,'s22'),40);
 assert.equal((await settle(s,q,'confirmed-fault')).state,'refunded');
 for(const id of ids)assert.equal(balance(s,id),40);
 assert.equal(s.writes,2);
});

test('22 concurrent separate solo intents use CAS; retry exact UUID only, with no duplicate debit',async()=>{
 const s=store(),qs=roster.students.map((p,i)=>req([p.id],{matchId:'solo-'+(i+1)}));
 const first=await Promise.all(qs.map(q=>charge(s,q)));
 assert.equal(first.filter(r=>r.state==='committed').length,1);
 assert.equal(first.filter(r=>r.state==='pending').length,21);
 for(const q of qs)assert.equal((await charge(s,q)).state,'committed');
 assert.equal(s.writes,22);
 for(const p of roster.students)assert.equal(balance(s,p.id),37);
 const second=await Promise.all(qs.map(q=>charge(s,q)));
 assert.ok(second.every(r=>r.state==='committed'&&r.duplicate));
 assert.equal(s.writes,22);
});

test('22-seat lost charge plus concurrent same UUID readback cannot multiply debit',async()=>{
 const s=store(),q=req(roster.students.map(x=>x.id));s.fault('lost');
 const first=await Promise.all(Array.from({length:22},()=>charge(s,q)));
 assert.ok(first.every(r=>r.state==='pending'));
 const again=await Promise.all(Array.from({length:22},()=>charge(s,q)));
 assert.ok(again.every(r=>r.state==='committed'));
 assert.equal(new Set(again.map(r=>r.receiptId)).size,1);
 assert.equal(s.writes,1);
 for(const p of roster.students)assert.equal(balance(s,p.id),37);
});

test('normal vs confirmed fault concurrent settlement accepts only one authoritative terminal batch',async()=>{
 for(const order of [['normal','confirmed-fault'],['confirmed-fault','normal']]){
  const s=store(),q=req(roster.students.map(x=>x.id));await charge(s,q);
  const first=await Promise.all(order.map(o=>settle(s,q,o)));
  const expected=order[0]==='normal'?'settled':'refunded';
  assert.equal(first[0].state,expected);assert.equal(first[1].state,'pending');
  const repeated=await settle(s,q,order[1]);
  assert.equal(repeated.state,expected);assert.equal(repeated.receiptId,first[0].receiptId);
  assert.equal(s.writes,2);
  for(const p of roster.students)assert.equal(balance(s,p.id),expected==='settled'?37:40);
 }
});

test('teacher free match never enters student free-play ledger path; unknown authority cannot authorize zero',async()=>{
 const s=store(),q=req(['s1','s2'],{mode:'teacher'});
 assert.equal((await charge(s,q,{fee:0})).code,'BAD_REQUEST');
 const f=req();assert.equal((await charge(s,f,{fee:0,verified:false})).code,'AUTHORITY_REQUIRED');
 assert.equal(s.writes,0);
});

test('warning boundary denies fresh charge even at zero price; existing UUID can be read back without another debit',async()=>{
 const s=store(),q=req(),old=await charge(s,q);const late={warningAt:now};
 assert.equal((await charge(s,req(),{...late,fee:0})).code,'POLICY_LOCKED');
 assert.equal((await charge(s,q,late)).receiptId,old.receiptId);
 assert.equal(s.writes,1);
});

test('same committed UUID with a different fee must not be returned as a matching charge authorization',async()=>{
 for(const [frozen,changed] of [[0,3],[3,0],[3,4]]){
  const s=store(),q=req();
  const first=await charge(s,q,{fee:frozen});
  assert.equal(first.state,'committed');
  const conflict=await charge(s,q,{fee:changed});
  assert.equal(conflict.state,'pending');
  assert.equal(conflict.code,'FEE_MISMATCH');
  assert.equal((await charge(s,q,{fee:frozen})).receiptId,first.receiptId);
  assert.equal(balance(s),40-frozen);
  assert.equal(s.writes,1);
 }
});
