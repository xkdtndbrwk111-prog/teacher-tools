// Browser test against the real patched panel, with isolated transport and ledger.
const fs=require('node:fs'),assert=require('node:assert/strict');
const {chromium}=require('playwright');
(async()=>{
 const all=fs.readFileSync(process.argv[2],'utf8');
 const a=all.indexOf('/* HOJA board — classroom server panel');
 const b=all.indexOf('</script>',a);
 const panel=all.slice(a,b);
 const units=all.match(/window\.HOJA_CLASSROOM_UNITS=(\[.*?\]);/)[1];
 const browser=await chromium.launch({headless:true});
 try {
  const page=await browser.newPage({viewport:{width:1280,height:800}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.goto('http://127.0.0.1:8765/');
  await page.evaluate(()=>{localStorage.clear();localStorage.setItem('hoja-classroom-live-pair',JSON.stringify('test'));});
  await page.evaluate(u=>{
    window.HOJA_CLASSROOM_UNITS=JSON.parse(u);
    window.TTQR=()=>Array.from({length:15},(_,i)=>Array.from({length:15},(_,j)=>(i+j)%2===0));
    window.TTCoins={snapshot:async()=>({roster:{cls:'5학년 1반',students:[{number:1,id:'s1'}]}})};
    window.HojaClassroomLedger={store:async()=>{},toBoardLedger:async()=>{},list:async()=>[]};
    window.HojaClassroomLive={createTeacherLink:opts=>{
      window.cb=opts;let phase='lobby';
      return {start:async()=>opts.onStatus({connected:true,peerFresh:true,liveSupported:true,lastPeerAt:Date.now()}),stop(){},ack(){},retryBatch(){},command:async c=>{
      if(c.op==='open'||c.op==='cancel'||c.op==='close')phase='lobby';
      if(c.op==='start'||c.op==='resume')phase='running';if(c.op==='pause')phase='paused';if(c.op==='end')phase='ending';
      window.current=c;
      return {ok:true,studentUrl:'http://127.0.0.1:1234/content/test/',status:{phase,remainingSec:600,admission:true}};}};}};
  },units);
  await page.setContent('<button id="hojaCsLaunch">launch</button>');
  await page.addScriptTag({content:panel});
  const check=async(stage)=>{await page.waitForFunction(s=>document.querySelector('#hojaCs').dataset.stage===s,stage);assert.equal(await page.locator('#hojaCs .stage-view:visible').count(),1);};
  const click=async name=>page.locator('#hojaCs').getByRole('button',{name,exact:true}).click();
  await page.locator('#hojaCsLaunch').click();await check('setup');
  assert.equal(await page.locator('#hojaCs .settings-box').isVisible(),false);
  assert.equal(await page.locator('#hojaCs .clock').isVisible(),false);
  await click('서버폰 설정');assert.equal(await page.locator('#hojaCs .settings-box').isVisible(),true);
  await click('서버폰 설정');
  await click('5학년');await click('국어');await page.locator('#hojaCs .units input').first().check();await click('게임 개설');
  assert.ok(await page.evaluate(()=>JSON.stringify(window.current).includes('https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta2/manifest.json')));
  await check('active');assert.equal(await page.locator('#hojaCs .lobby-qr').isVisible(),true);
  assert.equal(await page.locator('#hojaCs .setup-view').isVisible(),false);
  assert.equal(await page.locator('#hojaCs .settings-box').isVisible(),false);
  await page.screenshot({path:process.argv[3]+'/lobby.png'});
  assert.equal(await page.locator('#hojaCs .stage-label').innerText(),'02 입장 대기');
  await click('시작');await page.waitForFunction(()=>document.querySelector('#hojaCs').dataset.phase==='running');
  assert.equal(await page.locator('#hojaCs .lobby-qr').isVisible(),false);
  assert.equal(await page.locator('#hojaCs .clock').isVisible(),true);
  await page.screenshot({path:process.argv[3]+'/running.png'});
  assert.equal(await page.locator('#hojaCs .stage-label').innerText(),'03 게임 진행');
  await page.setViewportSize({width:1920,height:1080});await page.screenshot({path:process.argv[3]+'/running-1920.png'});
  await page.setViewportSize({width:768,height:1024});await page.screenshot({path:process.argv[3]+'/running-768.png'});
  await page.setViewportSize({width:1280,height:800});
  await click('일시정지');await page.waitForFunction(()=>document.querySelector('#hojaCs').dataset.phase==='paused');assert.equal(await page.locator('#hojaCs .stage-label').innerText(),'03 일시정지');assert.equal(await page.locator('#hojaCs .lobby-qr').isVisible(),false);await click('다시 시작');await click('게임 종료');await check('result');
  assert.equal(await page.locator('#hojaCs .active-view').isVisible(),false);
  await page.evaluate(()=>{const r=window.HOJA_CLASSROOM_PANEL.state.round;window.cb.onBatch({roundId:r.roundId,classId:r.classId,batchId:'b1',results:[{slot:1,score:10,correct:1,answered:1,complete:true}]},'{}')});
  await page.waitForFunction(()=>document.querySelector('#hojaCs').dataset.phase==='ended');
  assert.equal(await page.locator('#hojaCs .stage-label').innerText(),'04 결과');await page.screenshot({path:process.argv[3]+'/result.png'});
  await click('회차 닫기');await check('setup');assert.equal(await page.locator('#hojaCs').getByRole('button',{name:'지난 결과 보기'}).isVisible(),true);
  assert.deepEqual(errors,[]);
  console.log('PASS real panel with mock transport: setup/lobby/running/pause/result/close; exclusive screen visibility');
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
