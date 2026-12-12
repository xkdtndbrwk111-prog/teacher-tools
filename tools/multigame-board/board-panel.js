// Minimal native dashboard candidate. No secret, cloud, or phone URL in board JS.
// Transport injection is a future authenticated native/main-server bridge; the CI uses a local test proxy.
(()=>{'use strict';
 const A=window.HojaBoardAdmission,P=window.HojaBoardPrize,B=window.HojaBoardControl,R=window.HojaBoardRecovery,anchor=document.getElementById('openMiniGames');if(!A||!anchor||document.getElementById('hojaMultiOpen'))return;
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
 form.append(linked,info,manualName,manualSeats,field('목표 입장 인원 (선택)',target),field('제한 시간 (초)',duration),start,refresh);
 const retryRestore=el('button','기존 경기 연결 다시 확인'),forgetRestore=el('button','이전 경기 연결 지우기');retryRestore.type=forgetRestore.type='button';retryRestore.hidden=forgetRestore.hidden=true;const footer=el('div');footer.append(retryRestore,forgetRestore,close);
 const lobby=el('section');lobby.hidden=true;lobby.id='hojaMultiLobby';const phase=el('p'),links=el('div'),joined=el('div'),begin=el('button','경기 시작 (3초 후)'),reload=el('button','입장 현황 확인');begin.type=reload.type='button';begin.id='hojaMultiStart';reload.id='hojaMultiReload';phase.id='hojaMultiPhase';joined.id='hojaMultiJoined';links.id='hojaMultiLinks';lobby.append(el('h3','학생 입장'),phase,links,joined,begin,reload);const outcome=el('section');outcome.hidden=true;outcome.id='hojaMultiOutcome';const readResult=el('button','경기 결과 확인');readResult.type='button';const resultRows=el('div'),prize=el('button','선택 상품 지급 확정');prize.type='button';prize.hidden=true;outcome.append(readResult,resultRows,prize);d.append(title,sub,msg,form,result,lobby,outcome,footer);document.body.append(d);
 let roster=null,busy=false,creation=null,epoch=0,selectedRecord=null,prizeInputs=[],settled=false,gameTransport=null,lastStatus=null,checking=false,invitesReady=false,restoreBlocked=false,oldSession=null;
 function update(){use.disabled=busy||!roster;manualName.hidden=manualSeats.hidden=use.checked;start.disabled=busy||restoreBlocked||!!creation;refresh.disabled=busy||restoreBlocked||!!creation;retryRestore.disabled=forgetRestore.disabled=busy;close.disabled=busy;readResult.disabled=busy||checking;begin.disabled=busy||checking||!lastStatus?.admissionOpen||lastStatus?.phase!=='waiting'||lastStatus?.startAt!=null||lastStatus?.roster?.length<2;reload.disabled=busy||checking;prize.disabled=busy||settled;info.textContent=roster?roster.label+' · '+roster.rows.length+'명 사용 가능':'연동 명단 없음 · 직접 입장 가능';}
 async function load(){const e=++epoch;busy=true;roster=null;use.checked=false;update();try{const r=await A.readRoster();if(e!==epoch)return;roster=r;use.checked=!!r;msg.textContent=r?'명단 확인 완료':'명단 없음 · 무료 직접 입장';}catch(err){if(e===epoch)msg.textContent=err.message+' · 직접 입장 가능';}finally{if(e===epoch){busy=false;update();}}}
 use.onchange=update;refresh.onclick=load;
 async function resumeOrLoad(){if(busy||creation)return;busy=true;restoreBlocked=true;update();retryRestore.hidden=forgetRestore.hidden=true;oldSession=null;try{
 const transport=window.HojaMultigameTransport;
 const resumed=R?await R.restore({storage:window.localStorage,transport,readRoster:()=>A.readRoster()}):null;
 if(resumed?.kind==='restored'){
  creation=resumed.creation;gameTransport=transport;lastStatus=resumed.status;lobby.hidden=outcome.hidden=false;form.hidden=true;restoreBlocked=false;msg.textContent='기존 경기 연결 복원';result.textContent=resumed.warning||'기존 경기 연결을 복원했습니다.';
 }else if(resumed?.kind==='different-session'){
  oldSession=resumed.saved.sessionId;msg.textContent='이전 경기와 현재 서버의 경기 ID가 다릅니다.';result.textContent='다른 경기로 명단 또는 코인을 연결하지 않습니다.';retryRestore.hidden=false;forgetRestore.hidden=!resumed.canForget;
 }else{restoreBlocked=false;form.hidden=false;}
 }catch(e){msg.textContent=e.message;retryRestore.hidden=false;}finally{busy=false;update();if(creation)void checkLobby();else if(!restoreBlocked)void load();}}
 button.onclick=()=>{if(!d.open)d.showModal();if(!creation&&!busy)void resumeOrLoad();else if(creation)void checkLobby();};
 retryRestore.onclick=resumeOrLoad;
 forgetRestore.onclick=async()=>{if(busy||!oldSession||!confirm('이전 경기의 복원 정보를 지울까요? 이전 경기의 코인 상품 지급은 복원되지 않습니다.'))return;busy=true;update();try{await R.forget({storage:window.localStorage,transport:window.HojaMultigameTransport,expectedSessionId:oldSession});restoreBlocked=false;oldSession=null;retryRestore.hidden=forgetRestore.hidden=true;result.textContent='이전 경기 연결만 삭제했습니다.';}catch(e){result.textContent=e.message;}finally{busy=false;update();if(!restoreBlocked)void resumeOrLoad();}};
 close.onclick=()=>{if(!busy)d.close();};d.addEventListener('cancel',e=>{if(busy)e.preventDefault();});
 form.onsubmit=async e=>{e.preventDefault();if(busy||creation||restoreBlocked)return;busy=true;update();result.textContent='';try{const transport=window.HojaMultigameTransport;
  const created=await A.createMatch({transport,displayedRoster:roster,options:{linked:use.checked,label:name.value,seats:Number(seats.value),expected:target.value===''?null:Number(target.value),durationMs:Number(duration.value)*1000}});
  creation=created;gameTransport=transport;lobby.hidden=false;outcome.hidden=false;form.hidden=true;result.textContent='경기 개설 완료 · '+(created.localBinding?'학급 명단 연동':'직접 입장')+' · 참가 무료';
  try{R.save(window.localStorage,created);}catch{result.textContent+=' · 재시작 복원 정보 저장 실패 (현재 창에서 계속 진행 가능)';}
  // No admission fee or automatic payout. Only session and revision are stored.
 }catch(err){result.textContent=err.message;}finally{busy=false;update();if(creation)void checkLobby();}};
 async function checkLobby(){if(!creation||!B||busy||checking||!d.open)return;checking=true;update();try{if(gameTransport!==window.HojaMultigameTransport)throw Error('서버 연결이 변경되었습니다.');const s=await B.status(gameTransport,creation.sessionId);lastStatus=s;phase.textContent=(s.startAt!=null?'시작 예약됨':({waiting:'입장 대기',playing:'경기 중',finished:'경기 종료'}[s.phase]))+' · '+s.roster.length+'명 입장 / '+s.connected+'명 접속';if(!invitesReady){const list=await B.invitations(gameTransport,creation.sessionId);links.replaceChildren();for(const i of list){const a=el('a',i.classLabel+' 입장 링크');a.href=i.url;a.target='_blank';a.rel='noopener noreferrer';const c=el('button','링크 복사');c.type='button';c.onclick=async()=>{try{await navigator.clipboard.writeText(i.url);result.textContent='입장 링크 복사 완료';}catch{result.textContent='링크를 직접 복사하세요.';}};links.append(a,c);}invitesReady=true;}links.hidden=!s.admissionOpen;joined.replaceChildren();for(const p of s.roster){const row=el('div',p.number+'번 '+p.name+(p.connected?'':' (미접속)'));if(s.admissionOpen){const x=el('button','해제');x.type='button';x.onclick=async()=>{if(busy||checking||!confirm(p.number+'번 학생의 입장을 해제할까요?'))return;busy=true;update();try{await B.release(gameTransport,creation.sessionId,p.id);}catch(e){result.textContent=e.message;}finally{busy=false;update();void checkLobby();}};row.append(x);}joined.append(row);}
 }catch(e){lastStatus=null;phase.textContent=e.message;}finally{checking=false;update();}}
 reload.onclick=checkLobby;begin.onclick=async()=>{if(busy||checking||!creation)return;busy=true;update();try{await B.start(gameTransport,creation.sessionId);lastStatus=null;result.textContent='경기 시작 요청 완료';}catch(e){result.textContent=e.message;}finally{busy=false;update();void checkLobby();}};setInterval(()=>{if(d.open&&creation)void checkLobby();},1000);
 async function showResult(){if(!creation||busy||checking||!P)return;busy=true;update();result.textContent='';try{
  const record=await P.latest({transport:gameTransport,sessionId:creation.sessionId});
  selectedRecord=record;prizeInputs=[];resultRows.replaceChildren(el('h3',record.round+'라운드 종료'));
  const reasons={'time-limit':'시간 종료 · 승자 미확정','all-eliminated':'전원 탈락','last-player':'최후의 생존자','last-class':'최후의 생존 학급'};resultRows.append(el('p',reasons[record.result.reason]||record.result.reason));
  let names=null,coinEnabled=false;if(creation.localBinding){names=P.mapped(record,creation.localBinding);try{const snap=await window.TTCoins.snapshot(true);coinEnabled=snap.roster.cls===creation.localBinding.classId&&snap.seatRevision===creation.localBinding.revision&&window.TTCoins.stateOf(snap.events,snap.roster.cls).settings.enabled;settled=snap.events.some(e=>e.cls===snap.roster.cls&&e.type==='multigame-prize-settle'&&e.sessionId===creation.sessionId);}catch{}}
  for(const row of record.result.rows){const isWinner=record.result.winner?.playerId===row.id||record.result.winner?.classId===row.classId;const label=el('label',row.number+'번 '+(names?.get(row.id)?.name??'')+' · '+(isWinner?'승리':({alive:'생존',out:'탈락',support:'지원'}[row.status]||row.status)));label.style.cssText='display:flex;align-items:center;justify-content:space-between;gap:8px;margin:5px 0';if(coinEnabled&&!settled){const select=el('select');for(let i=0;i<=5;i++){const option=el('option',i+'코인');option.value=i;select.append(option);}label.append(select);prizeInputs.push({seatId:row.id,select});}resultRows.append(label);}
  prize.hidden=!coinEnabled||settled;resultRows.append(el('small',settled?'이미 상품 지급을 확정했습니다.':coinEnabled?'최종 경기로 확정할 경우에만 선택 지급하세요. 기본값 0코인.':'코인 상품 사용 안 함 · 경기 결과 확인 가능'));
 }catch(err){result.textContent=err.message;selectedRecord=null;prize.hidden=true;}finally{busy=false;update();}}
 readResult.onclick=showResult;
 prize.onclick=async()=>{if(busy||settled||!selectedRecord||!creation?.localBinding)return;const awards=prizeInputs.map(x=>({seatId:x.seatId,amount:Number(x.select.value)})).filter(a=>a.amount>0);if(!awards.length){result.textContent='지급할 상품을 선택하세요.';return;}if(!confirm('이 경기의 최종 상품으로 '+awards.length+'명에게 총 '+awards.reduce((n,a)=>n+a.amount,0)+'코인을 지급할까요? 기존 상한이 적용되며 한 경기당 한 번만 지급합니다.'))return;
  busy=true;update();try{const auth=window.ttPodo;if(!auth?.hasTeacherPin?.())throw Error('교사 공통 인증번호를 먼저 설정하세요.');const transport=gameTransport,record=selectedRecord,game=creation;
   const paid=await P.settle({transport,binding:game.localBinding,selectedRecord:record,awards,authorize:()=>auth.requestCoinAccess(),stillValid:()=>d.open&&creation===game&&window.HojaMultigameTransport===transport});
   settled=true;prize.hidden=true;for(const x of prizeInputs)x.select.disabled=true;result.textContent=(paid.already?'기존 지급 확인':'상품 지급 완료')+' · 실제 지급 '+paid.receipt.results.reduce((n,r)=>n+r.given,0)+'코인';
  }catch(err){result.textContent=err.message;}finally{busy=false;update();}};
 update();
})();