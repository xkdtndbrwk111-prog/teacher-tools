'use strict';
const assert=require("node:assert/strict");
const W=require("./room-workspace.js");
(async()=>{
const c={scope:"private",mode:"individual",game:"puzzle-bubble",format:"normal",rounds:1,durationSec:90,expected:null};
for(const bad of [{...c,scope:"public"},{...c,mode:"class"},{...c,mode:"team",format:"battle-royale"},{...c,rounds:3},{...c,expected:1}])assert.throws(()=>W.validate(bad));
assert.deepEqual(W.teamCounts(21),[11,10,1]);
const h=x=>W.openHint({hasApi:true,connected:true,controlReady:true,selectionReady:true,supported:false,needsExpected:false,...x});
assert.equal(h({supported:true}),"");assert.match(h({needsExpected:true}),/예상 인원/);assert.match(h({connected:false,needsExpected:true}),/메인 서버 연결/);assert.match(h({hasApi:false}),/운영 서버/);assert.match(h({}),/엔진 연결 준비/);assert.doesNotMatch(h({needsExpected:true}),/엔진/);
// Expected participants come from the class roster selection; the typed-count hint is only the no-roster fallback.
assert.match(h({rosterLoading:true,needsExpected:true,selectionReady:false}),/학급 명부에서 참가 인원/);assert.match(h({needsExpected:true,selectionReady:false}),/예상 인원/);assert.match(h({rosterLoading:true,connected:false}),/메인 서버 연결/);
const live={id:"room-x",round:1,phase:"playing",revision:8};
assert.equal(W.acceptSnapshot(live,{id:"room-x",round:1,phase:"waiting",revision:9}),live,"same-round phase regression must be ignored");
assert.equal(W.acceptSnapshot(live,{id:"room-x",round:1,phase:"playing",revision:7}),live,"older revision must be ignored");
assert.equal(W.acceptSnapshot(live,{id:"room-x",round:2,phase:"waiting",revision:9}).round,2,"new round may reset phase");
assert.equal(W.acceptSnapshot(live,null),null,"authoritative absence clears the room");
assert.equal(W.actionAvailable({canClose:true},"close"),true);
assert.equal(W.actionAvailable({canEnd:false},"end"),false);
assert.equal(W.actionAvailable({},"rematch"),false);
for(let n=2;n<=149;n++){const [a,b,bot]=W.teamCounts(n);assert.equal(a,b+bot);assert.equal(a+b,n);}
const t=W.demoTransport(),[a,b]=t.boards;
assert.equal(t.supports({...c,format:"tournament"}),false);
let r=await t.open(a,c);assert.equal((await t.list(b)).length,0);await assert.rejects(t.join(b,r.id));await assert.rejects(t.invitation(b,r.id));await t.close(a,r.id);
r=await t.open(a,{...c,scope:"public",mode:"class"});let list=await t.list(b);assert.equal(list.length,1);assert.equal("classes" in list[0],false);assert.equal("players" in list[0],false);
r=await t.join(b,r.id);r=await t.join(b,r.id);assert.equal(r.classes.length,2);
const qa=await t.invitation(a,r.id),qb=await t.invitation(b,r.id);assert.equal(W.ownInvitation(r,a,qa),true);assert.equal(W.ownInvitation(r,a,qb),false);
await t.fill(a,r.id,8);await t.fill(b,r.id,8);await t.ready(a,r.id);r=await t.ready(b,r.id);assert.equal(W.canStart(r,a),true);assert.equal(W.canStart(r,b),false);assert.notEqual(r.classes[0].players[0].id,r.classes[1].players[0].id);assert.equal(r.classes[0].players[0].number,r.classes[1].players[0].number);
await assert.rejects(t.start(b,r.id));r=await t.start(a,r.id);assert.equal(r.phase,"playing");assert.equal((await t.list(b)).length,0);await assert.rejects(t.join(b,r.id));await assert.rejects(t.fill(b,r.id,9));
await t.step(a,r.id);r=await t.end(a,r.id);assert.equal(r.phase,"results");r=await t.rematch(a,r.id);assert.equal(r.phase,"waiting");assert.equal(r.round,2);await t.close(a,r.id);
r=await t.open(a,{...c,mode:"team"});await t.fill(a,r.id,21);await t.ready(a,r.id);r=await t.start(a,r.id);const p=r.classes[0].players;assert.equal(p.filter(x=>x.teamId==="blue").length,11);assert.equal(p.filter(x=>x.teamId==="red").length,11);assert.equal(p.filter(x=>x.bot).length,1);await t.end(a,r.id);r=await t.rematch(a,r.id);assert.equal(r.classes[0].players.length,21);assert.equal(r.classes[0].players.some(x=>x.bot),false);await t.close(a,r.id);
r=await t.open(a,c);await t.fill(a,r.id,8);await t.ready(a,r.id);await t.start(a,r.id);await t.step(a,r.id);r=await t.end(a,r.id);assert.equal(r.ranks.length,8);assert.equal(r.ranks[0].rank,1);assert.equal(r.ranks.every((x,i)=>!i||x.score<=r.ranks[i-1].score),true);
console.log("ROOM_WORKSPACE_PASS: config, privacy, authority, QR scope, lifecycle, team balance 2–149, rematch and result ranks");
})().catch(e=>{console.error(e);process.exitCode=1;});

