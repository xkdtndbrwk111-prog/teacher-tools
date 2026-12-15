const {test}=require('node:test'),assert=require('node:assert/strict'),A=require('./native-room-adapter.js');
const identity={boardId:'a'.repeat(48),classId:'class-a',classLabel:'1반'},boot='b'.repeat(48),rid='c'.repeat(48);
const numbers=[3,25],roster={classId:identity.classId,students:numbers.map(number=>({number,name:'가상학생'}))};
for(const game of ['infinite-stairs','fish-bread','dance'])test(game+' sparse linked read only projection',()=>{
 const stairs=game==='infinite-stairs',durationMs=stairs?40000:game==='fish-bread'?120000:63000,metrics=game==='fish-bread'?{earned:120,served:1,lost:0,combo:1}:{score:120,combo:1,miss:0};
 const room={roomId:rid,hostBoardId:identity.boardId,game,scope:'private',mode:'individual',seats:2,durationMs,phase:'playing',available:true,joined:2,connected:2,remainingMs:1000,classes:[{boardId:identity.boardId,classId:identity.classId,classLabel:identity.classLabel,ready:true}],roster,liveStudents:numbers.map(number=>({number,status:stairs?'racing':'cooperating',score:stairs?5:0,connected:true})),...(stairs?{}:{sharedMetrics:metrics})};
 const raw={kind:'native-board-state-v1',p5Boot:boot,revision:1,controlReady:true,unresolved:false,room};
 const a=A.create(identity,async()=>raw,{extraRosterProjection:true}),old=A.create(identity,async()=>raw);
 assert.throws(()=>old.project(raw));assert.deepEqual(a.project(raw).room.classes[0].players.map(p=>[p.number,p.name]),[[3,'가상학생'],[25,'가상학생']]);
 const bad=structuredClone(raw);bad.room.liveStudents[1].number=26;assert.throws(()=>a.project(bad));
 const unlinked=structuredClone(raw);delete unlinked.room.roster;assert.throws(()=>a.project(unlinked));
 const cross=structuredClone(raw);cross.room.roster.classId='class-b';assert.throws(()=>a.project(cross));
 const final=structuredClone(raw);delete final.room.liveStudents;delete final.room.sharedMetrics;delete final.room.remainingMs;final.room.phase='results';final.room.resultId='result';final.room.final={reason:stairs?'race-complete':'cooperative-complete',winnerNumber:null,students:numbers.map(number=>({number,status:'finished',score:stairs?5:null,...(stairs?{rank:1}:{})})),...(stairs?{}:{sharedMetrics:metrics})};
 const result=a.project(final).room;assert.deepEqual(result.classes[0].players.map(p=>p.number),numbers);assert.equal(result.classes[0].players[1].name,'가상학생');if(!stairs){assert.equal(result.classes[0].players[0].score,null);assert.equal(result.classes[0].players[0].rank,undefined);}
 const oldFlag=globalThis.__hojaReleasePilot;try{globalThis.__hojaReleasePilot=true;assert.equal(a.supports({game,scope:'private',mode:'individual',format:'normal',rounds:1,expected:2,durationSec:durationMs/1000}),false);}finally{globalThis.__hojaReleasePilot=oldFlag;}
});
