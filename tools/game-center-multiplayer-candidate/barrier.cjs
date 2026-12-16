'use strict';
// Isolated single-class multiplayer barrier. All room/host/policy evidence is
// injected by trusted fixture ports; never call directly from student requests.
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto');
const A=require('../game-center-ledger-candidate/adapter.cjs');
const C=require('../../runtime-src/system/coins.js');
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,96}$/.test(x);
const rev=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const integer=Number.isSafeInteger;
const copy=x=>JSON.parse(JSON.stringify(x));
const equal=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const pending=code=>({state:'pending',code});
const denied=code=>({state:'denied',code});
const digest=x=>crypto.createHash('sha256').update(JSON.stringify(x)).digest('hex');
function freeze(v){
 if(!v||v.verified!==true||!id(v.school)||!id(v.cls)||!id(v.roomId)||!id(v.gameId)||!integer(v.roomRevision)||v.roomRevision<1||
 !rev(v.rosterRevision)||!id(v.policyRevision)||!id(v.boardId)||!id(v.phoneBoot)||!integer(v.epoch)||v.epoch<1||
 !id(v.hostId)||!id(v.hostBoot)||!id(v.sessionId)||!rev(v.setupDigest)||!integer(v.fee)||v.fee<0||!integer(v.floor)||
 !integer(v.warningAt)||!integer(v.stopAt)||v.warningAt<0||v.stopAt-v.warningAt!==30000||
 !Array.isArray(v.members)||v.members.length<2||v.members.length>22)return null;
 const members=v.members.map(m=>m&&({id:m.id,attemptId:m.attemptId,ready:m.ready,consent:m.consent,school:m.school,cls:m.cls}));
 if(members.some(m=>!m||!id(m.id)||!id(m.attemptId)||m.ready!==true||m.consent!==true||m.school!==v.school||m.cls!==v.cls)||
 new Set(members.map(m=>m.id)).size!==members.length||new Set(members.map(m=>m.attemptId)).size!==members.length)return null;
 members.sort((a,b)=>a.id.localeCompare(b.id));
 return {school:v.school,cls:v.cls,roomId:v.roomId,gameId:v.gameId,roomRevision:v.roomRevision,rosterRevision:v.rosterRevision,policyRevision:v.policyRevision,
 boardId:v.boardId,phoneBoot:v.phoneBoot,epoch:v.epoch,hostId:v.hostId,hostBoot:v.hostBoot,sessionId:v.sessionId,setupDigest:v.setupDigest,
 fee:v.fee,floor:v.floor,warningAt:v.warningAt,stopAt:v.stopAt,members};
}
function open(file,{board,clock,verifyFresh,hostAck},init=false){
 if(!board||typeof clock!=='function'||typeof verifyFresh!=='function'||typeof hostAck!=='function')throw Error('PORT_REQUIRED');
 let data,fault=false,busy=false;
 function save(next){
  const temp=file+'.'+crypto.randomUUID()+'.tmp';let renamed=false;
  try{const fd=fs.openSync(temp,'wx',0o600);try{fs.writeFileSync(fd,JSON.stringify(next));fs.fsyncSync(fd)}finally{fs.closeSync(fd)}
   fs.renameSync(temp,file);renamed=true;const dir=fs.openSync(path.dirname(file),'r');try{fs.fsyncSync(dir)}finally{fs.closeSync(dir)}data=next;
  }catch(e){if(renamed)fault=true;throw e}finally{try{fs.unlinkSync(temp)}catch{}}
 }
 if(!fs.existsSync(file)&&init){save({version:1,records:[]})}else{
  data=JSON.parse(fs.readFileSync(file,'utf8'));
  if(data.version!==1||!Array.isArray(data.records)||data.records.length>1024)throw Error('BAD_JOURNAL');
  const seen=new Set(),tx=new Set();for(const r of data.records){
   if(!r||!r.frozen||!id(r.matchId)||!C.validCharge(r.txId)||seen.has(r.matchId)||tx.has(r.txId)||!['pending','granted','terminal'].includes(r.state)||
    !equal(freeze({...r.frozen,verified:true}),r.frozen)||r.state==='granted'&&!r.grants||r.state==='terminal'&&!r.receipt)throw Error('BAD_JOURNAL');
   seen.add(r.matchId);tx.add(r.txId);
  }
 }
 const find=roomId=>data.records.find(r=>r.frozen.roomId===roomId);
 function put(r){const rows=data.records.map(x=>x.matchId===r.matchId?r:x);if(!rows.some(x=>x.matchId===r.matchId))rows.push(r);save({version:1,records:rows})}
 const serial=async fn=>{if(fault||busy)return pending('BUSY_OR_STORAGE');busy=true;try{return await fn()}catch{return pending('UNKNOWN')}finally{busy=false}};
 const request=r=>({txId:r.txId,matchId:r.matchId,cls:r.frozen.cls,gameId:r.frozen.gameId,mode:'friends',rosterRevision:r.frozen.rosterRevision,policyRevision:r.frozen.policyRevision,ids:r.frozen.members.map(m=>m.id)});
 const authority=(r,allowed,outcome)=>{const q=request(r),f=r.frozen;return {verified:true,cls:q.cls,txId:q.txId,matchId:q.matchId,intent:A.fingerprint(q),nowMs:clock(),allowed,policyRevision:f.policyRevision,warningAt:f.warningAt,fee:f.fee,floor:f.floor,outcome}};
 const fresh=async r=>clock()<r.frozen.warningAt&&await verifyFresh(copy(r.frozen))===true;
 async function readCharge(r){const s=await board.read(),q=request(r);const v=A.plan({...s,events:A.parseStrict(s.raw)},q,'charge',authority(r,false));return v.events.length?pending('UNKNOWN'):v}
 const receiptOK=(v,r)=>v&&v.txId===r.txId&&v.matchId===r.matchId&&id(v.receiptId);
 async function advance(r,allowNew){
  if(r.outcome)return pending('SETTLING');
  const ok=await fresh(r);
  const v=allowNew&&ok?await A.transact(board,request(r),'charge',authority(r,true)):await readCharge(r);
  if(v.state!=='committed'||!receiptOK(v,r)||!ok||!await fresh(r))return pending('CHARGE_OR_POLICY_UNKNOWN');
  const now=clock(),startBy=Math.min(now+10000,r.frozen.warningAt);if(startBy<=now)return pending('EXPIRED');
  const grants=r.frozen.members.map(m=>({studentId:m.id,grant:{grantId:crypto.randomUUID(),matchId:r.matchId,attemptId:m.attemptId,gameId:r.frozen.gameId,mode:'friends',payment:'committed',startBy,warningAt:r.frozen.warningAt,stopAt:r.frozen.stopAt}}));
  const next={...r,state:'granted',grants};put(next);return {state:'granted',matchId:r.matchId};
 }
 function begin(v){return serial(async()=>{
  const f=freeze(v);if(!f)return denied('ROOM_NOT_READY');
  const old=find(f.roomId);
  if(old){if(!equal(old.frozen,f))return denied('ROOM_CONFLICT');return old.state==='pending'?advance(old,false):{state:old.state,matchId:old.matchId}}
  if(data.records.length>=1024||data.records.some(r=>r.state!=='terminal'&&r.frozen.members.some(m=>f.members.some(n=>m.id===n.id&&m.school===n.school&&m.cls===n.cls))))return denied('MEMBER_BUSY');
  const r={frozen:f,matchId:crypto.randomUUID(),txId:crypto.randomUUID(),state:'pending',outcome:null,evidence:null,acked:false};
  if(!await fresh(r))return denied('POLICY_LOCKED');
  put(r);return advance(r,true);
 })}
 function lookup(p,roomId,attemptId){return serial(async()=>{
  const r=find(roomId);if(!r||!p||p.school!==r.frozen.school||p.cls!==r.frozen.cls||!r.frozen.members.some(m=>m.id===p.id&&m.attemptId===attemptId))return pending('UNKNOWN');
  if(r.state==='terminal')return {state:'terminal',receipt:{...r.receipt,attemptId}};
  if(r.state!=='granted'||r.outcome||!await fresh(r))return pending('UNKNOWN');
  const g=r.grants.find(x=>x.studentId===p.id).grant;
  if(clock()>=g.startBy)return pending('EXPIRED');
  return {state:'granted',grant:copy(g)};
 })}
 function matches(r,e){const f=r.frozen;return e&&e.verified===true&&e.matchId===r.matchId&&e.roomId===f.roomId&&e.hostId===f.hostId&&e.hostBoot===f.hostBoot&&e.sessionId===f.sessionId&&e.setupDigest===f.setupDigest}
 function finalize(roomId,e){return serial(async()=>{
  let r=find(roomId);if(!r||!matches(r,e)||!['normal','confirmed-fault','confirmed-not-started'].includes(e.outcome))return pending('EVIDENCE_REQUIRED');
  if(e.outcome==='normal'&&(r.state==='pending'||!id(e.resultId)||!rev(e.resultDigest)))return pending('RESULT_REQUIRED');
  const evidence={outcome:e.outcome,resultId:e.resultId||null,resultDigest:e.resultDigest||null};
  if(r.state==='terminal')return equal(r.evidence,evidence)?{state:'terminal',receipt:copy(r.receipt)}:pending('TERMINAL_CONFLICT');
  if(r.evidence&&!equal(r.evidence,evidence))return pending('OUTCOME_CONFLICT');
  if(!r.evidence){r={...r,outcome:e.outcome,evidence};put(r)}
  const v=await A.transact(board,request(r),'settle',authority(r,false,r.outcome));
  if(!receiptOK(v,r)||!(r.outcome==='normal'?v.state==='settled':['refunded','not-charged'].includes(v.state)))return pending('SETTLEMENT_UNKNOWN');
  const receipt={receiptId:v.receiptId,matchId:r.matchId,status:v.state};
  r={...r,state:'terminal',receipt};put(r);return {state:'terminal',receipt:copy(receipt)};
 })}
 function ack(roomId,e){return serial(async()=>{
  const r=find(roomId);if(!r||r.state!=='terminal'||!matches(r,e)||r.outcome!=='normal'||e.outcome!=='normal'||e.resultId!==r.evidence.resultId||e.resultDigest!==r.evidence.resultDigest)return pending('SETTLEMENT_REQUIRED');
  if(r.acked)return {state:'acked'};
  if(await hostAck(copy({frozen:r.frozen,matchId:r.matchId,resultId:e.resultId,resultDigest:e.resultDigest}))!==true)return pending('ACK_UNKNOWN');
  put({...r,acked:true});return {state:'acked'};
 })}
 return Object.freeze({begin,lookup,finalize,ack});
}
module.exports={open};
