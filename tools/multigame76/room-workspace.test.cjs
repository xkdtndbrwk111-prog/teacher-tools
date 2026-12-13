'use strict';
const assert=require("node:assert/strict");
const W=require("./room-workspace.js");
(async()=>{
const c={scope:"private",mode:"individual",game:"puzzle-bubble",format:"normal",rounds:1,durationSec:90,expected:null};
for(const bad of [{...c,scope:"public"},{...c,mode:"class"},{...c,mode:"team",format:"battle-royale"},{...c,rounds:3},{...c,expected:1}])assert.throws(()=>W.validate(bad));
assert.deepEqual(W.teamCounts(21),[11,10,1]);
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
