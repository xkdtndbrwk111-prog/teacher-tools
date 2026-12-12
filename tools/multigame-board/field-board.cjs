// P6 isolated Windows field launcher. No ADB actions, no installation, no live roster.
const fs=require('node:fs'),fsp=require('node:fs/promises'),path=require('node:path'),os=require('node:os'),net=require('node:net'),{spawn}=require('node:child_process'),{createHash,randomBytes}=require('node:crypto'),readline=require('node:readline/promises'),assert=require('node:assert/strict');
const kit=__dirname,boardBase='http://127.0.0.1:17451',bridgeEndpoint='127.0.0.1:28781',wait=ms=>new Promise(r=>setTimeout(r,ms));
const fail=m=>{throw Error(m)},hex48=s=>typeof s==='string'&&/^[a-f0-9]{48}$/.test(s)&&s.length===48;
function endpoint(s,privateIP=false){
 if(typeof s!=='string')return false;const m=/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3}):(\d{1,5})$/.exec(s);
 if(!m||m[0]!==s)return false;const n=m.slice(1).map(Number);if(n.some((x,i)=>String(x)!==m[i+1]||x>(i===4?65535:255))||n[4]<1024)return false;
 return privateIP?n[0]===10||n[0]===172&&n[1]>=16&&n[1]<=31||n[0]===192&&n[1]===168:n[0]===127&&n[1]===0&&n[2]===0&&n[3]===1;
}
function validate(c){
 if(!c||Object.keys(c).sort().join(',')!=='boardToken,gameEndpoint,gameToken,p5Endpoint,p5Token,reservationId,serverId,studentEndpoint')fail('invalid config keys');
 if(!endpoint(c.p5Endpoint)||!endpoint(c.gameEndpoint)||!endpoint(c.studentEndpoint,true)||new Set([c.p5Endpoint,c.gameEndpoint,bridgeEndpoint,'127.0.0.1:17451']).size!==4||![c.boardToken,c.p5Token,c.gameToken,c.reservationId].every(hex48)||new Set([c.boardToken,c.p5Token,c.gameToken,c.reservationId]).size!==4||!/^[A-Za-z0-9_-]{1,80}$/.test(c.serverId))fail('invalid isolated endpoint or credentials');
 return c;
}
function verify(){
 const entries=fs.readFileSync(path.join(kit,'SHA256SUMS'),'utf8').trim().split(/\r?\n/),seen=new Set();
 for(const line of entries){const m=/^([a-f0-9]{64})  ([A-Za-z0-9_./-]+)$/.exec(line);if(!m||m[2].split('/').some(x=>x==='..'||x==='.'||!x)||seen.has(m[2]))fail('invalid checksum manifest');seen.add(m[2]);const file=path.join(kit,m[2]);if(!fs.lstatSync(file).isFile()||createHash('sha256').update(fs.readFileSync(file)).digest('hex')!==m[1])fail('checksum mismatch: '+m[2]);}
 for(const name of ['field-board.cjs','HOJA-Native-Direct-TEST.exe','p6bridge-TEST.exe','dashboard-preview.html','assets/coins.js','SOURCE_PINS.json'])if(!seen.has(name))fail('missing required manifest entry');
 const walk=(d,prefix='')=>fs.readdirSync(d,{withFileTypes:true}).flatMap(e=>{const p=prefix+e.name;if(e.isSymbolicLink())fail('symlink not allowed');return e.isDirectory()?walk(path.join(d,e.name),p+'/'):[p]});
 for(const p of walk(kit))if(p!=='SHA256SUMS'&&!seen.has(p))fail('unexpected package entry: '+p);
 console.log('FIELD_KIT_VERIFY_PASS '+seen.size+' files');
}
async function request(base,p,token,body){
 const r=await fetch(base+p,{method:body===undefined?'GET':'POST',headers:{...(token?{Authorization:'Bearer '+token}:{}),'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),redirect:'error',signal:AbortSignal.timeout(3500)});if(!r.ok)fail('upstream unavailable or rejected');return r.json();
}
async function free(port){await new Promise((resolve,reject)=>{const s=net.createServer();s.once('error',()=>reject(Error('local port '+port+' already in use; do not stop an existing app automatically')));s.listen({host:'127.0.0.1',port,exclusive:true},()=>s.close(resolve));});}
async function until(fn,ms=15000){const end=Date.now()+ms;while(Date.now()<end){try{const v=await fn();if(v)return v;}catch{}await wait(150);}fail('service readiness timeout');}
async function stop(p){if(!p||p.exitCode!==null||p.signalCode!==null)return;await new Promise(resolve=>{p.once('exit',resolve);p.kill();});}
async function run(c,{headless=false,smoke=false,display=null}={}){
 const {chromium}=require(process.env.HOJA_TEST_PLAYWRIGHT||'playwright');
 await free(17451);await free(28781);
 const student='http://'+c.studentEndpoint;
 const p5=await request('http://'+c.p5Endpoint,'/v1/snapshot',c.p5Token);
 const game=await request('http://'+c.gameEndpoint,'/api/admin/teacher-status',c.gameToken,{});
 if(!Array.isArray(p5.rooms)||!Array.isArray(p5.servers)||game.phase!=='waiting'||game.round!==1||game.reservation!==null||!hex48(game.sessionId)||!hex48(game.hostBoot)||game.roster?.length!==0||game.admissionOpen!==true||p5.rooms.length!==0)fail('requires fresh isolated P5 state and fresh empty game host; existing sessions are not accepted');
 const response=await fetch(student+'/',{redirect:'error',signal:AbortSignal.timeout(3000)});if(!response.ok)fail('student endpoint unavailable');
 const denied=await fetch(student+'/teacher.html',{redirect:'error',signal:AbortSignal.timeout(3000)});if(denied.status!==404)fail('student teacher route not isolated');
 const lab=path.join(os.tmpdir(),'hoja-webview-lab-'+randomBytes(16).toString('hex')),local=path.join(lab,'local'),root=path.join(local,'TeacherToolsLocal'),cfg=path.join(lab,'private-controller.json'),profile=path.join(lab,'edge-profile');
 await fsp.mkdir(root,{recursive:true});for(const n of await fsp.readdir(path.join(kit,'assets')))await fsp.copyFile(path.join(kit,'assets',n),path.join(root,n));
 await fsp.copyFile(path.join(kit,'dashboard-preview.html'),path.join(root,'dashboard.html'));
 await fsp.writeFile(path.join(root,'release.json'),JSON.stringify({release:'2026-12-12-V1.66.74-STABLE-PILOT'}));await fsp.writeFile(path.join(lab,'coin-write-fixture.flag'),'fixture');await fsp.writeFile(path.join(lab,'multigame-direct-test.flag'),'fixture');
 const fixture={classId:'test-class',className:'P6 시험반',roster:[{id:'private-1',number:3,name:'가상가'},{id:'private-2',number:7,name:'가상나'},{id:'private-3',number:9,name:'가상다'}]};
 await fsp.writeFile(path.join(root,'seating.json'),JSON.stringify(fixture));await fsp.writeFile(path.join(root,'school.json'),JSON.stringify({office:'B10',code:'0000000',name:'가상 시험 학교',kind:'초등학교',grade:'5',cls:'1',sheet:''}));
 const C=require(path.join(kit,'assets','coins.js')),ledger=path.join(root,'coins.log');await fsp.writeFile(ledger,JSON.stringify(C.encodeEvent({cls:fixture.classId,type:'setting',enabled:true,cap:5,weeklyOn:false,at:new Date().toISOString()}))+'\n');
 await fsp.writeFile(cfg,JSON.stringify(c),{mode:0o600}); // OS temp profile ACL; never log contents.
 const env={...process.env,HOJA_LAB_ROOT:lab,LOCALAPPDATA:local,HOJA_TEST_GAME_PORT:'28781',HOJA_TEST_GAME_TOKEN:c.boardToken,HOJA_TEST_STUDENT_BASE:student+'/',...(display?{HOJA_TEST_DISPLAY_BASE:'https://'+display.endpoint+'/',HOJA_TEST_DISPLAY_TOKEN:display.readToken,HOJA_TEST_DISPLAY_PIN:display.certSha256}:{})};
 let controller=null,board=null,browser=null,page=null,closing=false;
 const start=(exe,args,e)=>spawn(path.join(kit,exe),args,{env:e,stdio:'ignore',windowsHide:true});
 async function controllerUp(){if(controller&&controller.exitCode===null)fail('controller already running');await free(28781);controller=start('p6bridge-TEST.exe',['-listen',bridgeEndpoint,'-config',cfg],process.env);await until(async()=>{if(controller.exitCode!==null)return false;const s=await request('http://'+bridgeEndpoint,'/api/admin/teacher-status',c.boardToken,{});return s.hostBoot===game.hostBoot&&s.studentBase===student+'/';});}
 async function boardUp(){if(board&&board.exitCode===null)fail('board already running');await free(17451);board=start('HOJA-Native-Direct-TEST.exe',['--lab-coin-server'],env);await until(async()=>board.exitCode===null&&(await fetch(boardBase+'/health',{signal:AbortSignal.timeout(1000)})).ok);
  browser=await chromium.launchPersistentContext(profile,{channel:'msedge',headless,viewport:{width:1440,height:900},args:['--disable-background-networking','--no-first-run'],serviceWorkers:'block'});
  await browser.route('**/*',r=>{const u=new URL(r.request().url());return u.origin===boardBase||u.origin===student?r.continue():r.abort();});
  if(browser.routeWebSocket)await browser.routeWebSocket(/.*/,ws=>{const u=new URL(ws.url());if(u.host===new URL(student).host&&u.protocol==='ws:')ws.connectToServer();else ws.close();});
  page=browser.pages()[0]||await browser.newPage();page.on('dialog',d=>d.type()==='confirm'?d.accept():d.dismiss());
  const pinHash=createHash('sha256').update('TT-PODO-V1/4826').digest('hex');
  await page.addInitScript(({origin,pinHash})=>{if(location.origin===origin&&!localStorage.getItem('class-podo-board'))localStorage.setItem('class-podo-board',JSON.stringify({version:1,configured:true,pinHash,goal:30,reward:'시험',type:'purple',stamps:[],events:[]}));},{origin:boardBase,pinHash});
  await page.goto(boardBase+'/',{waitUntil:'domcontentloaded'});await page.waitForFunction(()=>window.TTCoins&&window.ttPodo?.hasTeacherPin()&&document.querySelector('#hojaMultiOpen')&&document.querySelector('#schoolNow')?.textContent.includes('가상 시험 학교')&&!document.querySelector('#schoolSetup')?.open,{},{timeout:20000});
 }
 async function boardDown(){if(browser){await browser.close();browser=null;page=null;}await stop(board);board=null;}
 async function controllerDown(){await stop(controller);controller=null;}
 async function cleanup(){if(closing)return;closing=true;try{await boardDown();}finally{try{await controllerDown();}finally{await fsp.rm(lab,{recursive:true,force:true,maxRetries:8,retryDelay:200});}}}
 let rl;const interrupt=()=>{rl?.close();cleanup().catch(()=>{console.error('local cleanup incomplete');process.exitCode=1;});};
 process.once('SIGINT',interrupt);process.once('SIGTERM',interrupt);
 try{await controllerUp();await boardUp();console.log('FIELD_BOARD_READY (synthetic seats only, test PIN 4826; no live install touched)');
  if(smoke){console.log('FIELD_SMOKE_LOBBY');await page.locator('#hojaMultiOpen').click();assert.ok(await page.locator('#hojaGame-hoja15').isEnabled());await page.locator('#hojaMultiPuzzle').click();await page.waitForFunction(()=>document.querySelector('#hojaMultiStatus')?.textContent.includes('명단 확인 완료'));console.log('FIELD_SMOKE_RESTART');await boardDown();await boardUp();if(display){console.log('FIELD_SMOKE_DISPLAY');await page.evaluate(()=>window.HojaMatchDisplay.open());try{await page.waitForFunction(()=>document.querySelector('#hojaDisplayStatus')?.textContent==='메인 서버 연결됨',{},{timeout:16000});}catch(e){const v=await page.evaluate(async()=>{try{const r=await fetch('/api/multigame/display',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});const j=await r.json();return {status:r.status,connection:j.connection,diagnostic:j.diagnostic};}catch{return {connection:'request_failed'};}});console.error('DISPLAY_SMOKE_DIAGNOSTIC '+JSON.stringify(v));throw e;}assert.equal(await page.locator('#hojaDisplayMatches .hoja-display-student').count(),0,'unbound display must not show other pupils');assert.ok((await page.locator('#hojaDisplayMatches').innerText()).includes('우리 반 경기 정보 확인 중'));console.log('FIELD_SMOKE_DISPLAY_CONNECTED');try{await page.locator('#hojaDisplayClose').click({timeout:10000});await page.locator('#hojaDisplayOverlay').waitFor({state:'hidden',timeout:5000});console.log('FIELD_SMOKE_DISPLAY_CLOSE_PASS');}catch(e){const info=await page.evaluate(()=>{const btn=document.querySelector('#hojaDisplayClose'),r=btn?.getBoundingClientRect(),hit=r?document.elementFromPoint(r.x+r.width/2,r.y+r.height/2):null;return {overlayHidden:document.querySelector('#hojaDisplayOverlay')?.hidden,buttonRect:r?{x:Math.round(r.x),y:Math.round(r.y),w:Math.round(r.width),h:Math.round(r.height)}:null,hitTag:hit?.tagName,hitId:hit?.id,openDialogs:[...document.querySelectorAll('dialog[open]')].map(d=>d.id),buttonDisabled:btn?.disabled};});console.error('DISPLAY_CLOSE_DIAGNOSTIC '+JSON.stringify(info));throw e;}}console.log('FIELD_BOARD_LAUNCHER_SMOKE_PASS');return;}
  rl=readline.createInterface({input:process.stdin,output:process.stdout});
  console.log('Commands: board-down / board-up / controller-down / controller-up / status / quit');
  while(!closing){const cmd=(await rl.question('p6> ')).trim();if(cmd==='quit')break;
   try{if(cmd==='board-down')await boardDown();else if(cmd==='board-up')await boardUp();else if(cmd==='controller-down')await controllerDown();else if(cmd==='controller-up')await controllerUp();else if(cmd==='status'){const s=await request('http://'+c.gameEndpoint,'/api/admin/teacher-status',c.gameToken,{});const pool=await request('http://'+c.p5Endpoint,'/v1/snapshot',c.p5Token);console.log(JSON.stringify({phase:s.phase,round:s.round,connected:s.connected,roomCount:pool.rooms.length,resultComplete:pool.rooms.some(r=>r.id===c.reservationId&&r.complete)}));}else console.log('Unknown command');}catch{console.log('Command failed; check isolated process or endpoint, do not retry setup blindly.');}
  }
 }finally{rl?.close();process.removeListener('SIGINT',interrupt);process.removeListener('SIGTERM',interrupt);await cleanup();}
}
if(require.main===module){(async()=>{verify();if(process.argv[2]==='--verify')return;if(process.argv[2]==='--self-test'){const c={p5Endpoint:'127.0.0.1:28880',gameEndpoint:'127.0.0.1:28881',studentEndpoint:'192.168.1.2:28862',p5Token:'a'.repeat(48),gameToken:'b'.repeat(48),boardToken:'c'.repeat(48),reservationId:'d'.repeat(48),serverId:'test'};validate(c);for(const v of ['0.0.0.0:28862','8.8.8.8:28862','192.168.1.02:28862','192.168.1.2:80','192.168.1.2:65536'])assert.throws(()=>validate({...c,studentEndpoint:v}));assert.throws(()=>validate({...c,boardToken:c.gameToken}));assert.throws(()=>validate({...c,p5Endpoint:'127.0.0.1:17451'}));console.log('FIELD_BOARD_CONFIG_TEST_PASS');return;}
 if(process.platform!=='win32')fail('Windows field launcher only');if(!['--config','--smoke'].includes(process.argv[2])||!process.argv[3])fail('use --config PATH outside the kit');const p=path.resolve(process.argv[3]);if(p.startsWith(kit+path.sep))fail('private config must be outside kit');const c=validate(JSON.parse(fs.readFileSync(p,'utf8')));let display=null;if(process.argv[4]){const dp=path.resolve(process.argv[4]);if(dp.startsWith(kit+path.sep))fail('display config must be outside kit');display=JSON.parse(fs.readFileSync(dp,'utf8'));if(Object.keys(display).sort().join(',')!=='certSha256,endpoint,readToken'||!endpoint(display.endpoint,true)||!hex48(display.readToken)||[c.p5Token,c.gameToken,c.boardToken,c.reservationId].includes(display.readToken)||!/^[a-f0-9]{64}$/.test(display.certSha256))fail('invalid display config');}await run(c,{smoke:process.argv[2]==='--smoke',headless:process.argv[2]==='--smoke',display});
 })().catch(()=>{console.error('P6 isolated launcher failed; no credentials printed. Check config, ports, Node 22/Playwright/Edge and private upstreams.');process.exitCode=1;});}
