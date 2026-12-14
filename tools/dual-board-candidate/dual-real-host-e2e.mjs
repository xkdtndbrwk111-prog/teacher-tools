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
const seats=2,roster=[{number:3,name:'가상학생가'},{number:6,name:'가상학생나'}];
const reqmod=createRequire(join(resolve(process.env.HOJA_TEST_NODE_MODULES),'package.json'));
const {WebSocket}=reqmod('ws'),{PNG}=reqmod('pngjs'),jsQR=reqmod('jsqr');
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'hoja-real-host-ci-')),at=n=>join(dir,n),tok=()=>randomBytes(24).toString('hex');
const boardEP=ip+':28864',adminEP='http://127.0.0.1:28780',admin=tok();const hosts={};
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
function connect(student,cred){const p={view:null,acks:new Map(),ws:new WebSocket(student.replace('http:','ws:')+'/match',{origin:student})};peers.push(p);p.ws.on('open',()=>p.ws.send(JSON.stringify({type:'hello',version:1,sessionId:cred.sessionId,playerToken:cred.playerToken})));p.ws.on('error',()=>{});p.ws.on('close',()=>p.closed=true);p.ws.on('message',b=>{const m=JSON.parse(b);if(m.view)p.view=m.view;if(m.type==='ack')p.acks.set(m.requestId,m.accepted)});return p}
try{
 execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-ci','-addext','subjectAltName=IP:'+ip,'-keyout',key,'-out',cert],{stdio:'ignore'});
 const pin=createHash('sha256').update(new X509Certificate(await readFile(cert)).raw).digest('hex'),servers={};
 for(const [gameId,id,sp,cp] of [['puzzle-bubble','bubble-host',28862,28863],['air-hockey','hockey-host',28865,28866]]){
  const secret=randomBytes(32).toString('base64'),controlSecret=randomBytes(32).toString('base64'),studentEP=ip+':'+sp,controlEP=ip+':'+cp,student='http://'+studentEP;
  servers[id]={secret,network:'ci',deviceGroup:'same-phone',capacity:2,qualified:true,games:{[gameId]:2},externalUsed:0,controlEndpoint:controlEP,controlSecret,controlPin:pin};
  await writeFile(at(id+'-pool.json'),JSON.stringify({id,network:'ci',secret}),{mode:0o600});
  await writeFile(at(id+'-control.json'),JSON.stringify({bind:controlEP,cert,key,controlSecret,receiptDir:at(id+'-receipts')}),{mode:0o600});
  const h=gameId==='air-hockey',proc=run(process.env.HOJA_GAME,[h?'serve-hockey-class-pool':'serve'],{HOJA_REUSABLE_HOST_CANDIDATE:'1',HOJA_HOCKEY_CLASS_POOL_CANDIDATE:h?'1':'',HOJA_HOCKEY_EMBEDDED_STUDENT_CANDIDATE:h?'1':'',HOJA_STUDENT_BIND:studentEP,HOJA_POOL_CONFIG:at(id+'-pool.json'),HOJA_CONTROL_CONFIG:at(id+'-control.json'),HOJA_RESULT_DIR:at(id+'-results'),HOJA_HOST_SEATS:'2',HOJA_HOST_GAME:gameId});await proc.ready('GO_HOST_READY ');
  const boot=(await call(student,'/pool/v1/hello')).boot;hosts[gameId]={id,studentEP,student,boot,proc};
 }
 await writeFile(at('main.json'),JSON.stringify({adminToken:admin,servers}),{mode:0o600});await writeFile(at('board.json'),JSON.stringify({bind:boardEP,cert,key}),{mode:0o600});
 const p5=run(process.env.HOJA_P5,['-mode','main','-listen','127.0.0.1:28780','-config',at('main.json'),'-state',at('main-state.json'),'-board-config',at('board.json')]);await p5.ready('P5_READY ');
 for(const h of Object.values(hosts))await local('discover',{id:h.id,endpoint:h.studentEP});
 const code=await local('board/pair/open',{classId:'class-1',classLabel:'시험 1반'});
 await writeFile(info,JSON.stringify({endpoint:boardEP,pin,code:code.code,game:'puzzle-bubble',seats:'2',linkedRoster:'true'}),{mode:0o600});
 const launch=run('pwsh',['-NoProfile','-File',join(resolve(process.env.HOJA_FIELD_KIT),'Run-Isolated-Field.ps1'),'-CiSmoke','-CiRealHostInfo',info],{},true);
 await until(()=>exists(info+'.approval-request'),'native pair request',90000);const pending=await local('board/pair/pending',{});assert.equal(pending.classId,'class-1');assert.equal(pending.approved,false);await local('board/pair/approve',{requestId:pending.requestId,boardId:pending.boardId,classId:'class-1'});await writeFile(info+'.approved','yes');
 const previous=new Map(),digests=new Map();
 for(let n=1;n<=4;n++){
  const game=n%2?'puzzle-bubble':'air-hockey',h=hosts[game],suffix='.'+n,student=h.student;
  const qr=await until(async()=>{const raw=JSON.parse(await readFile(info+suffix+'.qr.json','utf8'));if(!raw.startsWith('data:image/png;base64,'))return null;const p=PNG.sync.read(Buffer.from(raw.slice(22),'base64'));return jsQR(new Uint8ClampedArray(p.data),p.width,p.height)?.data},'QR '+n,60000);
  const url=new URL(qr);assert.equal(url.origin,student);assert.match(url.hash,/^#entry=[a-f0-9]{48}$/);const entryToken=url.hash.slice(7);
  const prior=previous.get(game);if(prior){assert.notEqual(entryToken,prior);await assert.rejects(call(student,'/api/join',{entryToken:prior,number:3,name:'Old'}))}
  previous.set(game,entryToken);
  const list=await call(student,'/api/invitation',{entryToken});assert.equal(list.linked,true);assert.deepEqual(list.numbers.map(({number,name})=>({number,name})),roster);
  const round=[];for(const row of roster){const c=await call(student,'/api/join',{entryToken,number:row.number,name:'위조'});assert.equal(c.name,row.name);round.push(connect(student,c))}
  await until(()=>round.every(x=>x.view),'student sockets');
  if(game==='air-hockey'){for(const p of round)p.ws.send(JSON.stringify({type:'choice',requestId:10,round:1,character:'HOJA'}));await until(()=>round.every(x=>x.acks.get(10)===true),'character ACK')}
  await writeFile(info+suffix+'.students','yes');await until(()=>exists(info+suffix+'.playing'),'actual live board',40000);
  await until(()=>round.every(p=>p.view?.phase==='playing'),'student playing');
  for(const [i,p] of round.entries()){if(game==='air-hockey')p.ws.send(JSON.stringify({type:'input',requestId:11,round:1,input:{seq:0,s:[[performance.now(),i?1200:200,240]]}}));else{await until(()=>p.view?.field&&!p.view.field.shot,'bubble ready');p.ws.send(JSON.stringify({type:'input',requestId:11,round:1,seq:p.view.field.nextInputSeq,action:'fire',angle:0}));}}
  await until(()=>round.every(p=>p.acks.get(11)===true),'input ACK');
  await until(()=>exists(info+suffix+'.results'),'actual final board',180000);const results=await local('results');assert.equal(results.length,n);for(const x of results){assert.equal(x.acked,true);if(digests.has(x.id))assert.equal(digests.get(x.id),x.gameDigest);else digests.set(x.id,x.gameDigest)}
  const audit=async()=>local('retention/audit');
  let a=await audit();assert.equal(a.UnreviewedCompleted??a.unreviewedCompleted,1);assert.equal(a.deletionAuthorized,false);
  await writeFile(info+suffix+'.allow-cancel','yes');
  await until(()=>exists(info+suffix+'.cancelled'),'cancelled review',30000);
  a=await audit();assert.equal(a.unreviewedCompleted,1);assert.equal(a.deletionAuthorized,false);
  await writeFile(info+suffix+'.allow-confirm','yes');
  await until(()=>exists(info+suffix+'.reviewed'),'confirmed review',45000);
  a=await audit();assert.equal(a.unreviewedCompleted,0);assert.equal(a.deletionAuthorized,false);
  const after=await local('results');assert.deepEqual(after,results);
  await writeFile(info+suffix+'.next','yes');
  assert.equal(p5.p.exitCode,null);for(const x of Object.values(hosts)){assert.equal(x.proc.p.exitCode,null);assert.equal((await call(x.student,'/pool/v1/hello')).boot,x.boot)}
  for(const p of round)p.ws.terminate();console.log('PASS actual WebView2 round '+n+' '+game);
 }
 await until(()=>launch.p.exitCode!==null,'packaged launcher exit',30000);assert.equal(launch.p.exitCode,0);
 console.log('REVIEW_WINDOWS_FOUR_ROUNDS_PASS real WebView2 and P5, four games, cancel blocks, confirm persisted, no deletion');
}finally{for(const p of peers)p.ws.terminate();for(const p of children.reverse())if(p.exitCode===null&&p.signalCode===null){try{p.kill();await Promise.race([new Promise(r=>p.once('exit',r)),sleep(4000)])}catch{}}await rm(dir,{recursive:true,force:true,maxRetries:5,retryDelay:200})}