const test=require("node:test");
const BOOT_A="a".repeat(48),BOOT_B="b".repeat(48);
const board={id:"board-1",classId:"class-1",label:"시험 학급"};
const sampleRoom=(phase="playing",revision=11)=>({id:"room-1",revision,round:1,phase,hostBoardId:board.id,hostLabel:board.label,scope:"private",game:"puzzle-bubble",mode:"individual",format:"normal",rounds:1,durationSec:90,expected:2,remainingSec:40,canStart:phase==="waiting",canClose:false,canEnd:false,canRematch:false,classes:[{id:board.classId,label:board.label,ready:true,players:[{id:"seat-1",number:1,name:"시험학생",status:phase==="waiting"?"waiting":"alive",score:42,connected:true},{id:"seat-2",number:2,status:"out",score:8,connected:true}]}]});
const state=(boot,rev,room=sampleRoom("playing",rev),controlReady=true)=>({kind:"room-workspace-state",p5Boot:boot,revision:rev,room,rooms:[],controlReady});
test("boot fence accepts authenticated full restart baseline and rejects old boot, rollback, conflicting phase",()=>{
 const f=W.createStateFence(),a=state(BOOT_A,11),b=state(BOOT_B,6);
 assert.equal(f.accept(a),a);
 assert.throws(()=>f.accept(state(BOOT_A,10)));
 assert.throws(()=>f.accept(state(BOOT_A,11,sampleRoom("waiting",11))));
 assert.equal(f.accept(b),b);
 assert.throws(()=>f.accept(state(BOOT_A,99)));
 assert.throws(()=>f.accept(state(BOOT_B,7,sampleRoom("waiting",7))));
 assert.throws(()=>f.accept({...b,controlReady:undefined}));
 assert.throws(()=>f.accept({...b,room:{id:"bad"}}));
 assert.equal(f.current,b);
 const absent=state(BOOT_B,8,null);assert.equal(f.accept(absent),absent);
 assert.throws(()=>f.accept(state(BOOT_B,7)));
});
test("bounded read deadline rejects and clears timers",async()=>{assert.equal(await W.withDeadline(Promise.resolve(7),100),7);await assert.rejects(W.withDeadline(new Promise(()=>{}),10),/시간 초과/);});
function fakeDOM(){
 class E{constructor(tag,doc){this.tagName=tag;this.ownerDocument=doc;this.children=[];this.attributes={};this.textContent="";this.className="";this.classList={add:()=>{}};}append(...e){this.children.push(...e);}replaceChildren(){this.children=[];}setAttribute(k,v){this.attributes[k]=v;}closest(){return null;}querySelector(q){if(q==="[data-rw-open]")return walk(this).find(e=>Object.hasOwn(e.attributes,"data-rw-open"));return null;}}
 const doc={createElement(t){return new E(t,doc)},createTextNode(t){const e=new E("#text",doc);e.textContent=t;return e;},addEventListener(){},removeEventListener(){}};
 const walk=e=>[e,...e.children.flatMap(walk)];
 const el=new E("root",doc);
 return {el,read:()=>walk(el).map(x=>x.textContent).join(" "),button:name=>walk(el).find(x=>x.tagName==="button"&&x.textContent===name),checkboxes:()=>walk(el).filter(x=>x.tagName==="input"&&x.type==="checkbox")};
}
const tick=()=>new Promise(resolve=>setImmediate(resolve));
test("mounted board restores same room on P5 restart; old boot hides stale scores and QR",async()=>{
 const d=fakeDOM();let next=state(BOOT_A,11);let reads=0;
 const api={async current(){reads++;return next},supports:()=>true,async invitation(){return {roomId:"room-1",classId:board.classId,p5Boot:BOOT_A,url:"http://192.168.1.20:8000/#entry=test"}}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();assert.match(d.read(),/경기 전광판/);assert.match(d.read(),/42점/);
 next=state(BOOT_B,6);await ctrl.refresh();assert.match(d.read(),/42점/);
 next=state(BOOT_A,100);await ctrl.refresh();assert.doesNotMatch(d.read(),/42점/);assert.equal(d.button("접속 QR"),undefined);
 next=state(BOOT_B,7);await ctrl.refresh();assert.match(d.read(),/42점/);
 next=state(BOOT_B,8,{...sampleRoom("results",8),resultPending:true,winner:{label:"시험학생"}});await ctrl.refresh();assert.doesNotMatch(d.read(),/시험학생 승리|42점/);assert.match(d.read(),/최종 결과 확인 중/);
 next=state(BOOT_B,9,{...sampleRoom("results",9),resultPending:false,resultId:"test-final",winner:{label:"시험학생"}});await ctrl.refresh();assert.match(d.read(),/시험학생 승리/);assert.match(d.read(),/42점/);assert.ok(reads>=6);
 }finally{ctrl.dispose();}
});
test("mounted board never adopts mutation response; uncertain command locks until verified current",async()=>{
 const d=fakeDOM();let next=state(BOOT_A,1,sampleRoom("waiting",1)),starts=0;
 const api={async current(){return next},supports:()=>true,async start(){starts++;next=state(BOOT_A,2,sampleRoom("waiting",2),false);throw Error("uncertain");}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();const start=d.button("경기 시작");assert.ok(start&&!start.disabled);await start.onclick();await tick();assert.equal(starts,1);assert.equal(d.button("경기 시작"),undefined);assert.match(d.read(),/이전 명령 처리 상태/);
 next=state(BOOT_A,3,sampleRoom("playing",3));await ctrl.refresh();assert.match(d.read(),/경기 전광판/);assert.equal(starts,1);
 }finally{ctrl.dispose();}
});
test("mounted setup stays responsive, rechecks runtime capability and restores current room",async()=>{
 const d=fakeDOM();let next=state(BOOT_A,1,null),supported=true,opens=0;
 const api={async current(){return next},supports:()=>supported,async open(){opens++;next=state(BOOT_A,3,sampleRoom("waiting",3));return {id:"wrong",phase:"playing"};}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();d.button("방 만들기").onclick();assert.equal(d.button("경기 개설").disabled,false);
 supported=false;await ctrl.refresh();assert.equal(d.button("경기 개설").disabled,true);
 supported=true;next=state(BOOT_A,2,null);await ctrl.refresh();assert.equal(d.button("경기 개설").disabled,false);
 d.button("경기 개설").onclick();await tick();await tick();assert.equal(opens,1);assert.match(d.read(),/입장 대기실/);assert.doesNotMatch(d.read(),/경기 전광판/);
 }finally{ctrl.dispose();}
});
test("actual setup requires selected students and passes their snapshot to adapter",async()=>{
 const R=require('./shared-roster.js'),old=globalThis.HojaSharedRoster;globalThis.HojaSharedRoster=R;
 const d=fakeDOM(),roster={classId:board.classId,revision:'a'.repeat(64),students:Array.from({length:25},(_,i)=>({number:i+1,name:'가상'+(i+1),studentId:'private'+i}))};let config;
 const api={async current(){return state(BOOT_A,1,null)},supports:c=>Number.isInteger(c.expected)&&c.expected>=2&&c.expected<=20,async participants(){return roster},async open(b,c){config=c}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();d.button("방 만들기").onclick();await tick();assert.match(d.read(),/참가 학생 선택/);assert.equal(d.button("경기 개설").disabled,true);
 let boxes=d.checkboxes();boxes[2].checked=true;boxes[2].onchange();boxes=d.checkboxes();boxes[24].checked=true;boxes[24].onchange();assert.equal(d.button("경기 개설").disabled,false);
 d.button("경기 개설").onclick();await tick();assert.equal(config.expected,2);assert.deepEqual(config.rosterChoice.selection,[3,25]);
 }finally{ctrl.dispose();globalThis.HojaSharedRoster=old;}
});


