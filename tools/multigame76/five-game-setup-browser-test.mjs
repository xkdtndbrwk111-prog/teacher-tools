import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {resolve} from 'node:path';
const browser=await chromium.launch({headless:true,...(process.env.CHROME_BIN?{executablePath:process.env.CHROME_BIN}:{}),args:['--no-sandbox']});
try{
 for(const [game,title,n,duration] of [['puzzle-bubble','퍼즐버블',2,90],['air-hockey','에어하키',2,90],['infinite-stairs','무한의 계단',2,40],['fish-bread','붕어빵 가게',2,120],['fish-bread','붕어빵 가게',4,120],['dance','댄스 게임',2,63]]){
  const page=await browser.newPage({viewport:{width:1280,height:720}});
  try{
   await page.setContent('<main id="host"></main>');
   for(const p of ['shared-roster.js','native-room-adapter.js','room-workspace.js'])await page.addScriptTag({path:resolve('tools/multigame76',p)});
   await page.evaluate(()=>{
    window.__hojaReleasePilot=true;window.__hojaDualTransportTrial=true;window.HojaHockeyBoardCandidate={render(){},project(){}};
    const identity={boardId:'a'.repeat(48),classId:'class-a',classLabel:'가상학급',extraRosterTrial:true},roster={classId:identity.classId,revision:'b'.repeat(64),students:[3,25,29,31].map(number=>({number,name:'가상학생',studentId:'private-'+number}))};
    window.requests=[];let rev=0;
    const a=HojaNativeRoomAdapter.create(identity,async(op,args)=>{if(op==='current')return {kind:'native-board-state-v1',p5Boot:'c'.repeat(48),revision:++rev,controlReady:true,unresolved:false,room:null};window.requests.push({op,args});return {};},{readRoster:async()=>roster});
    const W=HojaRoomWorkspace,style=document.createElement('style');style.textContent=W.css;document.head.append(style);
    window.controller=W.mount(document.querySelector('#host'),{transport:a,board:a.board});
   });
   await page.getByRole('button',{name:'방 만들기',exact:true}).first().click();
   await page.getByRole('button',{name:title,exact:true}).click();
   await page.getByRole('button',{name:'전체 해제',exact:true}).waitFor();
   await page.getByRole('button',{name:'전체 해제',exact:true}).click();
   for(let i=0;i<n;i++)await page.locator('input[type=checkbox]').nth(i).check();
   const open=page.getByRole('button',{name:'경기 개설',exact:true});
   await open.click({timeout:10000});
   await page.waitForFunction(()=>window.requests.length===1);
   const sent=await page.evaluate(()=>window.requests[0]);
   assert.deepEqual(sent,{op:'open-linked',args:{game,seats:n,durationMs:duration*1000,roster:{classId:'class-a',students:[3,25,29,31].slice(0,n).map(number=>({number,name:'가상학생'}))}}});
   console.log('FIVE_GAME_SETUP_PASS '+game+' '+n);
  }finally{await page.evaluate(()=>window.controller?.dispose()).catch(()=>{});await page.close();}
 }
}finally{await browser.close();}
