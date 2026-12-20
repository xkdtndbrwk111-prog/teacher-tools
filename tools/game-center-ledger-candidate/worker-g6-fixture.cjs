'use strict';
// G6 test-only subprocess bridge to the pinned TTCoins adapter. Exactly 21 or 22 synthetic humans. No live ledger path.
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto');
const A=require('./adapter.cjs'),C=require('../../runtime-src/system/coins.js');
const q=JSON.parse(fs.readFileSync(0,'utf8'));
const file=path.join(q.dir,'synthetic-coins.jsonl'),rev='a'.repeat(64);
if(![21,22].includes(q.humans))throw Error('invalid cohort size');
const cls='class1',students=Array.from({length:q.humans},(_,i)=>({id:'s'+(i+1),name:'가상학생'+(i+1),number:i+1}));
const at='2026-12-16T00:00:00.000Z';
const hash=x=>crypto.createHash('sha256').update(x).digest('hex');
function save(raw){const tmp=file+'.tmp';const fd=fs.openSync(tmp,'w',0o600);try{fs.writeFileSync(fd,raw);fs.fsyncSync(fd)}finally{fs.closeSync(fd)}fs.renameSync(tmp,file);const d=fs.openSync(q.dir,'r');try{fs.fsyncSync(d)}finally{fs.closeSync(d)}}
const read=()=>{const raw=fs.readFileSync(file,'utf8');return {raw,revision:hash(raw),seatRevision:rev,roster:{cls,students}}};
const store={read:async()=>read(),commit:async b=>{const s=read();if(b.revision!==s.revision||b.seatRevision!==s.seatRevision)return false;save(s.raw+b.raw);return true}};
async function main(){
 if(q.op==='init'){
  if(fs.existsSync(file))throw Error('already initialized');
  const raw=[{at,cls,type:'setting',enabled:true},...students.map(s=>({at,cls,type:'grant',id:s.id,name:s.name,amount:40}))].map(e=>JSON.stringify(C.encodeEvent(e))).join('\n')+'\n';save(raw);return {ok:true};
 }
 const p=q.principal||q.intent?.Principal;
 if(p?.Scope?.School!=='school1'||p?.Scope?.Class!==cls||!students.some(s=>s.id===p.StudentID))throw Error('scope');
 if(q.op==='read'){const s=read();return {RosterRevision:rev,Balance:C.balanceOf(C.stateOf(A.parseStrict(s.raw),cls),p.StudentID)}}
 const i=q.intent;
 const request={txId:i.TxID,matchId:i.MatchID,cls,gameId:i.GameID,mode:'solo',rosterRevision:i.Permit.RosterRevision,policyRevision:i.Permit.Revision,ids:[p.StudentID]};
 const authority={verified:true,cls,txId:request.txId,matchId:request.matchId,intent:A.fingerprint(request),nowMs:q.now,allowed:q.allow===true,policyRevision:i.Permit.Revision,warningAt:i.Permit.WarningAt,fee:i.Permit.Fee,floor:C.FLOOR,outcome:q.outcome};
 let res;
 if(q.op==='charge'&&!q.allow){const s=read();const v=A.plan({...s,events:A.parseStrict(s.raw)},request,'charge',authority);res=v.events.length?{state:'pending'}:v;}
 else if(q.op==='charge'||q.op==='settle')res=await A.transact(store,request,q.op,authority);
 else throw Error('op');
 return {State:res.state,ReceiptID:res.receiptId||'',TxID:res.txId||'',MatchID:res.matchId||''};
}
main().then(v=>process.stdout.write(JSON.stringify(v))).catch(e=>{console.error('fixture failure');process.exitCode=1});
