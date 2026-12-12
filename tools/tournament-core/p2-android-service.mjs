// Isolated debug app lifecycle verification; traffic to the candidate is Wi-Fi only.
import {execFileSync} from 'node:child_process';
import {randomBytes} from 'node:crypto';
import {appendFileSync} from 'node:fs';
import {performance} from 'node:perf_hooks';
import {isIPv4} from 'node:net';
import {ServerRegistry} from './server-registry.mjs';
import {connectServer} from './lan-client.mjs';
const opt=Object.fromEntries(process.argv.slice(2).map(v=>{const p=v.indexOf('=');return [v.slice(0,p),v.slice(p+1)];}));
const {adb,serial,ip,out}=opt, seconds=Number(opt.seconds||600),pkg='kr.hoja.serverpool.p2';
if(!adb||!serial||!isIPv4(ip)||!out||!Number.isInteger(seconds)||seconds<60||seconds>3600)throw Error('invalid arguments');
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const cmd=(...args)=>execFileSync(adb,['-s',serial,...args],{encoding:'utf8',timeout:15000,stdio:['ignore','pipe','pipe']}).trim();
const shell=s=>cmd('shell',s), event=(type,data={})=>{const x={at:new Date().toISOString(),type,...data};appendFileSync(out,JSON.stringify(x)+'\n');console.log(JSON.stringify(x));};
const secret=randomBytes(32),id='s25-p2',network='p2-test-lan',registry=new ServerRegistry();registry.enroll({id,secret,capacityLimit:30});
let interrupted=false,initialAwake=false;process.on('SIGINT',()=>{interrupted=true;});process.on('SIGTERM',()=>{interrupted=true;});
const auth=async()=>{const t=performance.now();await connectServer(registry,{ip,port:28772},{expectedNetwork:network,expectedId:id});return Math.round((performance.now()-t)*1000)/1000;};
const start=()=>shell(`am start -n ${pkg}/.TestActivity -a ${pkg}.START --es ip ${ip}`);
try{
 initialAwake=/mWakefulness=Awake/.test(shell("dumpsys power | grep 'mWakefulness=' | head -1"));
 const config=JSON.stringify({id,secret:secret.toString('base64'),network,build:'p2-candidate'});
 shell(`run-as ${pkg} mkdir -p files`);
 execFileSync(adb,['-s',serial,'exec-in','run-as',pkg,'tee','files/serverpool-test-config.json'],{input:config,timeout:15000,stdio:['pipe','ignore','pipe']});
 shell(`run-as ${pkg} chmod 600 files/serverpool-test-config.json`);
 shell('input keyevent 224');start();await sleep(2500);
 let ms=await auth();let boot=registry.session(id).boot;
 const svc=shell(`dumpsys activity services ${pkg}`);if(!/isForeground=true/.test(svc))throw Error('foreground service not observed');
 event('authenticated',{auth_ms:ms,foreground:true,source:'isolated Android debug service over Wi-Fi'});
 shell(`am force-stop ${pkg}`);let rejected=false;try{await auth();}catch{rejected=true;}if(!rejected)throw Error('stopped test app still reachable');
 await sleep(16000);if(registry.status()[0].status!=='offline')throw Error('offline status missing');event('forced_stop_offline',{after_ms:16000});
 start();await sleep(2500);ms=await auth();if(registry.session(id).boot===boot)throw Error('boot id unchanged');event('restart_authenticated',{auth_ms:ms,new_boot:true});
 shell('input keyevent 223');await sleep(3000);event('screen_off_begin',{seconds,wake_lock:'bounded partial wake lock; USB powered conditions must be checked separately'});
 const end=Date.now()+seconds*1000;let ok=0,failed=0;
 while(Date.now()<end&&!interrupted){try{event('renewal',{auth_ms:await auth()});ok++;}catch(e){failed++;event('renewal_error',{kind:e.name});}await sleep(Math.min(5000,Math.max(0,end-Date.now())));}
 event(interrupted?'soak_interrupted':'soak_complete',{ok,failed,foreground:/isForeground=true/.test(shell(`dumpsys activity services ${pkg}`)),status:registry.status()[0].status});if(interrupted)process.exitCode=130;
}catch(e){event('failure',{kind:e.name,message:String(e.message).slice(0,160)});process.exitCode=1;}
finally{try{shell(`am force-stop ${pkg}`);shell(`run-as ${pkg} rm -f files/serverpool-test-config.json`);if(initialAwake)shell('input keyevent 224');}catch{event('cleanup_pending');}}
