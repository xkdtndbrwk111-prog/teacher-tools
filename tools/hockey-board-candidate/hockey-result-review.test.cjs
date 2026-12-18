'use strict';
// P3 F8/F9 regression for the separate hockey lineage (hockey pipe channel). Synthetic data only.
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const N=require('./hockey-native-adapter.js'),P=require('./hockey-board.js'),W=require('./hockey-workspace.js');
const id='a'.repeat(48),boot='b'.repeat(48),roomA='c'.repeat(48),roomB='d'.repeat(48),identity={boardId:id,classId:'A',classLabel:'1반'};
const cfg={game:'air-hockey',scope:'private',mode:'individual',format:'normal',rounds:1,durationSec:90,expected:2};
const finalRoom=(roomId,extra={})=>({roomId,hostBoardId:id,game:'air-hockey',scope:'private',mode:'individual',durationMs:90000,seats:2,phase:'results',available:true,canStart:false,joined:null,connected:null,classes:[{boardId:id,classId:'A',classLabel:'1반',ready:true}],resultId:roomId+'-1',final:{hockey:{matches:[{slot:1,decision:'final',students:[{number:1,score:3,outcome:'win'},{number:2,score:1,outcome:'loss'}]}],pending:0}},...extra});
const state=(room,revision=1,extra={})=>({kind:'native-board-state-v1',p5Boot:boot,revision,controlReady:true,unresolved:false,room,...extra});
const opts={enabled:true,projection:P,readRoster:async()=>null};

test('hockey review projection blocks next open until confirmed; legacy P5 keeps behaviour',async()=>{
 const calls=[];let s=state(finalRoom(roomA,{reviewAvailable:true}));
 const a=N.create(identity,async(op,args)=>{calls.push([op,args]);return op==='current'?s:{}},opts);
 let v=await a.current(a.board);assert.equal(v.room.reviewAvailable,true);assert.equal(v.room.resultReviewed,false);assert.equal(v.room.canOpenNext,false);assert.equal(v.room.resultId,roomA+'-1');
 await assert.rejects(a.open(a.board,cfg),/결과 확인/);assert.equal(calls.filter(c=>c[0]!=='current').length,0);
 s=state(finalRoom(roomA,{reviewAvailable:true,resultReviewed:true}),2);v=await a.current(a.board);assert.equal(v.room.canOpenNext,true);
 await a.open(a.board,cfg);assert.deepEqual(calls.at(-1),['open',{game:'air-hockey',seats:2,durationMs:90000}]);
 s=state(finalRoom(roomA),3);v=await a.current(a.board);assert.equal(v.room.reviewAvailable,false);assert.equal(v.room.canOpenNext,true);
});

test('hockey inconsistent review flags fail closed',async()=>{
 for(const extra of [{resultReviewed:true},{reviewAvailable:1},{reviewAvailable:true,resultId:'result-1'},{reviewAvailable:true,final:undefined}]){
  const a=N.create(identity,async()=>state(finalRoom(roomA,extra)),opts);await assert.rejects(a.current(a.board));
 }
});

test('hockey confirmResult: exact args, current boot/room only, no replay, strict reply',async()=>{
 const calls=[];let s=state(finalRoom(roomA,{reviewAvailable:true})),reply={reviewed:true,deletionAuthorized:false};
 const a=N.create(identity,async(op,args)=>{calls.push([op,args]);return op==='current'?s:reply},opts);
 await assert.rejects(a.confirmResult(a.board,roomA,roomA+'-1',boot));
 await a.current(a.board);
 await assert.rejects(a.confirmResult(a.board,roomA,roomA+'-1','e'.repeat(48)));
 await assert.rejects(a.confirmResult(a.board,roomB,roomB+'-1',boot));
 assert.equal(calls.filter(c=>c[0]==='confirm-result-review').length,0);
 assert.deepEqual(await a.confirmResult(a.board,roomA,roomA+'-1',boot),reply);
 assert.deepEqual(calls.at(-1),['confirm-result-review',{roomId:roomA,resultId:roomA+'-1',p5Boot:boot}]);
 await assert.rejects(a.confirmResult(a.board,roomA,roomA+'-1',boot),/review unavailable/);
 s={...s,revision:2};await a.current(a.board);reply={reviewed:true};await assert.rejects(a.confirmResult(a.board,roomA,roomA+'-1',boot),/unconfirmed/);
 const minimal={kind:'native-board-minimal-v1',mode:'supabase',p5Boot:boot,roomId:roomA,phase:'complete',unresolved:false,canCommand:false};
 s=minimal;await a.current(a.board);await assert.rejects(a.confirmResult(a.board,roomA,roomA+'-1',boot));await assert.rejects(a.open(a.board,cfg));
});

test('hockey open-linked request shape equals the Go strict keys',async()=>{
 const R=require('../multigame76/shared-roster.js'),C=require('../../runtime-src/system/coins.js');
 const displayed=R.snapshot({classId:'A',className:'1반',roster:[{id:'private1',number:3,name:'가상학생'},{id:'private2',number:25,name:'한글'}]},'b'.repeat(64),C);
 const calls=[];const a=N.create(identity,async(op,args)=>{calls.push({op,args});return {}},{enabled:true,projection:P,rosterTools:R,readRoster:async()=>displayed});
 await a.open(a.board,{...cfg,rosterChoice:{displayed,selection:[3,25]}});
 assert.deepEqual(calls[0],{op:'open-linked',args:{game:'air-hockey',seats:2,durationMs:90000,roster:{classId:'A',students:[{number:3,name:'가상학생'},{number:25,name:'한글'}]}}});
 assert.throws(()=>N.linkedArgs(24,{classId:'A',students:Array.from({length:24},(_,i)=>({number:i+1,name:'S'+i}))},'A'));
 assert.throws(()=>N.linkedArgs(2,{classId:'A',students:[{number:1,name:'가'},{number:2,name:'나',studentId:'x'}]},'A'));
 assert.equal(N.linkedArgs(22,{classId:'A',students:Array.from({length:22},(_,i)=>({number:i+1,name:'S'+i}))},'A').seats,22);
});

