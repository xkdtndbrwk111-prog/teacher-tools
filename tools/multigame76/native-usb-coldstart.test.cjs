const {test}=require("node:test"),assert=require("node:assert/strict");
const {connect,bootstrap}=require("./native-webview-bootstrap.js");
function fixture(responses,usbOnly=true){
 let listener,created=0,ready=0,closed=0,seq=[],states=[],timer=null;
 const web={addEventListener(n,f){listener=f;},removeEventListener(){listener=null;},postMessage(raw){
  const q=JSON.parse(raw);seq.push(q.op);const reply=responses.shift();
  queueMicrotask(()=>listener?.({data:{kind:"hoja-native-reply",id:q.id,ok:reply!==false,data:reply}}));
 }};
 const link=connect(web,{create(id){assert.equal(id.boardId,"synthetic");created++;return {}; }},()=>ready++,usbOnly);
 const realClose=link.close;link.close=()=>{closed++;realClose();};
 const b=bootstrap(link,usbOnly,{state:s=>states.push(s),schedule(f,ms){assert.equal(ms,1000);assert.equal(timer,null);timer=f;return f;},cancel(){timer=null;}});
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
