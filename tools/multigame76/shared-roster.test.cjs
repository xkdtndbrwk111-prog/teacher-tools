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
test('picker handles large classes, selection limit, even rule, and read errors',async()=>{
 const raw={classId:'c1',className:'우리 반',roster:Array.from({length:25},(_,i)=>({id:'s'+i,number:i+1,name:'학생'+i}))},displayed=A.snapshot(raw,rev,C);
 let now=displayed,changes=0;const p=A.createSelection({classId:'c1',loadRoster:async()=>{if(now instanceof Error)throw now;return now},max:20,even:true,onChange:()=>changes++});
 class E{constructor(tag,doc){this.tagName=tag;this.ownerDocument=doc;this.children=[];this.disabled=false;}append(...x){this.children.push(...x)}}
 const doc={createElement:t=>new E(t,doc),createTextNode:t=>({textContent:t})},host=new E('section',doc);
 await p.load();assert.equal(p.state(),'ready');assert.equal(p.count(),0);assert.equal(p.valid(),false);p.render(host);
 const list=host.children.at(-1),first=list.children[0].children[0],last=list.children[24].children[0];
 first.checked=true;first.onchange();assert.equal(p.valid(),false);last.checked=true;last.onchange();assert.equal(p.valid(),true);assert.deepEqual(p.value().selection,[1,25]);
 now=Error('read failed');await p.load();assert.equal(p.state(),'error');assert.equal(p.valid(),false);assert.equal(p.value(),null);
 now=null;await p.load();assert.equal(p.state(),'absent');assert.equal(p.valid(),true);assert.ok(changes>=5);
});
test('no-roster choice fails closed when a roster appears',async()=>{await assert.rejects(A.resolveChoice({choice:null,classId:'c1',expected:2,readRoster:async()=>({classId:'c1',students:[]})}));assert.equal(await A.resolveChoice({choice:null,classId:'c1',expected:2,readRoster:async()=>null}),null);});
