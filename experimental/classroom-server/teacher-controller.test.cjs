const assert=require("node:assert/strict");
const {test}=require("node:test");
const {createTeacherController}=require("./teacher-controller.js");
const ready=(transport)=>{const c=createTeacherController(transport);c.status({connected:true,phase:"idle"});return c};
const open={contentId:"hoja15",durationSec:900,cartridgeIds:["test-a"]};
test("student telemetry excluded from state and never causes outbound calls",()=>{
  let calls=0;const c=ready({request:async()=>{calls++}});
  for(const type of ["join","leave","rejoin","move","score","answer"]){
    c.status({type,studentCount:30,players:[1],score:10,position:2,downloadProgress:99});
  }
  assert.equal(calls,0);
  for(const k of ["studentCount","players","score","position","downloadProgress"])assert.ok(!(k in c.snapshot()));
});
test("open payload is allowlisted; installed status is server supplied",async()=>{
  const calls=[];const c=ready({request:async p=>{calls.push(p);return {ok:true,status:{phase:"lobby",roundId:"round-1",players:[1]}}}});
  await c.command("open",{...open,players:[1],studentCount:30});
  assert.deepEqual(calls,[{action:"open",...open}]);
  assert.equal(c.snapshot().phase,"lobby");
  assert.ok(!("players" in c.snapshot()));
});
test("start and pause are bound to the current round",async()=>{
  const calls=[];const c=ready({request:async p=>{calls.push(p);return {ok:true,status:{phase:p.action==="start"?"running":"paused"}}}});
  c.status({phase:"lobby",roundId:"round-1"});await c.command("start");await c.command("pause");
  assert.deepEqual(calls,[{action:"start",roundId:"round-1"},{action:"pause",roundId:"round-1"}]);
  await assert.rejects(c.command("delete",{contentId:"hoja15"}),/INVALID_PHASE/);
});
test("duplicate click and stale reply after disconnect",async()=>{
  let resolve;const c=ready({request:()=>new Promise(r=>resolve=r)});
  const p=c.command("open",open);await assert.rejects(c.command("open",open),/COMMAND_PENDING/);
  c.disconnect();resolve({ok:true,status:{connected:true,phase:"lobby",roundId:"stale"}});
  await assert.rejects(p,/STALE_CONNECTION/);assert.equal(c.snapshot().connected,false);
  await assert.rejects(c.command("start"),/DISCONNECTED/);
});
