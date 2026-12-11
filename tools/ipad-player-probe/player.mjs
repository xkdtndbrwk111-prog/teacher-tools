import {Probe} from './probe.mjs';
const $=id=>document.getElementById(id);
let socket,probe,timer,report,config,hidden=0,visibility=[],startWall=null,accepted=false,lastPaint=0;
function state(s){$('status').textContent=s;}
function send(m){if(!socket||socket.readyState!==WebSocket.OPEN||socket.bufferedAmount>65536)throw Error('not connected or backpressure');socket.send(JSON.stringify(m));}
function save(name,text,type){const a=document.createElement('a'),url=URL.createObjectURL(new Blob([text],{type}));a.href=url;a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(url),3000);}
function paint(force=false){if(!probe)return;const now=performance.now();if(!force&&!probe.finished&&now-lastPaint<500)return;lastPaint=now;const r=probe.report();$('report').textContent=JSON.stringify(r.summary,null,2);if(probe.finished){clearInterval(timer);timer=null;report={...r,startedAt:startWall,visibilityChanges:[...visibility],hiddenEvents:hidden,userAgent:navigator.userAgent,transport:'websocket-pair-relay'};$('export').disabled=$('csv').disabled=false;$('stop').disabled=true;$('start').disabled=true;state('측정 종료 · 결과 저장 가능 · 새 실험 ID로 다시 연결하세요');}}
document.addEventListener('visibilitychange',()=>{if(probe&&!probe.finished){visibility.push({at:performance.now()-probe.startAt,hidden:document.hidden});if(document.hidden)hidden++;}});
$('connect').onclick=()=>{
 try{if(probe&&!probe.finished){probe.stop();paint(true);}if(socket)socket.close();if(timer)clearInterval(timer);timer=null;probe=null;accepted=false;$('start').disabled=true;const u=new URL($('url').value.trim());if(!['ws:','wss:'].includes(u.protocol)||u.username||u.password||u.hash)throw Error('잘못된 주소');config={id:$('id').value.trim(),peer:$('peer').value.trim(),run:$('run').value.trim(),rate:Number($('rate').value),seconds:Number($('seconds').value)};new Probe({...config,send});
 const s=socket=new WebSocket(u.href);state('연결 중');
 s.onopen=()=>{if(s!==socket)return;send({v:1,type:'hello',run:config.run,from:config.id,to:config.peer});state('등록 응답 대기');};
 s.onmessage=e=>{if(s!==socket||typeof e.data!=='string'||e.data.length>2048)return;try{const m=JSON.parse(e.data);if(m.v!==1||m.run!==config.run)return;if(m.type==='ready'&&m.to===config.id){accepted=true;$('start').disabled=!!timer;state('연결 완료');return;}if(!accepted||m.from!==config.peer||m.to!==config.id)return;if(m.type==='ping'&&Number.isSafeInteger(m.seq)&&m.seq>=0&&m.seq<9000)send({v:1,type:'pong',run:config.run,from:config.id,to:config.peer,seq:m.seq});else if(m.type==='pong'&&probe)probe.receive(m);}catch{}};
 s.onclose=()=>{if(s!==socket)return;accepted=false;if(probe&&!probe.finished){probe.stop();paint();}state('연결 종료');$('start').disabled=true;};s.onerror=()=>{if(s===socket)state('연결 오류 · LAN 및 서버 주소 확인');};
 }catch(e){state(e.message);}
};
$('start').onclick=()=>{if(!accepted||timer||probe)return;probe=new Probe({...config,send});hidden=0;visibility=[];startWall=new Date().toISOString();probe.start();if(document.hidden)hidden++;$('start').disabled=true;$('stop').disabled=false;$('export').disabled=$('csv').disabled=true;state('측정 중');timer=setInterval(()=>{probe.tick();paint();},10);};
$('stop').onclick=()=>{if(probe&&!probe.finished){probe.stop();paint();}};
$('export').onclick=()=>{if(report)save('HOJA-'+report.run+'-'+report.player+'.json',JSON.stringify(report,null,2),'application/json');};
$('csv').onclick=()=>{if(report)save('HOJA-'+report.run+'-'+report.player+'.csv',['seq,due,sent,rtt,status',...report.records.map(r=>[r.seq,r.due,r.sent??'',r.rtt??'',r.status].join(','))].join('\n'),'text/csv');};
