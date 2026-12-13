/* Candidate-only, read-only projection and display. This does not issue commands. */
(function(root){'use strict';
const phases={waiting:'입장 대기',countdown:'시작 준비',live:'경기 중',paused:'재접속 대기',resume:'재개 카운트다운',finished:'종료'};
const outcomes={win:'승리',loss:'패배',draw:'무승부',undecided:'판정 보류'};
const num=(n,a,b)=>Number.isSafeInteger(n)&&n>=a&&n<=b;
function project(room,names={}){
 if(!room||room.game!=='air-hockey'||room.scope!=='private'||room.mode!=='individual'||room.durationMs!==90000||!num(room.seats,2,20)||room.seats%2)throw Error('unsupported hockey room');
 const done=room.phase==='results'||room.phase==='result-pending',final=room.phase==='results'?room.final?.hockey:null,source=done?final?.matches:room.hockeyMatches;
 // An unavailable final is distinct from the last live projection.
 if(!Array.isArray(source))return {available:false,final:done,matches:[],label:done?'최종 결과 확인 중':'경기 정보 확인 중'};
 if(done&&(room.available!==true||typeof room.resultId!=='string'||!room.resultId))throw Error('unconfirmed final');
 if(source.length!==room.seats/2)throw Error('invalid match count');
 let numbers=Array.from({length:room.seats},(_,i)=>i+1);if(room.roster!=null){const q=room.roster;if(!Array.isArray(q.students)||q.students.length!==room.seats)throw Error('invalid linked roster');numbers=[];names=Object.create(null);let last=0;for(const p of q.students){if(!num(p.number,last+1,150)||typeof p.name!=='string'||!p.name.trim()||p.name.length>64||/\p{C}/u.test(p.name))throw Error('invalid linked seat');last=p.number;numbers.push(p.number);names[p.number]=p.name;}}
 let pending=0;
 const matches=source.map((m,index)=>{
  if(!m||m.slot!==index+1||!Array.isArray(m.students)||m.students.length>2||done&&m.students.length!==2)throw Error('invalid match');
  if(done&&!['final','pending'].includes(m.decision))throw Error('invalid decision');
  const state=done?'finished':m.state;if(!Object.hasOwn(phases,state))throw Error('invalid match state');
  if(!done&&(state==='waiting'||state==='countdown')&&m.remainingMs!=null)throw Error('invalid waiting time');
  if(!done&&['live','paused','resume','finished'].includes(state)&&(!num(m.remainingMs,0,90000)||m.students.length!==2))throw Error('missing match time');
  const students=m.students.map((p,i)=>{
   if(!p||!numbers.slice(index*2,index*2+2).includes(p.number)||(i>0&&p.number<=m.students[i-1].number)||!num(p.score,0,5))throw Error('invalid student');
   if(!done&&(typeof p.connected!=='boolean'||p.status!==(state==='waiting'||state==='countdown'?'waiting':state==='finished'?'finished':'playing')||((state==='waiting'||state==='countdown')&&p.score!==0)))throw Error('invalid live status');
   if(done&&!Object.hasOwn(outcomes,p.outcome))throw Error('invalid outcome');
   if(done&&m.decision==='pending'&&p.outcome!=='undecided'||done&&m.decision==='final'&&p.outcome==='undecided')throw Error('invalid decision outcome');
   const raw=typeof names[p.number]==='string'?names[p.number].normalize('NFC').trim():'';const label=raw&&raw.length<=64&&!/[\p{C}]/u.test(raw)?raw:p.number+'번';
   return {number:p.number,label,score:p.score,connected:typeof p.connected==='boolean'?p.connected:null,...(done?{outcome:p.outcome}: {})};
  });
  if(done){const [a,b]=students;if(m.decision==='pending')pending++;else if(a.score===b.score?a.outcome!=='draw'||b.outcome!=='draw':a.score>b.score?a.outcome!=='win'||b.outcome!=='loss':a.outcome!=='loss'||b.outcome!=='win')throw Error('outcome mismatch');}
  return {slot:m.slot,state,label:done&&m.decision==='pending'?'판정 보류':phases[state],remainingMs:done?null:m.remainingMs??null,students:numbers.slice(index*2,index*2+2).map(n=>students.find(p=>p.number===n)??null),decision:done?m.decision:null};
 });
 if(done&&(!num(final.pending,0,matches.length)||final.pending!==pending))throw Error('pending count mismatch');
 return {available:true,final:done,matches,label:done?'최종 결과':'실시간 경기'};
}
function render(host,model){
 host.replaceChildren();const d=host.ownerDocument,make=(tag,cls,text)=>{const e=d.createElement(tag);e.className=cls;if(text!==undefined)e.textContent=text;return e;};
 const header=make('header','hockey-head');header.append(make('h2','','에어하키'),make('span','hockey-kind',model.label));host.append(header);
 if(!model.available){host.append(make('p','hockey-empty',model.label));return;}
 const grid=make('div','hockey-grid');for(const m of model.matches){const card=make('article','hockey-match');card.dataset.state=m.state;const head=make('div','hockey-line');head.append(make('strong','','경기 '+m.slot),make('span','hockey-status',m.label));card.append(head);const players=make('div','hockey-players');
 for(let i=0;i<2;i++){const p=m.students[i],tile=make('div','hockey-player');const name=make('span','hockey-name'),full=make('span','hockey-name-full',p?.label??'입장 대기'),short=make('span','hockey-name-short',p?p.number+'번':'대기');name.title=p?.label??'입장 대기';name.append(full,short);tile.append(name,make('strong','hockey-score',p?String(p.score):'—'));if(model.final&&p)tile.append(make('span','hockey-outcome',outcomes[p.outcome]));players.append(tile);}card.append(players);const time=m.remainingMs===null?'--:--':String(Math.floor(Math.ceil(m.remainingMs/1000)/60)).padStart(2,'0')+':'+String(Math.ceil(m.remainingMs/1000)%60).padStart(2,'0');card.append(make('div','hockey-time',model.final?'확정 결과':time));grid.append(card);}host.append(grid);
}
const api={project,render};if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaHockeyBoardCandidate=api;
})(typeof window==='undefined'?globalThis:window);
