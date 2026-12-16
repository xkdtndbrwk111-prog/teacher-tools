import test from 'node:test';
import assert from 'node:assert/strict';
import {invitation,sanitize,runMatch,bubbleAim,inputInterval} from './students.mjs';
import {createServer} from 'node:http';
import {chromium} from 'playwright';

test('private invitation validation and sanitized metrics',()=>{
 const token='a'.repeat(48);
 assert.equal(invitation('http://192.168.0.2:28862/#entry='+token,'puzzle-bubble'),'http://192.168.0.2:28862/?field=1#entry='+token);
 for(const raw of ['https://192.168.0.2:28862/#entry='+token,'http://8.8.8.8:28862/#entry='+token,'http://192.168.0.2:28865/#entry='+token,'http://192.168.0.2:28862/?token=x#entry='+token])assert.throws(()=>invitation(raw,'puzzle-bubble'));
 const a=sanitize({schema:1,phase:'playing',round:1,connection:'connected',token:'SECRET',counts:{accepted:1,secret:'SECRET'},delivered_view_gap:{count:3,max_ms:22}});
 assert.equal(a.counts.accepted,1);assert.equal(a.views.max_ms,22);assert.ok(!JSON.stringify(a).includes('SECRET'));
});
test('bubble pace and varied aim',()=>{
 assert.equal(inputInterval('puzzle-bubble'),4000);
 assert.equal(inputInterval('air-hockey'),800);
 assert.equal(inputInterval('puzzle-bubble','8000'),8000);
 assert.throws(()=>inputInterval('puzzle-bubble','0'));
 assert.ok(new Set(Array.from({length:7},(_,i)=>bubbleAim(i).x)).size>2);
});
test('two independent browser contexts and real pointer input against synthetic UI fixture',async()=>{
 // Fixture checks runner behavior only; not real game, P5 or relay evidence.
 const html=`<!doctype html><style>canvas{width:500px;height:300px}</style><form id="joinForm"><select id="number"><option value="1">1</option><option value="2">2</option></select><input id="name"><button id="join">join</button></form><section hidden id="picker"><button data-character="HOJA">H</button><button data-character="SUMAKSAE">S</button></section><canvas class="bubble-match-canvas" hidden></canvas><script>
 let phase='waiting',accepted=0;const c=document.querySelector('canvas');window.hojaFieldReport=()=>({schema:1,phase,round:1,connection:'connected',counts:{accepted,views:accepted}});
 document.querySelector('form').onsubmit=e=>{e.preventDefault();e.target.hidden=true;document.querySelector('#picker').hidden=false};
 document.querySelector('#picker').onclick=()=>{phase='playing';c.hidden=false};c.onclick=()=>{accepted++;if(accepted>=2)phase='finished'};
 </script>`;
 const server=createServer((q,s)=>{s.setHeader('Content-Type','text/html');s.end(html);});
 await new Promise(r=>server.listen(0,'127.0.0.1',r));let browser;
 try{browser=await chromium.launch();const events=[];assert.equal(await runMatch({browser,url:'http://127.0.0.1:'+server.address().port+'/',game:'puzzle-bubble',emit:(e,d)=>events.push([e,d]),waitMs:10000,playMs:15000,intervalMs:250}),true);
 assert.equal(events.filter(x=>x[0]==='joined').length,2);
 assert.ok(events.some(x=>x[0]==='sample'&&x[1].seats.every(s=>s.diag.counts.accepted>=2)));
 assert.equal(events.at(-1)[0],'two_students_finished');
 }finally{if(browser)await browser.close();await new Promise(r=>server.close(r));}
});
