'use strict';
// P3 F8/F9 regression: teacher result review and open-linked contract (school lineage).
// Synthetic data only. Cross-checks the page, the C# host source and the Go broker source.
const {test}=require("node:test"),assert=require("node:assert/strict"),fs=require("node:fs"),path=require("node:path");
const {create,reviewOf,linkedArgs}=require("./native-room-adapter.js"),B=require("./native-webview-bootstrap.js"),W=require("./room-workspace.js");
const id="a".repeat(48),boot="c".repeat(48),roomA="d".repeat(48),roomB="e".repeat(48),identity={boardId:id,classId:"c1",classLabel:"1반"};
const finalRoom=(roomId,extra={})=>({roomId,hostBoardId:id,scope:"private",game:"puzzle-bubble",mode:"individual",durationMs:90000,seats:2,classes:[{classId:"c1",boardId:id,classLabel:"1반",seats:2,ready:true}],phase:"results",available:true,canStart:false,joined:null,connected:null,resultId:roomId+"-1",final:{reason:"last-player",winnerNumber:2,students:[{number:1,status:"out",score:120},{number:2,status:"alive",score:10}]},...extra});
const state=(room,revision=1,extra={})=>({kind:"native-board-state-v1",p5Boot:boot,revision,controlReady:true,unresolved:false,room,...extra});
const cfg={game:"puzzle-bubble",scope:"private",mode:"individual",format:"normal",rounds:1,durationSec:90,expected:2};
const pipe=fs.readFileSync(path.join(__dirname,"native-webview-pipe.cs"),"utf8");
const nb=path.join(__dirname,"..","hockey-board-candidate","native-broker","internal","nativeboard");
function goKeys(file,anchor,nth=0){const src=fs.readFileSync(path.join(nb,file),"utf8"),i=src.indexOf(anchor);assert.ok(i>=0,file+" anchor "+anchor);const re=/\[\]string\{([^}]*)\}/g;re.lastIndex=i;let m=null;for(let k=0;k<=nth;k++)m=re.exec(src);assert.ok(m,file+" keys after "+anchor);return m[1].split(",").map(s=>JSON.parse(s.trim()));}
function csKeys(anchor,nth=0){const i=pipe.indexOf(anchor);assert.ok(i>=0,"C# anchor "+anchor);const re=/Keys\(\w+,([^)]*)\)/g;re.lastIndex=i;let m=null;for(let k=0;k<=nth;k++)m=re.exec(pipe);assert.ok(m,"C# keys after "+anchor);return m[1].split(",").map(s=>JSON.parse(s.trim()));}
const sorted=a=>a.slice().sort();

test("review projection: pending review blocks next open, confirmed or legacy P5 allows it",async()=>{
 let s=state(finalRoom(roomA,{reviewAvailable:true}));const a=create(identity,async()=>s);
 let v=await a.current(a.board);assert.equal(v.room.reviewAvailable,true);assert.equal(v.room.resultReviewed,false);assert.equal(v.room.canOpenNext,false);assert.equal(v.room.resultId,roomA+"-1");
 s=state(finalRoom(roomA,{reviewAvailable:true,resultReviewed:true}),2);v=await a.current(a.board);assert.equal(v.room.resultReviewed,true);assert.equal(v.room.canOpenNext,true);
 s=state(finalRoom(roomA),3);v=await a.current(a.board);assert.equal(v.room.reviewAvailable,false);assert.equal(v.room.canOpenNext,true,"legacy P5 without review fields keeps the original order");
});

test("inconsistent review flags fail closed instead of enabling the next game",async()=>{
 for(const extra of [{resultReviewed:true},{reviewAvailable:"yes"},{reviewAvailable:true,resultReviewed:"no"},{reviewAvailable:true,resultId:"result-1"},{reviewAvailable:true,resultId:roomA.toUpperCase()+"-1"},{reviewAvailable:true,final:null},{reviewAvailable:true,seats:23}]){
  const a=create(identity,async()=>state(finalRoom(roomA,extra)));await assert.rejects(a.current(a.board),undefined,JSON.stringify(extra));
 }
 assert.throws(()=>reviewOf({reviewAvailable:true,phase:"results",available:true,resultId:roomA+"-1",seats:2,game:"infinite-stairs"},true));
 assert.throws(()=>reviewOf({reviewAvailable:true,phase:"results",available:false,resultId:roomA+"-1",seats:2,game:"puzzle-bubble"},true));
 assert.deepEqual(reviewOf({phase:"waiting"},false),{reviewAvailable:false,resultReviewed:false,reviewPending:false});
});

