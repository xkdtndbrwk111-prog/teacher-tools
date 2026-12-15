const {test}=require('node:test'),assert=require('node:assert/strict'),A=require('./native-room-adapter.js'),R=require('./shared-roster.js');
const id={boardId:'a'.repeat(48),classId:'class-a',classLabel:'가상학급',extraRosterTrial:true},roster={classId:id.classId,revision:'b'.repeat(64),students:[{number:3,name:'가상',studentId:'private-1'},{number:25,name:'가상',studentId:'private-2'},{number:29,name:'가상',studentId:'private-3'},{number:31,name:'가상',studentId:'private-4'}]};
test('five-game trial exact configuration and common roster choice',async()=>{
 const before=[globalThis.__hojaReleasePilot,globalThis.__hojaDualTransportTrial];globalThis.__hojaReleasePilot=true;globalThis.__hojaDualTransportTrial=true;
 try{
 let current=roster,requests=[];const request=async(op,args)=>{requests.push({op,args});return {}};
 const opts={rosterTools:R,hockeyProjection:{project(){}},readRoster:async()=>current},a=A.create(id,request,opts),old=A.create({...id,extraRosterTrial:false},request,opts);
 for(const [game,expected,durationSec] of [['puzzle-bubble',2,90],['air-hockey',2,90],['infinite-stairs',2,40],['fish-bread',2,120],['fish-bread',4,120],['dance',2,63]]){
  const c={game,expected,durationSec,scope:'private',mode:'individual',format:'normal',rounds:1,rosterChoice:{displayed:roster,selection:roster.students.slice(0,expected).map(p=>p.number)}};
  assert.equal(a.supports(c),true);if(!['puzzle-bubble','air-hockey'].includes(game))assert.equal(old.supports(c),false);
  await a.open(a.board,c);const sent=requests.at(-1);assert.equal(sent.op,'open-linked');assert.equal(sent.args.game,game);assert.deepEqual(sent.args.roster.students,roster.students.slice(0,expected).map(({number,name})=>({number,name})));
  assert.equal(a.supports({...c,scope:'public'}),false);assert.equal(a.supports({...c,rounds:3}),false);
  if(!['puzzle-bubble','air-hockey'].includes(game)){assert.equal(a.supports({...c,durationSec:durationSec+1}),false);const x={...c};delete x.rosterChoice;await assert.rejects(()=>a.open(a.board,x));}
  current={...roster,revision:'c'.repeat(64)};const count=requests.length;await assert.rejects(()=>a.open(a.board,c));assert.equal(requests.length,count);current=roster;
  await assert.rejects(()=>a.open(a.board,{...c,rosterChoice:null}));assert.equal(requests.length,count);
  current=null;await a.open(a.board,{...c,rosterChoice:null});assert.equal(requests.at(-1).op,'open');current=roster;
 }
 assert.equal(a.supports({game:'fish-bread',expected:3,durationSec:120,scope:'private',mode:'individual',format:'normal',rounds:1}),false);
 globalThis.__hojaDualTransportTrial=false;assert.equal(A.create(id,request,opts).extraRosterTrial,false);
 }finally{[globalThis.__hojaReleasePilot,globalThis.__hojaDualTransportTrial]=before}
});
