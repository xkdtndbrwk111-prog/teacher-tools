'use strict';
// P3 E2E contract chain (CI only, synthetic data, NOT RELEASE).
// contract-frames.json is the single source of the page -> C# host -> Go broker frames for
// F8 confirm-result-review and F9 open-linked. This test drives the REAL page adapters
// (multigame76 + hockey lineage) through the REAL WebView bootstrap with a fake native bridge
// and fails if any emitted frame drifts from the fixture. The same file is consumed by
// PipeHarness.cs (HOJA_CONTRACT_FIXTURE, C# Allowed()) and by the Go broker tests
// (p3_contract_chain_test.go decoder, p3_e2e_p5_process_test.go real P5 replay).
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const FIXTURE=path.join(__dirname,'contract-frames.json');
const fx=JSON.parse(fs.readFileSync(FIXTURE,'utf8'));
const M=require('../multigame76/native-room-adapter.js'),B=require('../multigame76/native-webview-bootstrap.js');
const H=require('../hockey-board-candidate/hockey-native-adapter.js'),HP=require('../hockey-board-candidate/hockey-board.js');
const covered=new Set();
const frame=id=>{const f=fx.frames.find(x=>x.id===id);assert.ok(f,'fixture frame '+id);return f;};
const copy=v=>JSON.parse(JSON.stringify(v));
const pass=(id,detail)=>console.log('HOJA_RESULT E2E-CHAIN-JS-'+id+' PASS '+detail.replace(/\s+/g,'_'));

// Fake WebView2 bridge: records the exact strings the page posts and answers per op.
function webview(reply){
 let handler=null;const sent=[];
 const web={addEventListener(n,f){if(n==='message')handler=f;},removeEventListener(){},postMessage(s){
  assert.equal(typeof s,'string','page must post a JSON string');
  const q=JSON.parse(s);sent.push(q);const data=reply(q.op,q.args);
  queueMicrotask(()=>handler({data:{kind:'hoja-native-reply',id:q.id,ok:data!==undefined,data}}));
 }};
 return {web,sent};
}
async function connect(factory,reply){
 const {web,sent}=webview(reply);let adapter=null;
 const link=B.connect(web,{create:(identity,request)=>factory(identity,request)},a=>{adapter=a;});
 assert.equal(await link.initialize(),true,'bootstrap identity handshake');
 assert.ok(adapter,'adapter installed');
 return {adapter,sent,link};
}
function expectFrame(sent,f){
 const q=sent.filter(x=>x.op===f.op);
 assert.equal(q.length,1,'exactly one '+f.op+' frame');
 assert.equal(q[0].kind,'hoja-native-request');
 assert.ok(Number.isSafeInteger(q[0].id)&&q[0].id>0);
 assert.deepEqual(Object.keys(q[0]).sort(),['args','id','kind','op']);
 assert.deepEqual({op:q[0].op,args:q[0].args},{op:f.op,args:f.args},'adapter output drifted from '+f.id);
 covered.add(f.id);
}
const bubbleCfg=f=>({game:'puzzle-bubble',scope:'private',mode:'individual',format:'normal',rounds:1,durationSec:f.args.durationMs/1000,expected:f.args.seats});
const hockeyCfg={game:'air-hockey',scope:'private',mode:'individual',format:'normal',rounds:1,durationSec:90,expected:2};
const idReply=extra=>(op,args)=>op==='identity'?copy(fx.identity):extra(op,args);

test('fixture shape: unique IDs, allowed ops, 4 allow columns, synthetic identity',()=>{
 assert.equal(fx.schema,1);
 const ids=fx.frames.map(f=>f.id);assert.equal(new Set(ids).size,ids.length);
 for(const f of fx.frames){
  assert.match(f.allow,/^[YN]{4}$/,f.id);assert.ok(B.ALLOWED.includes(f.op),f.id+' op allowed by bootstrap');
  assert.ok(['multigame76','hockey'].includes(f.lineage),f.id);
  for(const p of f.args.roster?.students??[])assert.match(p.name,/^학생\d\d$/,'synthetic names only');
 }
 assert.match(fx.identity.boardId,/^[a-f0-9]{48}$/);assert.match(fx.p5Boot,/^[a-f0-9]{48}$/);
});

test('multigame76: open with a stored roster emits the fixture open-linked frame; without roster the plain open frame',async()=>{
 const linked=frame('BUBBLE-OPEN-LINKED'),plain=frame('BUBBLE-OPEN-PLAIN');let roster=linked.args.roster;
 const {adapter,sent,link}=await connect((identity,request)=>M.create(identity,request,{readRoster:async()=>roster===null?null:copy(roster)}),idReply(()=>({})));
 try{
  await adapter.open(adapter.board,bubbleCfg(linked));
  expectFrame(sent,linked);
  roster=null;await adapter.open(adapter.board,bubbleCfg(plain));
  expectFrame(sent,plain);
  assert.ok(!JSON.stringify(sent).includes('studentId'));
 }finally{link.close();}
 pass('BUBBLE-OPEN',`frames=${linked.id},${plain.id}`);
});