test("adapter refuses to open the next game while the current result is unreviewed",async()=>{
 const calls=[];let s=state(finalRoom(roomA,{reviewAvailable:true}));
 const a=create(identity,async op=>{calls.push(op);return op==="current"?s:{}},{readRoster:async()=>null});
 await a.current(a.board);await assert.rejects(a.open(a.board,cfg),/결과 확인/);assert.deepEqual(calls,["current"]);
 s=state(finalRoom(roomA,{reviewAvailable:true,resultReviewed:true}),2);await a.current(a.board);await a.open(a.board,cfg);assert.deepEqual(calls,["current","current","open"]);
});

test("confirmResult sends exactly the Go contract once, never replays, and validates the reply",async()=>{
 const calls=[];let s=state(finalRoom(roomA,{reviewAvailable:true})),reply={reviewed:true,deletionAuthorized:false};
 const a=create(identity,async(op,args)=>{calls.push([op,args]);return op==="current"?s:reply});
 await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1",boot),/review unavailable/);
 await a.current(a.board);
 await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1","f".repeat(48)));
 await assert.rejects(a.confirmResult(a.board,roomB,roomB+"-1",boot));
 await assert.rejects(a.confirmResult(a.board,roomA,roomB+"-1",boot));
 await assert.rejects(a.confirmResult({...a.board},roomA,roomA+"-1",boot));
 assert.equal(calls.filter(c=>c[0]==="confirm-result-review").length,0);
 assert.deepEqual(await a.confirmResult(a.board,roomA,roomA+"-1",boot),reply);
 assert.deepEqual(calls.at(-1),["confirm-result-review",{roomId:roomA,resultId:roomA+"-1",p5Boot:boot}]);
 assert.deepEqual(sorted(Object.keys(calls.at(-1)[1])),sorted(goKeys("broker.go",'case "confirm-result-review":')));
 await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1",boot),/review unavailable/,"no replay before a fresh current");
 await assert.rejects(a.open(a.board,cfg),/결과 확인/,"open stays blocked until a fresh current shows the review");
 await a.current(a.board);reply={reviewed:true,deletionAuthorized:false,coins:1};await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1",boot),/unconfirmed/);
 await a.current(a.board);reply={reviewed:true,deletionAuthorized:true};await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1",boot),/unconfirmed/);
 s=state(finalRoom(roomA,{reviewAvailable:true}),2,{controlReady:false});await a.current(a.board);await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1",boot),/review unavailable/);
});

test("minimal (Supabase) mode never offers review or next open",async()=>{
 const minimal={kind:"native-board-minimal-v1",mode:"supabase",p5Boot:boot,roomId:roomA,phase:"complete",unresolved:false,canCommand:false};
 const calls=[];const a=create(identity,async op=>{calls.push(op);return minimal},{readRoster:async()=>null});
 await a.current(a.board);await assert.rejects(a.confirmResult(a.board,roomA,roomA+"-1",boot));await assert.rejects(a.open(a.board,cfg));assert.deepEqual(calls,["current"]);
});

