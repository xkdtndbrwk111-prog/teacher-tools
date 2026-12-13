// Run only on the technician's computer with the actual two authorized USB phones.
// All game/control traffic is direct LAN. ADB is setup, process supervision and local admin only.
import {execFileSync} from 'node:child_process';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {join,resolve,dirname} from 'node:path';
import {fileURLToPath} from 'node:url';
import {tmpdir} from 'node:os';
import {randomBytes,createHash,X509Certificate,createPrivateKey,createPublicKey} from 'node:crypto';
import {createInterface} from 'node:readline/promises';
import assert from 'node:assert/strict';
const root=dirname(fileURLToPath(import.meta.url));
const argv=Object.fromEntries(process.argv.slice(2).map(v=>{const i=v.indexOf('=');if(i<1)throw Error('use key=value arguments');return [v.slice(0,i),v.slice(i+1)]}));
const allowed=['adb','pwsh','main','game','expectedP5'];for(const k of Object.keys(argv))assert.ok(allowed.includes(k),'unknown option');
for(const k of ['main','game'])assert.match(argv[k]??'',/^[A-Za-z0-9._:-]{1,128}$/,'explicit authorized device serial required');
assert.notEqual(argv.main,argv.game,'separate phones required');
assert.match(argv.expectedP5??'',/^[a-f0-9]{40}$/,'exact artifact source commit required');
const sha=b=>createHash('sha256').update(b).digest('hex');
const files=['p5-android-arm64','game-android-arm64','field-admin-android-arm64','P5_SOURCE_COMMIT','GAME_SOURCE_COMMIT','NOT-RELEASE.txt','FIELD_LAN_TEST_PLAN.md','field-lan-setup.mjs'];
const manifest=new Map();
for(const line of readFileSync(join(root,'SHA256SUMS'),'utf8').trim().split(/\r?\n/)){const m=/^([a-f0-9]{64}) [ *]([A-Za-z0-9_.-]+)$/.exec(line);assert.ok(m&&files.includes(m[2])&&!manifest.has(m[2]),'bad manifest');manifest.set(m[2],m[1])}
assert.equal(manifest.size,files.length);
for(const f of files)assert.equal(sha(readFileSync(join(root,f))),manifest.get(f),'artifact digest mismatch: '+f);
assert.equal(readFileSync(join(root,'P5_SOURCE_COMMIT'),'utf8').trim(),argv.expectedP5);
assert.equal(readFileSync(join(root,'GAME_SOURCE_COMMIT'),'utf8').trim(),'e82f0d4fc27a2fcb0747a16094dd6fcbec8d45fc');
function adb(serial,...args){try{return execFileSync(argv.adb||'adb',['-s',serial,...args],{encoding:'utf8',timeout:30000,stdio:['ignore','pipe','pipe']}).trim()}catch{throw Error('ADB operation failed: '+args[0])}}
const shell=(serial,cmd)=>adb(serial,'shell',cmd);
function privateIP(v){const a=v.split('.').map(Number);return a.length===4&&a.every((n,i)=>Number.isInteger(n)&&n>=0&&n<=255&&String(n)===v.split('.')[i])&&(a[0]===10||a[0]===192&&a[1]===168||a[0]===172&&a[1]>=16&&a[1]<=31)}
function device(serial,model){
 assert.equal(adb(serial,'get-state'),'device','ADB authorization required');
 assert.match(shell(serial,'getprop ro.product.model'),model,'unexpected device model');
 assert.match(shell(serial,'getprop ro.product.cpu.abilist'),/\barm64-v8a\b/);
 const rows=[...shell(serial,'ip -o -4 addr show dev wlan0').matchAll(/\binet ([0-9.]+)\/\d+\b/g)].map(m=>m[1]).filter(privateIP);
 assert.equal(rows.length,1,'exactly one private wlan0 address required');
 return rows[0]
}
const mainIP=device(argv.main,/^SM-S93[1-8][A-Z0-9]*$/i),gameIP=device(argv.game,/^SM-F731[A-Z0-9]*$/i);
assert.notEqual(mainIP,gameIP);
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const temp=mkdtempSync(join(tmpdir(),'hoja-field-provision-')),remote='/data/local/tmp/hoja-field-'+randomBytes(8).toString('hex');
const made=[],owned=new Map(),rl=createInterface({input:process.stdin,output:process.stdout});
function cert(role,ip){
 const crt=join(temp,role+'.pem'),key=join(temp,role+'-key.pem');
 assert.equal(process.platform,'win32','Windows PowerShell 7 and Windows CNG required');
 const ps=join(temp,'make-cert.ps1');
 writeFileSync(ps,`param([string]$ip,[string]$crt,[string]$key)
$ErrorActionPreference='Stop'
$ec=[System.Security.Cryptography.ECDsaCng]::new(256)
try {
 $req=[System.Security.Cryptography.X509Certificates.CertificateRequest]::new('CN=isolated-hoja-field',$ec,[System.Security.Cryptography.HashAlgorithmName]::SHA256)
 $san=[System.Security.Cryptography.X509Certificates.SubjectAlternativeNameBuilder]::new()
 $san.AddIpAddress([System.Net.IPAddress]::Parse($ip))
 $req.CertificateExtensions.Add($san.Build())
 $cert=$req.CreateSelfSigned([DateTimeOffset]::UtcNow.AddMinutes(-1),[DateTimeOffset]::UtcNow.AddDays(1))
 try { [IO.File]::WriteAllText($crt,$cert.ExportCertificatePem()); [IO.File]::WriteAllText($key,$ec.ExportPkcs8PrivateKeyPem()) } finally { $cert.Dispose() }
} finally { $ec.Dispose() }
`,{mode:0o600});
 execFileSync(argv.pwsh||'pwsh',['-NoProfile','-NonInteractive','-File',ps,ip,crt,key],{stdio:'ignore',timeout:30000});
 const x=new X509Certificate(readFileSync(crt)),priv=createPrivateKey(readFileSync(key));
 assert.equal(x.checkIP(ip),ip,'certificate IP SAN mismatch');
 assert.equal(x.publicKey.asymmetricKeyType,'ec');
 assert.equal(x.publicKey.asymmetricKeyDetails.namedCurve,'prime256v1');
 assert.ok(x.publicKey.export({type:'spki',format:'der'}).equals(createPublicKey(priv).export({type:'spki',format:'der'})),'certificate key mismatch');
 assert.ok(x.verify(x.publicKey),'certificate signature invalid');
 return {crt,key,pin:sha(x.raw)}
}
function push(serial,from,to,mode){
 assert.match(to,/^[A-Za-z0-9_.-]+$/);adb(serial,'push',from,remote+'/'+to);
 const hash=shell(serial,'sha256sum '+remote+'/'+to).split(/\s+/)[0];assert.equal(hash,sha(readFileSync(from)),'device transfer digest mismatch');shell(serial,'chmod '+mode+' '+remote+'/'+to)
}
function config(name,v){const p=join(temp,name);writeFileSync(p,JSON.stringify(v),{mode:0o600});return p}
function owns(serial,pid,exe){if(!Number.isInteger(pid)||pid<2)throw Error('invalid owned PID');const result=shell(serial,'if test -d /proc/'+pid+'; then readlink /proc/'+pid+'/exe || echo UNKNOWN; else echo ABSENT; fi');if(result==='ABSENT')return false;if(result!==remote+'/'+exe)throw Error('cannot verify process ownership; refusing stop or cleanup');return true}
async function launch(serial,exe,cmd,marker){
 assert.ok(!owned.has(serial));const raw=shell(serial,'umask 077; '+cmd+' >'+remote+'/'+exe+'.log 2>&1 </dev/null & echo $!');
 assert.match(raw,/^\d+$/,'invalid process id');const pid=Number(raw);owned.set(serial,{pid,exe});
 for(let i=0;i<100;i++){if(owns(serial,pid,exe)){try{shell(serial,'grep -q '+marker+' '+remote+'/'+exe+'.log');return}catch{}}await sleep(200)}
 throw Error('owned process readiness failed: '+exe)
}
async function stop(serial){
 const p=owned.get(serial);if(!p)return;
 if(owns(serial,p.pid,p.exe)){
  shell(serial,'kill -TERM '+p.pid);
  for(let i=0;i<30&&owns(serial,p.pid,p.exe);i++)await sleep(100);
  if(owns(serial,p.pid,p.exe))shell(serial,'kill -KILL '+p.pid);
  for(let i=0;i<20&&owns(serial,p.pid,p.exe);i++)await sleep(100);
  if(owns(serial,p.pid,p.exe))throw Error('owned process did not stop')
 }
 owned.delete(serial)
}
const local=(op,args='')=>JSON.parse(shell(argv.main,remote+'/field-admin -config '+remote+'/main.json -op '+op+(args?' '+args:'')));
const mainCmd=remote+'/p5 -mode main -listen 127.0.0.1:28780 -config '+remote+'/main.json -state '+remote+'/state.json -board-config '+remote+'/board.json';
async function pair(pin){
 const c=local('pair-open','-class field-class');assert.match(c.code,/^\d{8}$/);
 console.log('Native teacher pairing: endpoint='+mainIP+':28864 certificate SHA256='+pin+' one-time code='+c.code);
 console.log('Enter this in the isolated Windows board tray. Never include this screen in shared logs.');
 await rl.question('After the native request is visible, press Enter: ');
 const pending=local('pair-pending');assert.equal(pending.classId,'field-class');assert.equal(pending.approved,false);assert.match(pending.boardId,/^[a-f0-9]{48}$/);assert.match(pending.requestId,/^[a-f0-9]{48}$/);
 console.log('Pending board ID: '+pending.boardId);
 const confirm=(await rl.question('Compare the exact board ID in the native dialog and type its last 8 characters to approve: ')).trim();
 assert.equal(confirm,pending.boardId.slice(-8),'approval cancelled');
 local('pair-approve','-class field-class -board '+pending.boardId+' -request '+pending.requestId);
 console.log('Approved. Finish Claim in the native dialog; start room from the board UI only.');
}
try{
 console.log('Verified test package manifest and two authorized ARM64 phones; no port forwarding.');
 assert.equal((await rl.question('Type FIELD to start isolated servers (no existing app/profile changes): ')).trim(),'FIELD');
 const mc=cert('main',mainIP),gc=cert('game',gameIP);
 const secret=randomBytes(32).toString('base64'),controlSecret=randomBytes(32).toString('base64'),adminToken=randomBytes(24).toString('hex');
 for(const serial of [argv.main,argv.game]){shell(serial,'mkdir -m 700 '+remote);made.push(serial)}
 for(const [serial,from,to,mode] of [[argv.main,join(root,'p5-android-arm64'),'p5','700'],[argv.main,join(root,'field-admin-android-arm64'),'field-admin','700'],[argv.game,join(root,'game-android-arm64'),'game','700'],[argv.main,mc.crt,'cert.pem','600'],[argv.main,mc.key,'key.pem','600'],[argv.game,gc.crt,'cert.pem','600'],[argv.game,gc.key,'key.pem','600']])push(serial,from,to,mode);
 const server={secret,network:'field-isolated',capacity:60,qualified:true,games:{'puzzle-bubble':60},externalUsed:0,controlEndpoint:gameIP+':28863',controlSecret,controlPin:gc.pin};
 push(argv.main,config('main.json',{adminToken,servers:{'field-game':server}}),'main.json','600');
 push(argv.main,config('board.json',{bind:mainIP+':28864',cert:remote+'/cert.pem',key:remote+'/key.pem'}),'board.json','600');
 push(argv.game,config('pool.json',{id:'field-game',network:'field-isolated',secret}),'pool.json','600');
 push(argv.game,config('control.json',{bind:gameIP+':28863',cert:remote+'/cert.pem',key:remote+'/key.pem',controlSecret,receiptDir:remote+'/receipts'}),'control.json','600');
 await launch(argv.game,'game','HOJA_STUDENT_BIND='+gameIP+':28862 HOJA_POOL_CONFIG='+remote+'/pool.json HOJA_CONTROL_CONFIG='+remote+'/control.json HOJA_RESULT_DIR='+remote+'/results HOJA_HOST_SEATS=60 '+remote+'/game serve','GO_HOST_READY');
 await launch(argv.main,'p5',mainCmd,'P5_READY');
 local('discover','-endpoint '+gameIP+':28862');
 let status=local('status');assert.equal(status.gameOnline,true);assert.equal(status.gameEligible,true);
 console.log('Direct S25 → Flip5 enrollment verified. Test host capacity 60; not a measured load result.');
 await pair(mc.pin);
 while(true){
  const cmd=(await rl.question('status | results | restart-p5 | pair | stop > ')).trim();
  if(cmd==='stop')break;
  if(cmd==='status'||cmd==='results')console.log(JSON.stringify(local(cmd)));
  else if(cmd==='restart-p5'){
   if((await rl.question('Restart only owned P5 test process? Type RESTART: ')).trim()!=='RESTART')continue;
   await stop(argv.main);await launch(argv.main,'p5',mainCmd,'P5_READY');local('discover','-endpoint '+gameIP+':28862');console.log(JSON.stringify(local('status')));
  }else if(cmd==='pair')await pair(mc.pin);
 }
 console.log('Final anonymized evidence: '+JSON.stringify({state:local('status'),resultCounts:local('results')}));
}finally{
 rl.close();
 let clean=true;for(const serial of [argv.main,argv.game])try{await stop(serial)}catch{clean=false}
 if(clean){for(const serial of made)try{shell(serial,'rm -rf '+remote)}catch{clean=false}}
 rmSync(temp,{recursive:true,force:true});
 console.log(clean?'Owned test processes and temporary phone dirs cleaned.':'Cleanup incomplete: inspect only the owned temporary test directory on the affected phone.');
 if(!clean)process.exitCode=1;
}

