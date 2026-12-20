'use strict';
// Isolated pure candidate. Never call from a browser/student endpoint.
// All scope, prices, deadlines and evidence must originate at trusted board authority.
const C=require('../../runtime-src/system/coins.js');
const crypto=require('node:crypto');
const fail=(code)=>({state:'denied',code,events:[]});
const hold=(code)=>({state:'pending',code,events:[]});
const id=v=>typeof v==='string'&&/^[A-Za-z0-9_-]{1,160}$/.test(v)&&!['__proto__','constructor','prototype','toString','valueOf','hasOwnProperty','isPrototypeOf','propertyIsEnumerable','toLocaleString','__defineGetter__','__defineSetter__','__lookupGetter__','__lookupSetter__'].includes(v);
const revision=v=>typeof v==='string'&&/^[a-f0-9]{64}$/.test(v);
const int=Number.isSafeInteger;
const uuid=v=>C.validCharge(v)&&v===v.toLowerCase();
const digest=v=>crypto.createHash('sha256').update(JSON.stringify(v)).digest('hex');
const prefix='gc-v1-';
const types=new Set(['gc-v1-charge','gc-v1-debit','gc-v1-credit','gc-v1-terminal']);
// Validate the reserved journal rows before CANONICAL balance projection. This is
// independent of the new request: orphan credits for another UUID must not fund it.
// Legacy rows are unchanged; exact roster and transaction intent remain checked by prior().
function validateStoredRows(events){
 const groups=new Map();
 for(const e of events){
  if(!e.type.startsWith(prefix))continue;
  if(!uuid(e.gcTx)||!id(e.cls)||!id(e.matchId))throw Error('BAD_GC_ROW');
  if(!groups.has(e.gcTx))groups.set(e.gcTx,[]);
  groups.get(e.gcTx).push(e);
 }
 for(const rows of groups.values()){
  const first=rows[0];
  if(rows.some(e=>e.cls!==first.cls||e.matchId!==first.matchId))throw Error('BAD_GC_SCOPE');
  const charges=rows.filter(e=>e.type==='gc-v1-charge'),terminals=rows.filter(e=>e.type==='gc-v1-terminal');
  const debits=rows.filter(e=>e.type==='gc-v1-debit'),credits=rows.filter(e=>e.type==='gc-v1-credit');
  const charge=charges[0],terminal=terminals[0];
  if(charges.length>1||terminals.length>1||(!charge&&!terminal)||first!==(charge||terminal)||terminal&&rows.at(-1)!==terminal)throw Error('BAD_GC_SEQUENCE');
  // Marker rows never change a coin balance.
  if([charge,terminal].filter(Boolean).some(e=>!revision(e.intent)||Object.hasOwn(e,'id')||Object.hasOwn(e,'amount')))throw Error('BAD_GC_MARKER');
  if(!charge){
   if(rows.length!==1||terminal.outcome!=='not-charged')throw Error('BAD_GC_TERMINAL');
   continue;
  }
  if(!int(charge.fee)||charge.fee<0||(charge.fee===0?debits.length!==0:debits.length<1||debits.length>30)||
   new Set(debits.map(e=>e.id)).size!==debits.length||debits.some(e=>!id(e.id)||e.amount!==-charge.fee||e.source!=='game'||!id(e.game)||e.game!==debits[0].game||typeof e.name!=='string'))throw Error('BAD_GC_DEBITS');
  if(terminal){
   if(terminal.intent!==charge.intent||!['settled','refunded'].includes(terminal.outcome)||
    credits.length!==(terminal.outcome==='refunded'?debits.length:0)||
    new Set(credits.map(e=>e.id)).size!==credits.length||
    credits.some(c=>!debits.some(d=>d.id===c.id&&c.amount===-d.amount&&c.game===d.game&&c.name===d.name)||c.source!=='refund'))throw Error('BAD_GC_CREDITS');
  }else if(credits.length)throw Error('BAD_GC_CREDITS');
  const ordered=[charge,...debits,...credits,...(terminal?[terminal]:[])];
  if(rows.some((e,i)=>e!==ordered[i]))throw Error('BAD_GC_SEQUENCE');
 }
}
function parseStrict(text){
 if(typeof text!=='string')throw Error('BAD_LEDGER');
 const events=text.split('\n').filter(l=>l.trim()).map(l=>{
  const raw=JSON.parse(l);
  if(!raw||Array.isArray(raw)||typeof raw!=='object'||typeof raw.cls!=='string'||!raw.cls||typeof raw.type!=='string')throw Error('BAD_LEDGER');
  const e=C.decodeEvent(raw);
  if(['amount','cap','weeklyAmount'].some(k=>Object.hasOwn(e,k)&&!int(e[k])))throw Error('BAD_LEDGER');
  if(Object.hasOwn(e,'amount')&&!id(e.id))throw Error('BAD_LEDGER_ID');
  if(e.type.startsWith(prefix)&&!types.has(e.type))throw Error('BAD_LEDGER_TYPE');
  return e;
 });
 validateStoredRows(events);
 return events;
}
function validateRequest(q){
 return q&&uuid(q.txId)&&id(q.matchId)&&id(q.cls)&&id(q.gameId)&&['solo','friends'].includes(q.mode)&&
  revision(q.rosterRevision)&&id(q.policyRevision)&&Array.isArray(q.ids)&&q.ids.length>=1&&q.ids.length<=30&&
  (q.mode!=='solo'||q.ids.length===1)&&q.ids.every(id)&&new Set(q.ids).size===q.ids.length;
}
function fingerprint(q){return digest([q.cls,q.matchId,q.gameId,q.mode,q.rosterRevision,q.policyRevision,[...q.ids].sort()]);}
function receipt(q,state){return {state,txId:q.txId,matchId:q.matchId,receiptId:digest([q.txId,state])};}
function row(q,at,type,more={}){return {at,cls:q.cls,type,gcTx:q.txId,matchId:q.matchId,...more};}
function prior(events,q){
 // A transaction identifier is globally unique within this local ledger, including legacy charges.
 if(events.some(e=>e.charge===q.txId))return {error:'LEGACY_TX_COLLISION'};
 const rows=events.filter(e=>e.gcTx===q.txId);
 if(!rows.length)return {};
 if(rows.some(e=>!types.has(e.type)||e.cls!==q.cls||e.matchId!==q.matchId))return {error:'TX_COLLISION'};
 const charges=rows.filter(e=>e.type==='gc-v1-charge'),terminals=rows.filter(e=>e.type==='gc-v1-terminal');
 const debits=rows.filter(e=>e.type==='gc-v1-debit'),credits=rows.filter(e=>e.type==='gc-v1-credit');
 const charge=charges[0],terminal=terminals[0],hash=fingerprint(q);
 if(charges.length>1||terminals.length>1||(!charge&&!terminal)||rows[0]!== (charge||terminal)||terminal&&rows.at(-1)!==terminal)return {error:'LEDGER_INCONSISTENT'};
 if([charge,terminal].filter(Boolean).some(e=>e.intent!==hash))return {error:'TX_COLLISION'};
 if(charge){
  if(!int(charge.fee)||charge.fee<0||debits.length!==(charge.fee===0?0:q.ids.length)||
    new Set(debits.map(e=>e.id)).size!==debits.length||
    debits.some(e=>!q.ids.includes(e.id)||e.amount!==-charge.fee))return {error:'LEDGER_INCONSISTENT'};
 }else if(debits.length||credits.length||terminal?.outcome!=='not-charged')return {error:'LEDGER_INCONSISTENT'};
 if(terminal){
  if(!['settled','refunded','not-charged'].includes(terminal.outcome)||charge&&terminal.outcome==='not-charged'||
    credits.length!==(terminal.outcome==='refunded'?debits.length:0)||new Set(credits.map(e=>e.id)).size!==credits.length||
    credits.some(e=>!debits.some(d=>d.id===e.id&&d.amount===-e.amount)))return {error:'LEDGER_INCONSISTENT'};
 }else if(credits.length)return {error:'LEDGER_INCONSISTENT'};
 // A later class reset invalidates an outstanding payment; never recreate balances.
 const first=events.indexOf(rows[0]);
 if(events.slice(first+1).some(e=>e.cls===q.cls&&e.type==='reset'))return {error:'CLASS_RESET'};
 return {charge,terminal,debits};
}
function plan(snapshot,q,action,authority){
 if(!validateRequest(q))return fail('BAD_REQUEST');
 if(!snapshot||!revision(snapshot.revision)||!revision(snapshot.seatRevision)||!Array.isArray(snapshot.events))return hold('SNAPSHOT_UNKNOWN');
 if(!authority||authority.verified!==true||authority.cls!==q.cls||authority.txId!==q.txId||authority.matchId!==q.matchId||authority.intent!==fingerprint(q)||!int(authority.nowMs)||authority.nowMs<0||authority.nowMs>8640000000000000)return fail('AUTHORITY_REQUIRED');
 const events=snapshot.events,old=prior(events,q),at=new Date(authority.nowMs).toISOString();
 if(old.error)return hold(old.error);
 if(old.terminal)return {...receipt(q,old.terminal.outcome),events:[]};
 if(action==='charge'){
  if(old.charge){
   // A stored transaction is authoritative for its fee. A changed quote must
   // not look like a successful authorization for a different amount. Keep the
   // existing debit, return unknown, and reconcile the exact frozen charge.
   if(authority.fee!==old.charge.fee)return hold('FEE_MISMATCH');
   return {...receipt(q,'committed'),events:[],duplicate:true};
  }
  // No policy is inferred. These values are injected by trusted fixture/board authority.
  if(authority.allowed!==true||authority.policyRevision!==q.policyRevision||!int(authority.warningAt)||authority.nowMs>=authority.warningAt||
     !int(authority.fee)||authority.fee<0||!int(authority.floor))return fail('POLICY_LOCKED');
  if(snapshot.seatRevision!==q.rosterRevision||snapshot.roster?.cls!==q.cls)return fail('ROSTER_CHANGED');
  const students=snapshot.roster.students;
  if(!Array.isArray(students)||students.some(s=>!s||!id(s.id))||new Set(students.map(s=>s.id)).size!==students.length)return hold('ROSTER_INVALID');
  const players=[...q.ids].sort().map(i=>students.find(s=>s.id===i&&!s.excluded));
  if(players.some(s=>!s||typeof s.name!=='string'))return fail('ROSTER_CHANGED');
  const st=C.stateOf(events,q.cls);
  if(!st.settings.enabled)return fail('COINS_DISABLED');
  if(players.some(p=>!int(C.balanceOf(st,p.id))||!int(C.balanceOf(st,p.id)-authority.fee)||C.balanceOf(st,p.id)-authority.fee<authority.floor))return fail('INSUFFICIENT_BALANCE');
  const list=[row(q,at,'gc-v1-charge',{intent:fingerprint(q),fee:authority.fee})];
  if(authority.fee)for(const p of players)list.push(row(q,at,'gc-v1-debit',{id:p.id,name:p.name,amount:-authority.fee,source:'game',game:q.gameId}));
  return {...receipt(q,'committed'),events:list};
 }
 if(action==='settle'){
  // Only backend-confirmed outcomes, not a student's hint or mere timeout.
  if(!['normal','confirmed-fault','confirmed-not-started'].includes(authority.outcome))return hold('OUTCOME_UNCONFIRMED');
  if(!old.charge&&authority.outcome==='normal')return hold('CHARGE_UNCONFIRMED');
  const outcome=!old.charge?'not-charged':authority.outcome==='normal'?'settled':'refunded';
  const list=[];
  if(outcome==='refunded')for(const d of old.debits)list.push(row(q,at,'gc-v1-credit',{id:d.id,name:d.name,amount:-d.amount,source:'refund',game:q.gameId}));
  list.push(row(q,at,'gc-v1-terminal',{intent:fingerprint(q),outcome}));
  return {...receipt(q,outcome),events:list};
 }
 return fail('BAD_ACTION');
}
// Storage dependency only. commit must compare BOTH revisions and atomically append;
// exceptions/lost replies are unknown, never a denial. Retry same request after reread.
// No live HTTP, no production configuration, no retry loops here.
async function transact(store,q,action,authority){
 try{
  const snapshot=await store.read();
  const strict={...snapshot,events:parseStrict(snapshot.raw)};
  const result=plan(strict,q,action,authority);
  const {events,...publicReceipt}=result;
  if(!events.length)return publicReceipt;
  const raw=events.map(e=>JSON.stringify(C.encodeEvent(e))).join('\n')+'\n';
  if(await store.commit({revision:snapshot.revision,seatRevision:snapshot.seatRevision,raw})!==true)return {state:'pending',code:'COMMIT_UNKNOWN'};
  // Confirm durable readback, even if the storage adapter claimed success.
  const after=await store.read();
  const confirmed=plan({...after,events:parseStrict(after.raw)},q,action,authority);
  if(confirmed.events.length||confirmed.state!==result.state||confirmed.receiptId!==result.receiptId)return {state:'pending',code:'READBACK_UNKNOWN'};
  return publicReceipt;
 }catch{return {state:'pending',code:'STORAGE_UNKNOWN'};}
}
module.exports={parseStrict,plan,transact,fingerprint};