test("open-linked request equals the Go strict keys and decodeRoomRoster schema",async()=>{
 const R=require("./shared-roster.js"),C=require("../../runtime-src/system/coins.js");
 const displayed=R.snapshot({classId:"c1",className:"1반",roster:[{id:"secret1",number:3,name:"가상"},{id:"secret2",number:7,name:"가상"},{id:"secret3",number:25,name:"한글"}]},"d".repeat(64),C);
 const calls=[];const a=create(identity,async(op,args)=>{calls.push({op,args});return {}},{rosterTools:R,readRoster:async()=>displayed});
 await a.open(a.board,{...cfg,rosterChoice:{displayed,selection:[25,3]}});
 const q=calls[0];assert.equal(q.op,"open-linked");
 assert.deepEqual(sorted(Object.keys(q.args)),sorted(goKeys("broker.go",'case "open-linked":')));
 assert.deepEqual(sorted(Object.keys(q.args.roster)),sorted(goKeys("roster.go","func decodeRoomRoster")));
 for(const p of q.args.roster.students)assert.deepEqual(sorted(Object.keys(p)),sorted(goKeys("roster.go","func decodeRoomRoster",1)));
 assert.ok(!JSON.stringify(calls).includes("secret"));
 // Same keys in the C# host validator.
 assert.deepEqual(csKeys("static bool LinkedRoster"),goKeys("broker.go",'case "open-linked":'));
 assert.deepEqual(csKeys("static bool LinkedRoster",1),goKeys("roster.go","func decodeRoomRoster"));
 assert.deepEqual(csKeys("static bool LinkedRoster",2),goKeys("roster.go","func decodeRoomRoster",1));
 assert.deepEqual(csKeys('case "confirm-result-review":return '),goKeys("broker.go",'case "confirm-result-review":'));
 // linkedArgs never forwards extra fields and refuses what Go refuses.
 const ok={classId:"c1",students:[{number:1,name:"가"},{number:2,name:"나"}]};
 assert.deepEqual(linkedArgs("puzzle-bubble",2,90000,ok,"c1",22),{game:"puzzle-bubble",seats:2,durationMs:90000,roster:ok});
 for(const bad of [{...ok,school:"x"},{classId:"c.1",students:ok.students},{classId:"c1",students:[{number:1,name:"가",studentId:"s"},{number:2,name:"나"}]},{classId:"c1",students:[{number:1,name:" 가"},{number:2,name:"나"}]},{classId:"c1",students:[{number:1,name:"가​"},{number:2,name:"나"}]},{classId:"c1",students:[{number:1,name:"가"},{number:1,name:"나"}]},{classId:"c1",students:[{number:151,name:"가"},{number:2,name:"나"}]},{classId:"c1",students:[{number:1,name:"a".repeat(65)},{number:2,name:"나"}]}])assert.throws(()=>linkedArgs("puzzle-bubble",2,90000,bad,"c1",22),undefined,JSON.stringify(bad));
 assert.throws(()=>linkedArgs("puzzle-bubble",2,90000,ok,"c2",22));
 assert.throws(()=>linkedArgs("puzzle-bubble",23,90000,{classId:"c1",students:Array.from({length:23},(_,i)=>({number:i+1,name:"S"+i}))},"c1",22));
});

test("review ID, seat cap and timeouts agree across page, C# host and Go broker sources",()=>{
 const review=fs.readFileSync(path.join(nb,"result_review.go"),"utf8"),broker=fs.readFileSync(path.join(nb,"broker.go"),"utf8"),client=fs.readFileSync(path.join(nb,"client.go"),"utf8");
 assert.ok(review.includes('len(id)==50&&strings.HasSuffix(id,"-1")&&hexN(id[:48],48)'),"Go validReviewResultID drift");
 assert.ok(pipe.includes('s.Length==50&&s.EndsWith("-1",StringComparison.Ordinal)&&Hex(s.Substring(0,48),48)'),"C# review ID validation");
 assert.ok(broker.includes("room.Seats>22"),"Go reviewable seat cap drift");
 assert.ok(client.includes('case "air-hockey":return seats>=2&&seats<=22&&seats%2==0&&duration==90000'),"Go hockey open limit drift");
 assert.ok(pipe.includes('case "open-linked":return LinkedRoster(a,"puzzle-bubble",22)||(dualTrial&&LinkedRoster(a,"air-hockey",22));'));
 assert.ok(B.ALLOWED.includes("confirm-result-review"));
 assert.equal(B.timeoutFor("confirm-result-review"),90000);assert.equal(B.timeoutFor("current"),45000);
 const dialog=Number(/ReviewDialogMs=(\d+)/.exec(pipe)[1]),reply=Number(/ChildReplyMs=(\d+)/.exec(pipe)[1]);
 assert.equal(dialog,30000);assert.ok(B.timeoutFor("confirm-result-review")>=dialog+reply,"page must outwait native dialog + one host reply");
 assert.match(pipe,/Task\.Delay\(ChildReplyMs\)/);
 // The page alone can never confirm: native approval gate precedes the single pipe frame.
 assert.match(pipe,/if\(op=="confirm-result-review"&&!ReviewApproved\(fence,\(\)=>Own\(source\)\)\)throw/);
 assert.match(pipe,/AcceptButton=no;f\.CancelButton=no/);
});

