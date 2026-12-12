// Actual native server + actual canonical Go host (Windows test portability only).
// Synthetic pupils, separate processes, real native ledger, no installed app/profile.
const {networkInterfaces}=require('node:os');
const assert=require('node:assert/strict'),{spawn,execFileSync}=require('node:child_process'),{mkdtemp,mkdir,writeFile,copyFile,readFile,rm,readdir}=require('node:fs/promises'),{join}=require('node:path'),{tmpdir}=require('node:os'),{randomBytes,createHash}=require('node:crypto');
const A=require('./board-admission.js'),B=require('./board-control.js'),P=require('./board-prize.js'),R=require('./board-recovery.js'),D=require('./board-direct.js'),C=require(process.env.HOJA_TEST_COINS),WS=require(process.env.HOJA_TEST_WS);
const httpFetch=global.fetch,wait=ms=>new Promise(r=>setTimeout(r,ms)),boardBase='http://127.0.0.1:17451';
const fixture={classId:'test-class',className:'시험반',roster:[{id:'private-1',number:3,name:'가상가'},{id:'private-2',number:7,name:'가상나'},{id:'private-3',number:9,name:'가상다'}]};
async function until(fn,ms=20000){const end=Date.now()+ms;while(Date.now()<end){const x=await fn();if(x)return x;await wait(100);}throw Error('timeout');}
async function stop(p){if(p&&p.exitCode===null&&p.signalCode===null){const exited=new Promise(r=>p.once('exit',r));p.kill();await exited;}}
(async()=>{const temp=await mkdtemp(join(tmpdir(),'hoja-native-go-')),lab=join(temp,'hoja-webview-lab-'+randomBytes(16).toString('hex')),local=join(lab,'local'),root=join(local,'TeacherToolsLocal');let board,game,browser,main,controller;const sockets=[];
try{
 await mkdir(root,{recursive:true});await writeFile(join(root,'release.json'),JSON.stringify({release:'2026-12-12-V1.66.74-STABLE-PILOT'}));await writeFile(join(lab,'coin-write-fixture.flag'),'fixture');await writeFile(join(lab,'multigame-direct-test.flag'),'fixture');await copyFile(process.env.HOJA_PREVIEW,join(root,'dashboard.html'));
 if(process.env.HOJA_UI_ASSETS){for(const name of await readdir(process.env.HOJA_UI_ASSETS))await copyFile(join(process.env.HOJA_UI_ASSETS,name),join(root,name));}
 await writeFile(join(root,'seating.json'),JSON.stringify(fixture));await writeFile(join(root,'school.json'),JSON.stringify({office:'B10',code:'0000000',name:'가상 시험 학교',kind:'초등학교',grade:'5',cls:'1',sheet:''}));const ledger=join(root,'coins.log');await writeFile(ledger,JSON.stringify(C.encodeEvent({cls:fixture.classId,type:'setting',enabled:true,cap:5,weeklyOn:false,at:new Date().toISOString()}))+'\n');
 const privateIP=Object.values(networkInterfaces()).flat().find(x=>x.family==='IPv4'&&!x.internal&&/^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(x.address))?.address;
 assert.ok(privateIP,'Windows runner needs an assigned private IPv4');
 const studentEndpoint=privateIP+':28862',studentBase='http://'+studentEndpoint,p5Endpoint='127.0.0.1:28780',bridgeEndpoint='127.0.0.1:28781';
 const newToken=()=>randomBytes(24).toString('hex'),secret=randomBytes(32).toString('base64'),p5Token=newToken(),boardToken=newToken(),reservationId=newToken(),serverId='windows-ci-game',network='windows-ci';
 const p5Config=join(temp,'p5.json'),gameConfig=join(temp,'pool-game.json'),bridgeConfig=join(temp,'bridge.json'),state=join(temp,'p5-state.json');
 await writeFile(p5Config,JSON.stringify({adminToken:p5Token,servers:{[serverId]:{secret,network,capacity:3,qualified:true,games:{'puzzle-bubble':3},externalUsed:0}}}));
 await writeFile(gameConfig,JSON.stringify({id:serverId,network,secret}));
 const displayEndpoint=privateIP+':28863',displayToken=newToken(),displayCert=join(temp,'display-cert.pem'),displayKey=join(temp,'display-key.pem'),displayConfig=join(temp,'display.json'),boardDisplayConfig=join(temp,'board-display.json');
 const openssl=process.env.HOJA_TEST_OPENSSL||'openssl';
 execFileSync(openssl,['req','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN=P6 isolated display','-addext','subjectAltName=IP:'+privateIP,'-keyout',displayKey,'-out',displayCert],{stdio:'ignore'});
 const displayPin=createHash('sha256').update(execFileSync(openssl,['x509','-in',displayCert,'-outform','der'])).digest('hex');
 await writeFile(displayConfig,JSON.stringify({bind:displayEndpoint,cert:displayCert,key:displayKey,readToken:displayToken,sources:{[serverId]:studentEndpoint}}));
 await writeFile(boardDisplayConfig,JSON.stringify({endpoint:displayEndpoint,readToken:displayToken,certSha256:displayPin}));
 async function service(bin,args,marker){
  const p=spawn(bin,args,{stdio:['ignore','pipe','ignore'],windowsHide:true});let ready=false;
  p.stdout.on('data',b=>{if(b.toString().includes(marker))ready=true});
  try{await until(()=>ready||p.exitCode!==null);assert.ok(ready,'service startup '+marker);return p;}catch(e){await stop(p);throw e;}
 }
 async function startMain(){main=await service(process.env.HOJA_P5,['-mode','main','-listen',p5Endpoint,'-config',p5Config,'-state',state,'-display-config',displayConfig],'P5_READY');}
 async function startController(){controller=await service(process.env.HOJA_P6_BRIDGE,['-listen',bridgeEndpoint,'-config',bridgeConfig],'P6_BRIDGE_READY');}
 async function pool(path){const r=await httpFetch('http://'+p5Endpoint+'/v1/'+path,{headers:{Authorization:'Bearer '+p5Token},signal:AbortSignal.timeout(3000)});assert.equal(r.status,200);return r.json();}
 game=spawn(process.env.HOJA_GO_HOST,['serve'],{env:{...process.env,HOJA_HOST_SEATS:'30',HOJA_RESULT_DIR:join(temp,'results'),HOJA_STUDENT_BIND:studentEndpoint,HOJA_POOL_CONFIG:gameConfig},stdio:['ignore','pipe','inherit'],windowsHide:true});let output='',ready;game.stdout.on('data',b=>{output+=b;ready=output.match(/GO_HOST_READY ([^ ]+) ([a-f0-9]{48})\r?\n/);});await until(()=>ready||game.exitCode!==null);assert.ok(ready,'Go host startup');const gameBase=studentBase,token=ready[2],port=28781;
 await writeFile(bridgeConfig,JSON.stringify({p5Endpoint,p5Token,gameEndpoint:ready[1],gameToken:token,studentEndpoint,boardToken,serverId,reservationId}));
 await startMain();
 if(process.env.HOJA_FIELD_KIT){
  // Exercise the exact packaged launcher before the normal full-chain test, on the same fresh upstreams.
  const smoke=spawn(process.execPath,[join(process.env.HOJA_FIELD_KIT,'field-board.cjs'),'--smoke',bridgeConfig,boardDisplayConfig],{stdio:'inherit',windowsHide:true});
  const code=await new Promise((resolve,reject)=>{smoke.once('error',reject);smoke.once('exit',resolve);});
  assert.equal(code,0,'packaged field launcher smoke');
  assert.equal((await pool('snapshot')).rooms.length,0,'launcher smoke must not reserve a game');
 }
 await startController();
 assert.equal((await httpFetch(gameBase+'/')).status,200);assert.equal((await httpFetch(gameBase+'/teacher.html')).status,404);assert.equal((await httpFetch(gameBase+'/api/admin/teacher-status',{method:'POST',headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},body:'{}'})).status,403);
 const env={...process.env,HOJA_LAB_ROOT:lab,LOCALAPPDATA:local,HOJA_TEST_GAME_PORT:port,HOJA_TEST_GAME_TOKEN:boardToken,HOJA_TEST_STUDENT_BASE:studentBase+'/',HOJA_TEST_DISPLAY_BASE:'https://'+displayEndpoint+'/',HOJA_TEST_DISPLAY_TOKEN:displayToken,HOJA_TEST_DISPLAY_PIN:displayPin};
 async function launch(){board=spawn(process.env.HOJA_NATIVE_EXE,['--lab-coin-server'],{env,stdio:['ignore','ignore','inherit'],windowsHide:true});await until(async()=>{if(board.exitCode!==null)throw Error('native exited '+board.exitCode);try{return (await httpFetch(boardBase+'/health')).ok;}catch{return false;}});}
 const request=(path,opts={})=>httpFetch(boardBase+path,{...opts,headers:{...opts.headers,Origin:boardBase,'Sec-Fetch-Site':'same-origin'}});
 global.fetch=(path,opts={})=>typeof path==='string'&&path.startsWith('/')?request(path,opts):httpFetch(path,opts);
 async function post(path,data){const r=await httpFetch(gameBase+'/api/'+path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});const v=await r.json();if(!r.ok)throw Error(v.error);return v;}
 function connect(seat){const ws=new WS(gameBase.replace('http:','ws:')+'/match',{origin:gameBase});sockets.push(ws);const x={ws,view:null,ack:null,closed:false};ws.on('error',()=>{x.closed=true;});ws.on('close',()=>{x.closed=true;});ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:seat.sessionId,playerToken:seat.playerToken})));ws.on('message',raw=>{const v=JSON.parse(raw);if(v.view)x.view=v.view;if(v.type==='ack')x.ack=v;});return x;}
 await launch();let transport=D.create(request);
 assert.ok(process.env.HOJA_UI_ASSETS,'actual Edge fixture required');
 if(process.env.HOJA_UI_ASSETS){
  const {chromium}=require(process.env.HOJA_TEST_PLAYWRIGHT),pin='4826',pinHash=createHash('sha256').update('TT-PODO-V1/'+pin).digest('hex');
  const profile=join(temp,'edge-profile');let page;
  async function openBrowser(initial=false){
   browser=await chromium.launchPersistentContext(profile,{channel:'msedge',headless:true,viewport:{width:1440,height:900},args:['--disable-background-networking','--no-first-run'],serviceWorkers:'block'});
   await browser.route('**/*',r=>{const u=new URL(r.request().url());return u.origin===boardBase||u.origin===gameBase?r.continue():r.abort();});
   page=browser.pages()[0]||await browser.newPage();page.on('dialog',d=>d.type()==='confirm'?d.accept():d.dismiss());
   if(initial){await page.addInitScript(({origin,pinHash})=>{if(location.origin===origin&&!localStorage.getItem('class-podo-board'))localStorage.setItem('class-podo-board',JSON.stringify({version:1,configured:true,pinHash,goal:30,reward:'시험',type:'purple',stamps:[],events:[]}));},{origin:boardBase,pinHash});}
   await page.goto(boardBase+'/',{waitUntil:'domcontentloaded'});
   await page.waitForFunction(()=>window.TTCoins&&window.ttPodo?.hasTeacherPin()&&document.querySelector('#hojaMultiOpen')&&document.querySelector('#schoolNow')?.textContent.includes('가상 시험 학교')&&!document.querySelector('#schoolSetup')?.open,{},{timeout:20000});
  }
  async function closeBrowser(){await browser.close();browser=null;}
  const visible=sel=>page.locator(sel).waitFor({state:'visible',timeout:20000});
  const text=async(sel,word)=>page.waitForFunction(({sel,word})=>document.querySelector(sel)?.textContent.includes(word),{sel,word},{timeout:20000});
  await openBrowser(true);await page.locator('#hojaMultiOpen').click();assert.ok(await page.locator('#hojaGame-hoja15').isEnabled());await page.locator('#hojaGame-hoja15').click();await visible('#hojaCs');assert.ok(await page.locator('#hojaCs .setup-view').isVisible(),'real archived HOJA setup preserved');
  // Only this local UI adapter smoke uses synthetic round state; no phone command or cloud request.
  await page.evaluate(()=>{const panel=window.HOJA_CLASSROOM_PANEL;window.__hojaTestStateDescriptor=Object.getOwnPropertyDescriptor(panel,'state');Object.defineProperty(panel,'state',{configurable:true,get:()=>({round:{roundId:'fixture',classId:'fixture',phase:'running',remainingSec:60,at:Date.now(),studentUrl:'http://192.168.1.10:8000/'},status:{peerFresh:true,liveSupported:true},needsSync:false})});window.HojaGameHub.showHoja();});
  await visible('#hojaDisplayOverlay');assert.equal(await page.locator('#hojaCs').isVisible(),false);await page.locator('#hojaDisplayQR').click();await visible('#hojaDisplayQRPanel canvas');await page.keyboard.press('Escape');assert.equal(await page.locator('#hojaDisplayQRPanel').isVisible(),false);assert.equal(await page.locator('#hojaDisplayOverlay').isVisible(),true);await page.keyboard.press('Escape');assert.equal(await page.locator('#hojaDisplayOverlay').isVisible(),false);await visible('#hojaCs');await page.evaluate(()=>{Object.defineProperty(window.HOJA_CLASSROOM_PANEL,'state',window.__hojaTestStateDescriptor);delete window.__hojaTestStateDescriptor;});await page.locator('#hojaCs .top button').filter({hasText:'닫기'}).click();
  console.log('HOJA15_LEGACY_PICKER_AND_DISPLAY_UI_PASS fixture state, no phone command');
  await page.locator('#hojaMultiOpen').click();await page.locator('#hojaMultiPuzzle').click();await text('#hojaMultiStatus','명단 확인 완료');
  assert.equal(await page.locator('#hojaMultiLinked').isChecked(),true);
  await page.locator('#hojaMultiExpected').fill('3');await page.locator('#hojaMultiDuration').fill('90');await page.locator('#hojaMultiCreate').click();await visible('#hojaMultiLinks a');await visible('#hojaMultiQR canvas');assert.equal(await page.locator('#hojaMultiQR canvas').count(),1);
  const link=await page.locator('#hojaMultiLinks a').getAttribute('href'),entryToken=new URLSearchParams(new URL(link).hash.slice(1)).get('entry');assert.equal(new URL(link).origin,studentBase);const reserved=await pool('snapshot');assert.equal(reserved.rooms.length,1);assert.equal(reserved.rooms[0].id,reservationId);assert.ok(reserved.rooms[0].binding.gameSessionId);
  const a=await post('join',{entryToken,number:3}),b=await post('join',{entryToken,number:7});await post('correct',{sessionId:a.sessionId,playerToken:a.playerToken,number:9});const x=connect(a),y=connect(b);await until(()=>x.view&&y.view);
  await text('#hojaMultiJoined','9번 가상다');await page.locator('#hojaMultiStart').click();await visible('#hojaDisplayOverlay');assert.equal(await page.locator('#hojaMultiDialog').isVisible(),false);await page.waitForFunction(()=>document.querySelector('#hojaDisplayMatches article[data-phase="playing"] .hoja-display-clock[data-seconds]'),{},{timeout:15000});const before=await transport.status();assert.equal(before.sessionId,a.sessionId);assert.equal(reserved.rooms[0].binding.gameSessionId,a.sessionId);assert.equal((await pool('snapshot')).rooms[0].active,true);
  // Native subscriber connects directly to P5 private TLS interface, not the controller.
  await text('#hojaDisplayStatus','메인 서버 연결됨');
  await page.waitForFunction(()=>document.querySelector('#hojaDisplayMatches article[data-phase="playing"] .hoja-display-clock[data-seconds]'),{},{timeout:15000});
  assert.ok((await page.locator('#hojaDisplayMatches').innerText()).includes('입장 2/3'));
  await text('#hojaDisplayMatches .hoja-display-student[data-number="7"]','7번 가상나');await text('#hojaDisplayMatches .hoja-display-student[data-number="9"]','9번 가상다');assert.equal(await page.locator('#hojaDisplayMatches .hoja-display-student[data-number="3"]').count(),0,'corrected seat is not displayed');
  assert.equal(await page.locator('#hojaDisplayQRPanel').isVisible(),false);assert.equal(await page.locator('#hojaDisplayMatches .hoja-display-student').count(),2);assert.ok(await page.locator('#hojaDisplayMatches .hoja-display-student-score').first().isVisible());await page.locator('#hojaDisplayQR').click();await visible('#hojaDisplayQRPanel canvas');assert.equal(await page.locator('#hojaDisplayQRPanel canvas').count(),1);const modal=await page.locator('#hojaDisplayQRPanel').boundingBox();assert.ok(modal.width>1000&&modal.height>500);
  const qrGeometry=await page.locator('#hojaDisplayQRPanel canvas').evaluate(cv=>{const c=cv.getContext('2d'),p=c.getImageData(0,0,cv.width,cv.height).data;return {square:cv.width===cv.height,white:p[0]===255&&p[1]===255&&p[2]===255};});assert.ok(qrGeometry.square&&qrGeometry.white);
  await page.locator('#hojaDisplayQRClose').click();assert.equal(await page.locator('#hojaDisplayQRPanel').isVisible(),false);assert.equal(await page.locator('#hojaDisplayQRPanel canvas').count(),0);assert.equal(await page.locator('#hojaDisplayOverlay').isVisible(),true);
  console.log('P6_BOARD_QR_PASS offline admission QR and temporary display QR; close preserves scoreboard');
  const displaySeconds=()=>page.locator('#hojaDisplayMatches .hoja-display-clock').getAttribute('data-seconds').then(Number);
  const priorSec=await displaySeconds();
  await stop(controller);controller=null;
  await page.locator('#hojaDisplayQR').click();await visible('#hojaDisplayQRPanel canvas');await page.locator('#hojaDisplayQRClose').click();
  await page.waitForFunction(old=>Number(document.querySelector('#hojaDisplayMatches .hoja-display-clock')?.dataset.seconds)<old-1,priorSec,{timeout:10000});
  assert.equal(await page.locator('#hojaDisplayStatus').innerText(),'메인 서버 연결됨');
  await stop(main);main=null;
  await page.waitForFunction(()=>document.querySelector('#hojaDisplayStatus')?.textContent!=='메인 서버 연결됨'&&!document.querySelector('#hojaDisplayMatches .hoja-display-score'),{},{timeout:15000});
  assert.equal(x.closed,false);assert.equal(y.closed,false);
  await startMain();
  await page.waitForFunction(()=>document.querySelector('#hojaDisplayMatches article[data-phase="playing"] .hoja-display-clock[data-seconds]'),{},{timeout:15000});
  await startController();
  await page.locator('#hojaDisplayClose').click();
  console.log('P6_NATIVE_DISPLAY_PASS auto open after start; pinned TLS SSE from private main interface, countdown survives controller stop, stale hidden on main stop, fresh snapshot after main restart');
  const stored=await page.evaluate(()=>localStorage.getItem('hoja-multigame-resume-v1'));assert.equal(JSON.parse(stored).sessionId,a.sessionId);assert.ok(!stored.includes('private-')&&!stored.includes('가상')&&!stored.includes(token));
  await closeBrowser();await stop(board);board=null;await stop(main);main=null;await stop(controller);controller=null;
  x.ws.send(JSON.stringify({type:'input',requestId:1,round:x.view.round,seq:x.view.field.nextInputSeq,action:'fire',angle:0}));await until(()=>x.ack?.requestId===1);assert.equal(x.ack.accepted,true);await wait(1200);assert.equal(x.closed,false);assert.equal(y.closed,false);
  await startMain();await startController();await until(async()=>{const v=await pool('snapshot');return v.rooms[0]?.score!==null&&v.servers.some(s=>s.id===serverId&&s.online&&s.eligible);});
  await launch();await openBrowser();await visible('#hojaDisplayOverlay');await page.waitForFunction(()=>document.querySelector('#hojaDisplayMatches article[data-phase="playing"] .hoja-display-clock[data-seconds]'),{},{timeout:15000});await page.locator('#hojaDisplayClose').click();await text('#hojaMultiStatus','기존 경기 연결 복원');await text('#hojaMultiPhase','남은 시간');await text('#hojaMultiJoined','9번 가상다');assert.ok(B.projection(await transport.status()).remainingMs<B.projection(before).remainingMs-1000);
  assert.equal(x.closed,false);assert.equal(y.closed,false);
  await closeBrowser();await stop(board);board=null;await stop(main);main=null;await stop(controller);controller=null;await until(()=>x.view?.phase==='finished'&&y.view?.phase==='finished',110000);assert.equal(x.closed,false);assert.equal(y.closed,false);
  await startMain();await startController();await until(async()=>{const r=await pool('results');return r.length===1;});
  const storedResult=(await pool('results'))[0];const original=JSON.parse(storedResult.payload.recordJson);assert.equal(original.sessionId,a.sessionId);assert.equal(original.resultId,storedResult.id);assert.notEqual(original.digest,storedResult.digest);
  await launch();await openBrowser();await text('#hojaMultiOutcome','라운드 종료');
  const prize=page.getByRole('button',{name:'선택 상품 지급 확정'}),selected=page.locator('#hojaMultiOutcome label').filter({hasText:'9번 가상다'}).locator('select');
  const canonical=await transport.results();assert.equal(canonical.results.length,1);assert.equal(canonical.results[0].digest,original.digest);assert.equal(canonical.results[0].acked,false);
  const prePrize=await readFile(ledger,'utf8');assert.equal(C.stateOf((await C.snapshot(true)).events,fixture.classId).balances['private-3']??0,0);await selected.selectOption('2');await prize.click();await visible('#podoPinDialog');await page.locator('#podoPinInput').fill('0000');await page.locator('#podoPinDialog button[type=submit]').click();await text('#podoPinError','맞지 않습니다');assert.equal(await readFile(ledger,'utf8'),prePrize);assert.equal(C.stateOf((await C.snapshot(true)).events,fixture.classId).balances['private-3']??0,0);
  await page.locator('#podoPinInput').fill(pin);await page.locator('#podoPinDialog button[type=submit]').click();await text('#hojaMultiResult','상품 지급 완료');assert.equal(C.stateOf((await C.snapshot(true)).events,fixture.classId).balances['private-3'],2);
  const raw=await readFile(ledger,'utf8');await closeBrowser();await stop(board);board=null;await launch();await openBrowser();await text('#hojaMultiOutcome','이미 상품 지급을 확정했습니다');assert.equal(await page.getByRole('button',{name:'선택 상품 지급 확정'}).isVisible(),false);assert.equal(await readFile(ledger,'utf8'),raw);
  assert.equal((await pool('results')).length,1);assert.equal((await pool('snapshot')).rooms[0].complete,true);assert.equal((await transport.results()).results[0].acked,false);
  console.log('P6_FULL_BOARD_PASS actual archived Edge UI -> compiled Windows native -> P6 controller -> P5 authenticated binding -> real Go game on private interface; simultaneous board/main/controller outage during input and completion; resync, preserved digest, wrong PIN denied, correct native award, duplicate prevented');
  return;
 }
 throw Error('Edge fixture required');
}finally{if(browser)await browser.close();global.fetch=httpFetch;for(const ws of sockets)ws.terminate();await stop(board);await stop(controller);await stop(main);await stop(game);await rm(temp,{recursive:true,force:true,maxRetries:8,retryDelay:200});}})().catch(e=>{console.error(e);process.exitCode=1;});
