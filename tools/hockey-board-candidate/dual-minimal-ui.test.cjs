const {test}=require('node:test'),assert=require('node:assert/strict');
const H=require('./hockey-native-adapter.js'),P=require('./hockey-board.js'),M=require('../multigame76/native-room-adapter.js');
const id='a'.repeat(48),boot='b'.repeat(48),rid='c'.repeat(48),identity={boardId:id,classId:'A',classLabel:'1반'};
const state=()=>({kind:'native-board-minimal-v1',mode:'supabase',p5Boot:boot,roomId:rid,phase:'started',unresolved:false,canCommand:false});
for(const [name,N,options] of [['hockey',H,{enabled:true,projection:P}],['multigame',M,{}]]){
 test(name+' minimal mode never projects student details or allows room actions',async()=>{
  let s=state(),calls=[];
  const a=N.create(identity,async(op,args)=>{calls.push(op);return s;},options);
  const v=await a.current(a.board);
  assert.equal(v.kind,'native-minimal-display-v1');assert.equal(v.room,null);assert.equal(v.controlReady,false);assert.equal(v.phase,'started');
  assert.throws(()=>a.start(a.board,rid));
  await assert.rejects(a.invitation(a.board,rid));
  assert.deepEqual(calls,['current']);
  s={...state(),liveStudents:[{name:'synthetic'}]};await assert.rejects(a.current(a.board));
  s={...state(),unresolved:true,canCommand:true};await assert.rejects(a.current(a.board));
 });
}

for(const [name,N,options] of [['hockey',H,{enabled:true,projection:P}],['multigame',M,{}]]){
 test(name+' explicit minimal action and refresh use scoped operations',async()=>{
  let s={...state(),phase:'prepared',canCommand:true,nextAction:'start'},calls=[];
  const a=N.create(identity,async(op,args)=>{calls.push([op,args]);return s;},options);
  assert.equal((await a.current(a.board)).nextAction,'start');
  await assert.rejects(a.actMinimal(a.board,'ready'));
  await a.actMinimal(a.board,'start');
  await assert.rejects(a.actMinimal(a.board,'start'));
  await a.refreshMinimal(a.board);
  assert.deepEqual(calls,[['current',{}],['minimal-action',{roomId:rid,action:'start'}],['minimal-refresh',{}]]);
  s={...state(),phase:'prepared',canCommand:true,nextAction:'setup'};
  await assert.rejects(a.current(a.board));
 });
}

// Isolated dual-mode capacity only: the ordinary embedded release pilot stays at 20.
test('dual trial permits 22 Bubble students, not 23, and preserves ordinary pilot cap',async()=>{
 const oldPilot=globalThis.__hojaReleasePilot,oldDual=globalThis.__hojaDualTransportTrial;
 const cfg={game:'puzzle-bubble',scope:'private',mode:'individual',format:'normal',rounds:1,durationSec:90,expected:22};
 const roster={classId:'A',revision:'a'.repeat(64),students:Array.from({length:22},(_,i)=>({number:i+1,name:'synthetic'+i,studentId:'local'+i}))};
 const calls=[];const req=async(op,args)=>{calls.push([op,args]);return {}};
 const R=require('../multigame76/shared-roster.js');
 try{
  globalThis.__hojaReleasePilot=true;globalThis.__hojaDualTransportTrial=false;
  let a=M.create(identity,req,{rosterTools:R,readRoster:async()=>roster});
  assert.equal(a.supports(cfg),false);await assert.rejects(a.open(a.board,cfg));
  globalThis.__hojaDualTransportTrial=true;
  a=M.create(identity,req,{rosterTools:R,readRoster:async()=>roster});
  assert.equal(a.supports(cfg),true);assert.equal(a.supports({...cfg,expected:23}),false);assert.equal(a.supports({...cfg,game:'air-hockey'}),false);
  await a.open(a.board,{...cfg,rosterChoice:{displayed:roster,selection:roster.students.map(s=>s.number)}});
  assert.equal(calls[0][0],'open-linked');assert.equal(calls[0][1].roster.students.length,22);assert.equal(Object.hasOwn(calls[0][1].roster.students[0],'studentId'),false);
  a=M.create(identity,req,{rosterTools:R,readRoster:async()=>null});await a.open(a.board,cfg);
  assert.deepEqual(calls[1],['open',{game:'puzzle-bubble',seats:22,durationMs:90000}]);
 }finally{globalThis.__hojaReleasePilot=oldPilot;globalThis.__hojaDualTransportTrial=oldDual;}
});
