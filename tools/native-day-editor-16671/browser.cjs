const fs=require('fs'),assert=require('assert'),path=require('path');
const {chromium}=require(path.join(process.argv[3],'node_modules','playwright-core'));
const html=fs.readFileSync(process.argv[2],'utf8');
const css=[...html.matchAll(/<style(?:\s[^>]*)?>([\s\S]*?)<\/style>/g)].map(m=>m[1]).join('\n');
const section=html.match(/<section class="card tt-noise-card"[\s\S]*?<\/section>/)[0].replace(' hidden aria-label="소음 측정기"',' aria-label="소음 측정기"');
const candidates=[process.env['ProgramFiles(x86)'],process.env.ProgramFiles].filter(Boolean).map(p=>path.join(p,'Microsoft','Edge','Application','msedge.exe'));
const exe=candidates.find(p=>fs.existsSync(p));assert(exe,'Edge must be installed on the Windows test runner');
(async()=>{
 const browser=await chromium.launch({executablePath:exe,headless:true,args:['--no-sandbox']});
 try{
 const page=await browser.newPage({viewport:{width:1280,height:720}});
 await page.setContent('<!doctype html><meta charset="utf-8"><style>'+css+'</style><main class="grid" style="display:block!important;position:static!important;width:100%!important;height:100%!important">'+section+'</main>');
 const result=await page.evaluate(()=>{
 const c=document.querySelector('.tt-noise-card'),q=id=>document.getElementById(id),stage=c.querySelector('.tt-noise-stage'),meter=c.querySelector('.tt-noise-meter'),row=c.querySelector('.tt-noise-row'),title=c.querySelector('.tt-noise-title'),state=q('ttNoiseState'),gear=q('ttNoiseSettings'),records=q('ttNoiseRecords'),start=q('ttNoiseStart'),presets=q('ttNoisePresets');
 const icon=document.createElementNS('http://www.w3.org/2000/svg','svg');icon.setAttribute('class','tt-icon');title.prepend(icon);
 presets.innerHTML=['조용','수업 중','모둠 활동','노는 시간'].map(t=>'<button><span class="tt-noise-preset-label">'+t+'</span><svg class="tt-noise-preset-icon" viewBox="0 0 36 24"></svg></button>').join('');
 c.style.setProperty('--preset-count','4');c.hidden=false;
 const box=e=>{let r=e.getBoundingClientRect();return {x:r.x,y:r.y,w:r.width,h:r.height,right:r.right,bottom:r.bottom}};
 const snap=()=>[meter,row,records,start].map(box);
 const all=[];
 for(const [w,h] of [[290,290],[290,185],[220,220],[480,330],[150,130],[320,320]]){
 c.style.setProperty('width',w+'px','important');c.style.setProperty('height',h+'px','important');c.style.setProperty('box-sizing','border-box','important');c.style.setProperty('min-height','0','important');c.dataset.shape='round';c.dataset.compact=w<220||h<155?'1':'0';c.dataset.micro='0';c.dataset.presetIcons=h<190?'1':'0';
 state.textContent='꺼짐';start.textContent='시작';q('ttNoiseCurrent').textContent='0초';q('ttNoiseCurrent').dataset.digits='1';q('ttNoiseBest').textContent='0초';q('ttNoiseBest').dataset.digits='1';c.dataset.noiseActive='0';
 const first=snap(),g=first[0],stack=first[1],header=[title,state,gear].map(box),foot=box(presets);
 let drift=0;
 for(const [status,value,button] of [['조용해요','1','중지'],['조금 큰 소리','99','중지'],['시끄러워요','999','중지'],['신호 확인 중','86400','취소'],['꺼짐','0','시작']]){
 state.textContent=status;start.textContent=button;c.dataset.noiseActive=button==='중지'?'1':'0';
 q('ttNoiseCurrent').textContent=value+'초';q('ttNoiseCurrent').dataset.digits=String(value.length);
 q('ttNoiseBest').textContent='86400초';q('ttNoiseBest').dataset.digits='5';
 const next=snap();all.push({detail:true,w,h,status,first,next,stage:box(stage)});for(let i=0;i<first.length;i++)for(const key of ['x','y','w','h'])drift=Math.max(drift,Math.abs(first[i][key]-next[i][key]));
 }
 all.push({w,h,g,stack,header,foot,drift,titleFont:getComputedStyle(title).fontSize,recordFont:getComputedStyle(q('ttNoiseCurrent')).fontSize,stage:box(stage)});
 }
 return all;
 });
 for(const t of result){
 if(t.detail){console.log('GEOMETRY',JSON.stringify(t));continue;}const {g,stack,header,foot}=t;assert(t.drift<.1,'position drift '+JSON.stringify(t));
 assert(g.w>0&&Math.abs(g.w-g.h)<1,'non-square gauge '+JSON.stringify(t));
 assert(header.every(b=>b.bottom<=g.y+1),'header collides with gauge '+JSON.stringify(t));
 assert(g.bottom<=foot.y+1,'gauge collides with presets '+JSON.stringify(t));
 assert(Math.hypot(stack.w/2,stack.h/2)<=g.w*.40,'record stack exceeds safe ring interior '+JSON.stringify(t));
 assert(Math.abs(stack.x+stack.w/2-(g.x+g.w/2))<1&&Math.abs(stack.y+stack.h/2-(g.y+g.h/2))<1,'stack not centered '+JSON.stringify(t));
 console.log('PASS real Edge layout',t.w,t.h,'gauge',g.w,'title',t.titleFont,'record',t.recordFont,'drift',t.drift);
 }

 const squares=await page.evaluate(()=>{
  const c=document.querySelector('.tt-noise-card'),p=document.getElementById('ttNoisePresets'),g=c.querySelector('.tt-noise-meter');
  const rows=[];
  for(const [shape,w,h] of [['round',290,185],['round',290,290],['round',150,130],['round',220,220],['bar',480,100],['bar',380,85],['bar',600,145]]){
   for(const count of [2,3,4,5]){
    c.style.setProperty('width',w+'px','important');c.style.setProperty('height',h+'px','important');c.dataset.shape=shape;c.dataset.compact=h<155?'1':'0';c.dataset.micro='0';c.style.setProperty('--preset-count',String(count));
    p.innerHTML=Array.from({length:count},(_,i)=>'<button aria-pressed="'+(i===0)+'"><span class="tt-noise-preset-label">조용</span><svg class="tt-noise-preset-icon" viewBox="0 0 36 24"><path d="M2 8H8L16 2V22L8 16H2Z"/></svg></button>').join('');
    c.dataset.presetIcons='1';
    const box=e=>{const r=e.getBoundingClientRect();return {w:r.width,h:r.height,x:r.x,y:r.y,right:r.right,bottom:r.bottom}};
    const pr=box(p),gr=box(g),buttons=[...p.children].map(b=>({box:box(b),icon:box(b.querySelector('svg')),radius:getComputedStyle(b).borderTopLeftRadius}));
    c.dataset.presetIcons='0';const text=[...p.children].map(b=>({box:box(b),icon:getComputedStyle(b.querySelector('svg')).display}));
    rows.push({shape,w,h,count,pr,gr,buttons,text});
   }
  }return rows;
 });
 for(const t of squares){
  for(const b of t.buttons){
   assert(Math.abs(b.box.w-b.box.h)<1,'icon button not square '+JSON.stringify(t));
   assert.equal(b.radius,'8px');
   assert(b.box.x>=t.pr.x-.5&&b.box.right<=t.pr.right+.5,'button outside preset row '+JSON.stringify(t));
   assert(b.icon.w>0&&b.icon.h>0&&b.icon.w<=b.box.w&&b.icon.h<=b.box.h,'icon exceeds button '+JSON.stringify(t));
  }
  assert(t.buttons.every((b,i)=>i===0||b.box.x>=t.buttons[i-1].box.right-.5),'overlapping icons '+JSON.stringify(t));
  assert(t.gr.bottom<=t.pr.y+1,'gauge/preset overlap '+JSON.stringify(t));
  assert(t.text.every(b=>b.icon==='none'),'text mode changed');
  if(t.shape==='round'&&t.w===290&&t.h===185&&t.count===4)assert(t.buttons[0].box.w>=30&&t.buttons[0].box.w<=44,'requested compact square size');
  console.log('PASS real Edge icon preset',t.shape,t.w,t.h,t.count,JSON.stringify(t.buttons.map(b=>[b.box.w,b.box.h,b.radius])));
 }

 const day=html.match(/<dialog id="dayEditor"[\s\S]*?<\/dialog>/)[0].replace('<dialog id="dayEditor"','<dialog open id="dayEditor"');
 for(const width of [1280,480,360]){
  await page.setViewportSize({width,height:800});
  await page.setContent('<!doctype html><meta charset="utf-8"><style>'+css+'</style>'+day);
  const q=await page.evaluate(()=>{
   const el=document.querySelector('#dayEditor'),tools=el.querySelector('.tools'),b=document.createElement('button');b.id='ttDayToDday';b.textContent='📅 D-day로 복사';tools.append(b);
   const head=el.querySelector('.row'),style=getComputedStyle(head),rect=e=>{const r=e.getBoundingClientRect();return {x:r.x,y:r.y,w:r.width,h:r.height,right:r.right,bottom:r.bottom,font:parseFloat(getComputedStyle(e).fontSize)}};
   return {background:style.backgroundColor,border:style.borderBottomWidth,header:rect(head),title:rect(el.querySelector('h2')),close:rect(el.querySelector('#closeDay')),tools:rect(tools),buttons:[...tools.children].map(rect)};
  });
  assert.equal(q.background,'rgba(0, 0, 0, 0)');assert.equal(q.border,'0px');
  assert(q.title.right<=q.close.x+1,'title close overlap');
  assert(q.buttons.every(b=>b.w>0&&b.h>=56&&b.right<=q.tools.right+1),'button outside action row');
  assert(q.buttons.every((b,i)=>i===0||b.x>=q.buttons[i-1].right-.5),'buttons overlap');
  assert(q.buttons.every(b=>Math.abs(b.h-q.buttons[0].h)<1),'button heights differ');
  assert(q.buttons[0].font>=20&&q.buttons[1].font>=20&&q.buttons[2].font>=18);
  assert(q.buttons[2].w>=q.buttons[0].w,'D-day button too narrow');
  console.log('PASS real Edge day editor transparent title, large equal-height actions',width,JSON.stringify(q.buttons));
 }
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
