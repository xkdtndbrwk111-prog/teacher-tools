// Common game registry; reuse installed HOJA 1.5 pairing, commands and ledger.
(function(root){'use strict';
const registry=Object.freeze([
 ['hoja15','호자게임 1.5','학습형 경쟁',true],['puzzle-bubble','퍼즐버블','생존 경쟁',true],
 ['air-hockey','에어하키','득점 · 승패',false],['fish-bread','붕어빵 가게','매출 · 주문',false],
 ['infinite-stairs','무한의 계단','도달 층수',false],['dance','댄스 게임','점수 · 콤보',false]
].map(([id,label,description,enabled])=>Object.freeze({id,label,description,enabled})));
const int=(v,max)=>Number.isSafeInteger(v)&&v>=0&&v<=max;
function hojaSnapshot(state,roundId,now=Date.now()){
 const r=state?.round;if(!r||r.roundId!==roundId||!['lobby','running','paused','ending','ended'].includes(r.phase))return null;
 const rows=[],b=state.results,seen=new Set();
 // The legacy phone protocol sends final results, not per-student live progress.
 const final=r.phase==='ended'&&b?.roundId===r.roundId&&b.classId===r.classId&&Array.isArray(b.results);
 if(final)for(const p of b.results){if(!int(p.slot,30)||p.slot<1||seen.has(p.slot)||!int(p.score,Number.MAX_SAFE_INTEGER)||!int(p.answered,10000)||!int(p.correct,p.answered)||typeof p.complete!=='boolean')return null;seen.add(p.slot);rows.push({number:p.slot,score:p.score,answered:p.answered,correct:p.correct,complete:p.complete});}
 rows.sort((a,b)=>b.score-a.score||a.number-b.number);let rank=0,previous=null;for(let i=0;i<rows.length;i++){if(i===0||rows[i].score!==previous)rank=i+1;rows[i].rank=rank;previous=rows[i].score;}
 const confirmed=state.status?.peerFresh===true&&state.status?.liveSupported===true&&state.needsSync===false;
 const sec=int(r.remainingSec,3600)&&Number.isFinite(r.at)?Math.max(0,Math.round(r.remainingSec-(r.phase==='running'?Math.max(0,now-r.at)/1000:0))):null;
 return {phase:r.phase,remainingSec:sec,confirmed,final:!!final,rows,canInvite:confirmed&&['lobby','running','paused'].includes(r.phase)&&typeof r.studentUrl==='string'&&!!r.studentUrl};
}
const api={registry,hojaSnapshot};if(typeof module!=='undefined'&&module.exports){module.exports=api;return;}
const doc=root.document,open=doc.getElementById('hojaMultiOpen'),legacy=doc.getElementById('hojaCsLaunch');if(!open||!legacy||!root.HojaMatchDisplay)return;
const el=(t,v)=>{const e=doc.createElement(t);if(v!==undefined)e.textContent=v;return e;};
const choose=el('dialog');choose.id='hojaGameChooser';choose.style.cssText='width:min(680px,92vw);max-height:90vh;padding:24px;border-radius:16px;background:var(--panel,#fff);color:var(--text-primary,#222)';
const grid=el('div');grid.style.cssText='display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:12px';
const puzzleOpen=open.onclick;open.onclick=()=>{if(root.ttRoutine?.locked?.()){root.ttRoutine.open();return;}if(!choose.open)choose.showModal();};
for(const game of registry){const b=el('button');b.type='button';b.id=game.id==='puzzle-bubble'?'hojaMultiPuzzle':'hojaGame-'+game.id;b.disabled=!game.enabled;b.style.cssText='padding:16px;text-align:left;min-height:76px;white-space:normal';b.append(el('strong',game.label),el('div',game.enabled?game.description:'연결 준비 중'));b.onclick=()=>{choose.close();if(game.id==='hoja15')legacy.click();else if(game.id==='puzzle-bubble')puzzleOpen?.call(open);};grid.append(b);}
const close=el('button','닫기');close.type='button';close.onclick=()=>choose.close();choose.append(el('h2','멀티게임'),grid,close);doc.body.append(choose);
function drawHoja(container,list,size){
 if(list.length!==1||typeof root.TTQR!=='function')throw Error('QR unavailable');
 const u=new URL(list[0].url);if(!['http:','https:'].includes(u.protocol)||u.username||u.password)throw Error('Invalid student URL');
 const m=root.TTQR(u.href),n=m.length;if(n<21||n>177||!m.every(row=>Array.isArray(row)&&row.length===n))throw Error('Invalid QR');
 const unit=Math.max(1,Math.floor(size/(n+8))),cv=el('canvas');cv.width=cv.height=unit*(n+8);cv.style.cssText='max-width:100%;height:auto;image-rendering:pixelated;background:white';cv.setAttribute('aria-label','우리 반 접속 QR');
 const ctx=cv.getContext('2d');ctx.fillStyle='white';ctx.fillRect(0,0,cv.width,cv.height);ctx.fillStyle='black';for(let y=0;y<n;y++)for(let x=0;x<n;x++)if(m[y][x])ctx.fillRect((x+4)*unit,(y+4)*unit,unit,unit);container.replaceChildren(cv);
}
function showHoja(){
 const state=root.HOJA_CLASSROOM_PANEL?.state,id=state?.round?.roundId;if(!id||!hojaSnapshot(state,id))return false;
 for(const id of ['hojaCs','hojaCsStudentQr','hojaCsBoard'])doc.getElementById(id)?.classList.remove('on');
 root.HojaMatchDisplay.open(()=>{if(!doc.getElementById('hojaCs')?.classList.contains('on'))legacy.click();},()=>{
 const s=root.HOJA_CLASSROOM_PANEL?.state;if(!hojaSnapshot(s,id)?.canInvite)throw Error('입장 정보 확인 필요');return [{classLabel:'우리 반',url:s.round.studentUrl}];
 },{gameId:'hoja15',readSnapshot:()=>hojaSnapshot(root.HOJA_CLASSROOM_PANEL?.state,id),drawQR:drawHoja});return true;
}
root.HojaGameHub=Object.freeze({...api,showHoja});
 const controls=doc.querySelector('#hojaCs .active-view .control-row');if(controls){const b=el('button','전광판 다시 보기');b.id='hoja15DisplayAgain';b.type='button';b.onclick=showHoja;controls.append(b);}
})(typeof window!=='undefined'?window:globalThis);
