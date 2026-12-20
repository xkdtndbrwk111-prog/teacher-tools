const {test}=require("node:test"),assert=require("node:assert/strict");
const {connect,bootstrap}=require("./native-webview-bootstrap.js");
function fixture(responses,usbOnly=true,dual=false,registered=true){
 let listener,created=0,ready=0,closed=0,seq=[],states=[],timer=null;
 const web={addEventListener(n,f){listener=f;},removeEventListener(){listener=null;},postMessage(raw){
  const q=JSON.parse(raw);seq.push(q.op);const reply=responses.shift();
  queueMicrotask(()=>listener?.({data:{kind:"hoja-native-reply",id:q.id,ok:reply!==false,data:reply}}));
 }};
 const link=connect(web,{create(id){assert.equal(id.boardId,"synthetic");created++;return {}; }},()=>ready++,usbOnly||dual);
 const realClose=link.close;link.close=()=>{closed++;realClose();};
 const b=bootstrap(link,usbOnly,{dual,registered:()=>registered,state:s=>states.push(s),schedule(f,ms){assert.equal(ms,1000);assert.equal(timer,null);timer=f;return f;},cancel(){timer=null;}});
 return {b,seq,states,counts:()=>[created,ready,closed],hasTimer:()=>timer!==null,async fire(){assert.ok(timer);const f=timer;timer=null;f();await new Promise(setImmediate);}};
}
test("USB waits then mounts exactly once",async()=>{
 const f=fixture([{usbWaiting:true},{usbWaiting:true},{boardId:"synthetic"}]);
 await f.b.init();assert.deepEqual(f.states,["waiting"]);await f.fire();await f.fire();
 assert.deepEqual(f.states,["waiting","waiting","ready"]);assert.deepEqual(f.seq,["identity","identity","identity"]);
 await f.b.init();assert.deepEqual(f.counts(),[1,1,0]);assert.equal(f.hasTimer(),false);f.b.close();
});
test("generic error stops, not retried",async()=>{
 const f=fixture([false]);await f.b.init();await f.b.init();assert.deepEqual(f.states,["hold"]);assert.equal(f.hasTimer(),false);assert.equal(f.seq.length,1);f.b.close();
});
test("unpaired or malformed waiting is not retryable",async()=>{
 for(const r of [{paired:false},{usbWaiting:true,unexpected:true}]){
  const f=fixture([r]);await f.b.init();assert.deepEqual(f.states,["hold"]);assert.equal(f.hasTimer(),false);f.b.close();
 }
});
test("close cancels pending retry",async()=>{
 const f=fixture([{usbWaiting:true}]);await f.b.init();assert.ok(f.hasTimer());f.b.close();assert.equal(f.hasTimer(),false);await f.b.init();assert.equal(f.seq.length,1);
});
test("non USB path does not schedule retries",async()=>{
 const f=fixture([{usbWaiting:true},{boardId:"synthetic"}],false);await f.b.init();assert.equal(f.hasTimer(),false);await f.b.init();assert.deepEqual(f.counts(),[1,1,0]);f.b.close();
});
// Field 2026-12-20 (B2): the registered dual board started before USB keeps
// asking identity until the broker activates it; no teacher action.
test("dual trial waits for USB then mounts once",async()=>{
 const f=fixture([{usbWaiting:true},{usbWaiting:true},{boardId:"synthetic"}],false,true);
 await f.b.init();assert.deepEqual(f.states,["waiting"]);await f.fire();await f.fire();
 assert.deepEqual(f.states,["waiting","waiting","ready"]);assert.deepEqual(f.seq,["identity","identity","identity"]);
 await f.b.init();assert.deepEqual(f.counts(),[1,1,0]);assert.equal(f.hasTimer(),false);f.b.close();
 console.log("HOJA_RESULT DUAL-USB-WAIT-RETRY PASS waiting_identity_retried_until_activation");
});
test("dual trial unregistered: no notice, registration re-inits",async()=>{
 const f=fixture([{paired:false},{boardId:"synthetic"}],false,true);
 await f.b.init();assert.deepEqual(f.states,["ready"]);assert.equal(f.hasTimer(),false);
 await f.b.init();assert.deepEqual(f.counts(),[1,1,0]);f.b.close();
 console.log("HOJA_RESULT DUAL-UNREGISTERED-QUIET PASS no_hold_notice_reinit_after_registration");
});
test("dual trial broker hold shows hold once",async()=>{
 const f=fixture([false],false,true);await f.b.init();await f.b.init();assert.deepEqual(f.states,["hold"]);assert.equal(f.seq.length,1);f.b.close();
});
// Field 2026-12-20 (U1/U2): unregistered dual board, broker without a profile
// (identity fails): no restart notice; the registration event starts the
// transport so the 멀티게임 panel gets it.
test("dual unregistered broker error: no hold, registration mounts",async()=>{
 const f=fixture([false,{boardId:"synthetic"}],false,true,false);
 await f.b.init();assert.deepEqual(f.states,["ready"]);assert.equal(f.hasTimer(),false);
 f.b.reset();await f.b.init();assert.deepEqual(f.counts(),[1,1,0]);assert.deepEqual(f.states,["ready","ready"]);
 f.b.reset();await f.b.init();assert.equal(f.seq.length,2,"mounted transport is never re-created");f.b.close();
 console.log("HOJA_RESULT DUAL-UNREGISTERED-NO-RESTART PASS broker_error_before_registration_no_notice_registration_mounts_once");
});
test("dual registered broker error: hold until registration reset",async()=>{
 const f=fixture([false,{boardId:"synthetic"}],false,true,true);
 await f.b.init();await f.b.init();assert.deepEqual(f.states,["hold"]);assert.equal(f.seq.length,1);
 f.b.reset();await f.b.init();assert.deepEqual(f.counts(),[1,1,0]);assert.deepEqual(f.states,["hold","ready"]);f.b.close();
});
