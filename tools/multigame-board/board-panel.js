// Minimal native dashboard candidate. No secret, cloud, or phone URL in board JS.
// Transport injection is a future authenticated native/main-server bridge; the CI uses a local test proxy.
(()=>{'use strict';
 const A=window.HojaBoardAdmission,anchor=document.getElementById('openMiniGames');if(!A||!anchor||document.getElementById('hojaMultiOpen'))return;
 const el=(tag,text)=>{const e=document.createElement(tag);if(text!==undefined)e.textContent=text;return e;};
 const button=el('button','멀티게임');button.type='button';button.id='hojaMultiOpen';anchor.after(button);
 const d=el('dialog');d.id='hojaMultiDialog';d.style.cssText='width:min(580px,92vw);max-height:90vh;padding:22px;border-radius:12px;background:var(--panel,#fff);color:var(--text-primary,#222);overflow:auto';
 const title=el('h2','퍼즐버블 경기 개설'),sub=el('p','참가 무료 · 시험판'),form=el('form');form.style.cssText='display:grid;gap:12px';
 const msg=el('p','학급 명단 확인 전');msg.id='hojaMultiStatus';msg.setAttribute('role','status');
 const use=el('input');use.type='checkbox';use.id='hojaMultiLinked';const linked=el('label',' 교실매니저 학생 명단 활용');linked.prepend(use);
 const info=el('p');info.id='hojaMultiRoster';const name=el('input');name.value='우리 반';name.maxLength=24;name.id='hojaMultiClass';
 function field(label,input){const l=el('label',label);l.style.display='grid';l.append(input);return l;}
 const number=(id,value,min,max)=>{const e=el('input');e.type='number';e.id=id;e.value=value;e.min=min;e.max=max;return e;};
 const seats=number('hojaMultiSeats','30',2,150),target=number('hojaMultiExpected','',2,150),duration=number('hojaMultiDuration','90',10,300);
 target.placeholder='미설정';const manualName=field('학급 이름',name),manualSeats=field('입장 가능 좌석',seats);
 const start=el('button','경기 개설'),refresh=el('button','명단 새로 고침'),close=el('button','닫기');start.type='submit';start.id='hojaMultiCreate';refresh.type=close.type='button';refresh.id='hojaMultiRefresh';
 const result=el('p');result.id='hojaMultiResult';result.setAttribute('role','status');
 form.append(linked,info,manualName,manualSeats,field('목표 입장 인원 (선택)',target),field('제한 시간 (초)',duration),start,refresh,close);
 d.append(title,sub,msg,form,result);document.body.append(d);
 let roster=null,busy=false,creation=null,epoch=0;
 function update(){use.disabled=busy||!roster;manualName.hidden=manualSeats.hidden=use.checked;start.disabled=busy||!!creation;refresh.disabled=busy||!!creation;info.textContent=roster?roster.label+' · '+roster.rows.length+'명 사용 가능':'연동 명단 없음 · 직접 입장 가능';}
 async function load(){const e=++epoch;busy=true;roster=null;use.checked=false;update();try{const r=await A.readRoster();if(e!==epoch)return;roster=r;use.checked=!!r;msg.textContent=r?'명단 확인 완료':'명단 없음 · 무료 직접 입장';}catch(err){if(e===epoch)msg.textContent=err.message+' · 직접 입장 가능';}finally{if(e===epoch){busy=false;update();}}}
 use.onchange=update;refresh.onclick=load;
 button.onclick=()=>{if(!d.open)d.showModal();if(!creation&&!busy)void load();};
 close.onclick=()=>{if(!busy)d.close();};d.addEventListener('cancel',e=>{if(busy)e.preventDefault();});
 form.onsubmit=async e=>{e.preventDefault();if(busy||creation)return;busy=true;update();result.textContent='';try{const transport=window.HojaMultigameTransport;
  const created=await A.createMatch({transport,displayedRoster:roster,options:{linked:use.checked,label:name.value,seats:Number(seats.value),expected:target.value===''?null:Number(target.value),durationMs:Number(duration.value)*1000}});
  creation=created;result.textContent='경기 개설 완료 · '+(created.localBinding?'학급 명단 연동':'직접 입장')+' · 참가 무료';
  // No coin writes or ACK; localBinding deliberately retained only in this dialog closure.
 }catch(err){result.textContent=err.message;}finally{busy=false;update();}};
 update();
})();