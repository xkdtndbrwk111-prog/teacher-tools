/* HOJA15 LIVE v0.7-beta1 host: arcade patch + LAN bridge. Lab/beta only. */
(function(){'use strict';
const payload="/* Fixed-size progress HUD, no gameplay/physics dependency. */\n(function(g){'use strict';\nconst clamp=(n,a,b)=>Math.max(a,Math.min(b,n));\n// Native HOJA 1.5 indices: surface 0,1,2,3; cave 4. Display order only.\nfunction displayPosition(stage,progress,count=5){\n if(!Number.isInteger(stage)||stage<0||stage>=count)return null;\n const cave=count===5&&stage===4;\n const slot=count===5?[0,1,3,4,2][stage]:stage;\n if(!cave&&!Number.isFinite(progress))return null;\n return {slot,progress:cave?.5:clamp(progress,0,1),cave};\n}\n// Keep 22px height. Pack neighboring slots inside their own stage, and use a\n// count marker if the stage is too narrow for every two-digit label. Own slot\n// always stays visible; cave remains fixed at its center before packing.\nfunction packMarkers(state,self,count,left,seg){\n const gap=19,out=[];for(let i=0;i<count;i++){\n  const lo=left+i*seg+9,hi=left+(i+1)*seg-9;\n  const entries=state.map(p=>({p,pos:displayPosition(p.stage,p.progress,count)})).filter(e=>e.pos?.slot===i)\n    .map(e=>({...e.p,x:clamp(left+(i+e.pos.progress)*seg,Math.min(lo,hi),Math.max(lo,hi))})).sort((a,b)=>a.x-b.x||a.id-b.id);\n  if(!entries.length)continue;\n  const cap=Math.max(1,Math.floor(Math.max(0,hi-lo)/gap)+1);\n  let items=entries;\n  if(entries.length>cap){\n   const mine=entries.find(p=>p.id===self),others=entries.filter(p=>p.id!==self);\n   if(mine&&cap>=2){items=[mine,{id:0,count:others.length,x:others.reduce((sum,p)=>sum+p.x,0)/others.length}].sort((a,b)=>a.x-b.x||a.id-b.id)}\n   else if(mine){items=[{...mine,hiddenCount:others.length,x:(lo+hi)/2}]}\n   else items=[{id:0,count:entries.length,x:entries.reduce((sum,p)=>sum+p.x,0)/entries.length}];\n  }\n  const l=Math.min(lo,hi),h=Math.max(lo,hi);\n  for(let j=0;j<items.length;j++)items[j]={...items[j],x:Math.max(l+j*gap,items[j].x,j?items[j-1].x+gap:l)};\n  for(let j=items.length-1;j>=0;j--)items[j].x=Math.min(h-(items.length-1-j)*gap,items[j].x,j<items.length-1?items[j+1].x-gap:h);\n  out.push(...items);\n }return out;\n}\nfunction mount(score,opts={}){\n if(!score||!score.parentElement)throw Error('SCORE_HUD_NOT_FOUND');\n const doc=score.ownerDocument, host=score.parentElement;\n const canvas=doc.createElement('canvas');canvas.id='hojaClassProgress';canvas.setAttribute('role','img');canvas.setAttribute('aria-label','친구들의 실시간 맵 위치');\n Object.assign(canvas.style,{position:'absolute',height:'22px',pointerEvents:'none',zIndex:String(Math.max(0,(Number.parseInt(g.getComputedStyle(score).zIndex)||10)-1)),display:'block',borderRadius:'6px',boxSizing:'border-box'});score.insertAdjacentElement('afterend',canvas);\n let last='',state=[],self=0,count=5,drawn=0;const ctx=canvas.getContext('2d');\n function layout(){const r=score.getBoundingClientRect(),p=host.getBoundingClientRect();const sx=host.offsetWidth?p.width/host.offsetWidth:1,sy=host.offsetHeight?p.height/host.offsetHeight:1;const w=Math.max(1,Math.round(r.width/sx-12));canvas.style.left=`${(r.left-p.left)/sx+6}px`;canvas.style.top=`${(r.bottom-p.top)/sy+1}px`;canvas.style.width=w+'px';const dpr=Math.min(2,g.devicePixelRatio||1),cw=Math.round(w*dpr),ch=Math.round(22*dpr);if(canvas.width!==cw||canvas.height!==ch){canvas.width=cw;canvas.height=ch;last=''}ctx.setTransform(dpr,0,0,dpr,0,0);return w}\n function render(){if(!canvas.isConnected)return;const w=layout();const key=JSON.stringify([w,count,self,state]);if(key===last)return;last=key;drawn++;\n ctx.clearRect(0,0,w,22);ctx.fillStyle='rgba(22,31,40,.87)';ctx.beginPath();ctx.roundRect(0,0,w,22,4);ctx.fill();const left=15,right=w-15,span=Math.max(1,right-left),seg=span/count;\n ctx.font='bold 9px system-ui,sans-serif';ctx.textAlign='center';ctx.fillStyle='#d6e5eb';for(let i=0;i<count;i++){ctx.fillStyle=count===5&&i===2?'#75839a':'#98ad9c';ctx.fillRect(left+i*seg+1,13,Math.max(0,seg-2),3);ctx.fillStyle='#d9e5e5';ctx.fillText(count===5?['1','2','동굴','3','4'][i]:String(i+1),left+(i+.5)*seg,7)}\n const ordered=packMarkers(state,self,count,left,seg).sort((a,b)=>Number(a.id===self)-Number(b.id===self));\n canvas.setAttribute('aria-label','친구들의 실시간 맵 위치: '+state.map(p=>String(p.id)+'번 '+(displayPosition(p.stage,p.progress,count)?.cave?'동굴':String(p.stage+1)+'구간')).join(', '));\n for(const p of ordered){const mine=p.id===self,x=p.x;ctx.globalAlpha=mine?1:p.offline?.22:.8;ctx.fillStyle=mine?'#ffe08b':p.done?'#b9b9b9':'#9ed8ea';ctx.strokeStyle=mine?'#fff6d1':'#173642';ctx.lineWidth=mine?2:1;ctx.beginPath();ctx.roundRect(x-9,7,18,14,3);ctx.fill();ctx.stroke();ctx.font='bold 9px system-ui,sans-serif';ctx.fillStyle='#112a36';ctx.fillText(p.count?'+'+p.count:String(p.id).padStart(2,'0'),x,17);if(p.hiddenCount)ctx.fillText('+'+p.hiddenCount,x,6);if(p.event==='O'||p.event==='X'){ctx.font='bold 8px system-ui';ctx.fillStyle=p.event==='O'?'#83f2a8':'#ff9996';ctx.fillText(p.event,x,6)}ctx.globalAlpha=1}\n\n }\n const obs=typeof ResizeObserver==='function'?new ResizeObserver(()=>{last='';render()}):null;obs?.observe(score);g.addEventListener('resize',render);render();\n return {set(peers,myId,stages=5){self=myId;count=clamp(Number(stages)||5,1,20);state=peers.slice(0,30).map(p=>({id:p.id,stage:p.stage,progress:count===5&&p.stage===4?.5:p.progress,offline:!!p.offline,done:!!p.done,event:p.event||''}));render()},destroy(){obs?.disconnect();g.removeEventListener('resize',render);canvas.remove()},canvas,get draws(){return drawn}};\n}\ng.HojaProgressHUD={mount,displayPosition,packMarkers};\n})(window);\n\n/* HOJA15 LIVE v0.6 arcade hook. Injected right after `let ACTIVE_SCENE=null;`\n * inside the approved arcade (derived from v0.5 arcade.js). Reads state only\n * and drives the game's OWN pause (toggleManualPause) and OWN time-up flow\n * (startTimeUp); it adds no scoring, physics or question rule. */\n(function(){'use strict';\nlet hud=null,ghostScene=null,ghosts=new Map(),peerStates=[],myId=0,lastAnswerCount=0,event='',eventUntil=0,finalized=false,frame=0,lastHudAt=0,pausedScene=null;\nlet clock=Number(parent.HOJA_CLASSROOM_CONFIG?.remainingSec??600)*1000, teacherPhase=parent.HOJA_CLASSROOM_CONFIG?.phase||'running';\nfunction scene(){return ACTIVE_SCENE}\nfunction read(){const s=scene();if(!s?.hoja||!s.playerBody||!Number.isFinite(WORLD_W)||!RUN_STAGES?.length)return null;\n const correct=Number(s.correctQuizCount??RUN.correctQuiz??0),deaths=Number(RUN.deaths||0),now=performance.now();\n const answered=(RUN.step09History||[]).filter(q=>typeof q.correct==='boolean');\n if(answered.length<lastAnswerCount){lastAnswerCount=0;event='';eventUntil=0}\n if(answered.length>lastAnswerCount){event=answered[answered.length-1].correct?'O':'X';eventUntil=now+2500;lastAnswerCount=answered.length}\n const complete=!!(s.timeUp||(s.clear&&STAGE_INDEX===3&&s.clearTextShown&&s.timeBonusGiven));\n // The approved renderer has an independent review phase. Do not report a final score before it ends.\n const reviewDone=window.HOJA15_REVIEW_ALL_CORRECT_===true||window.HOJA15_REVIEW_ALL_CORRECT_===false;\n const quizAnswered=Math.max(correct,Number(RUN.quizAnswered||0),answered.length);\n return {seed:RUN.seed,stage:STAGE_INDEX,stages:RUN_STAGES.length,progress:Math.max(0,Math.min(1,s.playerBody.x/Math.max(1,WORLD_W))),x:Math.round(s.hoja.x),y:Math.round(s.hoja.y),flip:!!s.hoja.flipX,texture:String(s.hoja.texture?.key||'').slice(0,80),frame:String(s.hoja.frame?.name??'').slice(0,40),event:now<eventUntil?event:'',score:Number(s.score||0),correct,answered:quizAnswered,deaths,timeUp:!!s.timeUp,done:complete&&reviewDone};}\n// Teacher phase -> the game's own controls. Re-applied every tick so a new\n// stage scene inherits the teacher pause.\n// The server is authoritative even while a local quiz is open or a tab is throttled.\nfunction clockMs(){return Math.max(0,clock)}\nfunction shouldEnd(){return teacherPhase==='ending'||teacherPhase==='ended'}\nfunction control(phase,remainingSec){\n teacherPhase=phase;if(Number.isFinite(remainingSec))clock=Math.max(0,remainingSec*1000);\n const s=scene();if(!s||typeof s.toggleManualPause!=='function')return;\n if(!s.timeUp&&!(s.clear&&STAGE_INDEX===3&&s.timeBonusGiven)){\n  s.remainingMs=RUN.remainingMs=clockMs();\n  const t=document.getElementById('domTime');if(t)t.textContent=String(Math.ceil(clockMs()/1000)).padStart(3,'0');\n  document.getElementById('scoreHud')?.classList.toggle('timeLow',clockMs()<=30000);\n }\n const busy=s.clear||s.timeUp||s.dying||s.transitioning;\n if(phase==='paused'){if(!s.manualPaused&&!busy){s.toggleManualPause();pausedScene=s}return}\n if(pausedScene===s&&s.manualPaused&&!busy)s.toggleManualPause();pausedScene=null;\n if(shouldEnd()&&!busy&&typeof s.startTimeUp==='function'){\n  if(s.quizActive){s.closeQuizOverlay();s.scene.resume()}\n  if(s.manualPaused)s.toggleManualPause();s.startTimeUp();\n }\n}\nfunction clean(){for(const a of ghosts.values())a.destroy?.();ghosts.clear()}\nfunction paint(){const s=scene(),own=read();if(!own||!s?.add||!myId)return; if(!hud){const score=document.getElementById('scoreHud');if(score)hud=window.HojaProgressHUD.mount(score)}\n if(ghostScene!==s||[...ghosts.values()].some(v=>!v.scene)){clean();ghostScene=s}\n const friends=peerStates.filter(p=>p.slot!==myId&&p.seed===own.seed).map(p=>({...p,id:p.slot}));if(performance.now()-lastHudAt>=100){lastHudAt=performance.now();hud?.set([...friends,{...own,id:myId}],myId,own.stages);}\n const visible=new Set();for(const p of friends){if(p.stage!==own.stage||p.offline||p.done||!Number.isFinite(p.x)||!Number.isFinite(p.y))continue;visible.add(p.id);let sp=ghosts.get(p.id);const tex=s.textures.exists(p.texture)?p.texture:s.hoja.texture.key;\n if(!sp){sp=s.add.sprite(p.x,p.y,tex).setOrigin(s.hoja.originX,s.hoja.originY).setAlpha(.45).setDepth((s.hoja.depth||12)-1);ghosts.set(p.id,sp)}\n const f=s.textures.get(tex).has(p.frame)?p.frame:undefined;if(sp.texture.key!==tex||String(sp.frame?.name)!==String(f??sp.frame?.name))sp.setTexture(tex,f);sp.setFlipX(!!p.flip);sp.setScale(s.hoja.scaleX,s.hoja.scaleY);sp.x+=(p.x-sp.x)*.32;sp.y+=(p.y-sp.y)*.32;\n }for(const [id,sp] of ghosts)if(!visible.has(id)){sp.destroy();ghosts.delete(id)}\n}\nfunction loop(){frame=requestAnimationFrame(loop);if(document.hidden)return;paint()}\nwindow.HOJA_CLASSROOM_ARCADE={read,control,clockMs,shouldEnd,apply(peers,id){myId=id;peerStates=Array.isArray(peers)?peers:[];paint()},stop(){cancelAnimationFrame(frame);clean();hud?.destroy();hud=null},get finished(){return finalized},markFinal(){finalized=true;cancelAnimationFrame(frame);clean()}};\nwindow.addEventListener('pagehide',()=>window.HOJA_CLASSROOM_ARCADE.stop(),{once:true});frame=requestAnimationFrame(loop);\n})();\n";
function once(s,a,b){const i=s.indexOf(a);if(i<0||s.indexOf(a,i+a.length)>=0)throw Error('HOJA15_LIVE_ANCHOR:'+a.slice(0,65));return s.slice(0,i)+b+s.slice(i+a.length)}
const PHASER=new URL('vendor/phaser.min.js',location.href.replace(/[#?].*$/,'')).href;
window.HOJA_CLASSROOM_PATCH_ARCADE=function(raw){
 let s=once(raw,'let ACTIVE_SCENE=null;','let ACTIVE_SCENE=null;\n'+payload);
 s=once(s,'RUN.seed=PENDING_SEED??(1000+Math.floor(Math.random()*90000));','RUN.seed=Number(parent.HOJA_CLASSROOM_CONFIG?.seed)||PENDING_SEED||(1000+Math.floor(Math.random()*90000));');
 s=once(s,'function hojaRankShow_(scene, reason){',"function hojaRankShow_(scene, reason){\n  if(parent.HOJA_CLASSROOM_CONFIG){hojaStep09_3SetStatus_('교실 수업 회차 · 기존 GAS 랭킹 미등록');return;}");
 s=once(s,'const RUN_TIME_LIMIT_MS=600*1000;', 'const RUN_TIME_LIMIT_MS=Math.max(1000,Number(parent.HOJA_CLASSROOM_CONFIG?.remainingSec??600)*1000);');
 s=once(s,'this.remainingMs=Math.max(0,this.remainingMs-delta);','this.remainingMs=window.HOJA_CLASSROOM_ARCADE.clockMs();');
 s=once(s,'if(this.remainingMs<=0){\n      this.startTimeUp();','if(this.remainingMs<=0&&window.HOJA_CLASSROOM_ARCADE.shouldEnd()){\n      this.startTimeUp();');
 s=s.replaceAll('https://cdn.jsdelivr.net/npm/phaser@4.2.1/dist/phaser.min.js',PHASER);
 return s;
};
})();
/* HOJA15 LIVE v0.6 LAN bridge (parent page). Talks only to the classroom
 * server phone on the same origin (./live/*). No cloud transport, no Supabase,
 * no GAS ranking/statistics writes. Derived from the v0.5 host.js. */
(function(){'use strict';
const BASE=location.href.replace(/[#?].*$/,'').replace(/[^/]*$/,'');
const KEY='hoja-live-v06:'+location.pathname;
const POLL_MS=Math.max(150,Math.min(1000,Number(new URLSearchParams(location.search).get('poll'))||200));
let session=null,busy=false,final=null,finalStored=false,timer=0,lastArc=null,launched=false,phase='',remaining=0,failures=0,nextAt=0,launching=false;
const el=(t,css,txt)=>{const e=document.createElement(t);if(css)e.style.cssText=css;if(txt!=null)e.textContent=txt;return e};
let pill,veil,veilText,picker,go,launchedAt=0;
function ui(){
 if(pill)return;
 pill=el('div','position:fixed;bottom:4px;right:6px;padding:4px 10px;background:#162c38;color:#fff;font:12px system-ui;z-index:2147483600;pointer-events:none;border-radius:6px','교실 서버 연결 중');pill.id='hojaLiveStatus';
 veil=el('div','position:fixed;inset:0;z-index:2147483500;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:18px;background:rgba(6,18,34,.9);color:#fff;font:700 clamp(20px,3vw,34px) system-ui;text-align:center;padding:16px');veil.id='hojaLiveVeil';
 veilText=el('div','max-width:90vw;word-break:keep-all','교실 서버에 연결하는 중…');
 picker=el('div','display:none;grid-template-columns:repeat(6,minmax(48px,1fr));gap:10px;max-width:min(92vw,560px)');
 go=el('button','display:none;min-height:64px;padding:0 40px;font:800 28px system-ui;border-radius:16px;border:0;background:#ffd85e;color:#10253c;cursor:pointer;touch-action:manipulation','게임 시작');go.type='button';go.id='hojaLiveGo';
 go.addEventListener('click',()=>launch());
 veil.append(veilText,picker,go);document.body.append(veil,pill);
 for(const t of ['keydown','keyup','keypress'])veil.addEventListener(t,e=>e.stopPropagation());
}
function show(text,withPicker,withGo){ui();veil.style.display='flex';veilText.textContent=text;picker.style.display=withPicker?'grid':'none';go.style.display=withGo?'inline-block':'none';veil.tabIndex=-1;try{veil.focus()}catch(_){}}
function hide(){if(veil)veil.style.display='none'}
function status(t){ui();pill.textContent=t}
function mmss(s){s=Math.max(0,s|0);return String(Math.floor(s/60)).padStart(2,'0')+':'+String(s%60).padStart(2,'0')}
async function api(op,body){
 const c=new AbortController(),t=setTimeout(()=>c.abort(),4500);
 try{const res=await fetch(BASE+'live/'+op,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),cache:'no-store',signal:c.signal});
  const data=await res.json().catch(()=>({}));if(!res.ok){const e=Error(data.error||('HTTP_'+res.status));e.status=res.status;e.code=data.error;throw e}return data}
 finally{clearTimeout(t)}
}
const ERR={NUMBER_TAKEN:'이미 다른 친구가 고른 번호예요. 내 번호를 다시 확인해 주세요.',NUMBER_INVALID:'우리 반 번호 안에서 골라 주세요.',ADMISSION_CLOSED:'지금은 입장이 닫혀 있어요. 선생님께 말씀드려 주세요.',ROUND_ENDED:'이번 게임은 끝났어요.',ROUND_NOT_OPEN:'열린 게임이 없어요.'};
function choose(){
 ui();picker.replaceChildren();
 for(let n=1;n<=30;n++){const b=el('button','min-height:52px;font:800 22px system-ui;border-radius:12px;border:0;background:#ffd85e;color:#10253c;cursor:pointer;touch-action:manipulation',String(n));
  b.type='button';b.addEventListener('click',()=>joinAs(n));picker.append(b)}
 show('내 번호를 눌러 주세요',true);
}
async function joinAs(n){
 if(busy)return;busy=true;
 try{const s=await api('join',{number:n});accept(s)}
 catch(e){show(ERR[e.code]||'교실 서버에 연결하지 못했어요. 잠시 후 다시 눌러 주세요.',e.code!=='ROUND_ENDED');}
 finally{busy=false}
}
function accept(s){
 if(!s.token||!Number.isInteger(s.slot)||!Number.isInteger(s.seed))throw Error('INVALID_SESSION');
 session=s;finalStored=!!s.final;phase=s.phase;remaining=s.remainingSec|0;
 try{sessionStorage.setItem(KEY,s.token)}catch(_){}
 start();
}
async function resume(){
 let token='';try{token=sessionStorage.getItem(KEY)||''}catch(_){}
 if(!token){choose();return}
 try{accept(await api('join',{number:0,token}))}
 catch(e){if(e.status===403){try{sessionStorage.removeItem(KEY)}catch(_){}choose()}else if(e.status===404||e.status===410||e.code==='ROUND_ENDED'){closed()}else{show('교실 서버 재연결 중…');setTimeout(resume,1500)}}
}
window.HOJA_CLASSROOM_LOCAL_RPC=async(method,payload)=>{
 if(!['LIST','GET','RANK_LIST','RANK_SAVE'].includes(method))throw Error('RPC_METHOD_DENIED');
 if(!session)throw Error('LIVE_NOT_JOINED');
 return api('rpc',{token:session.token,method,payload:payload??null});
};
// The game's own student join route resolves the teacher's unit set here
// instead of Apps Script; LIST/GET then run through the normal path.
window.HOJA_CLASSROOM_JOIN_RESOLVE=async()=>{
 if(!session)throw Error('LIVE_NOT_JOINED');
 return {mode:'arcade',names:session.cartridges.slice(),season:''};
};
window.HOJA_CLASSROOM_CONFIG={get seed(){return session?.seed||0},get slot(){return session?.slot||0},get remainingSec(){return remaining},get phase(){return phase}};
// Launch only from the student's own click: the game unlocks audio and may
// open its own first-play tutorial from that gesture.
function launch(){
 if(launching||finalStored||phase!=='running')return;
 const J=window.HOJA15_JOIN;if(!J||typeof J.join!=='function'){status('게임 준비 중…');return}
 launching=true;hide();
 Promise.resolve(J.join('000000')).catch(()=>{status('게임을 다시 시작해 주세요.')}).finally(()=>{launching=false;launched=true;launchedAt=performance.now()});
}
function frameArc(){const f=document.getElementById('hqArcadeFrame');return f?.contentWindow?.HOJA_CLASSROOM_ARCADE}
function tutorialRunning(){try{return !!window.HOJA_TUTORIAL_GATE?.state?.running}catch(_){return false}}
// A student who leaves the tutorial or the arcade before playing (e.g. the
// game's own back button) gets the start button again instead of a dead end.
function inGame(){
 if(launching||tutorialRunning())return true;
 const f=document.getElementById('hqArcadeFrame');
 if(frameArc()||(f&&f.offsetParent&&f.getAttribute('srcdoc')))return true;
 if(launched&&performance.now()-launchedAt>4000)launched=false;
 return launched;
}
async function tick(){
 if(busy||!session||performance.now()<nextAt)return;busy=true;
 try{
  const arc=frameArc();
  if(arc&&lastArc&&arc!==lastArc&&(final||finalStored)){show('이번 게임 결과는 저장됐어요. 선생님 안내를 기다려 주세요.');}
  if(arc&&!(lastArc&&arc!==lastArc&&(final||finalStored)))lastArc=arc;
  let s=null;
  if(arc&&arc===lastArc&&!finalStored){s=arc.read();if(s&&s.done)final=final||s}
  const body={token:session.token};if(final&&!finalStored)body.state=final;else if(s&&(phase==='running'||phase==='paused'||phase==='ending'))body.state=s;
  const t0=performance.now();
  const c=await api('state',body);
  failures=0;phase=c.phase;remaining=c.remainingSec|0;
  if(c.finalStored&&!finalStored){finalStored=true;arc?.markFinal?.()}
  if(arc&&arc===lastArc){arc.apply(c.peers,session.slot);arc.control(phase,remaining)}
  if(phase==='lobby'){show(session.slot+'번 · 선생님이 시작하면 게임이 열려요')}
  else if(finalStored){status(session.slot+'번 · 결과 저장 완료');if(!arc)show('이번 게임 결과는 저장됐어요.')}
  else if(phase==='running'){if(inGame())hide();else show(session.slot+'번 · 게임이 시작됐어요!',false,true);status(session.slot+'번 · 남은 시간 '+mmss(remaining))}
  else if(phase==='paused'){show('선생님이 잠시 멈췄어요');status(session.slot+'번 · 일시정지')}
  else if(phase==='ending'||phase==='ended'){if(!arc)show('이번 게임은 끝났어요.');else hide();status(session.slot+'번 · 마무리 중')}
  // Adaptive pacing: slow phones/servers get fewer requests.
  const rtt=performance.now()-t0;nextAt=performance.now()+(rtt>300?POLL_MS*2:0);
 }catch(e){
  failures++;nextAt=performance.now()+Math.min(5000,POLL_MS*2**Math.min(failures,5));
  if(e.status===403){try{sessionStorage.removeItem(KEY)}catch(_){}session=null;clearInterval(timer);timer=0;choose();}
  else if(e.status===404||e.status===410||e.code==='ROUND_ENDED')closed();
  else {status('교실 서버 재연결 중…');if(failures>=3&&!finalStored){frameArc()?.control('paused',remaining);show('교실 서버 재연결 중…');}}
 }finally{busy=false}
}
// The teacher closed this round (its address is single-use): stop polling.
function closed(){
 clearInterval(timer);timer=0;try{sessionStorage.removeItem(KEY)}catch(_){}
 show(finalStored?'이번 게임 결과는 저장됐어요. 수고했어요!':'이번 게임은 끝났어요. 선생님 안내를 기다려 주세요.');
 status((session?.slot?session.slot+'번 · ':'')+'게임 종료');
}
function start(){if(timer)return;timer=setInterval(tick,POLL_MS);void tick()}
window.addEventListener('pagehide',()=>{clearInterval(timer)},{once:true});
window.HOJA_LIVE_BRIDGE={get state(){return {slot:session?.slot||0,phase,remaining,launched,finalStored,failures}}};
if(document.readyState==='loading')window.addEventListener('DOMContentLoaded',resume,{once:true});else resume();
})();
