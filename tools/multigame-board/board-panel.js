// Minimal native dashboard candidate. No secret, cloud, or phone URL in board JS.
// Transport injection is a future authenticated native/main-server bridge; the CI uses a local test proxy.
(()=>{'use strict';
 const A=window.HojaBoardAdmission,P=window.HojaBoardPrize,anchor=document.getElementById('openMiniGames');if(!A||!anchor||document.getElementById('hojaMultiOpen'))return;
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
 const outcome=el('section');outcome.hidden=true;outcome.id='hojaMultiOutcome';const readResult=el('button','경기 결과 확인');readResult.type='button';const resultRows=el('div'),prize=el('button','선택 상품 지급 확정');prize.type='button';prize.hidden=true;outcome.append(readResult,resultRows,prize);d.append(title,sub,msg,form,result,outcome);document.body.append(d);
 let roster=null,busy=false,creation=null,epoch=0,selectedRecord=null,prizeInputs=[],settled=false;
 function update(){use.disabled=busy||!roster;manualName.hidden=manualSeats.hidden=use.checked;start.disabled=busy||!!creation;refresh.disabled=busy||!!creation;readResult.disabled=busy;prize.disabled=busy||settled;info.textContent=roster?roster.label+' · '+roster.rows.length+'명 사용 가능':'연동 명단 없음 · 직접 입장 가능';}
 async function load(){const e=++epoch;busy=true;roster=null;use.checked=false;update();try{const r=await A.readRoster();if(e!==epoch)return;roster=r;use.checked=!!r;msg.textContent=r?'명단 확인 완료':'명단 없음 · 무료 직접 입장';}catch(err){if(e===epoch)msg.textContent=err.message+' · 직접 입장 가능';}finally{if(e===epoch){busy=false;update();}}}
 use.onchange=update;refresh.onclick=load;
 button.onclick=()=>{if(!d.open)d.showModal();if(!creation&&!busy)void load();};
 close.onclick=()=>{if(!busy)d.close();};d.addEventListener('cancel',e=>{if(busy)e.preventDefault();});
 form.onsubmit=async e=>{e.preventDefault();if(busy||creation)return;busy=true;update();result.textContent='';try{const transport=window.HojaMultigameTransport;
  const created=await A.createMatch({transport,displayedRoster:roster,options:{linked:use.checked,label:name.value,seats:Number(seats.value),expected:target.value===''?null:Number(target.value),durationMs:Number(duration.value)*1000}});
  creation=created;outcome.hidden=false;result.textContent='경기 개설 완료 · '+(created.localBinding?'학급 명단 연동':'직접 입장')+' · 참가 무료';
  // No admission fee or automatic payout. Local mapping stays in this dialog closure.
 }catch(err){result.textContent=err.message;}finally{busy=false;update();}};
 async function showResult(){if(!creation||busy||!P)return;busy=true;update();result.textContent='';try{
  const record=await P.latest({transport:window.HojaMultigameTransport,sessionId:creation.sessionId});
  selectedRecord=record;prizeInputs=[];resultRows.replaceChildren(el('h3',record.round+'라운드 종료'));
  const reasons={'time-limit':'시간 종료 · 승자 미확정','all-eliminated':'전원 탈락','last-player':'최후의 생존자','last-class':'최후의 생존 학급'};resultRows.append(el('p',reasons[record.result.reason]||record.result.reason));
  let names=null,coinEnabled=false;if(creation.localBinding){names=P.mapped(record,creation.localBinding);try{const snap=await window.TTCoins.snapshot(true);coinEnabled=snap.roster.cls===creation.localBinding.classId&&snap.seatRevision===creation.localBinding.revision&&window.TTCoins.stateOf(snap.events,snap.roster.cls).settings.enabled;settled=snap.events.some(e=>e.cls===snap.roster.cls&&e.type==='multigame-prize-settle'&&e.sessionId===creation.sessionId);}catch{}}
  for(const row of record.result.rows){const isWinner=record.result.winner?.playerId===row.id||record.result.winner?.classId===row.classId;const label=el('label',row.number+'번 '+(names?.get(row.id)?.name??'')+' · '+(isWinner?'승리':({alive:'생존',out:'탈락',support:'지원'}[row.status]||row.status)));label.style.cssText='display:flex;align-items:center;justify-content:space-between;gap:8px;margin:5px 0';if(coinEnabled&&!settled){const select=el('select');for(let i=0;i<=5;i++){const option=el('option',i+'코인');option.value=i;select.append(option);}label.append(select);prizeInputs.push({seatId:row.id,select});}resultRows.append(label);}
  prize.hidden=!coinEnabled||settled;resultRows.append(el('small',settled?'이미 상품 지급을 확정했습니다.':coinEnabled?'최종 경기로 확정할 경우에만 선택 지급하세요. 기본값 0코인.':'코인 상품 사용 안 함 · 경기 결과 확인 가능'));
 }catch(err){result.textContent=err.message;selectedRecord=null;prize.hidden=true;}finally{busy=false;update();}}
 readResult.onclick=showResult;
 prize.onclick=async()=>{if(busy||settled||!selectedRecord||!creation?.localBinding)return;const awards=prizeInputs.map(x=>({seatId:x.seatId,amount:Number(x.select.value)})).filter(a=>a.amount>0);if(!awards.length){result.textContent='지급할 상품을 선택하세요.';return;}if(!confirm('이 경기의 최종 상품으로 '+awards.length+'명에게 총 '+awards.reduce((n,a)=>n+a.amount,0)+'코인을 지급할까요? 기존 상한이 적용되며 한 경기당 한 번만 지급합니다.'))return;
  busy=true;update();try{const auth=window.ttPodo;if(!auth?.hasTeacherPin?.())throw Error('교사 공통 인증번호를 먼저 설정하세요.');const transport=window.HojaMultigameTransport,record=selectedRecord,game=creation;
   const paid=await P.settle({transport,binding:game.localBinding,selectedRecord:record,awards,authorize:()=>auth.requestCoinAccess(),stillValid:()=>d.open&&creation===game&&window.HojaMultigameTransport===transport});
   settled=true;prize.hidden=true;for(const x of prizeInputs)x.select.disabled=true;result.textContent=(paid.already?'기존 지급 확인':'상품 지급 완료')+' · 실제 지급 '+paid.receipt.results.reduce((n,r)=>n+r.given,0)+'코인';
  }catch(err){result.textContent=err.message;}finally{busy=false;update();}};
 update();
})();