test("closing and reopening the workspace hides old scores, actions and QR until a fresh read",async()=>{
 const d=fakeDOM();let next=state(BOOT_A,11),resolveRead;
 const api={async current(){return typeof next==="function"?next():next},supports:()=>true,async invitation(){return {roomId:"room-1",classId:board.classId,p5Boot:BOOT_A,url:"http://192.168.1.20:8000/#entry=test"}}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();assert.match(d.read(),/42점/);await d.button("접속 QR").onclick();assert.match(d.read(),/30초 후 자동 닫힘/);
 next=()=>new Promise(resolve=>{resolveRead=resolve});ctrl.setVisible(false);ctrl.setVisible(true);assert.doesNotMatch(d.read(),/42점|30초 후 자동 닫힘/);assert.equal(d.button("접속 QR"),undefined);
 resolveRead(state(BOOT_B,6));await tick();assert.match(d.read(),/42점/);assert.ok(d.button("접속 QR"));assert.doesNotMatch(d.read(),/30초 후 자동 닫힘/);
 }finally{ctrl.dispose();}
});
test("late invitation from a closed workspace cannot reopen the QR modal",async()=>{
 const d=fakeDOM();let resolveQR,reads=0;
 const api={async current(){reads++;return state(BOOT_A,11)},supports:()=>true,invitation(){return new Promise(resolve=>{resolveQR=resolve})}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();const pending=d.button("접속 QR").onclick();ctrl.setVisible(false);ctrl.setVisible(true);resolveQR({roomId:"room-1",classId:board.classId,p5Boot:BOOT_A,url:"http://192.168.1.20:8000/#entry=test"});await pending;await tick();assert.doesNotMatch(d.read(),/30초 후 자동 닫힘/);assert.match(d.read(),/42점/);assert.ok(reads>=2);
 }finally{ctrl.dispose();}
});
test("read started before reopening cannot establish the new visible baseline",async()=>{
 const d=fakeDOM();let pendingRead,reads=0;
 const api={current(){reads++;if(reads===1)return Promise.resolve(state(BOOT_A,11));if(reads===2)return new Promise(resolve=>{pendingRead=resolve});return Promise.resolve(state(BOOT_B,6,sampleRoom("playing",6)))},supports:()=>true};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();const old=ctrl.refresh();ctrl.setVisible(false);ctrl.setVisible(true);assert.doesNotMatch(d.read(),/42점/);pendingRead(state(BOOT_A,99));await old;await tick();assert.equal(reads,3);assert.match(d.read(),/42점/);
 }finally{ctrl.dispose();}
});
test("room cancel: 방 닫기 asks first, sends once, then home; stale room shows only 방 닫기",async()=>{
 const d=fakeDOM(),oldConfirm=globalThis.confirm;let answer=false,asked=[],closes=0;globalThis.confirm=m=>{asked.push(m);return answer;};
 let next=state(BOOT_A,1,{...sampleRoom("waiting",1),nativePhase:"waiting",canClose:true});
 const api={async current(){return next},supports:()=>true,async close(b,id){closes++;assert.equal(id,"room-1");next=state(BOOT_A,3,null);}};
 const ctrl=W.mount(d.el,{transport:api,board});
 try{await tick();const btn=d.button("방 닫기");assert.ok(btn);
  await btn.onclick();await tick();assert.equal(closes,0,"declined confirm sends nothing");assert.deepEqual(asked,[W.CLOSE_CONFIRM_TEXT]);
  answer=true;await d.button("방 닫기").onclick();await tick();await tick();assert.equal(closes,1);assert.equal(d.button("방 닫기"),undefined);assert.doesNotMatch(d.read(),/입장 대기실/);
  next=state(BOOT_A,4,{...sampleRoom("waiting",4),nativePhase:"unavailable",stale:true,canClose:true,canStart:false});await ctrl.refresh();
  assert.match(d.read(),/시작하지 않은 경기가 남아 있습니다/);assert.ok(d.button("방 닫기"));assert.equal(d.button("경기 시작"),undefined);assert.equal(d.button("우리 반 접속 QR"),undefined);assert.doesNotMatch(d.read(),/상세 경기 정보 확인 중/);
  next=state(BOOT_A,5,{...sampleRoom("waiting",5),nativePhase:"reserved",canClose:true});await ctrl.refresh();assert.ok(d.button("입장 대기실 준비"));assert.ok(d.button("방 닫기"));
  next=state(BOOT_A,6,{...sampleRoom("playing",6),canClose:false});await ctrl.refresh();assert.equal(d.button("방 닫기"),undefined);
  console.log("HOJA_RESULT ROOM-CANCEL-WORKSPACE PASS confirm_first_declined_sends_nothing_one_cancel_then_home_stale_room_only_close_reserved_close_started_none");
 }finally{ctrl.dispose();globalThis.confirm=oldConfirm;}
});
