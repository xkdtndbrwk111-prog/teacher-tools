// Sample two explicitly selected test-app processes; does not control either process.
import {execFileSync} from 'node:child_process';
import {appendFileSync} from 'node:fs';
import {procTicks,cpuPercent} from './p2-cpu.mjs';
const opt=Object.fromEntries(process.argv.slice(2).map(v=>{const p=v.indexOf('=');return [v.slice(0,p),v.slice(p+1)];}));
const {adb,serial,out}=opt,app=Number(opt.app),server=Number(opt.server),seconds=Number(opt.seconds||480);
if(!adb||!serial||!out||![app,server,seconds].every(Number.isSafeInteger)||app<1||server<1||seconds<30||seconds>3600)throw Error('invalid arguments');
const shell=s=>execFileSync(adb,['-s',serial,'shell',s],{encoding:'utf8',timeout:15000,stdio:['ignore','pipe','pipe']}).trim();
const hz=Number(shell('getconf CLK_TCK')),prev={};let interrupted=false;
process.on('SIGINT',()=>{interrupted=true;});process.on('SIGTERM',()=>{interrupted=true;});
const end=Date.now()+seconds*1000;
while(Date.now()<end&&!interrupted){
 try{
  const uptime=Number(shell('cat /proc/uptime').split(' ')[0]),processes={};
  for(const [name,pid] of Object.entries({app,server})){
   const stat=shell(`cat /proc/${pid}/stat`),status=shell(`cat /proc/${pid}/status`),curr={ticks:procTicks(stat),uptime};
   processes[name]={cpu_one_core_percent:cpuPercent(prev[name]||null,curr,hz),rss_kb:Number(status.match(/^VmRSS:\s+(\d+)/m)?.[1]||0)};prev[name]=curr;
  }
  const battery=shell('dumpsys battery'),power=shell("dumpsys power | grep 'mWakefulness=' | head -1");
  const row={at:new Date().toISOString(),type:'resource_sample',processes,battery_celsius:Number(battery.match(/temperature:\s+(\d+)/)?.[1])/10,usb_powered:/USB powered: true/.test(battery),wakefulness:power};appendFileSync(out,JSON.stringify(row)+'\n');console.log(JSON.stringify(row));
 }catch(e){console.log(JSON.stringify({type:'monitor_error',kind:e.name}));process.exitCode=1;break;}
 await new Promise(r=>setTimeout(r,Math.min(30000,Math.max(0,end-Date.now()))));
}
