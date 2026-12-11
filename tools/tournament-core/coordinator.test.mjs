import test from 'node:test';import assert from 'node:assert/strict';import {Coordinator,localTransport} from './coordinator.mjs';
function fixture(){
 let now=1000, seq=0;
 const profiles=[{id:'fast',capacity:4,used:0,p95:5,p99:10,loss:0,jitter:1,authorized:true,measuredAt:now},{id:'slow',capacity:4,used:0,p95:15,p99:20,loss:0,jitter:2,authorized:true,measuredAt:now}];
 const teacher={role:'teacher',id:'t'},server=id=>({role:'server',id}),student=id=>({role:'student',id});
 const c=new Coordinator({id:'cup',owner:'t',players:['1','2','3','4'],profiles:()=>profiles,policy:{maxAgeMs:10000,p95:30,p99:50,loss:.001,jitter:10},clock:()=>now,randomize:x=>x});
 const snap=()=>c.snapshot(teacher);
 const cmd=(type,p={})=>({id:'req'+(++seq),tournament:'cup',type,revision:snap().revision,...p});
 const send=(type,p={},actor=teacher)=>c.execute(actor,cmd(type,p));
 return {c,teacher,server,student,snap,cmd,send,profiles,clock:t=>now=t};
}
function ready(f){for(const m of f.snap().matches)for(const player of m.players)f.send('ready',{match:m.id,player,generation:f.snap().generation},f.server(m.server));}
test('authorized allocation, per-student routing, prestart reassignment invalidates readiness',()=>{
 const f=fixture();f.send('allocate');ready(f);assert.equal(f.c.assignment(f.student('1')).server,'fast');
 f.profiles[0].authorized=false;f.send('allocate');assert.equal(f.c.assignment(f.student('1')).server,'slow');assert.equal(f.snap().matches[0].ready.length,0);
 assert.throws(()=>f.send('ready',{match:'1:1',player:'1',generation:1},f.server('slow')),/generation/);
 assert.throws(()=>f.send('ready',{match:'1:1',player:'1',generation:2},f.server('fast')),/forbidden/);
 assert.throws(()=>f.send('start'),/not ready/);
 assert.equal(f.c.assignment(f.student('unknown')),null);
});
test('start rechecks capacity, five-second scheduled start, locked allocation, round barrier and consolidation',()=>{
 const f=fixture();f.send('allocate');ready(f);f.profiles[0].used=1;assert.throws(()=>f.send('start'),/qualified/);f.profiles[0].used=0;
 assert.equal(f.send('start').startAt,6000);assert.throws(()=>f.send('allocate'),/locked/);
 const result={match:'1:1',winner:'1',generation:1};assert.throws(()=>f.send('result',result,f.server('fast')),/not started/);
 f.clock(6000);f.send('result',result,f.server('fast'));assert.throws(()=>f.send('advance'),/incomplete/);
 f.send('result',{match:'1:2',winner:'3',generation:1},f.server('fast'));f.send('advance');f.send('allocate');assert.deepEqual(f.snap().matches[0].players,['1','3']);assert.equal(f.snap().matches[0].server,'fast');
});
test('idempotent authenticated transport retry, conflicts and cross-tournament rejection',async()=>{
 const f=fixture(),port=localTransport(f.c,f.teacher),cmd=f.cmd('allocate'),a=await port.send(cmd);
 assert.deepEqual(await port.send(cmd),a);assert.equal(f.snap().revision,1);
 await assert.rejects(port.send({...cmd,type:'start'}),/conflict/);
 await assert.rejects(port.send({...cmd,tournament:'else'}),/envelope/);
 await assert.rejects(localTransport(f.c,f.student('1')).send(cmd),/forbidden/);
 assert.throws(()=>f.c.snapshot(f.student('1')),/forbidden/);
});
test('failed allocation is atomic and never silently degrades criteria',()=>{
 const f=fixture();f.send('allocate');ready(f);const before=f.snap();f.profiles.forEach(s=>s.p95=99);
 assert.throws(()=>f.send('allocate'),/insufficient/);assert.deepEqual(f.snap(),before);
});
