'use strict';
function patchDashboard(s){
 const one=(a,b)=>{if(s.split(a).length!==2)throw Error("dashboard anchor: "+a.slice(0,110));s=s.replace(a,b)};
 const all=(a,b,n)=>{if(s.split(a).length!==n+1)throw Error("dashboard count: "+a);s=s.split(a).join(b)};
 one("function renderWeek(d){",`const ttSpecialSubjectKey='class-special-subjects-v1';
const ttSubjectName=value=>String(value??'').split('\\n')[0].normalize('NFKC').trim();
function ttReadSpecialSubjects(){try{const a=JSON.parse(localStorage.getItem(ttSpecialSubjectKey)||'[]');return new Set(Array.isArray(a)?a.filter(x=>typeof x==='string').map(ttSubjectName).filter(Boolean).slice(0,80):[])}catch{return new Set()}}
let ttSpecialSubjects=ttReadSpecialSubjects();
function ttSpecialSubject(value){return ttSpecialSubjects.has(ttSubjectName(value))}
function ttSpecialLead(value){return ttSpecialSubject(value)?3:2}
function renderWeek(d){`);
 one("const on=current&&day===i+1&&!!x;return", "const on=current&&day===i+1&&!!x,special=ttSpecialSubject(x);return");
 one("'<span class=\"tt-subject\"'+", "'<span class=\"tt-subject'+(special?' tt-special-subject':'')+'\"'+");
 one("esc(String(x||'—').split('\\n')[0])+'</span>'+(on?", "esc(String(x||'—').split('\\n')[0])+'</span>'+(special?'<small class=\"tt-special-tag\" title=\"교과시간 · 1분 일찍 준비\">교과</small>':'')+(on?");
 one("if(rebuilt||weekEl.classList.contains('tt-week-compact'))window.applyWeekView?.();", "if(rebuilt||weekEl.classList.contains('tt-week-compact'))window.applyWeekView?.();window.ttRefreshSpecialSubjects?.();");
 one("const leads=[2]; // V1.62.4: one alert per lesson, including after lunch", "const leads=[ttSpecialLead(row.cells[clock.day-1])]; // one alert per lesson");
 one("if(lessonAlertPending.has(item.key)||previousLessonAlertHistory(clock.date).sent.includes(item.key))continue;", "if(lessonAlertPending.has(item.key)||[2,3].some(lead=>previousLessonAlertHistory(clock.date).sent.includes(clock.date+':'+item.period+':'+lead+':'+item.start)))continue;");
 one("slots.push({start,end});", "slots.push({start,end,deadline:start-(ttSpecialSubject(row.cells[day])?60000:0)});");
 one("return slot?{start:slot.start,end:slot.end,locked:now>=slot.start-30000&&now<slot.end}:null;", "return slot?{start:slot.start,end:slot.end,deadline:slot.deadline,locked:now>=slot.deadline-30000&&now<slot.end}:null;");
 one("enabled=!!plan,start=plan?.start??null;", "enabled=!!plan,start=plan?.deadline??null;");
 one("e.data.lessonStartMs===plan.start", "e.data.lessonStartMs===plan.deadline");
 one("voice2:'수업 시작 2분 전입니다.'", "voice2:'수업 시작 2분 전입니다.',voice3:'수업 시작 3분 전입니다.'");
 one("await speak(fx.voice2,manual,item)", "await speak(lead===3?fx.voice3:fx.voice2,manual,item)");
 one("b=await clip('lead2')", "b=await clip(lead===3?'lead3':'lead2')");
 one('aria-label="2분 전 안내 문장"></div></div>', 'aria-label="2분 전 안내 문장"></div><label for="voice3">지정 교과 · 수업 3분 전</label><input id="voice3" maxlength="40" aria-label="3분 전 안내 문장"></div>');
 one('선생님 녹음 (2분 전 전용 · 최대 8초)', '선생님 녹음 (최대 8초)');
 one('<button type="button" data-del="2">지우기</button></div>', '<button type="button" data-del="2">지우기</button></div><div class="settings-inline"><button type="button" data-rec="3">🎙 3분 전 녹음</button><button type="button" data-play="3">▶ 듣기</button><button type="button" data-del="3">지우기</button></div>');
 one(" v2.onchange=()=>{fx.voice2=v2.value.trim()||DEF.voice2;saveFx()};", " v2.onchange=()=>{fx.voice2=v2.value.trim()||DEF.voice2;saveFx()};const v3=$id('voice3');v3.value=fx.voice3;v3.onchange=()=>{fx.voice3=v3.value.trim()||DEF.voice3;saveFx()};");
 one("item.lead===2&&!document.hidden", "(item.lead===2||item.lead===3)&&!document.hidden");
 one("2분 전부터 화면 가장자리에 심지 불꽃", "수업 예고부터 화면 가장자리에 심지 불꽃");
 one("2분 전에 계절 효과 10초", "수업 예고 시 계절 효과 10초");
 one("알림음과 계절 효과는 매 교시 시작 2분 전에 한 번만 시작합니다.", "알림음과 계절 효과는 일반 수업 2분 전, 지정 교과 3분 전에 한 번만 시작합니다.");
 one("자동 예고는 2분 전에만 실행", "일반 수업 2분 전 · 지정 교과 3분 전");
 one("const secs=x.sec-at,one=x.sec-60,five=x.sec-300;", "const secs=x.sec-at,lead=ttSpecialLead(x.subject),alertAt=x.sec-lead*60;");
 one("   const lead5=x.n===lunchSettings.afterPeriod+1;\n", "");
 one("(lead5?'5분 예고 '+fmt(five)+' · ':'')+'1분 예고 '+fmt(one)", "lead+'분 예고 '+fmt(alertAt)");
 all("'class-periods','class-lunch-settings'", "'class-periods','class-special-subjects-v1','class-lunch-settings'",3);
 all("['lead1','lead5']", "['lead1','lead2','lead3','lead5']",4);
 one("for(let i=0;i<2;i++){if(!vals[i])", "for(let i=0;i<vals.length;i++){if(!vals[i])");
 one("delete x.voice1;delete x.voice5;delete x.voice2;", "delete x.voice1;delete x.voice5;delete x.voice2;delete x.voice3;");
 const begin=s.indexOf(" $('ttPrivacyReset').onclick=async()=>{");
 const finish=s.indexOf("\n };\n})();",begin);
 if(begin<0||finish<0||s.indexOf(" $('ttPrivacyReset').onclick=async()=>{",begin+1)>=0)throw Error("privacy anchor");
 s=s.slice(0,begin)+` const resetButton=$('ttPrivacyReset'),visibleReset=$('ttSeparateReset');
 const resetStatus=document.createElement('p');resetStatus.className='sub';resetStatus.setAttribute('role','status');
 const cancelReset=document.createElement('button');cancelReset.type='button';cancelReset.textContent='초기화 예약 취소';cancelReset.hidden=true;
 visibleReset.parentElement.append(cancelReset);visibleReset.parentElement.after(resetStatus);
 let resetBusy=false;
 async function resetRead(){const r=await fetch('/api/privacy/status',{cache:'no-store',credentials:'same-origin'});if(!r.ok)throw Error('HTTP '+r.status);return r.json()}
 function resetShow(x){visibleReset.disabled=resetBusy||!x.supported||x.queued;cancelReset.hidden=!x.queued;cancelReset.disabled=resetBusy||!x.supported;resetStatus.textContent=!x.supported?'이 실행 환경에서는 초기화를 예약할 수 없습니다.':x.queued?'예약됨 · 다음 정상 실행 시 Windows 확인창이 표시됩니다. 확인하기 전에는 삭제되지 않습니다.':'현재 교실 데이터 초기화 · 이전 복구 백업, 다운로드 영상 및 외부 파일은 보존됩니다.'}
 async function resetAction(action){if(resetBusy)return;resetBusy=true;visibleReset.disabled=cancelReset.disabled=true;
  try{let x=await resetRead();if(action&&x.supported){const r=await fetch('/api/privacy/'+action,{method:'POST',cache:'no-store',credentials:'same-origin',headers:{'X-TT-Privacy-Token':x.token}});if(!r.ok)throw Error('HTTP '+r.status);x=await r.json()}resetBusy=false;resetShow(x)}
  catch(e){resetBusy=false;visibleReset.disabled=false;cancelReset.disabled=false;resetStatus.textContent='초기화 예약 상태를 확인하지 못했습니다. 다시 시도해 주세요.'}
 }
 resetButton.onclick=()=>{if(taskBusy||resetBusy)return;if(!confirm('현재 교실의 학생·학교·좌석·코인·메모·전용 브라우저 설정 초기화를 예약할까요? 기존 복구 백업과 외부 파일은 보존되며 다음 정상 실행 시 Windows 확인창에서 최종 승인해야 삭제됩니다.'))return;if(prompt('예약하려면 "초기화"를 입력하세요.','')!=='초기화')return;void resetAction('request')};
 cancelReset.onclick=()=>{if(!taskBusy)void resetAction('cancel')};
 document.querySelector('.settings-nav')?.addEventListener('click',e=>{if(e.target.closest('[data-pane="privacy"]'))void resetAction()});
 void resetAction();`+s.slice(finish+4);
 one('"x":230,"y":0,"w":250,"h":176,"cols":4,', '"x":-75,"y":0,"w":250,"h":176,"cols":4,');
 const extra=`<style id="tt-special-subject-style">
 #week .schedule td:has(>.tt-special-tag){position:relative;padding-inline:1.08em!important}
 #week .schedule .tt-special-subject{color:inherit;font-weight:inherit}
 #week .schedule .tt-special-tag{position:absolute;inset-inline-end:.16em;top:50%;transform:translateY(-50%);display:block;margin:0;padding:0;font-size:.42em;font-weight:500;line-height:1.05;white-space:nowrap;color:inherit;opacity:.67;border:0;pointer-events:none}
 #week .schedule td.current .tt-special-tag{color:inherit;opacity:.8}
 #ttSpecialChoices{display:flex;flex-wrap:wrap;gap:8px 14px}#ttSpecialChoices label{display:inline-flex;align-items:center;gap:5px}
 </style><script>
 (()=>{const pane=document.querySelector('.settings-pane[data-pane="lesson"]');if(!pane)return;
 const section=document.createElement('section');section.className='settings-section';section.innerHTML='<h3>교과시간 지정</h3><p class="sub">선택한 과목은 수업 예고와 미니게임 종료를 1분 앞당깁니다. 시간표 시각은 바뀌지 않습니다.</p><div id="ttSpecialChoices"></div><p class="sub" id="ttSpecialInfo"></p>';pane.append(section);
 const choices=section.querySelector('#ttSpecialChoices'),info=section.querySelector('#ttSpecialInfo');let signature='';
 function ttRankSpecialSubjects(week,selected){const counts=new Map([...selected].map(name=>[name,0]));for(const row of week?.rows||[])for(const value of row.cells||[]){const name=ttSubjectName(value);if(name&&name!=='—')counts.set(name,(counts.get(name)||0)+1)}return [...counts.keys()].sort((a,b)=>counts.get(b)-counts.get(a)||a.localeCompare(b,'ko'))}
 function refresh(){const list=ttRankSpecialSubjects(lastWeek,ttSpecialSubjects);const next=JSON.stringify([list,[...ttSpecialSubjects].sort()]);if(next===signature)return;signature=next;choices.replaceChildren();
 for(const name of list){const label=document.createElement('label'),input=document.createElement('input');input.type='checkbox';input.style.width='auto';input.checked=ttSpecialSubjects.has(name);label.append(input,document.createTextNode(name));choices.append(label);
 input.onchange=()=>{const copy=new Set(ttSpecialSubjects);if(input.checked)copy.add(name);else copy.delete(name);try{localStorage.setItem(ttSpecialSubjectKey,JSON.stringify([...copy]));ttSpecialSubjects=copy;signature='';refresh();if(lastWeek)renderWeek(lastWeek)}catch{input.checked=ttSpecialSubjects.has(name);info.textContent='교과 설정 저장 실패'}}}
 info.textContent=list.length?(ttSpecialSubjects.size?'지정: '+[...ttSpecialSubjects].join(', '):'지정된 과목 없음'):'시간표가 확인되면 과목을 선택할 수 있습니다.'}
 window.ttRefreshSpecialSubjects=refresh;window.addEventListener('storage',e=>{if(e.key===ttSpecialSubjectKey||e.key===null){ttSpecialSubjects=ttReadSpecialSubjects();signature='';refresh();if(lastWeek)renderWeek(lastWeek)}});
 document.querySelector('.settings-nav')?.addEventListener('click',e=>{if(e.target.closest('[data-pane="lesson"]'))refresh()});refresh();
 })();
 </script>`;
 one("</body>",extra+"</body>");
 if(!s.includes("1.66.44"))throw Error("version missing");s=s.replaceAll("1.66.44","1.66.45");
 return s;
}
function patchUpdate(s){
 const mark="(()=>{'use strict';const p=document.querySelector('#ttUpdateNow')?.closest('.settings-section')?.parentElement;if(!p)return;";
 const i=s.indexOf(mark);if(i<0||s.indexOf(mark,i+1)>=0)throw Error("update reset anchor");
 s=s.slice(0,i)+`(()=>{'use strict';const p=document.querySelector('#ttUpdateNow')?.closest('.settings-section')?.parentElement;if(!p)return;
 const section=document.createElement('section');section.className='settings-section';section.innerHTML='<h3>최신 업데이트 내용 · V1.66.45</h3><ul style="padding-inline-start:1.25em;line-height:1.8"><li>교과시간 지정 및 시간표 강조 표시</li><li>지정 교과 알림과 미니게임 종료 1분 앞당김</li><li>데이터 초기화 메뉴 통합</li><li>겨울 소나무 배경 위치 조정</li></ul>';p.append(section);
 })();\n`;
 if(s.includes("/api/privacy/"))throw Error("privacy still in update");
 return s;
}
module.exports={patchDashboard,patchUpdate};
