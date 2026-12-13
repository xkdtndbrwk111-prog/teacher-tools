(function(root){'use strict';
function snapshot(raw,revision,coins){if(!/^[a-f0-9]{64}$/.test(revision||''))throw Error('명단 변경 확인 필요');if(!raw||typeof raw!=='object'||Array.isArray(raw)||(!Array.isArray(raw.roster)&&!Array.isArray(raw.students)))throw Error('저장 명부 형식 오류');const r=coins.rosterOf(raw);if(!r.cls||!r.students.length){if(!r.cls&&r.students.length)throw Error('학급 식별 정보 없음');return null;}if(typeof raw.classId!=='string'||!raw.classId)throw Error('학급 식별 정보 없음');const numbers=new Set(),ids=new Set();const students=r.students.filter(s=>!s.excluded).map(s=>{const name=typeof s.name==='string'?s.name.normalize('NFC').trim():'';if(!Number.isInteger(s.number)||s.number<1||s.number>150||numbers.has(s.number)||typeof s.id!=='string'||!s.id||ids.has(s.id)||!name||name.length>64||/\p{C}/u.test(name))throw Error('학생 명단 오류');numbers.add(s.number);ids.add(s.id);return {number:s.number,name,studentId:s.id};}).sort((a,b)=>a.number-b.number);return students.length?{classId:r.cls,label:r.className,revision,students}:null;}
async function read({request=root.fetch,coins=root.TTCoins}={}){if(!coins?.rosterOf)throw Error('학급 명단 모듈 없음');const r=await request('/api/seating',{cache:'no-store'});if(r.status===404)return null;if(!r.ok)throw Error('학급 명단 확인 실패');return snapshot(await r.json(),r.headers.get('X-TT-Seating-Revision'),coins);}
function payload(r,limit=30){if(!r||!r.students.length||r.students.length>limit||r.students.some(s=>s.number>limit))throw Error('서버 지원 학생 번호 범위 확인');return r.students.map(({number,name})=>({number,name}));}
async function prepare({transport,roundId,classId,displayed,limit=30,readRoster=read}){if(!/^[A-Za-z0-9_-]{1,64}$/.test(roundId||'')||!/^[A-Za-z0-9_-]{1,64}$/.test(classId||''))throw Error('경기 정보 확인 필요');const now=await readRoster();if(!displayed||!now||JSON.stringify(now)!==JSON.stringify(displayed))throw Error('명단 변경 · 다시 불러오세요');if(typeof transport?.installRoster!=='function')throw Error('서버폰 명단 연결 준비 필요');const students=payload(now,limit);const ack=await transport.installRoster({classId,roundId,students});if(ack?.classId!==classId||ack?.roundId!==roundId||ack?.count!==students.length||ack?.ok!==true)throw Error('서버폰 명단 수신 확인 실패');return {classId,roundId,revision:now.revision,students:now.students};}
// Selection stays local: only canonical number/name pairs may cross the native bridge.
async function selectParticipants({displayed,selection,classId,max=20,even=false,readRoster=read}){
 if(!displayed||displayed.classId!==classId||!Array.isArray(displayed.students)||!Array.isArray(selection)||!Number.isInteger(max)||max<2)throw Error('참가 명단 확인 필요');
 if(selection.length<2||selection.length>max||(even&&selection.length%2))throw Error('참가 인원 확인 필요');
 const selected=new Set(selection);if(selected.size!==selection.length||selection.some(n=>!Number.isInteger(n)||n<1||n>150))throw Error('참가 학생 번호 확인 필요');
 const now=await readRoster();if(!now||JSON.stringify(now)!==JSON.stringify(displayed))throw Error('명단 변경 · 다시 불러오세요');
 const students=now.students.filter(s=>selected.has(s.number)).map(({number,name})=>({number,name}));
 if(students.length!==selection.length)throw Error('명단에 없는 학생입니다');
 return {classId,students};
}
async function resolveChoice({choice,classId,expected,max=20,even=false,readRoster=read}){
 if(choice===null){if(await readRoster()!==null)throw Error('명단 변경 · 다시 불러오세요');return null;}
 if(!choice||!Array.isArray(choice.selection)||choice.selection.length!==expected)throw Error('참가 인원 확인 필요');
 return selectParticipants({displayed:choice.displayed,selection:choice.selection,classId,max,even,readRoster});
}
function createSelection({classId,loadRoster,max=20,even=false,onChange=()=>{}}){
 let state='loading',displayed=null,selected=new Set(),generation=0;
 async function load(){const token=++generation;state='loading';onChange();try{const r=await loadRoster();if(token!==generation)return;if(r!==null&&(r.classId!==classId||!Array.isArray(r.students)||!r.students.length))throw Error('학급 명부 확인 실패');displayed=r;selected=new Set(r&&r.students.length<=max?r.students.map(s=>s.number):[]);state=r?'ready':'absent';}catch{if(token!==generation)return;displayed=null;selected.clear();state='error';}onChange();}
 function render(parent){const d=parent.ownerDocument,add=(tag,text)=>{const el=d.createElement(tag);if(text!==undefined)el.textContent=text;parent.append(el);return el;};add('h3','참가 학생 선택');
  if(state==='loading'){add('p','학급 명부를 불러오는 중입니다.');return;}
  if(state==='error'){add('p','학급 명부를 확인하지 못했습니다. 다시 불러오세요.');const retry=add('button','다시 불러오기');retry.type='button';retry.onclick=()=>void load();return;}
  if(state==='absent'){add('p','저장된 명부가 없습니다. 학생이 입장할 때 이름을 입력합니다.');return;}
  add('p',selected.size+'명 선택 · 최대 '+max+'명'+(even?' · 짝수 선택':''));
  const reload=add('button','명부 다시 불러오기');reload.type='button';reload.onclick=()=>void load();
  const all=add('button','전체 선택');all.type='button';all.disabled=displayed.students.length>max;all.onclick=()=>{selected=new Set(displayed.students.map(s=>s.number));onChange();};
  const clear=add('button','전체 해제');clear.type='button';clear.onclick=()=>{selected.clear();onChange();};
  const list=add('div');list.className='rw-students';
  for(const s of displayed.students){const label=d.createElement('label'),box=d.createElement('input');box.type='checkbox';box.checked=selected.has(s.number);box.disabled=!box.checked&&selected.size>=max;box.onchange=()=>{if(box.checked)selected.add(s.number);else selected.delete(s.number);onChange();};label.append(box,d.createTextNode(' '+s.number+'번 '+s.name));list.append(label);}
 }
 function value(){return state==='ready'?{displayed,selection:[...selected]}:null;}
 function valid(){return state==='absent'||state==='ready'&&selected.size>=2&&selected.size<=max&&(!even||selected.size%2===0);}
 return {load,render,value,valid,count:()=>selected.size,state:()=>state,destroy(){generation++;}};
}
const api={snapshot,read,payload,prepare,selectParticipants,resolveChoice,createSelection};if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaSharedRoster=Object.freeze(api);
})(typeof window!=='undefined'?window:globalThis);