function fakeDOM(){
 class E{constructor(tag,doc){this.tagName=tag;this.ownerDocument=doc;this.children=[];this.textContent='';this.className='';this.classList={add(){}};}append(...x){this.children.push(...x)}replaceChildren(){this.children=[]}}
 const d={createElement:t=>new E(t,d),createTextNode:t=>Object.assign(new E('#text',d),{textContent:t})},host=new E('root',d);
 const walk=e=>[e,...e.children.flatMap(walk)];
 return {host,read:()=>walk(host).map(x=>x.textContent).join(' '),button:name=>walk(host).find(e=>e.tagName==='button'&&e.textContent===name)};
}
const settle=async(cond,n=50)=>{for(let i=0;i<n&&!cond();i++)await new Promise(r=>setImmediate(r));};

test('hockey workspace: stuck older room shows review, then next-game setup with a back action',async()=>{
 const dom=fakeDOM(),calls=[];let s=state(finalRoom(roomA,{reviewAvailable:true}),3);
 const a=N.create(identity,async(op,args)=>{calls.push([op,args]);if(op==='current')return s;if(op==='confirm-result-review'){s=state(finalRoom(roomA,{reviewAvailable:true,resultReviewed:true}),4);return {reviewed:true,deletionAuthorized:false};}throw Error('unexpected '+op);},opts);
 const ctrl=W.mount(dom.host,{adapter:a,projection:{render(){}}});
 try{
  await settle(()=>!!dom.button('결과 확인'));
  assert.ok(dom.button('결과 확인'));assert.equal(dom.button('새 경기 설정'),undefined);assert.equal(dom.button('경기 개설'),undefined);
  assert.doesNotMatch(dom.read(),/코인|지급|원장/);
  await dom.button('결과 확인').onclick();
  await settle(()=>!!dom.button('새 경기 설정'));
  assert.deepEqual(calls.filter(c=>c[0]==='confirm-result-review'),[['confirm-result-review',{roomId:roomA,resultId:roomA+'-1',p5Boot:boot}]]);
  assert.match(dom.read(),/결과 확인 완료/);
  dom.button('새 경기 설정').onclick();assert.ok(dom.button('경기 개설'));assert.match(dom.read(),/짝수 2~22명/);
  dom.button('뒤로').onclick();assert.ok(dom.button('새 경기 설정'));
 }finally{ctrl.destroy();}
});

test('hockey bootstrap: review allowed with 90 s timeout, other ops 45 s, build anchors intact',async()=>{
 const src=fs.readFileSync(path.join(__dirname,'hockey-webview-bootstrap.js'),'utf8');
 const count=s=>src.split(s).length-1;
 assert.equal(count("m.kind!=='hoja-native-reply'"),1);assert.equal(count("kind:'hoja-native-request'"),1);
 // build-hockey-pilot.py renames exactly these anchors; the result must stay valid JS.
 new Function(src.replace("m.kind!=='hoja-native-reply'","m.kind!=='hoja-hockey-native-reply'").replace("kind:'hoja-native-request'","kind:'hoja-hockey-native-request'"));
 const timers=[];const fakeSetTimeout=(fn,ms)=>{timers.push(ms);return timers.length;};
 let handler,request;const frames=[];
 const win={__hojaHockeyCandidate:true,chrome:{webview:{addEventListener(n,f){handler=f},removeEventListener(){},postMessage(s){const q=JSON.parse(s);frames.push(q);if(q.op==='identity')queueMicrotask(()=>handler({data:{kind:'hoja-native-reply',id:q.id,ok:true,data:{boardId:id,classId:'A',classLabel:'1반'}}}));}}},HojaHockeyNativeCandidate:{create(identity,req){request=req;return {board:{}}}},HojaHockeyBoardCandidate:{},HojaHockeyWorkspaceCandidate:{mount(){return {destroy(){}}}},document:{getElementById:()=>({textContent:''})},addEventListener(){}};
 win.top=win;
 new Function('window','setTimeout','clearTimeout',src)(win,fakeSetTimeout,()=>{});
 await settle(()=>typeof request==='function');
 assert.equal(typeof request,'function');assert.equal(timers[0],45000);
 const args={roomId:roomA,resultId:roomA+'-1',p5Boot:boot};
 const p=request('confirm-result-review',args);
 assert.equal(timers.at(-1),90000);
 assert.deepEqual(frames.at(-1),{kind:'hoja-native-request',id:2,op:'confirm-result-review',args});
 handler({data:{kind:'hoja-native-reply',id:2,ok:true,data:{reviewed:true,deletionAuthorized:false}}});
 assert.deepEqual(await p,{reviewed:true,deletionAuthorized:false});
 await assert.rejects(request('pair-claim',{}));await assert.rejects(request('transport-status',{}));
});
