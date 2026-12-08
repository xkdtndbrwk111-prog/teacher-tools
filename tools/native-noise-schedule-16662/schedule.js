// The streak is deliberately memory-only. Monotonic time avoids clock adjustments.
function ttNoiseRecordStep(r,date,t,valid,quiet,key){
 if(r.date!==date){r.date=date;r.current=0;r.best=0;r.at=null;r.key=null}
 const elapsed=r.at===null?0:t-r.at;
 if(!valid||!quiet||r.key!==key||elapsed<0||elapsed>500)r.current=0;
 else r.current+=elapsed;
 r.at=valid&&quiet?t:null;r.key=key;r.best=Math.max(r.best,r.current);return r;
}
function ttNoiseSchedulePhase(mode,minute,first,lunchStart,lunchEnd,morningStart){
 if(mode==='unknown')return 'off';
 if(mode==='lesson')return 'lesson';
 if(mode==='break'||mode==='lunch')return 'break';
 if(Number.isFinite(first)&&minute>=lunchStart&&minute<lunchEnd)return 'break';
 if(Number.isFinite(first)&&minute>=morningStart&&minute<first)return 'morning';
 return 'off';
}
// Injected within the existing noise widget closure.
const scheduleKey=KEY+'-schedule-v1',scheduleDefaults={enabled:false,lesson:'normal',break:'group',morning:'off',morningStart:'08:30'};
let noiseSchedule={...scheduleDefaults};
try{const saved=JSON.parse(localStorage.getItem(scheduleKey)||'null');if(saved&&typeof saved==='object'){for(const k of ['lesson','break','morning'])if(typeof saved[k]==='string')noiseSchedule[k]=saved[k];noiseSchedule.enabled=saved.enabled===true;if(/^([01]\d|2[0-3]):[0-5]\d$/.test(saved.morningStart))noiseSchedule.morningStart=saved.morningStart}}catch{}
const record={date:seoulClock().date,current:0,best:0,at:null,key:null};let recordDate=record.date,recordSecond=-1,recordText='';
const recordView=q('ttNoiseRecords');
function drawNoiseRecord(){const now=Math.floor(record.current/1000),best=Math.floor(record.best/1000),key=now+':'+best;if(key===recordText)return;recordText=key;q('ttNoiseCurrent').textContent=now+'초';q('ttNoiseBest').textContent=best+'초'}
function noiseRecordSample(t,valid,quiet){ttNoiseRecordStep(record,recordDate,t,valid,quiet,selectedMode+':'+threshold.value);drawNoiseRecord()}
function noiseRecordReset(){noiseRecordSample(performance.now(),false,false)}
const scheduleUI=document.createElement('fieldset');scheduleUI.id='ttNoiseSchedule';
scheduleUI.innerHTML='<legend>시간표 자동 연동</legend><label class="tt-noise-auto-toggle"><input id="ttNoiseScheduleEnabled" type="checkbox"> 시간표에 맞춰 자동 측정</label><label>수업시간<select id="ttNoiseScheduleLesson"></select></label><label>쉬는 시간 · 점심시간<select id="ttNoiseScheduleBreak"></select></label><label>아침 자습<select id="ttNoiseScheduleMorning"></select></label><label>아침 자습 시작<input type="time" id="ttNoiseMorningStart"></label><p id="ttNoiseScheduleStatus" role="status"></p><p>프리셋 또는 측정 안 함을 선택하세요. 처음 마이크 사용은 직접 허용해야 합니다.</p>';
options.append(scheduleUI);
const scheduleEnabled=q('ttNoiseScheduleEnabled'),morningStart=q('ttNoiseMorningStart'),scheduleStatus=q('ttNoiseScheduleStatus');
const scheduleSelects={lesson:q('ttNoiseScheduleLesson'),break:q('ttNoiseScheduleBreak'),morning:q('ttNoiseScheduleMorning')};
let autoArmed=false,manualPhase=null,lastPhase=null,autoOwns=false;
const mins=x=>{if(!/^([01]\d|2[0-3]):[0-5]\d$/.test(String(x||'')))return NaN;const [h,m]=x.split(':').map(Number);return h*60+m};
function refreshScheduleChoices(){
 for(const [k,el] of Object.entries(scheduleSelects)){
  const keys=Object.keys(modeConfig);if(noiseSchedule[k]!=='off'&&!Object.hasOwn(modeConfig,noiseSchedule[k]))noiseSchedule[k]='off';
  const items=[['off','측정 안 함'],...sortedModes().map(id=>[id,modeConfig[id].name])];const signature=JSON.stringify(items);
  if(el.dataset.signature!==signature){el.replaceChildren(...items.map(([id,name])=>{const o=document.createElement('option');o.value=id;o.textContent=name;return o}));el.dataset.signature=signature}
  el.value=noiseSchedule[k];el.disabled=!noiseSchedule.enabled;
 }
 scheduleEnabled.checked=noiseSchedule.enabled;morningStart.value=noiseSchedule.morningStart;morningStart.disabled=!noiseSchedule.enabled||noiseSchedule.morning==='off';
}
function phaseNow(){
 try{
  const c=seoulClock(),w=lastWeek,mode=window.ttSound?.mode?.()||'unknown';
  if(c.day<1||c.day>5||!weekAlertConfirmed||!savedPeriodTimesConfirmed()||!w||ttWeekDate(w,c.day-1)!==c.date||window.ttHouse?.schoolDay&&!window.ttHouse.schoolDay())return {date:c.date,phase:'off'};
  const times=w.rows.map(r=>{const n=Number(String(r.label).match(/\d+/)?.[0]);return String(r.cells?.[c.day-1]||'').trim()?mins(periods[n-1]?.[0]):NaN}).filter(Number.isFinite);
  if(!times.length)return {date:c.date,phase:'off'};
  const lunch=ttLunchForDate(c.date,w);
  return {date:c.date,phase:ttNoiseSchedulePhase(mode,c.minute,Math.min(...times),mins(lunch.start),mins(lunch.end),mins(noiseSchedule.morningStart))};
 }catch{return {date:seoulClock().date,phase:'off'}}
}
function saveNoiseSchedule(){try{localStorage.setItem(scheduleKey,JSON.stringify(noiseSchedule))}catch{}}
function syncNoiseSchedule(userGesture=false){
 const {date,phase}=phaseNow(),key=date+':'+phase;recordDate=date;
 if(record.date!==date)noiseRecordReset();
 if(lastPhase!==key){manualPhase=null;if(noiseSchedule.enabled){noiseRecordReset();if(active||pending)autoOwns=true}lastPhase=key}
 if(!noiseSchedule.enabled){scheduleStatus.textContent='자동 연동 꺼짐';return}
 const target=noiseSchedule[phase]||'off',names={lesson:'수업시간',break:'쉬는 시간 · 점심시간',morning:'아침 자습',off:'연동 시간 아님'};
 scheduleStatus.textContent=names[phase]+' · '+(target==='off'?'측정 안 함':modeConfig[target]?.name||'측정 안 함');
 if(manualPhase===key||card.hidden)return;
 if(target==='off'||!Object.hasOwn(modeConfig,target)){
  if((active||pending)&&autoOwns){cleanup();autoOwns=false}return;
 }
 if(selectedMode!==target&&!dragId){chooseMode(target);noiseRecordReset()}
 if(active||pending){autoOwns=true;return}
 if(!blocked()&&image&&(userGesture||(autoArmed&&micLive()))){autoOwns=true;void start()}
 else if(!active&&!pending&&!micLive())scheduleStatus.textContent+=' · 시작 버튼으로 마이크 허용';
}
function scheduleChanged(){manualPhase=null;refreshScheduleChoices();saveNoiseSchedule();syncNoiseSchedule(true)}
scheduleEnabled.addEventListener('change',()=>{noiseSchedule.enabled=scheduleEnabled.checked;autoArmed=noiseSchedule.enabled;if(!noiseSchedule.enabled)autoOwns=false;scheduleChanged()});
for(const [k,el] of Object.entries(scheduleSelects))el.addEventListener('change',()=>{noiseSchedule[k]=el.value;scheduleChanged()});
morningStart.addEventListener('change',()=>{if(Number.isFinite(mins(morningStart.value)))noiseSchedule.morningStart=morningStart.value;scheduleChanged()});
button.addEventListener('click',()=>{const p=phaseNow();manualPhase=p.date+':'+p.phase;autoArmed=true;autoOwns=false;noiseRecordReset()},true);
modes.addEventListener('click',e=>{if(e.target.closest('button')){const p=phaseNow();manualPhase=p.date+':'+p.phase;noiseRecordReset()}},true);
new MutationObserver(()=>{refreshScheduleChoices();saveNoiseSchedule()}).observe(preset,{childList:true});
refreshScheduleChoices();drawNoiseRecord();syncNoiseSchedule();
setInterval(()=>{syncNoiseSchedule();drawNoiseRecord()},1000);
