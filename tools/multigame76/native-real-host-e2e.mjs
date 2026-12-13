// CI only: all three actual executables on one Windows runner, synthetic students.
// No wire fixture, no teacher HTTP room commands, no physical device claims.
import assert from 'node:assert/strict';
import {spawn,execFileSync} from 'node:child_process';
import {mkdtemp,readFile,writeFile,rm,access} from 'node:fs/promises';
import {tmpdir,networkInterfaces} from 'node:os';
import {join,resolve} from 'node:path';
import {randomBytes,createHash,X509Certificate} from 'node:crypto';
import {createRequire} from 'node:module';
assert.equal(process.env.GITHUB_ACTIONS,'true');
const gameId=process.env.HOJA_TEST_GAME||'puzzle-bubble',stairs=gameId==='infinite-stairs',fish=gameId==='fish-bread',dance=gameId==='dance',coop=fish||dance,capacity=Number(process.env.HOJA_TEST_SEATS||25),seats=coop?capacity:gameId==='puzzle-bubble'&&capacity===20?20:2;assert.ok(stairs||coop||gameId==='puzzle-bubble');assert.ok(!coop||seats===2||fish&&seats===4);assert.equal(gameId,'puzzle-bubble');assert.equal(capacity,seats);const roster=Array.from({length:seats},(_,i)=>({number:3*(i+1),name:i%2?'가상학생나':'가상학생가'}));
const reqmod=createRequire(join(resolve(process.env.HOJA_TEST_NODE_MODULES),'package.json'));
const {WebSocket}=reqmod('ws'),{PNG}=reqmod('pngjs'),jsQR=reqmod('jsqr');
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'hoja-real-host-ci-')),at=n=>join(dir,n),tok=()=>randomBytes(24).toString('hex');
const studentEP=ip+':28862',controlEP=ip+':28863',boardEP=ip+':28864',student='http://'+studentEP,adminEP='http://127.0.0.1:28780',admin=tok(),secret=randomBytes(32).toString('base64'),controlSecret=randomBytes(32).toString('base64');
const cert=at('cert.pem'),key=at('key.pem'),info=at('pair.json'),children=[],peers=[];
// Restrict ACL before any private configuration is written.
const sid=execFileSync('whoami',['/user','/fo','csv','/nh'],{encoding:'utf8'}).match(/S-1-\d+(?:-\d+)+/)?.[0];assert.ok(sid,'current user SID');execFileSync('icacls',[dir,'/inheritance:r','/grant:r','*'+sid+':(OI)(CI)F'],{stdio:'ignore'});
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function until(fn,stage,ms=20000){const end=Date.now()+ms;while(Date.now()<end){try{const v=await fn();if(v)return v}catch{}await sleep(100)}throw Error('timeout '+stage)}
async function exists(f){try{await access(f);return true}catch{return false}}
function run(file,args,env={},visible=false){
 const p=spawn(file,args,{env:{...process.env,HOJA_CI_PRIVATE_ROOT:dir,...env},stdio:['ignore',visible?'inherit':'pipe',visible?'inherit':'pipe'],windowsHide:true});children.push(p);let out='',err='',spawnFailed=false;p.stdout?.on('data',d=>{out=(out+d).slice(-4096)});p.stderr?.on('data',d=>{err=(err+d).slice(-4096)});p.on('error',()=>{spawnFailed=true});
 return {p,ready:async word=>{const end=Date.now()+30000;while(Date.now()<end){if(out.includes(word))return;if(spawnFailed||p.exitCode!==null||p.signalCode!==null)break;await sleep(100)}
 // Log only fixed classifications, never raw child output or secrets.
 const allowed=['unsafe control config','unsafe control private key','unsafe control receipt directory','control storage unavailable','invalid pool config','invalid control bind','control bind mismatch','invalid control certificate','invalid control secret','invalid receipt directory','invalid control config','address already in use','Only one usage','Access is denied','permission denied','cannot assign requested address','invalid capacity','invalid setup'];
 const reason=allowed.find(x=>err.includes(x))||'unclassified startup failure';throw Error(word+' exit='+p.exitCode+' '+reason);
 }};
}
async function call(base,path,body,token){const r=await fetch(base+path,{method:body===undefined?'GET':'POST',headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(6000),redirect:'error'});if(r.status!==200)throw Error('HTTP '+r.status+' '+path);return r.json()}
const local=(path,body)=>call(adminEP,'/v1/'+path,body,admin);
function connect(cred){const p={view:null,acks:new Map(),ws:new WebSocket(student.replace('http:','ws:')+'/match',{origin:student})};peers.push(p);p.ws.on('open',()=>p.ws.send(JSON.stringify({type:'hello',version:1,sessionId:cred.sessionId,playerToken:cred.playerToken})));p.ws.on('error',()=>{});p.ws.on('message',b=>{const m=JSON.parse(b);if(m.view)p.view=m.view;if(m.type==='ack')p.acks.set(m.requestId,m.accepted)});return p}
try{
 execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-ci','-addext','subjectAltName=IP:'+ip,'-keyout',key,'-out',cert],{stdio:'ignore'});
 const pin=createHash('sha256').update(new X509Certificate(await readFile(cert)).raw).digest('hex');
 for(const [name,v] of Object.entries({'pool.json':{id:'game-1',network:'ci',secret},'control.json':{bind:controlEP,cert,key,controlSecret,receiptDir:at('receipts')},'main.json':{adminToken:admin,servers:{'game-1':{secret,network:'ci',capacity,qualified:true,games:{[gameId]:capacity},externalUsed:0,controlEndpoint:controlEP,controlSecret,controlPin:pin}}},'board.json':{bind:boardEP,cert,key}}))await writeFile(at(name),JSON.stringify(v),{mode:0o600});
 const game=run(process.env.HOJA_GAME,['serve'],{HOJA_STUDENT_BIND:studentEP,HOJA_POOL_CONFIG:at('pool.json'),HOJA_CONTROL_CONFIG:at('control.json'),HOJA_RESULT_DIR:at('results'),HOJA_HOST_SEATS:String(capacity),HOJA_HOST_GAME:gameId,HOJA_EXTRA_POOL_CANDIDATE:gameId!=='puzzle-bubble'?'1':''});await game.ready('GO_HOST_READY ');
 const p5=run(process.env.HOJA_P5,['-mode','main','-listen','127.0.0.1:28780','-config',at('main.json'),'-state',at('main-state.json'),'-board-config',at('board.json')]);await p5.ready('P5_READY ');
 await local('discover',{id:'game-1',endpoint:studentEP});const code=await local('board/pair/open',{classId:'class-1',classLabel:'시험 1반'});
 await writeFile(info,JSON.stringify({endpoint:boardEP,pin,code:code.code,game:gameId,seats:String(seats),linkedRoster:'true'}),{mode:0o600});
 const launch=run('pwsh',['-NoProfile','-File',join(resolve(process.env.HOJA_FIELD_KIT),'Run-Isolated-Field.ps1'),'-CiSmoke','-CiRealHostInfo',info],{},true);
 await until(()=>exists(info+'.approval-request'),'native pair request',60000);
 const pending=await local('board/pair/pending',{});assert.equal(pending.classId,'class-1');assert.equal(pending.approved,false);
 await local('board/pair/approve',{requestId:pending.requestId,boardId:pending.boardId,classId:'class-1'});await writeFile(info+'.approved','yes');
 const qr=await until(async()=>{const raw=JSON.parse(await readFile(info+'.qr.json','utf8'));if(!raw.startsWith('data:image/png;base64,'))return null;const p=PNG.sync.read(Buffer.from(raw.slice(22),'base64'));return jsQR(new Uint8ClampedArray(p.data),p.width,p.height)?.data},'QR canvas',30000);
 const url=new URL(qr);assert.equal(url.origin,student);assert.match(url.hash,/^#entry=[a-f0-9]{48}$/);const entryToken=url.hash.slice(7);
 const list=await call(student,'/api/invitation',{entryToken});assert.equal(list.linked,true);assert.deepEqual(list.numbers.map(({number,name})=>({number,name})),roster);for(const row of roster){const c=await call(student,'/api/join',{entryToken,number:row.number,name:'위조'});assert.equal(c.name,row.name);connect(c);}
 await until(()=>peers.every(x=>x.view),'student sockets');await until(()=>exists(info+'.playing'),'live board',30000);
 if(coop){await until(()=>peers.every(p=>p.view?.phase==='playing'),'cooperative playing');if(fish){const p=peers[0];p.ws.send(JSON.stringify({type:'input',requestId:1,round:1,seq:0,action:{type:'prep',fill:0}}));await until(()=>p.acks.has(1),'bakery ACK');assert.equal(p.acks.get(1),true);await until(()=>peers.at(-1).view.state.raw.includes(0),'shared dough');}else{const event=peers[0].view.state.event,p=peers[event.owner];await until(()=>p.view.state.time>=event.at-.035,'dance beat');p.ws.send(JSON.stringify({type:'input',requestId:1,round:1,seq:0,action:{type:'tap',event:p.view.state.next}}));await until(()=>p.acks.has(1),'dance ACK');assert.equal(p.acks.get(1),true);}}else for(const p of peers){await until(()=>p.view?.phase==='playing'&&(stairs?p.view?.state?.path:p.view?.field&&!p.view.field.shot),'student playing');const v=p.view,cmd=stairs?{seq:(v.ack??-1)+1,action:{value:v.state.path[0]===v.state.dir?'forward':'turn'}}:{seq:v.field.nextInputSeq,action:'fire',angle:0};p.ws.send(JSON.stringify({type:'input',requestId:1,round:1,...cmd}));await until(()=>p.acks.has(1),'input ACK');assert.equal(p.acks.get(1),true)}
 if(stairs)await until(()=>exists(info+'.floor'),'actual board floor changed');
 await until(()=>exists(info+'.results'),'final UI',coop||seats===20?170000:90000);
 const results=await local('results');assert.equal(results.length,1);assert.equal(results[0].acked,true);
 const record=JSON.parse(results[0].payload.recordJson);assert.deepEqual(record.result.rows.map(p=>p.number).sort((a,b)=>a-b),roster.map(p=>p.number));if(coop){assert.equal(record.result.reason,'cooperative-complete');assert.equal(record.result.gameId,gameId);assert.ok(record.result.metrics);assert.ok(record.result.rows.every(p=>!Object.hasOwn(p,'score')&&!Object.hasOwn(p,'rank')));}if(stairs){assert.equal(record.result.gameId,gameId);assert.equal(record.result.reason,'race-complete');assert.ok(record.result.rows.some(p=>p.score>0));for(const p of record.result.rows)assert.equal(p.rank,1+record.result.rows.filter(q=>q.score>p.score).length)}
 await until(()=>launch.p.exitCode!==null,'packaged launcher exit',30000);assert.equal(launch.p.exitCode,0);
 console.log('REAL_HOST_WINDOWS_E2E_PASS '+gameId+' real dashboard buttons, QR-decoded students, actual P5 + game, input ACK, stored final and clean exit');
}finally{for(const p of peers)p.ws.terminate();for(const p of children.reverse())if(p.exitCode===null&&p.signalCode===null){try{p.kill();await Promise.race([new Promise(r=>p.once('exit',r)),sleep(4000)])}catch{}}await rm(dir,{recursive:true,force:true,maxRetries:5,retryDelay:200})}