test('multigame76: confirmResult emits the fixture confirm-result-review frame once and blocks open until reviewed',async()=>{
 const f=frame('BUBBLE-CONFIRM'),{roomId,resultId,p5Boot}=f.args,id=fx.identity;
 const room={roomId,hostBoardId:id.boardId,scope:'private',game:'puzzle-bubble',mode:'individual',durationMs:60000,seats:2,classes:[{classId:id.classId,boardId:id.boardId,classLabel:id.classLabel,seats:2,ready:true}],phase:'results',available:true,canStart:false,joined:null,connected:null,resultId,reviewAvailable:true,final:{reason:'last-player',winnerNumber:3,students:[{number:3,status:'alive',score:120},{number:5,status:'out',score:80}]}};
 const state={kind:'native-board-state-v1',p5Boot,revision:1,controlReady:true,unresolved:false,room};
 const {adapter,sent,link}=await connect((identity,request)=>M.create(identity,request,{readRoster:async()=>null}),idReply(op=>op==='current'?copy(state):op==='confirm-result-review'?{reviewed:true,deletionAuthorized:false}:undefined));
 try{
  const v=await adapter.current(adapter.board);
  assert.equal(v.room.reviewAvailable,true);assert.equal(v.room.resultReviewed,false);assert.equal(v.room.canOpenNext,false);
  await assert.rejects(adapter.open(adapter.board,bubbleCfg(frame('BUBBLE-OPEN-PLAIN'))),/결과 확인/);
  assert.deepEqual(await adapter.confirmResult(adapter.board,roomId,resultId,p5Boot),{reviewed:true,deletionAuthorized:false});
  expectFrame(sent,f);
  assert.equal(sent.filter(q=>q.op==='open'||q.op==='open-linked').length,0,'no open frame before review');
 }finally{link.close();}
 pass('BUBBLE-CONFIRM',`frame=${f.id}`);
});

test('hockey lineage: open with a stored roster emits the fixture open-linked frame; without roster the plain open frame',async()=>{
 const linked=frame('HOCKEY-OPEN-LINKED'),plain=frame('HOCKEY-OPEN-PLAIN');let roster=linked.args.roster;
 const {adapter,sent,link}=await connect((identity,request)=>H.create(identity,request,{enabled:true,projection:HP,readRoster:async()=>roster===null?null:copy(roster)}),idReply(()=>({})));
 try{
  await adapter.open(adapter.board,hockeyCfg);
  expectFrame(sent,linked);
  roster=null;await adapter.open(adapter.board,hockeyCfg);
  expectFrame(sent,plain);
 }finally{link.close();}
 pass('HOCKEY-OPEN',`frames=${linked.id},${plain.id}`);
});

test('hockey lineage: confirmResult emits the fixture confirm-result-review frame once',async()=>{
 const f=frame('HOCKEY-CONFIRM'),{roomId,resultId,p5Boot}=f.args,id=fx.identity;
 const room={roomId,hostBoardId:id.boardId,game:'air-hockey',scope:'private',mode:'individual',durationMs:90000,seats:2,phase:'results',available:true,canStart:false,joined:null,connected:null,classes:[{boardId:id.boardId,classId:id.classId,classLabel:id.classLabel,ready:true}],resultId,reviewAvailable:true,final:{hockey:{matches:[{slot:1,decision:'final',students:[{number:1,score:3,outcome:'win'},{number:2,score:1,outcome:'loss'}]}],pending:0}}};
 const state={kind:'native-board-state-v1',p5Boot,revision:1,controlReady:true,unresolved:false,room};
 const {adapter,sent,link}=await connect((identity,request)=>H.create(identity,request,{enabled:true,projection:HP,readRoster:async()=>null}),idReply(op=>op==='current'?copy(state):op==='confirm-result-review'?{reviewed:true,deletionAuthorized:false}:undefined));
 try{
  const v=await adapter.current(adapter.board);
  assert.equal(v.room.reviewAvailable,true);assert.equal(v.room.canOpenNext,false);
  await assert.rejects(adapter.open(adapter.board,hockeyCfg),/결과 확인/);
  assert.deepEqual(await adapter.confirmResult(adapter.board,roomId,resultId,p5Boot),{reviewed:true,deletionAuthorized:false});
  expectFrame(sent,f);
 }finally{link.close();}
 pass('HOCKEY-CONFIRM',`frame=${f.id}`);
});

test('single source: every fixture frame was produced by a real adapter and is consumed by the C# and Go harnesses',()=>{
 assert.deepEqual([...covered].sort(),fx.frames.map(f=>f.id).sort(),'uncovered fixture frames');
 const root=path.join(__dirname,'..','hockey-board-candidate');
 const cs=fs.readFileSync(path.join(root,'native-launcher','tests','PipeHarness.cs'),'utf8');
 assert.match(cs,/HOJA_CONTRACT_FIXTURE/);
 const nb=path.join(root,'native-broker','internal','nativeboard');
 for(const f of ['p3_contract_chain_test.go','p3_e2e_p5_process_test.go'])assert.match(fs.readFileSync(path.join(nb,f),'utf8'),/contract-frames\.json|loadE2EFixture/,f);
 pass('SINGLE-SOURCE',`frames=${covered.size}`);
});
