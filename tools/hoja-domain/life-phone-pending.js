/* Candidate-only: school survey module awaits an approved phone-server contract.
 * No cloud authentication, data store, board request, QR, or submission exists here.
 */
(()=>{
 'use strict';
 const bar=document.querySelector('#teacherScreen .prototype-mode-switch');
 const studio=document.querySelector('#teacherScreen > .studio');
 if(!bar||!studio)return;
 const surveyBase=new URL('../survey/',document.currentScript.src);
 const tab=document.createElement('button');
 tab.id='tt-life-tab';tab.type='button';tab.textContent='학급생활';tab.setAttribute('aria-pressed','false');
 bar.append(tab);
 const panel=document.createElement('section');
 panel.className='tt-life-panel';panel.setAttribute('aria-label','학급생활');
 panel.innerHTML=`<div class="life-body">
  <header class="life-header"><div><h1>학급생활</h1><p role="status" id="life-phone-status">서버폰 연동 준비 중</p></div></header>
  <section class="life-card"><h3>설문 운영</h3><p>호자보드와 서버폰의 정식 연동이 확정되면 사용할 수 있습니다. 현재는 설문 발송, 학생 접속 QR, 응답 수합 및 학생 관찰 기록·통계 조회를 사용할 수 없습니다.</p>
  <button type="button" class="life-primary" id="life-phone-send" disabled>설문 발송</button></section>
  <section class="life-card"><h3>기존 설문 문항 미리보기</h3><p>문항만 확인할 수 있습니다. 학생 선택, 응답 입력, 저장이나 전송은 하지 않습니다.</p>
  <label>설문 월 <select id="life-phone-month"></select></label><button type="button" id="life-phone-preview">문항 보기</button>
  <p id="life-phone-preview-status" role="status"></p><ol id="life-phone-questions"></ol></section></div>`;
 studio.querySelector('.student-strip').before(panel);
 const month=panel.querySelector('#life-phone-month'),list=panel.querySelector('#life-phone-questions'),preview=panel.querySelector('#life-phone-preview'),status=panel.querySelector('#life-phone-preview-status');
 for(const m of [3,4,5,6,7,9,10,11,12]){const option=document.createElement('option');option.value=String(m);option.textContent=m+'월';month.append(option)}
 let definition, generation=0;
 month.addEventListener('change',()=>{generation++;list.replaceChildren();status.textContent='선택한 월의 문항 보기를 눌러 주세요.'});
 preview.addEventListener('click',async()=>{
  const current=++generation,selected=Number(month.value);
  list.replaceChildren();status.textContent='문항 불러오는 중';
  if(!definition)definition=Promise.all([import(new URL('core.mjs',surveyBase).href),fetch(new URL('v0.2.md',surveyBase),{credentials:'omit',redirect:'error'})]).then(async ([module,response])=>{
   if(!response.ok)throw Error('문항 파일을 읽지 못했습니다.');
   return module.parseQuestions(await response.text());
  }).catch(error=>{definition=null;throw error});
  try{const questions=(await definition)[selected];if(current!==generation)return;if(!questions||questions.length!==8)throw Error('문항 구성 오류');
   for(const q of questions){const li=document.createElement('li'),title=document.createElement('strong'),body=document.createElement('p');title.textContent=q.text;body.textContent=q.body;body.style.whiteSpace='pre-wrap';li.append(title,body);list.append(li)}
   status.textContent='8문항 · 읽기 전용 미리보기';
  }catch{if(current===generation)status.textContent='문항을 불러오지 못했습니다. 다시 시도하세요.'}
 });
 tab.addEventListener('click',()=>{
  document.body.classList.add('tt-life-active');
  bar.querySelectorAll('button').forEach(b=>{b.classList.toggle('on',b===tab);b.setAttribute('aria-pressed',String(b===tab))});
 });
 const leave=event=>{const button=event.target.closest('button');if(button&&button!==tab&&document.body.classList.contains('tt-life-active')){document.body.classList.remove('tt-life-active');tab.classList.remove('on');tab.setAttribute('aria-pressed','false')}};
 bar.addEventListener('click',leave,true);
 document.querySelector('#teacherScreen>.tt-seating-submodes')?.addEventListener('click',leave,true);
})();
