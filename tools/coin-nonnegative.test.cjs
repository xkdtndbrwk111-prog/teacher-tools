const {test}=require('node:test');
const assert=require('node:assert/strict');
const C=require('../runtime-src/system/coins.js');
const student={id:'s',name:'학생'},cls='A',at='2026-12-03T00:00:00Z';
const st=n=>({settings:{...C.DEFAULTS,enabled:true},balances:{s:n}});
test('teacher debit caps at available coins',()=>{
 for(const [balance,amount,expected] of [[3,-5,-3],[0,-2,0],[2,-2,-2],[4,-1,-1]]){
  const r=C.grant(st(balance),{cls,students:[student],amount,source:'dashboard',at});
  assert.equal(r.results[0].given,expected);assert.equal(r.results[0].balance,balance+expected);
  assert.equal(r.events.length,expected===0?0:1);
 }
});
test('solo and multi-player reject insufficient balance atomically',()=>{
 const p={id:'p',name:'다른 학생'},s=st(1);s.balances.p=0;
 assert.equal(C.spend(s,{cls,players:[student],game:'solo',charge:'x',at}).ok,false);
 assert.equal(C.spend(s,{cls,players:[student,p],game:'duo',charge:'x',at}).ok,false);
 s.balances.s=2;assert.equal(C.spend(s,{cls,players:[student],game:'solo',charge:'x',at}).events[0].amount,-2);
});
test('migration preserves original events and does not suppress school-year reset',()=>{
 const events=[{cls,id:'s',type:'grant',amount:-5,at:'2025-12-03T00:00:00Z'},{cls,id:'s',type:'grant',amount:5,source:'nonnegative-migration',at}];
 assert.equal(C.balanceOf(C.stateOf(events,cls),'s'),0);
 assert.equal(C.yearReset(events,{cls,now:new Date('2026-12-03T12:00:00')}).length,1);
});
