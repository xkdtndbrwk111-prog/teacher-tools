'use strict';
const fs=require('node:fs'),path=require('node:path'),vm=require('node:vm'),assert=require('node:assert/strict');
const {patchDashboard,patchUpdate}=require('./patch.cjs');
const [base,overlay]=process.argv.slice(2);
const runtime='local/TeacherToolsLocal',src=path.join(base,'payload',runtime),dst=path.join(overlay,runtime);
fs.mkdirSync(dst,{recursive:true});
const original=fs.readFileSync(path.join(src,'dashboard.html'),'utf8'),s=patchDashboard(original);
const update=patchUpdate(fs.readFileSync(path.join(src,'update-ui.js'),'utf8'));
const read=(from,to)=>{const a=s.indexOf(from),b=s.indexOf(to,a+from.length);assert.ok(a>=0&&b>a,from);return s.slice(a,b)};
let parsed=0;
for(const [,attr,body] of s.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script\s*>/gi)){
 if(/\bsrc=/.test(attr))continue;
 new vm.Script(body,{filename:'dashboard-inline-'+(++parsed)+'.js'});
}
assert.ok(parsed>=45);
new vm.Script(update,{filename:'update-ui.js'});
let saved=JSON.stringify(['영어']);
const c=vm.createContext({localStorage:{getItem:()=>saved},Date,Set,JSON});
vm.runInContext(read('const ttSpecialSubjectKey=','function renderWeek(d){')+
 read('function lessonAlertsDue(','const lessonAlertPreferenceKey=')+
 read('const miniLessonPlan=',' let miniLessonSession=')+
 ';globalThis.api={lessonAlertsDue,miniLessonPlan,ttSpecialLead,reload:()=>{ttSpecialSubjects=ttReadSpecialSubjects()}}',c);
const api=c.api,date='2026-11-30',clock={day:1,date,md:'11/30',minute:637,second:0},times=[['10:40','11:20']];
const week=name=>({dates:['11/30'],rows:[{label:'1교시',cells:[name]}]});
const now=t=>Date.parse(date+'T'+t+'+09:00');
assert.equal(api.ttSpecialLead(' 영어\n준비물'),3);
assert.equal(api.ttSpecialLead('수학'),2);
assert.equal(api.lessonAlertsDue(clock,week('영어'),times)[0].lead,3);
assert.equal(api.lessonAlertsDue({...clock,minute:638},week('영어'),times).length,0);
assert.equal(api.lessonAlertsDue({...clock,minute:638},week('수학'),times)[0].lead,2);
assert.equal(api.lessonAlertsDue({...clock,second:7},week('영어'),times).length,0);
assert.equal(api.lessonAlertsDue({...clock,md:'12/1'},week('영어'),times).length,0);
assert.equal(api.miniLessonPlan(clock,week('영어'),times,now('10:38:29')).locked,false);
assert.equal(api.miniLessonPlan(clock,week('영어'),times,now('10:38:30')).locked,true);
assert.equal(api.miniLessonPlan(clock,week('영어'),times,now('11:20:00')),null);
assert.equal(api.miniLessonPlan(clock,week('수학'),times,now('10:39:29')).locked,false);
assert.equal(api.miniLessonPlan(clock,week('수학'),times,now('10:39:30')).locked,true);
const p=api.miniLessonPlan(clock,week('영어'),times,now('10:37:00'));
assert.equal(p.start,now('10:40:00'));assert.equal(p.deadline,now('10:39:00'));
assert.equal(p.deadline-now('10:38:00'),60000); // existing game warning threshold
saved='[]';api.reload();assert.equal(api.ttSpecialLead('영어'),2);
assert.equal(api.miniLessonPlan(clock,week('영어'),times,now('10:38:30')).locked,false);
assert.ok(s.includes('tt-special-tag')&&s.includes('class-special-subjects-v1'));
assert.ok(s.includes('"x":-75,"y":0,"w":250,"h":176,"cols":4,'));
assert.ok(s.includes("e.data.lessonStartMs===plan.deadline"));
assert.ok(s.includes("fetch('/api/privacy/status'")&&s.includes("fetch('/api/privacy/'+action"));
assert.ok(!s.includes("fetch('/api/privacy-reset/token'"));
assert.ok(!update.includes('ttPrivacyReset')&&!update.includes('/api/privacy/'));
assert.ok(update.includes('V1.66.45')&&update.includes('교과시간 지정'));
assert.equal((s.match(/id="ttPrivacyReset"/g)||[]).length,1);
const meta=JSON.parse(fs.readFileSync(path.join(src,'release.json'),'utf8').replace(/^\uFEFF/,''));
assert.equal(meta.version,'1.66.44');assert.ok(meta.release.includes('V1.66.44-'));
meta.version='1.66.45';meta.release=meta.release.replace('V1.66.44-','V1.66.45-');
fs.writeFileSync(path.join(dst,'dashboard.html'),s);
fs.writeFileSync(path.join(dst,'update-ui.js'),update);
fs.writeFileSync(path.join(dst,'release.json'),JSON.stringify(meta,null,2)+'\n');
console.log('PASS '+parsed+' inline scripts; normal/special alert and lock boundaries, no-date/late alert guard, subject normalization, unchanged lesson time, reset routing, winter geometry and versioned notes.');