test("bootstrap forwards the review request on the private channel and waits 90 s",async t=>{
 t.mock.timers.enable({apis:["setTimeout"]});
 let handler;const frames=[];
 const web={addEventListener(n,f){handler=f},removeEventListener(){},postMessage(s){const q=JSON.parse(s);frames.push(q);if(q.op==="identity")queueMicrotask(()=>handler({data:{kind:"hoja-native-reply",id:q.id,ok:true,data:{boardId:"a",classId:"b",classLabel:"c"}}}));}};
 let transport;const x=B.connect(web,{create(identity,request){return {request}}},v=>transport=v);
 assert.equal(await x.initialize(),true);
 let settled=null;const args={roomId:roomA,resultId:roomA+"-1",p5Boot:boot};
 transport.request("confirm-result-review",args).then(v=>settled=["ok",v],e=>settled=["err",e.message]);
 assert.deepEqual(frames.at(-1),{kind:"hoja-native-request",id:2,op:"confirm-result-review",args});
 const flush=()=>new Promise(r=>setImmediate(r));
 t.mock.timers.tick(45001);await flush();assert.equal(settled,null,"review must outlive the 45 s default");
 t.mock.timers.tick(45000);await flush();assert.deepEqual(settled,["err","native response unconfirmed"]);
 let other=null;transport.request("current",{}).catch(e=>other=e.message);t.mock.timers.tick(45001);await flush();assert.equal(other,"native response unconfirmed");
 await assert.rejects(transport.request("pair-claim",{}));
 x.close();
});

function fakeDOM(){
 class E{constructor(tag,doc){this.tagName=tag;this.ownerDocument=doc;this.children=[];this.attributes={};this.textContent="";this.className="";this.classList={add:()=>{}};}append(...e){this.children.push(...e);}replaceChildren(){this.children=[];}setAttribute(k,v){this.attributes[k]=v;}closest(){return null;}querySelector(q){if(q==="[data-rw-open]")return walk(this).find(e=>Object.hasOwn(e.attributes,"data-rw-open"));return null;}}
 const doc={createElement(t){return new E(t,doc)},createTextNode(t){const e=new E("#text",doc);e.textContent=t;return e;},addEventListener(){},removeEventListener(){}};
 const walk=e=>[e,...e.children.flatMap(walk)];
 const el=new E("root",doc);
 return {el,read:()=>walk(el).map(x=>x.textContent).join(" "),button:name=>walk(el).find(x=>x.tagName==="button"&&x.textContent===name)};
}
const settle=async(cond,n=50)=>{for(let i=0;i<n&&!cond();i++)await new Promise(r=>setImmediate(r));};

test("stuck board: an older unreviewed room projected by P5 shows the review action, then unlocks next game",async()=>{
 const d=fakeDOM(),calls=[];
 let s=state(finalRoom(roomB,{reviewAvailable:true,resultReviewed:true}),5);
 const a=create(identity,async(op,args)=>{calls.push([op,args]);if(op==="current")return s;if(op==="confirm-result-review"){s=state(finalRoom(roomA,{reviewAvailable:true,resultReviewed:true}),7);return {reviewed:true,deletionAuthorized:false};}throw Error("unexpected "+op);},{readRoster:async()=>null});
 const ctrl=W.mount(d.el,{transport:a,board:a.board});
 try{
  await settle(()=>!!d.button("새 경기 설정"));assert.match(d.read(),/결과 확인 완료/);assert.ok(d.button("새 경기 설정"));
  // P5 now projects the oldest unreviewed room of this board (older room A) as current.
  s=state(finalRoom(roomA,{reviewAvailable:true}),6);await ctrl.refresh();
  assert.ok(d.button("결과 확인"),"review action for the older room");assert.equal(d.button("새 경기 설정"),undefined);assert.match(d.read(),/다음 경기를 개설할 수 있습니다/);
  assert.doesNotMatch(d.read(),/코인|지급|원장/,"review is not payment approval");
  assert.equal(d.button("결과 확인").disabled,false);
  await d.button("결과 확인").onclick();
  await settle(()=>!!d.button("새 경기 설정"));
  assert.deepEqual(calls.filter(c=>c[0]==="confirm-result-review"),[["confirm-result-review",{roomId:roomA,resultId:roomA+"-1",p5Boot:boot}]]);
  assert.match(d.read(),/결과 확인 완료/);assert.ok(d.button("새 경기 설정"));
 }finally{ctrl.dispose();}
});
