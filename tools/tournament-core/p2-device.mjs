// Isolated S25 candidate-core / registry verification. No production app or student data.
import {execFileSync} from 'node:child_process';
import {randomBytes,randomUUID} from 'node:crypto';
import {mkdtempSync,writeFileSync,rmSync,appendFileSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join,resolve} from 'node:path';
import {performance} from 'node:perf_hooks';
import {ServerRegistry} from './server-registry.mjs';
import {connectServer} from './lan-client.mjs';
import {procTicks,cpuPercent} from './p2-cpu.mjs';

const opt=Object.fromEntries(process.argv.slice(2).map(v=>{const p=v.indexOf('=');return [v.slice(0,p),v.slice(p+1)];}));
const {adb,serial,ip,binary,out}=opt;const seconds=Number(opt.seconds||600);
if(!adb||!serial||!ip||!binary||!out||!Number.isInteger(seconds)||seconds<60||seconds>86400||!existsSync(binary))throw Error('invalid arguments');
const secret=randomBytes(32),network='p2-test-lan',id='s25-p2',build='p2-candidate';
const suffix=randomBytes(8).toString('hex'),remote='/data/local/tmp/hoja-p2-'+suffix,local=mkdtempSync(join(tmpdir(),'hoja-p2-'));
const endpoint={ip,port:28772};const file=resolve(out);let pid=null;let initialAwake=false;const rows=[];let previousCpu=null,hz=null,interrupted=false;
process.on('SIGINT',()=>{interrupted=true;});process.on('SIGTERM',()=>{interrupted=true;});
const event=(type,data={})=>{const x={at:new Date().toISOString(),type,...data};rows.push(x);appendFileSync(file,JSON.stringify(x)+'\n');console.log(JSON.stringify(x));};
const command=(...a)=>execFileSync(adb,['-s',serial,...a],{encoding:'utf8',timeout:15000,stdio:['ignore','pipe','pipe']}).trim();
const shell=(s)=>command('shell',s);const sleep=ms=>new Promise(r=>setTimeout(r,ms));
function wakeState(){return /mWakefulness=Awake/.test(shell("dumpsys power | grep 'mWakefulness=' | head -1"));}
function sample(){
 try{const stat=shell(`cat /proc/${pid}/stat`);const up=Number(shell('cat /proc/uptime').split(' ')[0]);const current={ticks:procTicks(stat),uptime:up};const cpu=cpuPercent(previousCpu,current,hz);previousCpu=current;event('cpu_sample',{cpu_one_core_percent:cpu});}catch{event('cpu_sample',{cpu_one_core_percent:null});}
 const p=shell(`if kill -0 ${pid} 2>/dev/null; then echo alive; cat /proc/${pid}/status | grep -E '^(VmRSS|Threads):'; else echo absent; fi; cat /proc/loadavg; head -3 /proc/meminfo; dumpsys battery | head -18; dumpsys power | grep 'mWakefulness=' | head -1`);
 const safe=p.split('\n').filter(x=>/^(alive|absent|VmRSS:|Threads:|MemTotal:|MemFree:|MemAvailable:|\s*(AC powered:|USB powered:|Wireless powered:|status:|level:|temperature:|mWakefulness=)|\d+\.\d+ )/.test(x));
 event('sample',{values:safe});
}
function start(){
 const cmd=`HOME=${remote} XDG_CONFIG_HOME=${remote} HOJA_POOL_DEV_CONFIG=${remote}/pool.json ${remote}/server -role mac -ip ${ip} -port 28771 -student-port 28772 -no-open -rt-test-url http://127.0.0.1:28775 >${remote}/server.log 2>&1 & echo $!`;
 const x=shell(cmd);if(!/^\d+$/.test(x))throw Error('could not start candidate process');pid=Number(x);
}
function stop(){if(pid!==null){try{shell('kill -9 '+pid+' 2>/dev/null || true');}catch{}pid=null;}}
async function auth(reg){const t=performance.now();await connectServer(reg,endpoint,{expectedNetwork:network,expectedId:id});return Math.round((performance.now()-t)*1000)/1000;}
const registry=new ServerRegistry();registry.enroll({id,secret,capacityLimit:30});
try{
 initialAwake=wakeState();writeFileSync(join(local,'pool.json'),JSON.stringify({id,secret:secret.toString('base64'),network,build}),{mode:0o600});
 shell('mkdir -m 700 '+remote);command('push',binary,remote+'/server');shell('chmod 700 '+remote+'/server');command('push',join(local,'pool.json'),remote+'/pool.json');shell('chmod 600 '+remote+'/pool.json');
 start();await sleep(2000);hz=Number(shell('getconf CLK_TCK'));if(!Number.isFinite(hz)||hz<=0)hz=null;
 if(opt.soakOnly!=='1'){
 const wrong=new ServerRegistry();wrong.enroll({id,secret:randomBytes(32),capacityLimit:30});let wrongRejected=false;try{await auth(wrong);}catch{wrongRejected=true;}if(!wrongRejected)throw Error('wrong key accepted');event('wrong_key_rejected');
 const first=await auth(registry);let boot=registry.session(id).boot;event('authenticated',{auth_ms:first,status:registry.status()[0].status,source:'S25 candidate Go core over Wi-Fi; in-memory Node registry'});
 for(let i=0;i<3;i++){await sleep(3000);event('renewal',{auth_ms:await auth(registry),status:registry.status()[0].status});}
 stop();let disconnected=false;try{await auth(registry);}catch{disconnected=true;}if(!disconnected)throw Error('stopped server still reachable');event('forced_stop_observed');
 await sleep(16000);const stopped=registry.status()[0].status;if(stopped!=='offline')throw Error('offline status missing');event('offline_detected',{after_ms:16000,status:stopped});
 start();await sleep(2000);let retry=await auth(registry);let newBoot=registry.session(id).boot;if(boot===newBoot)throw Error('boot id unchanged');event('restart_authenticated',{auth_ms:retry,new_boot:true});
 }else{event('authenticated',{auth_ms:await auth(registry),status:registry.status()[0].status,source:'S25 candidate Go core over Wi-Fi; in-memory Node registry'});}
 shell('input keyevent 223');await sleep(3000);event('screen_off_begin',{awake:wakeState(),soak_seconds:seconds});
 const end=Date.now()+seconds*1000;let i=0,ok=0,failed=0;
 while(Date.now()<end&&!interrupted){let ms=null,error=null;try{ms=await auth(registry);ok++;}catch(e){failed++;error=e.name||'Error';}event('soak_renewal',{auth_ms:ms,error,status:registry.status()[0].status});if(i%6===0)sample();i++;await sleep(Math.min(5000,Math.max(0,end-Date.now())));}
 event(interrupted?'soak_interrupted':'soak_complete',{ok,failed,status:registry.status()[0].status,qualification_granted:false});if(interrupted)process.exitCode=130;
}catch(e){event('failure',{kind:e.name||'Error',message:String(e.message).slice(0,160)});process.exitCode=1;}
finally{stop();try{shell('rm -rf '+remote);}catch{event('cleanup_pending',{component:'device temporary directory'});}if(initialAwake){try{shell('input keyevent 224');}catch{event('cleanup_pending',{component:'screen wake'});}}rmSync(local,{recursive:true,force:true});}
