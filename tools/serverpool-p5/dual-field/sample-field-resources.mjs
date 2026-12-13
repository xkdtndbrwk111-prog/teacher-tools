// Read-only qualification sampler for the isolated APK or shell reference.
import assert from 'node:assert/strict';
import {execFile} from 'node:child_process';
import {promisify} from 'node:util';
import {open} from 'node:fs/promises';
import {performance} from 'node:perf_hooks';
import {pathToFileURL} from 'node:url';
const exec=promisify(execFile),pkg='kr.hoja.classroom.poolpilot22',sleep=ms=>new Promise(r=>setTimeout(r,ms));
const shellPath=/^\/data\/local\/tmp\/hoja-field-[a-f0-9]{16}\/(p5|bubble|hockey)$/;
const apkPath=/^\/data\/app\/[A-Za-z0-9_./=+~-]+\/lib\/arm64\/libhoja_(p5|game)\.so$/;
export function parseStat(raw){
 // comm may contain spaces or parentheses; trailing numeric fields follow final ).
 const m=/^(\d+) \((.*)\) (.*)$/.exec(raw.trim());if(!m)return null;
 const f=m[3].split(/\s+/),n=i=>/^\d+$/.test(f[i]??'')?Number(f[i]):NaN;
 const user=n(11),sys=n(12),start=n(19);
 if(![user,sys,start].every(Number.isSafeInteger))return null;
 return {pid:Number(m[1]),cpuTicks:user+sys,startTicks:start};
}
export function battery(raw){
 const value=k=>{const m=new RegExp('^\\s*'+k+':\\s*(-?\\d+)\\s*$','m').exec(raw);return m?Number(m[1]):null};
 const t=value('temperature'),level=value('level');
 return {batteryC:t===null||t<0||t>1000?null:t/10,batteryPct:level===null||level<0||level>100?null:level};
}
export function sampleDelta(previous,next,elapsedMs){
 if(!previous||!next||previous.pid!==next.pid||previous.startTicks!==next.startTicks||elapsedMs<=0||next.cpuTicks<previous.cpuTicks)return null;
 return Math.round((next.cpuTicks-previous.cpuTicks)*100000/elapsedMs)/100;
}
export function rss(raw){const m=/^VmRSS:\s+(\d+)\s+kB\s*$/m.exec(raw);return m?Number(m[1]):null}
export function matchesPath(mode,role,path){
 const m=(mode==='shell'?shellPath:apkPath).exec(path);if(!m)return false;
 return role==='main'?m[1]==='p5':mode==='shell'?['bubble','hockey'].includes(m[1]):m[1]==='game';
}
const quote=s=>"'"+s.replaceAll("'","'\\''")+"'";
async function main(){
 const opt=Object.fromEntries(process.argv.slice(2).map(x=>{const i=x.indexOf('=');assert.ok(i>0,'key=value required');return [x.slice(0,i),x.slice(i+1)]}));
 for(const k of Object.keys(opt))assert.ok(['adb','main','game','mode','phase','seconds','interval','out','mainDir','gameDir'].includes(k),'unknown option');
 for(const k of ['main','game'])assert.match(opt[k]??'',/^[A-Za-z0-9._:-]{1,128}$/);
 assert.notEqual(opt.main,opt.game);assert.ok(['apk','shell'].includes(opt.mode));assert.ok(['idle','bubble2','hockey2','bubble20','hockey20','bubble21','bubble22','hockey22','screenoff-idle','screenoff-bubble20','screenoff-hockey20','screenoff-bubble21','screenoff-bubble22','screenoff-hockey22'].includes(opt.phase));
 const seconds=Number(opt.seconds??180),interval=Number(opt.interval??5);assert.ok(Number.isInteger(seconds)&&seconds>=10&&seconds<=900&&Number.isInteger(interval)&&interval>=5&&interval<=30);assert.ok(opt.out);
 if(opt.mode==='shell')for(const k of ['mainDir','gameDir'])assert.match(opt[k]??'',/^\/data\/local\/tmp\/hoja-field-[a-f0-9]{16}$/);
 const adb=async(serial,...args)=>{try{return (await exec(opt.adb||'adb',['-s',serial,...args],{encoding:'utf8',timeout:12000,maxBuffer:1024*1024})).stdout.trim()}catch{return null}};
 const sh=(serial,cmd)=>adb(serial,'shell',cmd),as=(serial,cmd)=>opt.mode==='apk'?sh(serial,'run-as '+pkg+' sh -c '+quote(cmd)):sh(serial,cmd);
 const targets=[{role:'main',serial:opt.main,model:/^SM-S93[1-8][A-Z0-9]*$/i,expected:1},{role:'game',serial:opt.game,model:/^SM-F731[A-Z0-9]*$/i,expected:2}];
 for(const t of targets){
  assert.equal(await adb(t.serial,'get-state'),'device','USB authorization required');assert.match(await sh(t.serial,'getprop ro.product.model')??'',t.model,'role/model mismatch');
  if(opt.mode==='apk'){const v=await sh(t.serial,'pm path '+pkg);assert.match(v??'',/^package:\/data\/app\/[A-Za-z0-9_./=+~-]+\/base\.apk$/);t.lib=v.slice(8,-'/base.apk'.length)+'/lib/arm64/';}
  else t.lib=(t.role==='main'?opt.mainDir:opt.gameDir)+'/';
 }
 // Only candidate executable names; no argv or student/session data. Validate
 // each proc exe path before reading /proc/PID/stat and VmRSS.
 async function processes(t){
  const list=await sh(t.serial,'ps -A -o PID,NAME');if(list===null)return null;
  const ids=list.split('\n').map(l=>/^\s*(\d+)\s+(\S+)\s*$/.exec(l)).filter(Boolean).filter(m=>opt.mode==='apk'?/^(?:.*\/)?libhoja_(p5|game)\.so$/.test(m[2]):/^(?:.*\/)?(p5|bubble|hockey)$/.test(m[2])).map(m=>Number(m[1]));
  const rows=[];
  for(const pid of ids){if(!Number.isSafeInteger(pid)||pid<2)continue;const path=await as(t.serial,'readlink /proc/'+pid+'/exe');if(!path||!path.startsWith(t.lib)||!matchesPath(opt.mode,t.role,path))continue;
   const raw=await as(t.serial,'cat /proc/'+pid+'/stat');const stat=raw&&parseStat(raw);if(!stat||stat.pid!==pid)continue;
   const mem=await as(t.serial,'cat /proc/'+pid+'/status');const again=await as(t.serial,'cat /proc/'+pid+'/stat');const stable=again&&parseStat(again);if(!stable||stable.startTicks!==stat.startTicks)continue;
   rows.push({...stable,rssKiB:mem===null?null:rss(mem)});
  }
  return rows;
 }
 const fh=await open(opt.out,'wx',0o600),prev=new Map(),start=performance.now();
 let sample=0;
 try{
  await fh.writeFile(JSON.stringify({kind:'hoja-field-sample-v1',mode:opt.mode,phase:opt.phase,intervalSec:interval,durationSec:seconds,units:{cpu:'process ticks per second (not percent)',memory:'KiB',battery:'C'}})+'\n');
  while(performance.now()-start<seconds*1000){
   const now=performance.now(),data=await Promise.all(targets.map(async t=>{
    const [rows,b]=await Promise.all([processes(t),sh(t.serial,'dumpsys battery')]);
    const current=rows??[],old=prev.get(t.role),cpu=current.length===t.expected&&old?.rows.length===t.expected?current.map(x=>sampleDelta(old.rows.find(v=>v.pid===x.pid),x,now-old.at)):null;
    prev.set(t.role,{at:now,rows:current});
    // Never output PID, serial, executable path, address, or raw system dumps.
    return {role:t.role,processCount:rows===null?null:rows.length,expectedProcessCount:t.expected,validCount:rows!==null&&rows.length===t.expected,cpuTicksPerSec:cpu&&cpu.every(x=>x!==null)?cpu.reduce((a,b)=>a+b,0):null,rssKiB:current.length===t.expected&&current.every(x=>x.rssKiB!==null)?current.reduce((a,b)=>a+b.rssKiB,0):null,...battery(b??'')};
   }));
   await fh.writeFile(JSON.stringify({sample:++sample,elapsedSec:Math.round((now-start)/1000),devices:data})+'\n');
   // Missing readings are null, never fabricated; no process restart or thermal changes.
   console.log('sample '+sample+' '+data.map(x=>x.role+': '+(x.validCount?'verified processes':'process evidence unavailable')+', battery '+(x.batteryC??'unknown')).join(' | '));
   const delay=Math.min(interval*1000-(performance.now()-now),seconds*1000-(performance.now()-start));if(delay>0)await sleep(delay);
  }
 }finally{await fh.close();}
}
if(process.argv[1]&&pathToFileURL(process.argv[1]).href===import.meta.url)main().catch(()=>{console.error('Read-only sampling stopped; inspect authorized device connection and output path. No device changes made.');process.exitCode=1});
