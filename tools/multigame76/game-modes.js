(function(root){'use strict';
const modes=Object.freeze({hoja15:['normal'],'puzzle-bubble':['normal','battle-royale','tournament'],'air-hockey':['normal','tournament'],'fish-bread':['normal','tournament'],'infinite-stairs':['normal','tournament'],'dance':['normal']});
const labels={'normal':'일반전','battle-royale':'배틀로얄','tournament':'토너먼트'};
function validate(game,type,rounds=1){if(!modes[game]?.includes(type)||!Number.isInteger(rounds)||(type==='battle-royale'?![1,3,5].includes(rounds):rounds!==1))throw Error('지원하지 않는 경기 유형');return {game,type,rounds};}
const api={modes,validate};if(typeof module!=='undefined'&&module.exports){module.exports=api;return;}
root.HojaGameModes=Object.freeze(api);
const doc=root.document,chooser=doc.getElementById('hojaGameChooser');if(!chooser)return;
chooser.classList.add('hoja-full-game-menu');
const style=doc.createElement('style');style.id='hoja76-full-menu-css';style.textContent=`
#hojaGameChooser{position:fixed!important;inset:0!important;width:100%!important;height:100%!important;max-width:none!important;max-height:none!important;margin:0!important;border:0!important;border-radius:0!important;box-sizing:border-box!important;padding:clamp(16px,3vw,52px)!important;overflow:auto!important;transform:none!important;background:var(--tt-modal-panel,var(--panel,#162334))!important}
#hojaGameChooser[open]{display:flex!important;flex-direction:column;gap:clamp(16px,3vh,30px);align-items:stretch}
#hojaGameChooser[hidden],#hojaGameChooser [hidden]{display:none!important}
#hojaGameChooser>h2{flex:none;font-size:clamp(26px,3vw,46px);margin:0!important;line-height:1.2}
#hojaGameChooser .hoja-mode-grid{flex:1;min-height:0;grid-template-columns:repeat(3,minmax(0,1fr))!important;grid-auto-rows:minmax(100px,1fr);gap:clamp(12px,1.5vw,26px)!important;align-content:stretch}
#hojaGameChooser .hoja-mode-grid>button{display:flex!important;flex-direction:column;justify-content:center;align-items:flex-start;gap:10px;min-width:0;min-height:100px;padding:clamp(16px,2.4vw,36px)!important;overflow-wrap:anywhere;line-height:1.3}
#hojaGameChooser .hoja-mode-grid strong{font-size:clamp(22px,2.5vw,38px)}#hojaGameChooser .hoja-mode-grid>button>div{font-size:clamp(15px,1.5vw,24px);opacity:.85}
#hojaGameChooser .hoja-mode-detail{flex:1;display:flex;flex-direction:column;justify-content:center;gap:clamp(18px,3vh,36px);padding:clamp(18px,3vw,48px);min-width:0;border:1px solid var(--border,#53657a);border-radius:16px}
#hojaGameChooser .hoja-mode-detail h3{font-size:clamp(24px,3vw,42px);margin:0;line-height:1.3;overflow-wrap:anywhere}
#hojaGameChooser .hoja-mode-types,#hojaGameChooser .hoja-mode-rounds,#hojaGameChooser .hoja-mode-actions{display:flex;flex-wrap:wrap;align-items:center;gap:clamp(12px,1.5vw,24px);min-width:0}
#hojaGameChooser button{position:static!important;margin:0!important;transform:none!important;white-space:normal!important;min-height:48px;line-height:1.25;box-sizing:border-box;flex-shrink:0;overflow-wrap:anywhere}
#hojaGameChooser .hoja-mode-types button,#hojaGameChooser .hoja-mode-rounds button,#hojaGameChooser .hoja-mode-actions button{padding:14px 22px;font-size:clamp(17px,1.65vw,26px)}
#hojaGameChooser button[aria-pressed=true]{outline:3px solid #e9ba62;outline-offset:-3px;background:#365984;color:white}
#hojaGameChooser button:disabled{opacity:.38;cursor:default}
#hojaGameChooser .hoja-mode-notice{font-size:clamp(16px,1.5vw,24px);line-height:1.5;margin:0;overflow-wrap:anywhere}
#hojaGameChooser .hoja-mode-close{align-self:flex-end;margin-top:auto!important;padding:12px 24px;font-size:clamp(17px,1.5vw,24px)}
@media(max-width:760px){#hojaGameChooser .hoja-mode-grid{grid-template-columns:repeat(2,minmax(0,1fr))!important;grid-auto-rows:minmax(90px,1fr)}}
`;doc.head.append(style);
let ownsFullscreen=false,requesting=false,session=false;
const panels=['hojaCs','hojaCsStudentQr','hojaCsBoard','hojaDisplayOverlay','hojaMultiPanel'];
function active(){return chooser.open||panels.some(id=>{const e=doc.getElementById(id);return e&&(e.classList.contains('on')||(id==='hojaDisplayOverlay'&&!e.hidden)||(id==='hojaMultiPanel'&&!e.hidden));});}
function finish(){if(!session||active()||requesting)return;session=false;if(ownsFullscreen){ownsFullscreen=false;if(doc.fullscreenElement===doc.documentElement)doc.exitFullscreen?.().catch(()=>{});}}
const check=()=>root.requestAnimationFrame(finish);
const launch=doc.getElementById('hojaMultiOpen'),oldLaunch=launch?.onclick;
if(launch)launch.onclick=function(e){oldLaunch?.call(this,e);if(!chooser.open)return;session=true;if(!doc.fullscreenElement&&doc.documentElement.requestFullscreen&&!requesting){requesting=true;doc.documentElement.requestFullscreen().then(()=>{ownsFullscreen=doc.fullscreenElement===doc.documentElement;}).catch(()=>{}).finally(()=>{requesting=false;check();});}};
new MutationObserver(check).observe(doc.body,{subtree:true,attributes:true,attributeFilter:['class','hidden','open']});
chooser.addEventListener('close',check);doc.addEventListener('fullscreenchange',()=>{if(!doc.fullscreenElement)ownsFullscreen=false;});
const create=(t,txt)=>{const e=doc.createElement(t);if(txt!=null)e.textContent=txt;return e;};
const detail=create('section'),title=create('h3','경기 유형 선택'),buttons=create('div'),roundBox=create('div'),notice=create('p'),go=create('button','경기 설정으로'),back=create('button','게임 다시 선택');
detail.hidden=true;detail.className='hoja-mode-detail';buttons.className='hoja-mode-types';roundBox.className='hoja-mode-rounds';notice.className='hoja-mode-notice';go.type=back.type='button';go.classList.add('accent');const actions=create('div');actions.className='hoja-mode-actions';actions.append(go,back);
detail.append(title,buttons,roundBox,notice,actions);chooser.lastElementChild.classList.add('hoja-mode-close');chooser.insertBefore(detail,chooser.lastElementChild);
let game=null,type='normal',rounds=1,original=null;
function available(){return game==='hoja15'&&type==='normal'||typeof root.HojaMultigameTransport?.openConfigured==='function'&&root.HojaMultigameTransport?.capabilities?.some(c=>c.game===game&&c.type===type&&Array.isArray(c.rounds)&&c.rounds.includes(rounds))===true;}
function paint(){buttons.replaceChildren();for(const t of ['normal','tournament','battle-royale']){const b=create('button',labels[t]);b.type='button';b.disabled=!modes[game]?.includes(t);b.setAttribute('aria-pressed',String(t===type));b.title=b.disabled?'이 게임에서 지원하지 않는 유형':'';b.onclick=()=>{type=t;rounds=1;paint();};buttons.append(b);}
roundBox.replaceChildren();roundBox.hidden=type!=='battle-royale';roundBox.style.display=roundBox.hidden?'none':'flex';if(!roundBox.hidden){roundBox.append(create('span','회전 수'));for(const n of [1,3,5]){const b=create('button',n+'회');b.type='button';b.setAttribute('aria-pressed',String(n===rounds));b.onclick=()=>{rounds=n;paint();};roundBox.append(b);}}
go.disabled=!available();notice.textContent=go.disabled?'운영 서버 연결 준비 중 · 현재 개설할 수 없습니다.':'선택한 경기 유형으로 진행합니다.';}
const grid=chooser.querySelector('div');grid.classList.add('hoja-mode-grid');for(const id of Object.keys(modes)){const b=doc.getElementById(id==='puzzle-bubble'?'hojaMultiPuzzle':'hojaGame-'+id);if(!b)continue;const old=b.onclick;b.disabled=false;b.onclick=()=>{game=id;type='normal';rounds=1;original=old;grid.hidden=true;grid.style.display='none';detail.hidden=false;title.textContent=b.querySelector('strong')?.textContent+' · 경기 유형';paint();};}
back.onclick=()=>{detail.hidden=true;grid.hidden=false;grid.style.display='grid';game=null;};
go.onclick=()=>{const config=validate(game,type,rounds);if(!available())return;if(game==='hoja15'&&type==='normal'){original?.();return;}root.HojaMultigameTransport.openConfigured(config);};
chooser.addEventListener('close',()=>back.onclick());
})(typeof window!=='undefined'?window:globalThis);