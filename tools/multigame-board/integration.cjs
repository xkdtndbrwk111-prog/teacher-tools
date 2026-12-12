const assert=require('node:assert/strict'),{spawn}=require('node:child_process'),{mkdtemp,writeFile,readFile,rename,rm}=require('node:fs/promises'),{tmpdir}=require('node:os'),{join}=require('node:path'),{createHash}=require('node:crypto');
const A=require('./board-admission.js'),B=require('./board-control.js'),P=require('./board-prize.js'),C=require(process.env.HOJA_TEST_COINS);
const wait=ms=>new Promise(r=>setTimeout(r,ms)),hash=s=>createHash('sha256').update(s).digest('hex'),fixture={classId:'test-class',className:'시험반',roster:[{id:'private-1',number:3,name:'가상가'},{id:'private-2',number:7,name:'가상나'},{id:'private-3',number:9,name:'가상다'}]},seatRevision=hash(JSON.stringify(fixture));
async function until(fn,ms=20000){const end=Date.now()+ms;while(Date.now()<end){const x=await fn();if(x)return x;await wait(100);}throw Error('timeout');}
(async()=>{const dir=await mkdtemp(join(tmpdir(),'hoja-board-integration-'));let child;
try{
 const ledger=join(dir,'coins.log');await writeFile(ledger,JSON.stringify(C.encodeEvent({cls:fixture.classId,type:'setting',enabled:true,cap:5}))+'\n');
 let ready;child=spawn(process.env.HOJA_GO_HOST,['serve'],{env:{...process.env,HOJA_HOST_SEATS:'30',HOJA_RESULT_DIR:join(dir,'results')},stdio:['ignore','pipe','inherit']});let stdout='';child.stdout.on('data',b=>{stdout+=b;ready=stdout.match(/GO_HOST_READY ([^ ]+) ([a-f0-9]{48})\n/);});await until(()=>ready||child.exitCode!==null,15000);assert.ok(ready,'actual Go host startup');const base='http://'+ready[1],token=ready[2];
 async function post(path,data={},admin=false){const r=await fetch(base+'/api/'+path,{method:'POST',headers:{'Content-Type':'application/json',...(admin?{Authorization:'Bearer '+token}:{})},body:JSON.stringify(data)});const v=await r.json();if(!r.ok)throw Error(v.error||'HTTP '+r.status);return v;}
 const transport={studentBase:base+'/',status:()=>post('admin/teacher-status',{},true),setup:d=>post('admin/setup',d,true),invitations:()=>post('admin/invitations',{},true),start:(sessionId,delayMs)=>post('admin/prepare',{sessionId,delayMs},true),release:(sessionId,id)=>post('admin/release',{sessionId,id},true),results:()=>post('admin/results',{},true)};
 const response={ok:true,status:200,headers:{get:k=>k==='X-TT-Seating-Revision'?seatRevision:null},json:async()=>fixture};
 const request=async()=>response,roster=await A.readRoster({request,coins:C}),options={linked:true,expected:3,durationMs:10000};
 const created=await A.createMatch({transport,options,displayedRoster:roster,request,coins:C}),sessionId=created.sessionId;
 const [invite]=await B.invitations(transport,sessionId),entryToken=new URLSearchParams(new URL(invite.url).hash.slice(1)).get('entry');
 const available=await post('invitation',{entryToken});assert.equal(available.linked,true);assert.deepEqual(available.numbers.map(n=>n.number),[3,7,9]);assert.ok(!JSON.stringify(available).includes('private-'));
 const a=await post('join',{entryToken,number:3}),b=await post('join',{entryToken,number:7});assert.equal(a.name,'가상가');assert.equal(b.name,'가상나');
 await post('correct',{sessionId,playerToken:a.playerToken,number:9});const s=await B.status(transport,sessionId);assert.equal(s.roster.length,2);assert.ok(s.roster.some(p=>p.number===9&&p.name==='가상다'));assert.ok(!s.roster.some(p=>p.number===3));
 await B.start(transport,sessionId);await until(async()=> (await transport.status()).phase==='finished',20000);
 const record=await P.latest({transport,sessionId});assert.equal(record.result.rows.length,2);assert.equal(record.acked,false);
 const mapped=P.mapped(record,created.localBinding);assert.equal(mapped.get(a.id).studentId,'private-3');assert.equal(mapped.get(b.id).studentId,'private-2');
 let writes=0;const coins={...C,snapshot:async()=>{const raw=await readFile(ledger,'utf8');return {events:C.parse(raw),revision:hash(raw),seatRevision,roster:C.rosterOf(fixture)};},commit:async(s,rows)=>{const raw=await readFile(ledger,'utf8');assert.equal(hash(raw),s.revision);assert.equal(s.seatRevision,seatRevision);const next=raw+rows.map(e=>JSON.stringify(C.encodeEvent(e))).join('\n')+'\n';await writeFile(ledger+'.tmp',next);await rename(ledger+'.tmp',ledger);writes++;}};
 const award={transport,binding:created.localBinding,selectedRecord:record,awards:[{seatId:a.id,amount:2}],coins,authorize:async()=>()=>true};
 const paid=await P.settle(award);assert.equal(paid.receipt.results[0].id,'private-3');assert.equal(paid.receipt.results[0].given,2);
 assert.equal((await P.settle(award)).already,true);assert.equal(writes,1);assert.equal(C.stateOf((await coins.snapshot()).events,fixture.classId).balances['private-3'],2);assert.equal((await transport.results()).results[0].acked,false);
 console.log('BOARD_GO_E2E_PASS real HTTP host, linked sparse roster, correction, target-short start, durable result, actual installed coin JS with fixture CAS file, one prize, no ACK');
}finally{if(child&&child.exitCode===null){child.kill();await new Promise(r=>child.once('exit',r));}await rm(dir,{recursive:true,force:true});}})().catch(e=>{console.error(e);process.exitCode=1;});
