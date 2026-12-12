(function(root){'use strict';
const modes=Object.freeze({hoja15:['normal'],'puzzle-bubble':['normal','battle-royale','tournament'],'air-hockey':['normal','tournament'],'fish-bread':['normal','tournament'],'infinite-stairs':['normal','tournament'],'dance':['normal']});
const labels={'normal':'일반전','battle-royale':'배틀로얄','tournament':'토너먼트'};
function validate(game,type,rounds=1){if(!modes[game]?.includes(type)||!Number.isInteger(rounds)||(type==='battle-royale'?![1,3,5].includes(rounds):rounds!==1))throw Error('지원하지 않는 경기 유형');return {game,type,rounds};}
const api={modes,validate};if(typeof module!=='undefined'&&module.exports){module.exports=api;return;}
root.HojaGameModes=Object.freeze(api);
const doc=root.document,chooser=doc.getElementById('hojaGameChooser');if(!chooser)return;
const create=(t,txt)=>{const e=doc.createElement(t);if(txt!=null)e.textContent=txt;return e;};
const detail=create('section'),title=create('h3','경기 유형 선택'),buttons=create('div'),roundBox=create('div'),notice=create('p'),go=create('button','경기 설정으로'),back=create('button','게임 다시 선택');
detail.hidden=true;detail.style.cssText='margin:12px 0;padding:12px;border:1px solid currentColor;border-radius:10px';buttons.style.cssText='display:flex;gap:8px;flex-wrap:wrap';roundBox.style.cssText='display:flex;gap:8px;align-items:center;margin:12px 0';go.type=back.type='button';
detail.append(title,buttons,roundBox,notice,go,back);chooser.insertBefore(detail,chooser.lastElementChild);
let game=null,type='normal',rounds=1,original=null;
function available(){return game==='hoja15'&&type==='normal'||typeof root.HojaMultigameTransport?.openConfigured==='function'&&root.HojaMultigameTransport?.capabilities?.some(c=>c.game===game&&c.type===type&&Array.isArray(c.rounds)&&c.rounds.includes(rounds))===true;}
function paint(){buttons.replaceChildren();for(const t of ['normal','tournament','battle-royale']){const b=create('button',labels[t]);b.type='button';b.disabled=!modes[game]?.includes(t);b.setAttribute('aria-pressed',String(t===type));b.title=b.disabled?'이 게임에서 지원하지 않는 유형':'';b.onclick=()=>{type=t;rounds=1;paint();};buttons.append(b);}
roundBox.replaceChildren();roundBox.hidden=type!=='battle-royale';roundBox.style.display=roundBox.hidden?'none':'flex';if(!roundBox.hidden){roundBox.append(create('span','회전 수'));for(const n of [1,3,5]){const b=create('button',n+'회');b.type='button';b.setAttribute('aria-pressed',String(n===rounds));b.onclick=()=>{rounds=n;paint();};roundBox.append(b);}}
go.disabled=!available();notice.textContent=go.disabled?'운영 서버 연결 준비 중 · 현재 개설할 수 없습니다.':'선택한 경기 유형으로 진행합니다.';}
const grid=chooser.querySelector('div');for(const id of Object.keys(modes)){const b=doc.getElementById(id==='puzzle-bubble'?'hojaMultiPuzzle':'hojaGame-'+id);if(!b)continue;const old=b.onclick;b.disabled=false;b.onclick=()=>{game=id;type='normal';rounds=1;original=old;grid.hidden=true;grid.style.display='none';detail.hidden=false;title.textContent=b.querySelector('strong')?.textContent+' · 경기 유형';paint();};}
back.onclick=()=>{detail.hidden=true;grid.hidden=false;grid.style.display='grid';game=null;};
go.onclick=()=>{const config=validate(game,type,rounds);if(!available())return;if(game==='hoja15'&&type==='normal'){original?.();return;}root.HojaMultigameTransport.openConfigured(config);};
chooser.addEventListener('close',()=>back.onclick());
})(typeof window!=='undefined'?window:globalThis);