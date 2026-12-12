import {MatchRoom} from '../platform/match-room.mjs';
import {bubbleGame} from '../advanced/bubble-game.mjs';
import {bubbleAdapter} from '../advanced/bubble-adapter.mjs';
import {classroomGame} from '../platform/classroom-games.mjs';
import {adapterFor} from '../classroom-probe/adapters.mjs';
import {mountMatchScene} from '../platform/match-scene.mjs';
import {mountLandscapePage} from '../platform/landscape-game.mjs';

const $=id=>document.getElementById(id),q=new URLSearchParams(location.search),game=['stairs','bakery','dance'].includes(q.get('game'))?q.get('game'):'bubble';
const label={bubble:'퍼즐버블',stairs:'무한의 계단',bakery:'붕어빵 가게',dance:'댄스 게임'}[game],people=game==='bakery'&&q.get('people')==='4'?4:2,limit=game==='bubble'?25:game==='stairs'?25:people;
const roster=Array.from({length:limit},(_,i)=>({number:i+1,name:'가상학생 '+(i+1)}));
const room=new MatchRoom({classes:[{id:'preview',label:'5학년 1반',color:'#3779ca',numbers:roster.map(p=>p.number),roster}],capacity:limit,game:game==='bubble'?bubbleGame({durationMs:90000,seriesRounds:3}):classroomGame({game,people})});
const entry=room.invitations()[0].entryToken,online=new Set(),friends=[];
let seat=null,scene=null,editing=false;
const now=()=>performance.now();
for(const p of roster.filter(p=>p.number!==(game==='bubble'||game==='stairs'?7:1)).slice(0,game==='bubble'||game==='stairs'?17:people-1)){const f=room.claim({entryToken:entry,number:p.number});friends.push(f);online.add(f.id);}
const initial=game==='bubble'||game==='stairs'?7:1;
function update(){if(!seat||!scene)return;room.advance(now());const v=room.view(seat.id,{online});scene.update(v);$('identityBar').hidden=v.phase!=='waiting';$('editSeat').hidden=!v.admissionOpen;$('demo-start').disabled=v.phase!=='waiting'||room.startAt!==null;$('demo-rejoin').disabled=room.phase!=='waiting';$('demo-more').disabled=room.phase!=='waiting'||!room.admissionOpen||room.roster().length>=limit;}
function paintNames(){const data=room.available(entry),sel=$('number');sel.replaceChildren();const blank=new Option('내 이름을 선택하세요','');blank.disabled=true;sel.append(blank);for(const p of data.numbers){const o=new Option(p.number+'번 '+p.name+(p.occupied&&p.number!==seat?.number?' · 입장 완료':''),p.number);o.disabled=p.occupied&&p.number!==seat?.number;sel.append(o);}sel.value=editing&&seat?seat.number:'';$('join').disabled=!sel.value;$('join').textContent=editing?'이름 변경 완료':'입장하기';$('cancelEdit').hidden=!editing;$('entryStatus').textContent='5학년 1반 · 가상 명단';}
function show(){editing=false;$('entry').hidden=true;$('scene').hidden=false;$('identityBar').hidden=false;$('identity').textContent=seat.number+'번 '+seat.name;if(!scene){scene=mountMatchScene($('scene'),{adapter:game==='bubble'?bubbleAdapter:adapterFor(game),sendChoice:async c=>{room.choose(seat.id,c,now());return room.view(seat.id,{online});},sendInput:async c=>({accepted:room.command(seat.id,c,now()),view:room.view(seat.id,{online})})});}update();}
$('entry').querySelector('h1').textContent=label+' · 이름 선택';$('numberLabel').textContent='내 이름';$('nameLabel').hidden=true;$('name').required=false;$('joinForm').hidden=false;
$('number').onchange=()=>$('join').disabled=!$('number').value;
$('joinForm').onsubmit=e=>{e.preventDefault();try{const n=Number($('number').value);if(editing)seat=room.correct({sessionId:room.sessionId,playerToken:seat.playerToken,number:n});else{seat=room.claim({entryToken:entry,number:n});online.add(seat.id);}show();}catch(e){$('entryStatus').textContent=e.message;}};
$('editSeat').onclick=()=>{editing=true;$('entry').hidden=false;$('scene').hidden=true;paintNames();};$('cancelEdit').onclick=show;
$('demo-start').onclick=()=>{try{room.prepare(now(),0);update();}catch(e){$('netStatus').textContent=e.message;}};
$('demo-rejoin').onclick=()=>{const f=friends[0];if(f){if(online.has(f.id))online.delete(f.id);else online.add(f.id);update();}};
$('demo-more').onclick=()=>{const p=room.available(entry).numbers.find(p=>!p.occupied);if(p){const f=room.claim({entryToken:entry,number:p.number});friends.push(f);online.add(f.id);update();}};
mountLandscapePage($('main'));
if(q.get('screen')==='entry')paintNames();else{seat=room.claim({entryToken:entry,number:initial});online.add(seat.id);if(game==='bubble')room.choose(seat.id,{round:1,character:'HOJA'},now());show();}
setInterval(update,100);
