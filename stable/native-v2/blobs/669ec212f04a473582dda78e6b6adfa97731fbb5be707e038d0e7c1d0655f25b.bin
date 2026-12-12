// Native update request controller: serialize status/token requests and keep pending requests visible.
(()=>{'use strict';
const p=window.ttAddPane?.('updates','download','업데이트');if(!p)return;
const s=document.createElement('section');s.className='settings-section';
s.innerHTML='<h3>자동 업데이트</h3><label style="display:flex;align-items:center;gap:10px;padding:8px 0;font-weight:700"><input type="checkbox" role="switch" id="ttStartupUpdate" disabled style="width:auto;accent-color:var(--accent)"> 시작할 때 자동 업데이트</label><p class="sub" id="ttStartupUpdateText">설정 확인 중…</p><p class="sub" id="ttPilotStatus" role="status" aria-live="polite">버전 확인 중…</p><p class="sub" id="ttUpdateRequest"></p><p class="sub" id="ttUpdateLast"></p><button type="button" class="accent" id="ttUpdateNow" disabled>↻ 지금 업데이트 확인</button><p class="sub">지금 최신 버전을 확인합니다. 업데이트가 있으면 다운로드·검증 후 호자보드를 자동으로 재실행합니다.</p>';p.append(s);
const q=id=>s.querySelector('#'+id),toggle=q('ttStartupUpdate'),toggleText=q('ttStartupUpdateText'),b=q('ttUpdateNow'),label=q('ttPilotStatus'),last=q('ttUpdateLast'),request=q('ttUpdateRequest');
let state=null,timer=0,serial=Promise.resolve(),intent=false,setting=false,attempt=null,requestNote='';
const busy=x=>!!x&&(x.manualQueued||['checking','installing'].includes(x.status));
const fmt=v=>{const d=new Date(v||'');return Number.isFinite(d.getTime())?d.toLocaleString('ko-KR'):''};
function show(x){state=x;const waiting=intent||setting||busy(x)||!!attempt;toggle.checked=x.autoStartup===true;toggle.disabled=waiting||!x.startupSupported;toggleText.textContent=x.startupSupported?(x.autoStartup?'켜짐 · 시작 시 자동 확인':'꺼짐 · 시작 시 확인하지 않습니다. 아래 버튼으로 확인할 수 있습니다.'):'시작 설정을 바꾸려면 실행기 업데이트가 필요합니다.';label.textContent='현재 버전: '+x.current+(x.latest?' · 확인된 버전: '+x.latest:'')+' · '+(x.message||'');last.textContent=fmt(x.checkedAt)?'마지막 서버 확인: '+fmt(x.checkedAt):'서버 확인 성공 기록이 없습니다.';request.textContent=requestNote;b.disabled=waiting||!x.manualSupported;b.textContent=x.status==='installing'?'업데이트 및 재시작 중…':waiting?'업데이트 확인 중…':'↻ 지금 업데이트 확인'}
function run(fn){const next=serial.then(fn,fn);serial=next.catch(()=>{});return next}
async function api(path,token){const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),8000);try{const r=await fetch(path,{cache:'no-store',credentials:'same-origin',signal:controller.signal,...(token?{method:'POST',headers:{'X-TT-Update-Token':token}}:{})});if(!r.ok)throw Error('HTTP '+r.status);return await r.json()}finally{clearTimeout(timeout)}}
const status=()=>api('/api/update/status');
function later(ms){clearTimeout(timer);timer=setTimeout(poll,ms)}
function settle(x){
 if(!attempt)return;
 if(busy(x)){attempt.seen=true;if(Date.now()-attempt.at>180000){requestNote='요청 처리 시간이 길어지고 있습니다. 서버 상태를 확인 중입니다.'}return}
 if(x.checkedAt&&x.checkedAt!==attempt.before){requestNote='요청 '+fmt(attempt.at)+' · 서버 확인 완료';attempt=null;return}
 if(x.status==='error'&&attempt.seen){requestNote='요청 '+fmt(attempt.at)+' · 서버 확인 또는 파일 검증 실패';attempt=null;return}
 if(Date.now()-attempt.at>12000){requestNote='요청 '+fmt(attempt.at)+' · 새 서버 확인 기록 없음. 다시 시도하거나 호자보드를 완전히 종료 후 실행해 주세요.';attempt=null}
}
function poll(){return run(async()=>{try{const x=await status();settle(x);show(x)}catch(e){label.textContent='업데이트 상태 연결 실패 ('+e.message+')';if(attempt&&Date.now()-attempt.at>180000){requestNote='업데이트 상태 확인 시간 초과';attempt=null}request.textContent=requestNote;b.disabled=!!attempt||intent||setting;toggle.disabled=true}finally{if(attempt||busy(state))later(1000)}})}
b.addEventListener('click',()=>{if(intent||setting||attempt)return;intent=true;clearTimeout(timer);const at=Date.now();requestNote='요청 '+fmt(at)+' · 실행기에 전달 중';request.textContent=requestNote;b.disabled=true;toggle.disabled=true;b.textContent='업데이트 확인 중…';
 run(async()=>{try{const x=await status();if(!x.manualSupported)throw Error('실행기 미지원');if(busy(x)){attempt={at,before:x.checkedAt,seen:true};return show(x)}attempt={at,before:x.checkedAt,seen:false};const next=await api('/api/update/apply',x.token);if(!next.manualQueued&&!busy(next)&&next.checkedAt===x.checkedAt)throw Error('실행기 요청 접수 미확인');requestNote='요청 '+fmt(at)+' · 실행기 접수';attempt.seen=busy(next);settle(next);show(next)}catch(e){attempt=null;requestNote='요청 '+fmt(at)+' · 전달 실패 ('+e.message+'). 다시 시도해 주세요.';request.textContent=requestNote}finally{intent=false;if(state)show(state);later(250)}})
});
toggle.addEventListener('change',()=>{if(intent||setting||attempt||busy(state)){if(state)show(state);return}setting=true;const want=toggle.checked;toggle.disabled=b.disabled=true;clearTimeout(timer);run(async()=>{try{const x=await status();if(!x.startupSupported||busy(x)){show(x);return}const next=await api('/api/update/auto/'+(want?'on':'off'),x.token);if(next.autoStartup!==want)throw Error('설정 불일치');show(next)}catch(e){requestNote='자동 업데이트 설정 저장 실패 ('+e.message+')'}finally{setting=false;if(state)show(state);later(250)}})});
document.querySelector('.settings-nav')?.addEventListener('click',e=>{if(e.target.closest('[data-pane="updates"]'))poll()});poll();
})();

