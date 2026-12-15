import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {resolve} from 'node:path';
const browser=await chromium.launch({headless:true,...(process.env.CHROME_BIN?{executablePath:process.env.CHROME_BIN}:{}),args:['--no-sandbox']});
try{
 for(const [width,height] of [[800,480],[1280,720],[1920,1080]])for(const game of ['puzzle-bubble','air-hockey','infinite-stairs','fish-bread','dance']){
  const count=game==='infinite-stairs'?30:game==='fish-bread'?4:game==='dance'?2:22;
  const page=await browser.newPage({viewport:{width,height}});
  await page.setContent('<style>html,body{margin:0;width:100%;height:100%}#host{height:100%;font:16px system-ui}</style><main id="host"></main>');
  await page.addScriptTag({path:resolve('tools/multigame76/room-workspace.js')});
  await page.evaluate(({game,count})=>{
   window.__hojaReleasePilot=true;window.__hojaDualTransportTrial=true;window.HojaHockeyBoardCandidate={render(){throw Error('old renderer');}};
   const W=window.HojaRoomWorkspace,style=document.createElement('style');style.textContent=W.css;document.head.append(style);
   const b={id:'board',classId:'A',label:'1반'},boot='a'.repeat(48),players=Array.from({length:count},(_,i)=>({id:'p'+i,number:i+1,name:i===0?'테스트학생이름이아주깁니다'.repeat(3):'학생'+(i+1),status:'alive',score:i*100,connected:true}));
   let rev=0;
   window.setPhase=(phase)=>{
    if(phase==='minimal'){window.payload={kind:'native-minimal-display-v1',phase:'started',unresolved:false,room:null};return;}
    const final=phase==='results',waiting=phase==='waiting';
    const stairs=game==='infinite-stairs',coop=game==='fish-bread'||game==='dance';
    const roster=players.map(p=>({...p,name:stairs||coop?undefined:p.name,status:waiting?'waiting':stairs?(final?'finished':'racing'):coop?(final?'finished':'cooperating'):p.number%3===0?'out':'alive',score:coop?null:stairs?p.number: p.score,...(stairs&&final?{rank:count-p.number+1}:{})}));
    const matches=Array.from({length:11},(_,i)=>({slot:i+1,state:final?'finished':waiting?'waiting':'live',label:final?'종료':waiting?'입장 대기':'경기 중',remainingMs:waiting||final?null:75000-i*1000,decision:final?(i===0?'pending':'final'):null,students:roster.slice(i*2,i*2+2).map((p,j)=>({number:p.number,label:p.name,connected:true,score:j,outcome:final?(i===0?'undecided':j?'win':'loss'):undefined}))}));
    const room={id:'r',revision:++rev,round:1,phase,game,scope:'private',mode:'individual',format:'normal',rounds:1,hostBoardId:b.id,expected:count,durationSec:stairs?40:game==='fish-bread'?120:game==='dance'?63:90,remainingSec:stairs?25:40,joined:count,connectedCount:count,rosterKnown:game!=='air-hockey',canStart:waiting,canOpenNext:final,resultId:final?'result':undefined,winner:final?null:undefined,classes:[{id:'A',label:'1반',ready:true,players:game!=='air-hockey'?roster:[]}],...(game==='air-hockey'?{hockeyModel:{available:true,matches}}:{}),...(coop&&!waiting?{sharedMetrics:game==='fish-bread'?{earned:12345,served:16,lost:3,combo:5}:{score:54321,combo:123,miss:4}}:{})};
    window.payload={kind:'room-workspace-state',p5Boot:boot,revision:rev,room,rooms:[],controlReady:true};
   };
   window.setPhase('waiting');
   window.controller=W.mount(document.querySelector('#host'),{board:b,transport:{current:async()=>window.payload,supports:()=>true}});
  },{game,count});
  let bounds=null;
  for(const phase of ['waiting','playing','results','minimal']){
   await page.evaluate(async p=>{window.setPhase(p);await window.controller.refresh();},phase);
   await page.locator('.rw-v3').waitFor();
   await page.waitForTimeout(60);
   const info=await page.evaluate(()=>{const shell=document.querySelector('.rw-v3'),hud=shell.querySelector('.rw-v3-hud'),footer=shell.querySelector('.rw-v3-footer'),rect=e=>{const r=e.getBoundingClientRect();return [r.top,r.height];};return {bounds:[rect(hud),rect(footer)],tiles:shell.querySelectorAll('.rw-v3-tile').length,matches:shell.querySelectorAll('.rw-v3-match').length,text:shell.innerText,overflow:[...shell.querySelectorAll('.rw-v3-grid,.rw-v3-tile,.rw-v3-match,.rw-v3-footer,.rw-v3-shared')].filter(e=>e.scrollWidth>e.clientWidth+2||e.scrollHeight>e.clientHeight+2).map(e=>({cls:e.className,w:e.clientWidth,h:e.clientHeight,sw:e.scrollWidth,sh:e.scrollHeight,text:e.innerText}))};});
   if(bounds)assert.deepEqual(info.bounds,bounds,game+' '+phase+' fixed geometry');else bounds=info.bounds;
   assert.equal(info.tiles,phase==='minimal'?0:count);
   assert.equal(info.matches,phase==='minimal'||game!=='air-hockey'?0:11);
   if(phase==='minimal'){assert.match(info.text,/최소 메시지 모드/);assert.doesNotMatch(info.text,/학생[0-9]/);}
   if(game==='infinite-stairs'&&phase==='results'){assert.match(info.text,/30층/);assert.match(info.text,/1위/);}
   if((game==='fish-bread'||game==='dance')&&['playing','results'].includes(phase)){assert.match(info.text,game==='fish-bread'?/12,345원/:/54,321점/);assert.doesNotMatch(info.text,/생존|탈락/);}
   assert.deepEqual(info.overflow,[],game+' '+width+'x'+height+' '+phase+' overflow');
  }
  await page.evaluate(()=>window.controller.dispose());await page.close();
 }
 console.log('V3 workspace 60 synthetic browser screens PASS');
}finally{await browser.close();}
