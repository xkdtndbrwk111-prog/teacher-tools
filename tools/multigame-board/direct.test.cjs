const {test}=require('node:test'),assert=require('node:assert/strict'),D=require('./board-direct.js'),B=require('./board-control.js');
const sid='a'.repeat(48);
test('native adapter sends only same-origin allowlisted commands; credential absent',async()=>{const calls=[];const t=D.create(async(path,opts)=>{calls.push({path,body:JSON.parse(opts.body),headers:opts.headers});assert.equal(opts.credentials,'same-origin');return {ok:true,json:async()=>path.endsWith('status')?{sessionId:sid,studentBase:'http://127.0.0.1:19481/',phase:'waiting',round:1,roster:[],connected:0}:path.endsWith('invitations')?{sessionId:sid,classes:[{classId:'A',classLabel:'시험',entryToken:'b'.repeat(48)}]}:{}};});await B.status(t,sid);assert.equal((await B.invitations(t,sid))[0].url,'http://127.0.0.1:19481/#entry='+'b'.repeat(48));await t.setup({sessionId:sid});await t.start(sid,3000);await t.release(sid,'c'.repeat(48));await t.results();assert.deepEqual(calls.map(c=>c.path),['/api/multigame/status','/api/multigame/invitations','/api/multigame/setup','/api/multigame/start','/api/multigame/release','/api/multigame/results']);assert.ok(calls.every(c=>!('Authorization'in c.headers)));assert.deepEqual(calls[3].body,{sessionId:sid,delayMs:3000});});
test('unavailable native route or non-loopback endpoint refused',async()=>{await assert.rejects(D.create(async()=>({ok:false,json:async()=>({error:'disabled'})})).status(),/disabled/);await assert.rejects(D.create(async()=>({ok:true,json:async()=>({studentBase:'http://10.0.0.1:1234/'})})).status(),/주소/);});

test('field LAN student links require explicit native confirmation and strict private literal',async()=>{
 const make=(studentBase,fieldLan=true)=>D.create(async path=>({ok:true,json:async()=>path.endsWith('status')?{sessionId:sid,phase:'waiting',round:1,roster:[],connected:0,studentBase,fieldLan}:{sessionId:sid,classes:[{classId:'A',classLabel:'시험',entryToken:'b'.repeat(48)}]}}));
 const t=make('http://192.168.1.23:28862/');await B.status(t,sid);assert.equal((await B.invitations(t,sid))[0].url,'http://192.168.1.23:28862/#entry='+'b'.repeat(48));
 for(const v of ['http://8.8.8.8:28862/','http://127.0.0.1:28862/','http://192.168.1.23:80/','http://192.168.1.23:65536/','http://192.168.1.023:28862/','http://192.168.1.23:28862/?x','http://192.168.1.23:28862/\n','http://192.168.1.23:28862/other'])await assert.rejects(make(v).status(),/주소/);
 await assert.rejects(make('http://192.168.1.23:28862/',false).status(),/주소/);
});

test('board receives exactly its bound class invitation; no unbound multi-class fallback',async()=>{
 const classes=[{classId:'A',classLabel:'1반',entryToken:'a'.repeat(48)},{classId:'B',classLabel:'2반',entryToken:'b'.repeat(48)},{classId:'C',classLabel:'3반',entryToken:'c'.repeat(48)}];
 const t={studentBase:'http://192.168.1.2:28862/',invitations:async()=>({sessionId:sid,classes})};
 for(const c of classes){const r=await B.invitations(t,sid,c.classId);assert.equal(r.length,1);assert.equal(r[0].classLabel,c.classLabel);assert.equal(new URL(r[0].url).hash,'#entry='+c.entryToken);}
 await assert.rejects(B.invitations(t,sid),/우리 반/);await assert.rejects(B.invitations(t,sid,'D'),/우리 반/);
 await assert.rejects(B.invitations({...t,invitations:async()=>({sessionId:sid,classes:[classes[0],classes[0]]})},sid,'A'),/입장 링크/);
});

test('bounded read-only 503 retry; never resend mutations or auth errors',async()=>{let calls=0;const t=D.create(async()=>{calls++;return calls===1?{ok:false,status:503,json:async()=>({error:'busy'})}:{ok:true,status:200,json:async()=>({studentBase:'http://127.0.0.1:19481/',sessionId:sid})};});assert.equal((await t.status()).sessionId,sid);assert.equal(calls,2);
 for(const action of ['setup','start','release']){calls=0;const x=D.create(async()=>{calls++;return {ok:false,status:503,json:async()=>({error:'busy'})};});await assert.rejects(x[action](sid,3000),/busy/);assert.equal(calls,1);}
 calls=0;const denied=D.create(async()=>{calls++;return {ok:false,status:403,json:async()=>({error:'forbidden'})};});await assert.rejects(denied.status(),/forbidden/);assert.equal(calls,1);
 calls=0;const down=D.create(async()=>{calls++;return {ok:false,status:503,json:async()=>({error:'unavailable'})};});await assert.rejects(down.results(),/unavailable/);assert.equal(calls,4);
 calls=0;const lost=D.create(async()=>{calls++;throw Error('network lost');});await assert.rejects(lost.status(),/network lost/);assert.equal(calls,1);
});
