'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const {project}=require('./project.cjs');
const html=fs.readFileSync(path.join(__dirname,'../../runtime-src/system/dashboard.html'),'utf8');
const start=html.indexOf(' const miniLessonPlan='),end=html.indexOf(' let miniLessonSession',start);
assert.ok(start>=0&&end>start);
const plan=new Function(html.slice(start,end)+';return miniLessonPlan;')();
const now=Date.parse('2026-12-16T08:55:00+09:00');
const input={scope:{school:'s1',class:'c1'},epoch:1,sequence:1,now,validUntil:now+10000,rosterRevision:'a'.repeat(64),
 clock:{date:'2026-12-16',day:3},week:{rows:[{label:'1교시',cells:['','','국어']},{label:'2교시',cells:['','','수학']}]},times:[['09:00','09:40'],['09:50','10:30']],weekConfirmed:true,timesConfirmed:true,weekDate:'2026-12-16',routineLocked:false,coinEnabled:true,enabled:true,quotes:[{gameId:'bubble',mode:'solo',coins:0},{gameId:'bubble',mode:'friends',coins:3}],warningLeadMs:60000};
const p=x=>project({...input,...x},plan);
test('actual dashboard lesson function, zero fee and explicit deadline',()=>{const v=p({});assert.equal(v.available,true);assert.equal(v.warningAt,Date.parse('2026-12-16T08:59:00+09:00'));assert.equal(v.stopAt,v.warningAt+30000);assert.equal(v.quotes[0].coins,0)});
test('confirmed week/time and Seoul date required',()=>{for(const x of [{weekConfirmed:false},{timesConfirmed:false},{weekDate:'2026-12-15'},{clock:{date:'2026-12-16',day:2}}])assert.equal(p(x).available,false)});
test('routine and teacher disable take precedence',()=>{assert.equal(p({routineLocked:true}).reason,'ROUTINE_LOCKED');assert.equal(p({enabled:false}).reason,'GAME_DISABLED');assert.equal(p({coinEnabled:false}).reason,'COINS_DISABLED')});
test('warning boundary and occupied period lock new starts',()=>{for(const t of ['08:59:00','09:10:00']){const n=Date.parse('2026-12-16T'+t+'+09:00');assert.equal(p({now:n,validUntil:n+10000}).reason,'LESSON_LOCKED')}});
test('next break opens with next lesson deadline',()=>{const n=Date.parse('2026-12-16T09:40:00+09:00');const v=p({now:n,validUntil:n+10000});assert.equal(v.available,true);assert.equal(v.warningAt,Date.parse('2026-12-16T09:49:00+09:00'))});
test('after last class or empty timetable no invented permit',()=>{const n=Date.parse('2026-12-16T10:30:00+09:00');assert.equal(p({now:n,validUntil:n+10000}).available,false);assert.equal(p({week:{rows:[]}}).available,false)});
test('invalid fee, duplicate quotes and unapproved warning rejected',()=>{for(const x of [{quotes:[{gameId:'bubble',mode:'solo',coins:-1}]},{quotes:[input.quotes[0],input.quotes[0]]},{warningLeadMs:undefined},{warningLeadMs:10000}])assert.equal(p(x).available,false)});
