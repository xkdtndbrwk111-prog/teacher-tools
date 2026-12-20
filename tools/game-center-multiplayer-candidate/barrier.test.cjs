'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),os=require('node:os'),path=require('node:path'),crypto=require('node:crypto');
const {open}=require('./barrier.cjs'),C=require('../../runtime-src/system/coins.js'),A=require('../game-center-ledger-candidate/adapter.cjs');
const hash=x=>crypto.createHash('sha256').update(x).digest('hex');
const rev='a'.repeat(64),at='2026-12-16T00:00:00.000Z';
function fixture(t,n=2,fee=3,poor=false){
 const dir=fs.mkdtempSync(path.join(os.tmpdir(),'gc-multi-'));t.after(()=>fs.rmSync(dir,{recursive:true,force:true}));
 const file=path.join(dir,'ledger'),journal=path.join(dir,'matches');
 const roster={cls:'class1',students:Array.from({length:n},(_,i)=>({id:'s'+(i+1),name:'가상'+(i+1),number:i+1}))};
 const enc=events=>events.map(e=>JSON.stringify(C.encodeEvent(e))).join('\n')+'\n';
 fs.writeFileSync(file,enc([{at,cls:roster.cls,type:'setting',enabled:true},...roster.students.map((s,i)=>({at,cls:roster.cls,type:'grant',id:s.id,name:s.name,amount:poor&&i===n-1?-6:40}))]));
 let now=1000,fresh=true,lose=false,drop=false,loseAck=false,change=false,writes=0,acks=0,reads=0;
 const read=()=>{const raw=fs.readFileSync(file,'utf8');return {raw,revision:hash(raw),seatRevision:rev,roster}};
 const board={read:async()=>{reads++;return read()},commit:async b=>{const s=read();if(b.revision!==s.revision||b.seatRevision!==s.seatRevision)return false;if(drop){drop=false;throw Error('not delivered')}
  const tmp=file+'.tmp';fs.writeFileSync(tmp,s.raw+b.raw);fs.renameSync(tmp,file);writes++;if(change){fresh=false;change=false}if(lose){lose=false;throw Error('lost response')}return true}};
 const ports={board,clock:()=>now,verifyFresh:async()=>fresh,hostAck:async()=>{acks++;if(loseAck){loseAck=false;return false}return true}};
 let svc=open(journal,ports,true);
 const room={verified:true,school:'school1',cls:'class1',roomId:'room1',gameId:'bubble',roomRevision:1,rosterRevision:rev,policyRevision:'policy1',boardId:'board1',phoneBoot:'boot1',epoch:1,hostId:'host1',hostBoot:'hostboot1',sessionId:'session1',setupDigest:rev,fee,floor:-6,warningAt:60000,stopAt:90000,
 members:roster.students.map(s=>({id:s.id,attemptId:'attempt-'+s.id,ready:true,consent:true,school:'school1',cls:'class1'}))};
 const principal=i=>({id:'s'+i,school:'school1',cls:'class1'});
 const evidence=(matchId,outcome='normal')=>({verified:true,matchId,roomId:room.roomId,hostId:room.hostId,hostBoot:room.hostBoot,sessionId:room.sessionId,setupDigest:room.setupDigest,outcome,...outcome==='normal'?{resultId:'result1',resultDigest:rev}:{}});
 return {room,principal,evidence,get svc(){return svc},reopen(){svc=open(journal,ports)},get record(){return JSON.parse(fs.readFileSync(journal,'utf8')).records[0]},get writes(){return writes},get acks(){return acks},get reads(){return reads},
 balance(i){return C.balanceOf(C.stateOf(A.parseStrict(read().raw),roster.cls),'s'+i)},lose(){lose=true},drop(){drop=true},loseAck(){loseAck=true},change(){change=true},time(n){now=n},setFresh(v){fresh=v}};
}
test('22 players one atomic batch, individual grants, result then ACK',async t=>{
 const f=fixture(t,22),v=await f.svc.begin(f.room);assert.equal(v.state,'granted');assert.equal(f.writes,1);
 for(let i=1;i<=22;i++){assert.equal(f.balance(i),37);const a=await f.svc.lookup(f.principal(i),'room1','attempt-s'+i);assert.equal(a.grant.matchId,v.matchId);assert.equal(a.grant.attemptId,'attempt-s'+i)}
 const e=f.evidence(v.matchId);assert.equal((await f.svc.ack('room1',e)).state,'pending');assert.equal(f.acks,0);
 assert.equal((await f.svc.finalize('room1',e)).receipt.status,'settled');assert.equal(f.writes,2);
 f.reopen();assert.equal((await f.svc.ack('room1',e)).state,'acked');assert.equal((await f.svc.ack('room1',e)).state,'acked');assert.equal(f.acks,1);
});
test('missing consent, duplicate identity, cross-class denied before debit',async t=>{
 const f=fixture(t);for(const m of [{...f.room.members[0],consent:false},{...f.room.members[0],cls:'other'},f.room.members[1]]){
  assert.equal((await f.svc.begin({...f.room,members:[m,f.room.members[1]]})).state,'denied')
 }assert.equal(f.writes,0)
});
test('insufficient participant blocks all, no execution right',async t=>{
 const f=fixture(t,22,3,true);assert.equal((await f.svc.begin(f.room)).state,'pending');assert.equal(f.writes,0);assert.equal(f.balance(1),40);assert.equal(f.balance(22),-6);
 assert.equal((await f.svc.lookup(f.principal(1),'room1','attempt-s1')).state,'pending')
});
test('lost charge response, restart and read-only reconcile, no duplicate',async t=>{
 const f=fixture(t);f.lose();assert.equal((await f.svc.begin(f.room)).state,'pending');assert.equal(f.writes,1);f.reopen();
 assert.equal((await f.svc.begin(f.room)).state,'granted');assert.equal(f.writes,1);assert.equal(f.balance(1),37)
});
test('undelivered debit is not replayed; verified no-start terminal',async t=>{
 const f=fixture(t);f.drop();assert.equal((await f.svc.begin(f.room)).state,'pending');f.reopen();assert.equal((await f.svc.begin(f.room)).state,'pending');assert.equal(f.writes,0);
 const e=f.evidence(f.record.matchId,'confirmed-not-started');assert.equal((await f.svc.finalize('room1',e)).receipt.status,'not-charged');assert.equal(f.balance(1),40)
});
test('policy loss after debit stops all grants and confirmed failure refunds',async t=>{
 const f=fixture(t);f.change();assert.equal((await f.svc.begin(f.room)).state,'pending');assert.equal(f.balance(1),37);
 const e=f.evidence(f.record.matchId,'confirmed-not-started');assert.equal((await f.svc.finalize('room1',e)).receipt.status,'refunded');assert.equal(f.balance(1),40);assert.equal(f.balance(2),40)
});
test('room revision mismatch, other student, wrong host and expired grant denied',async t=>{
 const f=fixture(t),v=await f.svc.begin(f.room);
 assert.equal((await f.svc.begin({...f.room,roomRevision:2})).state,'denied');
 assert.equal((await f.svc.lookup(f.principal(1),'room1','attempt-s2')).state,'pending');
 const e=f.evidence(v.matchId);assert.equal((await f.svc.finalize('room1',{...e,hostBoot:'wrong'})).state,'pending');assert.equal(f.writes,1);
 f.time(11000);assert.equal((await f.svc.lookup(f.principal(1),'room1','attempt-s1')).state,'pending')
});
test('lost refund response recovered, late normal cannot change outcome',async t=>{
 const f=fixture(t),v=await f.svc.begin(f.room),e=f.evidence(v.matchId,'confirmed-fault');f.lose();
 assert.equal((await f.svc.finalize('room1',e)).state,'pending');f.reopen();assert.equal((await f.svc.finalize('room1',e)).receipt.status,'refunded');
 assert.equal((await f.svc.finalize('room1',f.evidence(v.matchId))).state,'pending');assert.equal(f.writes,2);assert.equal(f.balance(1),40)
});
test('0 fee is durable, lost ACK retried only after terminal',async t=>{
 const f=fixture(t,2,0),v=await f.svc.begin(f.room),e=f.evidence(v.matchId);assert.equal(v.state,'granted');assert.equal(f.writes,1);assert.equal(f.balance(1),40);
 assert.equal((await f.svc.finalize('room1',e)).receipt.status,'settled');f.loseAck();assert.equal((await f.svc.ack('room1',e)).state,'pending');f.reopen();
 assert.equal((await f.svc.ack('room1',e)).state,'acked');assert.equal(f.acks,2)
});
test('overlapping active membership and parallel begin prevented',async t=>{
 const f=fixture(t);const out=await Promise.all([f.svc.begin(f.room),f.svc.begin(f.room)]);assert.equal(out.filter(x=>x.state==='granted').length,1);assert.equal(f.writes,1);
 assert.equal((await f.svc.begin({...f.room,roomId:'room2'})).state,'denied')
});
test('21 human grants only (no bot ledger entry), restart after lost charge and settlement, no premature host ACK',async t=>{
 const f=fixture(t,21),bot={id:'synthetic-bot',attemptId:'bot-attempt',ready:true,consent:true,school:'school1',cls:'class1'};
 // A separate room with an invalid bot roster must not consume coins or issue grants.
 assert.equal((await f.svc.begin({...f.room,roomId:'wrong-bot-room',members:[...f.room.members,bot]})).state,'pending');
 assert.equal(f.writes,0);
 assert.equal((await f.svc.lookup({...f.principal(1),id:bot.id},'wrong-bot-room',bot.attemptId)).state,'pending');
 // Finalize the separate failed room using authority before reusing these students.
 const wrong=f.record;
 const wrongEnd={...f.evidence(wrong.matchId,'confirmed-not-started'),roomId:'wrong-bot-room'};
 assert.equal((await f.svc.finalize('wrong-bot-room',wrongEnd)).receipt.status,'not-charged');
 f.lose();assert.equal((await f.svc.begin(f.room)).state,'pending');
 f.reopen();const v=await f.svc.begin(f.room);assert.equal(v.state,'granted');
 for(let i=1;i<=21;i++){
  const a=await f.svc.lookup(f.principal(i),'room1','attempt-s'+i);
  assert.equal(a.state,'granted');assert.equal(f.balance(i),37);
 }
 const e=f.evidence(v.matchId);
 assert.equal((await f.svc.ack('room1',e)).state,'pending');assert.equal(f.acks,0);
 f.lose();assert.equal((await f.svc.finalize('room1',e)).state,'pending');
 f.reopen();assert.equal((await f.svc.ack('room1',e)).state,'pending');
 assert.equal((await f.svc.finalize('room1',e)).receipt.status,'settled');
 assert.equal((await f.svc.ack('room1',e)).state,'acked');
 assert.equal((await f.svc.ack('room1',e)).state,'acked');assert.equal(f.acks,1);
 assert.equal(f.writes,3); // failed room cancellation, one valid debit, one valid terminal
});
