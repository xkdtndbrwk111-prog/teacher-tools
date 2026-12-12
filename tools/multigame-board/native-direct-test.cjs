// Real compiled Windows native server, isolated data root, synthetic authenticated upstream.
const assert=require('node:assert/strict'),{spawn}=require('node:child_process'),{createServer}=require('node:http'),{mkdtemp,mkdir,writeFile,copyFile,rm}=require('node:fs/promises'),{join}=require('node:path'),{tmpdir}=require('node:os'),{randomBytes}=require('node:crypto'),D=require('./board-direct.js');
const wait=ms=>new Promise(r=>setTimeout(r,ms)),sid='a'.repeat(48),token=randomBytes(24).toString('hex'),calls=[];
(async()=>{const temp=await mkdtemp(join(tmpdir(),'hoja-direct-')),lab=join(temp,'hoja-webview-lab-'+randomBytes(16).toString('hex')),local=join(lab,'local'),root=join(local,'TeacherToolsLocal');let proc,server;
try{
 await mkdir(root,{recursive:true});await writeFile(join(root,'release.json'),JSON.stringify({release:'2026-12-12-V1.66.74-STABLE-PILOT'}));await writeFile(join(lab,'coin-write-fixture.flag'),'fixture');await writeFile(join(lab,'multigame-direct-test.flag'),'fixture');await copyFile(process.env.HOJA_PREVIEW,join(root,'dashboard.html'));
 let mode='normal',claimedBase=null;
 server=createServer(async(req,res)=>{let text='';for await(const c of req)text+=c;calls.push({path:req.url,auth:req.headers.authorization,body:text});if(req.headers.authorization!=='Bearer '+token){res.writeHead(403,{'Content-Type':'application/json'});res.end('{"error":"forbidden"}');return;}if(mode==='redirect'){res.writeHead(302,{Location:'http://127.0.0.1:17451/api/coins'});res.end();return;}if(mode==='oversize'){res.writeHead(200,{'Content-Length':2097153});res.end();return;}const data=req.url.endsWith('teacher-status')?{sessionId:sid,phase:'waiting',round:1,roster:[],connected:0,...(claimedBase?{studentBase:claimedBase}:{})}:req.url.endsWith('results')?{results:[]}:{ok:true};res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(data));});
 await new Promise(r=>server.listen(0,'127.0.0.1',r));const port=server.address().port,base='http://127.0.0.1:17451';
 const env={...process.env,HOJA_LAB_ROOT:lab,LOCALAPPDATA:local,HOJA_TEST_GAME_PORT:String(port),HOJA_TEST_GAME_TOKEN:token};
 async function launch(){proc=spawn(process.env.HOJA_NATIVE_EXE,['--lab-coin-server'],{env,stdio:['ignore','ignore','inherit'],windowsHide:true});for(let i=0;i<80;i++){if(proc.exitCode!==null)throw Error('native exited '+proc.exitCode);try{if((await fetch(base+'/health')).ok)return;}catch{}await wait(250);}throw Error('native startup timeout');}
 const request=(path,opts={})=>fetch(base+path,{...opts,headers:{...opts.headers,Origin:base,'Sec-Fetch-Site':'same-origin'}});
 await launch();assert.ok((await request('/')).ok);const t=D.create(request);const status=await t.status();assert.equal(status.sessionId,sid);assert.equal(status.studentBase,'http://127.0.0.1:'+port+'/');assert.ok(!JSON.stringify(status).includes(token));await t.setup({sessionId:sid});await t.invitations();await t.start(sid,3000);await t.release(sid,'c'.repeat(48));await t.results();assert.deepEqual(calls.map(c=>c.path),['/api/admin/teacher-status','/api/admin/setup','/api/admin/invitations','/api/admin/prepare','/api/admin/release','/api/admin/results']);assert.ok(calls.every(c=>c.auth==='Bearer '+token));
 const before=calls.length;const post=(path,headers={},body='{}')=>fetch(base+path,{method:'POST',headers:{'Content-Type':'application/json',Origin:base,'Sec-Fetch-Site':'same-origin',...headers},body});assert.equal((await post('/api/multigame/status',{Origin:'https://evil.invalid','Sec-Fetch-Site':'cross-site'})).status,403);assert.equal((await post('/api/multigame/metrics')).status,404);assert.equal((await post('/api/multigame/status',{},'x'.repeat(4097))).status,400);assert.equal(calls.length,before);
 mode='redirect';await assert.rejects(t.status(),/unexpected/);mode='oversize';await assert.rejects(t.status(),/large/);mode='normal';
 // Kill the board-side native process only; the upstream listener must remain reachable.
 proc.kill();await new Promise(r=>proc.once('exit',r));proc=null;
 assert.equal((await fetch('http://127.0.0.1:'+port+'/api/admin/teacher-status',{method:'POST',headers:{Authorization:'Bearer '+token},body:'{}'})).status,200);
 await launch();assert.equal((await D.create(request).status()).sessionId,sid);assert.ok((await request('/api/coins')).ok);
 // Explicit field endpoint: native relay remains loopback and only publishes a matching private address.
 proc.kill();await new Promise(r=>proc.once('exit',r));proc=null;
 env.HOJA_TEST_STUDENT_BASE='http://192.168.1.23:28862/';claimedBase=env.HOJA_TEST_STUDENT_BASE;
 await launch();const lan=await D.create(request).status();assert.equal(lan.studentBase,claimedBase);assert.equal(lan.fieldLan,true);
 claimedBase='http://192.168.1.24:28862/';await assert.rejects(D.create(request).status(),/endpoint mismatch/);
 claimedBase='http://8.8.8.8:28862/';await assert.rejects(D.create(request).status(),/endpoint mismatch/);
 console.log('NATIVE_FIELD_LAN_PASS explicit configured student base, mismatch rejected, admin relay remains loopback');
 console.log('NATIVE_DIRECT_PASS Windows compiled native server, same-origin relay, hidden bearer, fixed operations, redirect/size/origin rejection, board process restart, upstream preserved');
}finally{if(proc&&proc.exitCode===null){proc.kill();await new Promise(r=>proc.once('exit',r));}if(server)await new Promise(r=>server.close(r));await rm(temp,{recursive:true,force:true,maxRetries:5,retryDelay:200});}})().catch(e=>{console.error(e);process.exitCode=1;});
