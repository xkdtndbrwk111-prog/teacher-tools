const {test}=require('node:test'),assert=require('node:assert/strict'),A=require('./shared-roster.js'),C=require('../../runtime-src/system/coins.js');const rev='a'.repeat(64),f={classId:'private-class',className:'우리 반',roster:[{id:'private-a',number:3,name:'가상학생'},{id:'private-b',number:7,name:'가상학생'},{id:'excluded',number:8,name:'제외',excluded:true}]};
test('sparse names, duplicate names, private IDs local, revision and round checks',async()=>{const r=A.snapshot(f,rev,C);let sent;const t={installRoster:async p=>(sent=p,{ok:true,classId:p.classId,roundId:p.roundId,count:2})};const q={transport:t,classId:'A',roundId:'r1',displayed:r,readRoster:async()=>r};const b=await A.prepare(q);assert.deepEqual(sent.students,[{number:3,name:'가상학생'},{number:7,name:'가상학생'}]);assert.ok(!JSON.stringify(sent).includes('private'));assert.equal(b.students[0].studentId,'private-a');await assert.rejects(A.prepare({...q,readRoster:async()=>({...r,revision:'b'.repeat(64)})}),/변경/);await assert.rejects(A.prepare({...q,transport:{installRoster:async()=>({ok:true,classId:'A',roundId:'old',count:2})}}),/수신/);assert.throws(()=>A.payload(r,6));});
test('selection uses confirmed canonical roster and exposes no local IDs',async()=>{
 const raw={classId:'c1',className:'우리 반',roster:Array.from({length:25},(_,i)=>({id:'local-'+i,number:i+1,name:i===24?'한글 이름':'가상학생'}))};
 const displayed=A.snapshot(raw,rev,C), q={displayed,classId:'c1',selection:[25,3],readRoster:async()=>displayed};
 const result=await A.selectParticipants(q);
 assert.deepEqual(result,{classId:'c1',students:[{number:3,name:'가상학생'},{number:25,name:'한글 이름'}]});
 assert.ok(!JSON.stringify(result).includes('local-'));
 for(const selection of [[3,3],[3,26],[3],[3,7,25],Array.from({length:21},(_,i)=>i+1)])await assert.rejects(A.selectParticipants({...q,selection,even:selection.length===3}));
 await assert.rejects(A.selectParticipants({...q,classId:'other'}));
 await assert.rejects(A.selectParticipants({...q,readRoster:async()=>null}));
 await assert.rejects(A.selectParticipants({...q,readRoster:async()=>({...displayed,revision:'b'.repeat(64)})}));
 await assert.rejects(A.selectParticipants({...q,readRoster:async()=>{throw Error('read failed')}}));
});