(()=>{'use strict';const p=document.querySelector('#ttUpdateNow')?.closest('.settings-section')?.parentElement;if(!p)return;
 const section=document.createElement('section');section.className='settings-section';section.innerHTML='<h3>최신 업데이트 내용 · 최근 3개 버전</h3><div id="ttRecentChanges" data-retention="3"><h4>V1.66.75</h4><ul><li>최초 1회 수동 설치 · 이후 네이티브 실행 파일까지 서명 자동 업데이트</li><li>공통 멀티게임 메뉴와 호자게임 1.5 전광판</li><li>퍼즐버블 및 다른 멀티게임은 서버 연동 준비 중</li></ul><h4>V1.66.74</h4><ul><li>호자게임 1.5 신규 콘텐츠 기본 주소 적용</li><li>준비·입장 대기·게임 진행·결과 화면 분리</li><li>교사용 서버 설정 접기 및 게임 진행 화면 정리</li></ul><h4>V1.66.73</h4><ul><li>호자게임 콘텐츠 주소 기본 설정 및 빈 주소 복구</li><li>학년·과목·영어 출판사별 단원 선택 및 단원명 정리</li><li>닫기 버튼 상단 이동·보드 연결 해제 및 기기 변경</li></ul></div>';p.append(section);
 })();
