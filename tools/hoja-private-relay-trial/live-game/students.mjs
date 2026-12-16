import {readFile,lstat,open} from 'node:fs/promises';
import {pathToFileURL} from 'node:url';
import {parseArgs} from 'node:util';

const sleep=ms=>new Promise(r=>setTimeout(r,ms));
export function invitation(raw,game){
 const u=new URL(raw.trim()), ip=u.hostname.split('.').map(Number);
 const local=ip.length===4&&ip.every(n=>Number.isInteger(n)&&n>=0&&n<=255)&&(ip[0]===10||ip[0]===172&&ip[1]>=16&&ip[1]<=31||ip[0]===192&&ip[1]===168);
 const port=game==='puzzle-bubble'?'28862':game==='air-hockey'?'28865':null;
 if(!port||!local||u.protocol!=='http:'||u.port!==port||u.pathname!=='/'||u.username||u.password||u.search||!/^#entry=[a-f0-9]{48}$/.test(u.hash))throw Error('invalid private phone invitation');
 u.searchParams.set('field','1');return u.href;
}
const phases=new Set(['waiting','playing','finished']), connections=new Set(['idle','connecting','connected','reconnecting','replaced','unauthorized','closed']);
const num=v=>typeof v==='number'&&Number.isFinite(v)&&v>=0?v:null;
function fields(v,keys){return Object.fromEntries(keys.map(k=>[k,num(v?.[k])]));}
export function sanitize(report){
 if(report?.schema!==1||!phases.has(report.phase))return null;
 const series=['count','window','mean_ms','p50_ms','p95_ms','max_ms'];
 return {phase:report.phase,round:num(report.round),connection:connections.has(report.connection)?report.connection:'unknown',visiblePlayMs:num(report.visible_play_ms),
 counts:fields(report.counts,['views','inputs','accepted','rejected','inputErrors','connects','reconnects','hidden','errors','unhandled']),
 views:fields(report.delivered_view_gap,series),ack:fields(report.accepted_input_ack_rtt,series),frames:fields(report.animation_frame_interval,series)};
}
async function until(fn,ms,label){const end=Date.now()+ms;while(Date.now()<end){if(await fn())return;await sleep(150);}throw Error(label);}
export async function join(page,url,seat){
 await page.goto(url,{waitUntil:'domcontentloaded',timeout:20000});
 await page.locator('#joinForm:not([hidden])').waitFor({timeout:20000});
 await page.selectOption('#number',String(seat));
 if(await page.locator('#name').isVisible())await page.fill('#name',seat===1?'시험가':'시험나');
 await page.locator('#join').click();
 const character=page.locator('[data-character='+(seat===1?'HOJA':'SUMAKSAE')+']');
 await character.waitFor({timeout:20000});await character.click();
 await until(()=>page.evaluate(()=>typeof window.hojaFieldReport==='function'),10000,'diagnostic unavailable');
}
async function read(page,game){
 const raw=await page.evaluate(g=>{
  const canvas=document.querySelector(g==='air-hockey'?'canvas[aria-label="에어하키 경기장"]':'.bubble-match-canvas');
  const scores=document.querySelector('[data-scores]')?.getAttribute('data-scores');
  const side=canvas?.dataset.side;
  const finalText=['승리!','패배','무승부','판정 보류'].find(v=>[...document.querySelectorAll('.hoja-game-protected div')].some(e=>e.textContent===v&&e.getClientRects().length&&getComputedStyle(e).visibility!=='hidden'));
  return {diag:typeof window.hojaFieldReport==='function'?window.hojaFieldReport():null,
   state:canvas?.dataset.state,tick:canvas?.dataset.tick,side,scores,finalText,canvas:!!canvas,visible:document.visibilityState==='visible'};
 },game);
 return {diag:sanitize(raw.diag),canvas:raw.canvas,visible:raw.visible,state:['live','paused','resume','finished','countdown'].includes(raw.state)?raw.state:null,
 tick:raw.tick&&/^\d+$/.test(raw.tick)?Number(raw.tick):null,side:['0','1'].includes(raw.side)?Number(raw.side):null,
 scores:typeof raw.scores==='string'&&/^\d{1,7},\d{1,7}$/.test(raw.scores)?raw.scores.split(',').map(Number):null,
 outcome:['승리!','패배','무승부','판정 보류'].includes(raw.finalText)?raw.finalText:null};
}
export function bubbleAim(turn,pattern="sweep"){
 const points=pattern==="alternate"?[.36,.64]:[.22,.43,.68,.79,.57,.32,.49];
 return {x:points[turn%points.length],y:.36+(turn%3)*.07};
}
export function inputInterval(game,value){
 const n=value===undefined?(game==="puzzle-bubble"?4000:800):Number(value);
 if(!Number.isInteger(n)||n<250||n>30000)throw Error("invalid input interval");
 return n;
}
async function input(page,game,turn,pattern){
 const canvas=page.locator(game==='air-hockey'?'canvas[aria-label="에어하키 경기장"]':'.bubble-match-canvas');
 const box=await canvas.boundingBox();if(!box||box.width<20||box.height<20)return;
 if(game==='puzzle-bubble'){const aim=bubbleAim(turn,pattern);await page.mouse.click(box.x+box.width*aim.x,box.y+box.height*aim.y);return;}
 const y=turn%2?.28:.72;
 await page.mouse.move(box.x+box.width*.14,box.y+box.height*.5);
 await page.mouse.down();try{await page.mouse.move(box.x+box.width*.22,box.y+box.height*y,{steps:8});}finally{await page.mouse.up();}
}
export async function runMatch({browser,url,game,emit,waitMs=150000,playMs=210000,intervalMs=inputInterval(game),pattern="sweep"}){
 const contexts=await Promise.all([1,2].map(()=>browser.newContext({viewport:{width:1100,height:720}})));
 try{
  // One join at a time so seat selection is deterministic.
  const pages=await Promise.all(contexts.map(c=>c.newPage()));
  for(let i=0;i<2;i++){await join(pages[i],url,i+1);emit('joined',{seat:i+1});}
  emit('two_students_ready',{game});
  await until(async()=>{const rows=await Promise.all(pages.map(p=>read(p,game)));return rows.every(x=>x.diag?.phase==='playing'&&x.canvas&&(game!=='air-hockey'||x.state==='live'));},waitMs,'match did not start');
  emit('playing',{game});
  let turn=0,finished=false,nextInput=0;const deadline=Date.now()+playMs;
  while(Date.now()<deadline){
   const rows=await Promise.all(pages.map(p=>read(p,game)));emit('sample',{seats:rows});
   if(rows.every(x=>x.diag?.phase==='finished')){finished=true;break;}
   if(rows.some(x=>!x.diag||['unauthorized','replaced'].includes(x.diag.connection)))throw Error('student connection identity lost');
   if(Date.now()>=nextInput){
    await Promise.all(pages.map((p,i)=>rows[i].diag.phase==='playing'&&rows[i].canvas&&(game!=='air-hockey'||rows[i].state==='live')?input(p,game,turn+i,pattern):null));
    turn++;nextInput=Date.now()+intervalMs;
   }
   await sleep(400);
  }
  if(!finished)throw Error('match finish not observed');
  emit('two_students_finished',{game});return true;
 }finally{await Promise.all(contexts.map(c=>c.close()));}
}
async function main(){
 let stage='arguments',browser,log;
 try{
  const {values:v}=parseArgs({options:{game:{type:'string'},invite:{type:'string'},out:{type:'string'},chrome:{type:'string'},preflight:{type:'boolean'},headful:{type:'boolean'},'interval-ms':{type:'string'},aim:{type:'string'}}});
  stage='browser dependency';
  const {chromium}=await import(process.env.PLAYWRIGHT_MODULE||'playwright');
  stage='browser launch';
  browser=await chromium.launch({headless:!v.headful,...(v.chrome?{executablePath:v.chrome}:{})});
  if(v.preflight){const c=await browser.newContext();await c.newPage();await c.close();console.log('PREFLIGHT PASS: browser available');return;}
  stage='input settings';
  const intervalMs=inputInterval(v.game,v['interval-ms']),pattern=v.aim||'sweep';
  if(!['sweep','alternate'].includes(pattern))throw Error('invalid aim pattern');
  stage='private invitation';
  if(!v.invite||!v.out)throw Error('required files');
  const st=await lstat(v.invite);
  if(!st.isFile()||(st.mode&0o077)!==0||(process.getuid&&st.uid!==process.getuid())||st.size>512)throw Error('private file required');
  const url=invitation(await readFile(v.invite,'utf8'),v.game);
  stage='private output';log=await open(v.out,'wx',0o600);
  // FileHandle.writeFile is async; serialize records so none are lost on exit.
  let writes=Promise.resolve();
  const record=(event,data={})=>{const line=JSON.stringify({time:new Date().toISOString(),event,...data});console.log(line);writes=writes.then(()=>log.writeFile(line+'\n'));};
  stage='match';
  try{await runMatch({browser,url,game:v.game,emit:record,intervalMs,pattern});}finally{await writes;}
 }catch{console.error('HOLD: '+stage+'; no URL, token or raw browser error logged');process.exitCode=1;}
 finally{if(browser)await browser.close();if(log)await log.close();}
}
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href)await main();
