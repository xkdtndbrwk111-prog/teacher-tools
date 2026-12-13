// CI only: actual P5 (7bbbde4, hockeyclass), actual Go game host (1d45f90),
// actual Windows hockey launcher + broker, synthetic students decoded from the board QR.
// Based on tools/multigame76/native-real-host-e2e.mjs. Board actions are DOM clicks in the
// launcher; this driver only runs servers/students and the P5 admin approval.
import assert from 'node:assert/strict';
import {spawn,execFileSync} from 'node:child_process';
import {mkdtemp,readFile,writeFile,rm,access} from 'node:fs/promises';
import {tmpdir,networkInterfaces} from 'node:os';
import {join,resolve} from 'node:path';
import {randomBytes,createHash,X509Certificate} from 'node:crypto';
import {createRequire} from 'node:module';
assert.equal(process.env.GITHUB_ACTIONS,'true');
const gameId='air-hockey',seats=Number(process.env.HOJA_TEST_SEATS||2);assert.ok(seats===2||seats===20);
const reqmod=createRequire(join(resolve(process.env.HOJA_TEST_NODE_MODULES),'package.json'));
const {WebSocket}=reqmod('ws'),{PNG}=reqmod('pngjs'),jsQR=reqmod('jsqr');
const ip=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
assert.ok(ip,'private IPv4 required');
const dir=await mkdtemp(join(tmpdir(),'hoja-real-host-ci-')),at=n=>join(dir,n),tok=()=>randomBytes(24).toString('hex');
const studentEP=ip+':28862',controlEP=ip+':28863',boardEP=ip+':28864',student='http://'+studentEP,adminEP='http://127.0.0.1:28780',admin=tok(),secret=randomBytes(32).toString('base64'),controlSecret=randomBytes(32).toString('base64');
const cert=at('cert.pem'),key=at('key.pem'),info=at('pair.json'),children=[],peers=[];
const sid=execFileSync('whoami',['/user','/fo','csv','/nh'],{encoding:'utf8'}).match(/S-1-\d+(?:-\d+)+/)?.[0];assert.ok(sid,'current user SID');execFileSync('icacls',[dir,'/inheritance:r','/grant:r','*'+sid+':(OI)(CI)F'],{stdio:'ignore'});
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const progress=[];const log=s=>{progress.push(s);console.log(new Date().toISOString().slice(11,19)+' '+s)};
async function exists(f){try{await access(f);return true}catch{return false}}
async function until(fn,stage,ms=20000){const end=Date.now()+ms;while(Date.now()<end){try{const v=await fn();if(v)return v}catch{}if(await exists(info+'.failed-stage'))throw Error('board failed: '+(await readFile(info+'.failed-stage','utf8')).slice(0,400));await sleep(100)}throw Error('timeout '+stage)}
const step=async(name,stage,ms)=>{await until(()=>exists(info+'.'+name),stage,ms);log('board: '+stage)};
const mark=n=>writeFile(info+'.'+n,'yes');
function run(file,args,env={},visible=false){
 const p=spawn(file,args,{env:{...process.env,HOJA_CI_PRIVATE_ROOT:dir,...env},stdio:['ignore',visible?'inherit':'pipe',visible?'inherit':'pipe'],windowsHide:true});children.push(p);let out='',err='',spawnFailed=false;p.stdout?.on('data',d=>{out=(out+d).slice(-4096)});p.stderr?.on('data',d=>{err=(err+d).slice(-4096)});p.on('error',()=>{spawnFailed=true});
 return {p,tail:()=>out.slice(-1500)+' ERR '+err.slice(-600),ready:async word=>{const end=Date.now()+30000;while(Date.now()<end){if(out.includes(word))return;if(spawnFailed||p.exitCode!==null||p.signalCode!==null)break;await sleep(100)}
 const allowed=['unsafe control config','unsafe control private key','unsafe control receipt directory','control storage unavailable','invalid pool config','invalid control bind','control bind mismatch','invalid control certificate','invalid control secret','invalid receipt directory','invalid control config','address already in use','Only one usage','Access is denied','permission denied','cannot assign requested address','invalid capacity','invalid setup','hockey'];
 const reason=allowed.find(x=>err.includes(x))||'unclassified startup failure';throw Error(word+' exit='+p.exitCode+' '+reason);
 }};
}
async function kill(h){const p=h.p;if(p.exitCode===null&&p.signalCode===null){const done=new Promise(r=>p.once('exit',r));p.kill();await Promise.race([done,sleep(5000)])}}
async function call(base,path,body,token){const r=await fetch(base+path,{method:body===undefined?'GET':'POST',headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(6000),redirect:'error'});if(r.status!==200)throw Error('HTTP '+r.status+' '+path);return r.json()}
const local=(path,body)=>call(adminEP,'/v1/'+path,body,admin);
function connect(cred){const p={cred,view:null,acks:new Map(),states:0,closed:false,ws:new WebSocket(student.replace('http:','ws:')+'/match',{origin:student})};peers.push(p);p.ws.on('open',()=>p.ws.send(JSON.stringify({type:'hello',version:1,sessionId:cred.sessionId,playerToken:cred.playerToken})));p.ws.on('error',e=>{p.closed=true;log('socket error seat '+(peers.indexOf(p)+1)+' '+String(e?.message).slice(0,160))});p.ws.on('close',(c,r)=>{p.closed=true;if(!p.expectedClose)log('socket closed seat '+(peers.indexOf(p)+1)+' code '+c+' '+String(r).slice(0,80)+' phase '+(p.view?.phase??'-'));});p.ws.on('message',(b,bin)=>{let m;try{m=JSON.parse(b)}catch(e){log('unparsed '+(bin?'binary':'text')+' frame seat '+(peers.indexOf(p)+1)+' bytes '+b.length);return}p.last=Date.now();p.types=(p.types||new Set()).add(m.type);if(m.type==='error'||m.type==='reject')log('server '+m.type+' seat '+(peers.indexOf(p)+1)+' '+JSON.stringify(m).slice(0,160));if(m.view)p.view=m.view;if(m.type==='state')p.states++;if(m.type==='ack')p.acks.set(m.requestId,m.accepted)});return p}
let p5,launch;
const startP5=async()=>{p5=run(process.env.HOJA_P5,['-mode','main','-listen','127.0.0.1:28780','-config',at('main.json'),'-state',at('main-state.json'),'-board-config',at('board.json')]);await p5.ready('P5_READY ')};
try{
 execFileSync('openssl',['req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes','-days','1','-subj','/CN=isolated-ci','-addext','subjectAltName=IP:'+ip,'-keyout',key,'-out',cert],{stdio:'ignore'});
 const pin=createHash('sha256').update(new X509Certificate(await readFile(cert)).raw).digest('hex');
 for(const [name,v] of Object.entries({'pool.json':{id:'game-1',network:'ci',secret},'control.json':{bind:controlEP,cert,key,controlSecret,receiptDir:at('receipts')},'main.json':{adminToken:admin,servers:{'game-1':{secret,network:'ci',capacity:seats,qualified:true,games:{[gameId]:seats},externalUsed:0,controlEndpoint:controlEP,controlSecret,controlPin:pin}}},'board.json':{bind:boardEP,cert,key}}))await writeFile(at(name),JSON.stringify(v),{mode:0o600});
 const game=run(process.env.HOJA_GAME,['serve-hockey-class-pool'],{HOJA_HOCKEY_CLASS_POOL_CANDIDATE:'1',HOJA_STUDENT_BIND:studentEP,HOJA_POOL_CONFIG:at('pool.json'),HOJA_CONTROL_CONFIG:at('control.json'),HOJA_RESULT_DIR:at('results'),HOJA_HOST_SEATS:String(seats),HOJA_HOST_GAME:gameId,HOJA_EXTRA_POOL_CANDIDATE:'1'});await game.ready('GO_HOST_READY ');
 await startP5();
 await local('discover',{id:'game-1',endpoint:studentEP});const code=await local('board/pair/open',{classId:'class-1',classLabel:'시험 1반'});
 await writeFile(info,JSON.stringify({endpoint:boardEP,pin,code:code.code,seats:String(seats)}),{mode:0o600});
 launch=run('pwsh',['-NoProfile','-File',join(resolve(process.env.HOJA_FIELD_KIT),'Run-Hockey-Isolated.ps1'),'-CiSmoke','-CiRealHostInfo',info]);
 // 1. board authentication (P5 admin approves the native hockey broker's pairing request)
 await step('approval-request','native pair request',90000);
 const pending=await local('board/pair/pending',{});assert.equal(pending.classId,'class-1');assert.equal(pending.approved,false);
 await local('board/pair/approve',{requestId:pending.requestId,boardId:pending.boardId,classId:'class-1'});await mark('approved');
 // 2. actual QR from the dashboard canvas
 const qr=await until(async()=>{const raw=JSON.parse(await readFile(info+'.qr.json','utf8'));if(!raw.startsWith('data:image/png;base64,'))return null;const p=PNG.sync.read(Buffer.from(raw.slice(22),'base64'));return jsQR(new Uint8ClampedArray(p.data),p.width,p.height)?.data},'QR canvas',90000);
 const url=new URL(qr);assert.equal(url.origin,student);assert.match(url.hash,/^#entry=[a-f0-9]{48}$/);const entryToken=url.hash.slice(7);log('QR decoded '+url.origin);
 // 3. students (synthetic seat names only)
 for(let n=1;n<=seats;n++)connect(await call(student,'/api/join',{entryToken,number:n,name:'T'+String(n).padStart(2,'0')}));
 await until(()=>peers.every(x=>x.view&&!x.closed),'student sockets');
 for(const p of peers)p.ws.send(JSON.stringify({type:'choice',requestId:10,round:1,character:'HOJA'}));
 await until(()=>peers.every(x=>x.acks.get(10)===true),'character choice ACK');log(seats+' students connected');
 // 4/5. board starts; live duels and moving clock on the board
 await step('playing','live duels on board',90000);
 await until(()=>peers.every(x=>x.view?.phase==='playing'),'students playing');
 for(let i=0;i<seats;i++)peers[i].ws.send(JSON.stringify({type:'input',requestId:11,round:1,input:{seq:0,s:[[performance.now(),i%2?1200:200,200+i*10]]}}));
 await until(()=>peers.every(x=>x.acks.get(11)===true),'input ACK');
 // 7a. one student drops and rejoins with the same credentials
 await step('clock-ok','board clock moving and rejoin QR',60000);
 const drop=peers[seats-1];drop.expectedClose=true;drop.ws.terminate();await mark('disconnected');
 await step('paused-seen','paused duel on board',30000);
 const back=connect(drop.cred);await until(()=>back.view&&!back.closed,'rejoin socket');await mark('reconnected');
 await step('resumed','duel resumed on board',40000);
 // 7b. P5 restart during play: game continues, board must not show stale live data
 const before=peers.filter(x=>!x.closed).map(x=>x.states);await kill(p5);await mark('p5-down');
 await step('stale-hidden','board hid live data while P5 down',40000);
 await sleep(1000);assert.ok(peers.filter(x=>!x.closed).every((x,i)=>x.states>before[i]),'game kept running without P5');
 await startP5();await step('live-after-restart','board live again after P5 restart',70000);
 // 6. end of match and confirmed final
 await step('results','confirmed final on board',220000);
 const results=await local('results');assert.equal(results.length,1);assert.equal(results[0].acked,true);
 const record=JSON.parse(results[0].payload.recordJson);assert.ok(record&&typeof record==='object');
 log('board final: '+(await readFile(info+'.final-text','utf8')).slice(0,600));
 // 7c. P5 restart after final: hidden while down, identical final after restart
 await kill(p5);await mark('p5-down-final');await step('final-hidden','board hid final while P5 down',40000);
 await startP5();await step('final-restored','same final after P5 restart',70000);
 assert.deepEqual((await local('results')).map(x=>[x.acked,x.payload.recordJson]),[[true,results[0].payload.recordJson]]);
 await until(()=>launch.p.exitCode!==null,'packaged launcher exit',60000);assert.equal(launch.p.exitCode,0);
 console.log('HOCKEY_REAL_HOST_WINDOWS_E2E_PASS seats='+seats+' native pairing, dashboard QR, QR-decoded students, start, live board, rejoin pause/resume, P5 restart fences, confirmed final, durable ACK, clean exit');
}catch(e){
 // Job logs need admin access; annotations carry the evidence (test-only data, no secrets).
 const clean=x=>String(x).replace(/[\r\n%]+/g,' ').replace(/[a-f0-9]{48,}/g,'<hex>');
 let stage='';try{stage=await readFile(info+'.failed-stage','utf8')}catch{}
 console.log('::error title=hockey e2e seats '+seats+'::'+clean(e.message+' | steps: '+progress.join(' > ')+' | peers: '+peers.map((p,i)=>(i+1)+':closed='+p.closed+',states='+p.states+',age='+(p.last?Date.now()-p.last:-1)+',phase='+(p.view?.phase??'-')+',online='+JSON.stringify(p.view?.online??p.view?.state?.online??null)+',types='+[...(p.types||[])].join('/')).join(' ; ')+' | board: '+stage+' | launcher: '+(launch?launch.tail():'')).slice(0,3800));
 throw e;
}finally{for(const p of peers)p.ws.terminate();for(const p of children.reverse())if(p.exitCode===null&&p.signalCode===null){try{p.kill();await Promise.race([new Promise(r=>p.once('exit',r)),sleep(4000)])}catch{}}await rm(dir,{recursive:true,force:true,maxRetries:5,retryDelay:200})}
