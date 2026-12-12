// Runs only the verified artifact's standalone bench in the P4 debug service.
// ADB handles lifecycle and logs. This benchmark has no network clients.
import {execFileSync} from 'node:child_process';
import {appendFileSync,writeFileSync} from 'node:fs';
const opt=Object.fromEntries(process.argv.slice(2).map(x=>{const i=x.indexOf('=');return [x.slice(0,i),x.slice(i+1)];}));
const {adb,serial,out,resources}=opt,pkg='kr.hoja.serverpool.p4';if(!adb||!serial||!out||!resources)throw Error('missing arguments');
const cmd=(...a)=>execFileSync(adb,['-s',serial,...a],{encoding:'utf8',timeout:15000,stdio:['ignore','pipe','pipe']}).trim(),shell=s=>cmd('shell',s),sleep=ms=>new Promise(r=>setTimeout(r,ms));
const event=(type,data={})=>{const x={at:new Date().toISOString(),type,...data};appendFileSync(out,JSON.stringify(x)+'\n');console.log(JSON.stringify(x));};
try{
 shell(`run-as ${pkg} rm -f files/p4-telemetry.jsonl`);
 for(const n of [10,20,30]){
  shell(`run-as ${pkg} rm -f files/bench-${n}.log files/bench-${n}.exit`);shell('input keyevent 224');const startedAt=new Date().toISOString();
  shell(`am start -n ${pkg}/.TestActivity -a ${pkg}.START --ei size ${n}`);event('bench_started',{n});
  let status=null;const deadline=Date.now()+300000;while(Date.now()<deadline){try{status=shell(`run-as ${pkg} cat files/bench-${n}.exit`);break;}catch{}await sleep(2000);}
  if(status!=='0')throw Error(`benchmark ${n} exit ${status??'timeout'}`);
  const log=shell(`run-as ${pkg} cat files/bench-${n}.log`);const line=log.split('\n').find(x=>x.startsWith('GOJA_BENCH '));if(!line)throw Error(`benchmark ${n} result missing`);
  const result=JSON.parse(line.slice('GOJA_BENCH '.length));if(result.n!==n)throw Error('wrong benchmark size');event('bench_result',{n,started_at:startedAt,result});shell(`am force-stop ${pkg}`);
 }
 event('bench_complete');
}catch(e){event('failure',{message:String(e.message)});process.exitCode=1;}
finally{try{writeFileSync(resources,cmd('exec-out','run-as',pkg,'cat','files/p4-telemetry.jsonl')+'\n');}catch{event('resource_collection_failed');}try{shell(`am force-stop ${pkg}`);}catch{event('cleanup_pending');}}
