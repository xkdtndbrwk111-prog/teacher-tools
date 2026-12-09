const fs=require('fs'),vm=require('vm'),assert=require('assert');const d=fs.readFileSync(process.argv[2],'utf8');for(const m of d.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi))if(!/\bsrc\s*=/.test(m[1])&&(!/\btype\s*=/.test(m[1])||/javascript/.test(m[1])))new vm.Script(m[2]);const script=d.match(/<script id="tt-noise-script">([\s\S]*?)<\/script>/)[1];const c={};vm.createContext(c);vm.runInContext(script.split('(()=>{')[0],c);let s=c.ttNoiseState(),t=0,count=0;function step(level,n){let r;for(let i=0;i<n;i++){t+=100;r=c.ttNoisePolicy(s,level,48,100,t,count);if(r.action==='add')count++;if(r.action==='all')count=0;if(r.action==='one')count--}return r}step(10,21);assert.equal(count,0);step(10,120);assert.equal(count,6);step(90,5);assert.equal(count,6);step(52,19);assert.equal(count,6);step(52,1);assert.equal(count,5);step(90,12);assert.equal(count,0);step(10,20);assert.equal(count,0);step(10,30);assert(count>0);assert(d.includes("noise:{x:0,y:0,w:12,h:8,off:true}"));assert(script.includes("getTracks().forEach(t=>t.stop())"));assert(!script.includes("MediaRecorder"));console.log("PASS noise policy quiet arrival, brief spike tolerance, partial departure, loud flight, return, hidden default and local-only microphone cleanup");
const m=script.match(/builtinSparrow\.src='data:image\/png;base64,([A-Za-z0-9+/=]+)'/);assert(m);const png=Buffer.from(m[1],'base64');assert.equal(png.readUInt32BE(16),224);assert.equal(png.readUInt32BE(20),280);assert(!d.includes('ttNoiseAsset'));assert(!script.includes('class-noise-sparrow-v1'));assert(script.includes('image=builtinSparrow;button.disabled=false'));assert(script.includes('button.disabled=true'));console.log('PASS built-in sprite, no registration UI or stored asset dependency');

const social={Math:Object.create(Math),scale:2,feedGroup:null,feedCooldown:0,nextRelocate:0,quietBand:true,rideCooldown:0,innerWidth:1000,window:{ttHoja:{}},spots:[],birds:[]};social.Math.random=()=>0.1;
vm.createContext(social);
vm.runInContext(script.slice(script.indexOf('function birdTone('),script.indexOf('function cleanup(')),social);
vm.runInContext(script.slice(script.indexOf('function rand(lo,hi)'),script.indexOf('function paint(b,t)')),social);
assert.equal(social.birdTone(.1),.85);assert.equal(social.birdTone(.3),1.15);assert.equal(social.birdTone(.7),1);
const mk=(x,y,i)=>({x,y,idx:i,el:{},range:24});social.spots=[mk(100,100,0),mk(150,100,1),mk(180,100,2),mk(100,300,3),mk(200,500,4),mk(500,300,5)];
const make=(p)=>({kind:'rest',p,x:p.x,y:p.y,offset:0,phase:0,face:1,brightness:.85});
social.birds=social.spots.slice(0,3).map(make);
social.beginFeed(social.birds[0],1000);
assert.equal(social.feedGroup.members.length,3);assert.equal(social.birds[0].kind,'feed');assert.equal(social.birds[1].kind,'feedFly');assert.equal(social.birds[2].kind,'feedFly');
for(const b of social.birds){b.kind='feed';b.x=b.p.x;b.y=b.p.y}
social.socialTick(8000,true);assert.equal(social.birds.filter(b=>b.kind==='transfer').length,1);const mover=social.birds.find(b=>b.kind==='transfer');assert.notEqual(mover.p.y,100);assert.equal(mover.brightness,.85);
social.socialTick(9000,true);assert.equal(social.birds.filter(b=>b.kind==='transfer').length,1);
social.landRest(mover,9000);social.socialTick(10000,true);assert.equal(social.birds.filter(b=>b.kind==='transfer').length,1);
social.feedGroup=null;social.birds=social.spots.slice(0,3).map(make);social.nextRelocate=1;social.socialTick(20000,true);assert.equal(social.birds.filter(b=>b.kind==='transfer').length,1);
social.birds=social.spots.slice(0,3).map(make);social.feedCooldown=0;social.beginFeed(social.birds[0],30000);social.birds.forEach(b=>b.leaveAt=31000);social.socialTick(30100,false);assert.equal(social.feedGroup,null);assert(social.birds.every(b=>b.leaveAt===31000));
assert(script.includes("['idle2','idle3','eat','peck','walk','hop','turn']"));
console.log('PASS fixed tones, unchanged action choices, nearby flock feeding, sequential cross-row dispersion, occasional transfers and noise priority');

assert(d.includes('WIDGETS.noise.min=[9,8]'));
assert(d.indexOf('WIDGETS.noise.min=[9,8]')>d.indexOf('widget.min=ttSquareMin(widget.min)'));
assert(d.includes('data-compact="1"')&&d.includes('data-micro="1"'));
const callbacks={},attrs={},popup={hidden:true,style:{},offsetWidth:280,offsetHeight:170,contains:e=>e==='inside'},gear={contains:e=>e==='gear',setAttribute:(k,v)=>attrs[k]=v,getBoundingClientRect:()=>({right:180,top:250,bottom:270}),focus:()=>{}},card={hidden:false};
const ui={options:popup,settings:gear,card,preset:{},rename:{},selectedMode:'normal',modeConfig:{normal:{name:'일반 수업'}},innerWidth:600,innerHeight:400,document:{body:{classList:{contains:()=>false}},addEventListener:(k,v)=>callbacks[k]=v}};
vm.createContext(ui);
vm.runInContext(script.slice(script.indexOf("function closeSettings()"),script.indexOf("window.addEventListener('resize',positionSettings)")),ui);
gear.onclick();assert.equal(popup.hidden,false);assert.equal(attrs['aria-expanded'],'true');assert.equal(popup.style.left,'8px');assert.equal(popup.style.top,'74px');
callbacks.pointerdown({target:'inside'});assert.equal(popup.hidden,false);
callbacks.pointerdown({target:'gear'});assert.equal(popup.hidden,false);
callbacks.pointerdown({target:'outside'});assert.equal(popup.hidden,true);assert.equal(attrs['aria-expanded'],'false');
gear.onclick();callbacks.keydown({key:'Escape',stopPropagation(){}});assert.equal(popup.hidden,true);
gear.onclick();gear.onclick();assert.equal(popup.hidden,true);
assert(script.includes('document.body.append(options)'));
console.log('PASS actual minimum 9x8 after grid conversion, compact gauge rules, popup outside touch, inside controls, Escape and settings toggle');

assert(d.includes('id="ttNoisePresets"')&&d.includes('id="ttNoiseHandle"')&&d.includes('id="ttNoisePresetName"'));
assert(d.includes('#week .schedule .tt-special-tag{background:var(--tt-badge-blue-bg)'));
assert(script.includes("detachMicGraph();resetMicWatch();"));
assert(script.includes("if(!micLive())"));
assert(script.includes("window.addEventListener('pagehide',releaseMic)"));
assert(script.includes("modeConfig[selectedMode].limit=+threshold.value"));
assert(script.includes("limitValue.hidden=true;delete card.dataset.limitAdjusting;renderModes();saveModes()"));
assert(script.includes("limitValue.hidden=false"));
const e={Math,q:()=>({dataset:{}}),policy:{},ttNoiseState:()=>({}),threshold:{value:'48'},card:{dataset:{shape:'bar'},style:{setProperty(){}}},handle:{style:{setProperty(){}},setAttribute(){}},limitValue:{},modeConfig:{normal:{limit:48},read:{limit:30}},selectedMode:'normal',meter:{getBoundingClientRect:()=>({left:0,top:0,width:100,height:100})}};
vm.createContext(e);
vm.runInContext(script.slice(script.indexOf('function clampLimit('),script.indexOf('function finishDrag(')),e);
e.setLimit(90);assert.equal(e.modeConfig.normal.limit,85);assert.equal(e.modeConfig.read.limit,30);e.setLimit(12);assert.equal(e.modeConfig.normal.limit,15);
assert.equal(e.pointerLimit({clientX:70,clientY:20}),70);e.card.dataset.shape='round';assert.equal(e.pointerLimit({clientX:50,clientY:0}),50);
const up=fs.readFileSync(require('path').join(require('path').dirname(process.argv[2]),'update-ui.js'),'utf8');const notes=up.match(/<div id="ttRecentChanges" data-retention="3">([\s\S]*?)<\/div>/);assert(notes);assert.deepEqual([...notes[1].matchAll(/<h4>V(.*?)<\/h4>/g)].map(m=>m[1]),['1.66.71','1.66.70','1.66.69']);
console.log('PASS per-mode threshold, drag geometry, persistent mic lifecycle, board palette and three release history entries');

assert(!d.includes('<option value="custom">사용자 지정</option>'));
assert(d.includes('id="ttNoiseAdd"')&&d.includes('id="ttNoiseDelete"'));
assert(d.includes('.tt-noise-card[data-shape="bar"] #ttNoisePresets{grid-area:2/2;'));
const modeTest={modeConfig:{read:{limit:30},normal:{limit:48},group:{limit:70}},PRESETS:{read:30,normal:48,group:70},threshold:{value:'42'},Date,selectedMode:'normal',rename:{focus(){},select(){}},preset:{value:'normal'}};
modeTest.chooseMode=k=>{modeTest.selectedMode=k};
vm.createContext(modeTest);
vm.runInContext(script.slice(script.indexOf('function sortedModes()'),script.indexOf('function chooseMode(')),modeTest);
assert.equal(Array.from(modeTest.sortedModes()).join(','),'read,normal,group');modeTest.modeConfig.normal.limit=20;assert.equal(Array.from(modeTest.sortedModes()).join(','),'normal,read,group');
modeTest.addMode();modeTest.addMode();modeTest.addMode();assert.equal(Object.keys(modeTest.modeConfig).length,5);
modeTest.preset.value=modeTest.selectedMode;modeTest.deleteMode();assert.equal(Object.keys(modeTest.modeConfig).length,4);assert.equal(modeTest.selectedMode,'normal');
modeTest.preset.value='read';modeTest.deleteMode();assert.equal(Object.keys(modeTest.modeConfig).length,4);
console.log('PASS preset sorting, five-mode maximum, optional addition and deletion, responsive placement');

const rider={Math:Object.create(Math),quietBand:true,rideCooldown:0,scale:2,birds:[],spots:[]};rider.Math.random=()=>.1;
vm.createContext(rider);
vm.runInContext(script.slice(script.indexOf('function rand(lo,hi)'),script.indexOf('function paint(b,t)')),rider);
const rp=mk(100,100,0),same=mk(110,100,1),below=mk(200,250,2);const rb={kind:'ride',part:'head',p:rp,x:100,y:100,offset:0,face:1,brightness:1};rider.birds=[rb];rider.spots=[rp,same,below];
rider.ridePeckPlan(rb,1000);assert.equal(rb.ridePeckAt,6500);assert.equal(rider.ridePeckStep(rb,6400),'');assert.equal(rider.ridePeckStep(rb,6500),'peck');assert.equal(rider.ridePeckStep(rb,7400),'react');assert.equal(rider.ridePeckStep(rb,7600),'');
rider.rideRelocate(rb,7600);assert.equal(rb.kind,'transfer');assert.equal(rb.p,below);assert.equal(rb.fromY,100);
rb.kind='ride';rider.ridePeckPlan(rb,10000);rb.leaveAt=15500;assert.equal(rider.ridePeckStep(rb,16000),'');
assert(script.includes("if(b.kind!=='rest'||!quietBand"));
assert(script.includes("window.ttHoja?.noiseRidePeck?.(b.part);rideRelocate(b,t)"));
const hst={x:100,feet:200,act:'sit',path:{x0:0,x1:500,y:200},sleeping:false,classNap:false,talking:false};
const h={st:hst,S:2,ttHudSafeFeet:()=>true,hojaHudHeight:()=>100,cv:{hidden:false},window:{},document:{querySelector:()=>null},dashboardSpeakerAvailable:()=>true,performance:{now:()=>10000},Date,rnd:(a,b)=>a,pickOne:a=>a[0],noiseReactionUntil:0,noiseSpeech:false,walkTo:(dest,run,flee)=>{hst.to={x:dest,run,flee};hst.act='run'},say:(l,o)=>{h.spoken={l,o}},cancelSpeech(){},paths:()=>[]};
vm.createContext(h);vm.runInContext(d.slice(d.indexOf(' let noisePeckRunUntil=0;'),d.indexOf(' function noiseStop(){noisePeckRunUntil=0;')),h);
assert.equal(h.noiseRidePeck('head'),true);assert.equal(hst.act,'run');assert.equal(hst.to.run,true);assert.equal(hst.to.flee,true);assert.equal(h.spoken.o.quiet,true);assert(h.spoken.l.text.includes('머리'));assert.equal(h.noiseRidePeck('head'),false);
hst.act='sit';assert.equal(h.noiseRidePeck('tail'),true);assert(h.spoken.l.text.includes('꼬리'));hst.act='sit';hst.escape={};assert.equal(h.noiseRidePeck('tail'),false);
console.log('PASS isolated rider peck timing, noise priority, cross-row escape, silent Hoja dash and three-version history');

new vm.Script(up);
const track={readyState:'live',enabled:true,muted:false,addEventListener(){},stop(){this.readyState='ended'}};
let calls=0, nodes=0, signal=.001;
function node(){return {connect(){},disconnect(){},gain:{value:1},getFloatTimeDomainData(a){a.fill(signal)}}}
class AC{constructor(){this.state='running';this.destination={}}createMediaStreamSource(){nodes++;return node()}createAnalyser(){return node()}createGain(){return node()}resume(){this.state='running';return Promise.resolve()}close(){this.state='closed';return Promise.resolve()}}
const mic={stream:null,ac:null,an:null,generation:1,active:true,pending:false,info:{},performance:{now:()=>3000},blocked:()=>false,AudioContext:AC,navigator:{mediaDevices:{getUserMedia:async()=>{calls++;const t={...track,readyState:'live'};return {getTracks:()=>[t],getAudioTracks:()=>[t]}}}},setTimeout,clearTimeout,cleanup:()=>{mic.active=false}};
vm.createContext(mic);
vm.runInContext(script.slice(script.indexOf('let micSource=null'),script.indexOf('async function start()')),mic);
vm.runInContext(script.slice(script.indexOf('const samples=new Float32Array(1024)'),script.indexOf('function perches()')),mic);
async function lifecycle(){assert(await mic.prepareMic(1));assert(mic.micUsable());assert.notEqual(mic.sample(),null);mic.detachMicGraph();assert(!mic.micUsable());assert(mic.micLive());assert(await mic.prepareMic(1));assert.equal(calls,1);assert.equal(nodes,2);signal=0;assert.equal(mic.sample(),null);assert.equal(mic.micWatch(null,0),false);await mic.recoverMic(3000);assert.equal(calls,2);signal=.000001;assert.equal(mic.sample(),0);assert.equal(mic.micWatch(0,6000),true);assert(mic.micLive());mic.dropMic();assert(!mic.micLive());console.log('PASS retained stream, rebuilt analyser, zero-sample recovery, genuine low-level quiet signal and teardown')}
async function uiTest(){
 const controls={};const fake=()=>({disabled:false,textContent:'',checked:false,addEventListener(k,fn){this[k]=fn}});
 const pane={append(){}},section={className:'',innerHTML:'',querySelector(q){return controls[q]??=fake()}};
 let t=0,posts=0,token=0,server={current:'1.66.58',latest:'1.66.58',status:'current',message:'ok',checkedAt:'2026-12-08T00:00:00Z',autoStartup:true,startupSupported:true,manualSupported:true,manualQueued:false};
 const timers=[];const ui={window:{ttAddPane:()=>pane},document:{createElement:()=>section,querySelector:()=>null},Date,AbortController,setTimeout:(f,n)=>{timers.push({f,n});return ++t},clearTimeout(){},fetch:async(path,opts)=>{if(path.endsWith('/status'))return {ok:true,json:async()=>({...server,token:'token'+ ++token})};if(path.endsWith('/apply')){assert.equal(opts.headers['X-TT-Update-Token'],'token'+token);posts++;server={...server,manualQueued:true,status:'checking'};return {ok:true,json:async()=>({...server})}}throw Error(path)}};
 vm.createContext(ui);vm.runInContext(up.slice(0,up.indexOf("(()=>{'use strict';const p=document.querySelector('#ttUpdateNow')")),ui);
 const flush=async()=>{for(let i=0;i<20;i++)await Promise.resolve()};await flush();
 controls['#ttUpdateNow'].click();await flush();assert.equal(posts,1);assert(controls['#ttUpdateRequest'].textContent.includes('접수'));assert(controls['#ttUpdateNow'].disabled);
 server={...server,manualQueued:false,status:'current',checkedAt:'2026-12-08T01:00:00Z'};
 const task=timers.filter(x=>x.n===250||x.n===1000).at(-1);task.f();await flush();assert(controls['#ttUpdateRequest'].textContent.includes('서버 확인 완료'));assert(!controls['#ttUpdateNow'].disabled);console.log('PASS serialized manual request, acknowledged queue, fresh checked timestamp and restored button');
}
(async()=>{await lifecycle();await uiTest()})().catch(e=>{console.error(e);process.exitCode=1});

assert(d.includes("window.ttIcon('settings')"));
assert(d.includes('<span class="tt-noise-title">소음 측정기</span>'));
assert(d.includes('grid-template-rows:max-content minmax(0,1fr) max-content max-content'));
assert(d.includes('body:not(.layout-editing) .spk-vol *{cursor:pointer!important}'));
const holdSrc=d.slice(d.indexOf('const HOLD=600;'),d.indexOf("document.addEventListener('pointermove',e=>{if(holdAt"));
assert(holdSrc.includes("if(e.target.closest?.('.spk-vol,.tt-noise-meter,#ttNoiseHandle'))return;"));
{
 const vm=require('node:vm');let onDown,scheduled=0,entered=0;const env={document:{body:{classList:{contains:()=>false,remove(){},add(){}}},querySelector:()=>null,addEventListener:(n,fn)=>{if(n==='pointerdown')onDown=fn}},clearTimeout(){},setTimeout(fn){scheduled++;fn();return 1},innerWidth:1920,layoutEnter(){entered++},window:{}};
 vm.runInNewContext(holdSrc,env);
 const evt=volume=>({button:0,isPrimary:true,target:{closest:s=>s==='main.grid,body>header'?{}:s==='.spk-vol,.tt-noise-meter,#ttNoiseHandle'&&volume?{}:null}});
 onDown(evt(true));assert.equal(scheduled,0);assert.equal(entered,0);
 onDown(evt(false));assert.equal(scheduled,1);assert.equal(entered,1);
}
console.log('PASS shared settings icon, reserved noise title row, volume hold exclusion and ordinary widget hold preserved');

{
 const c={Math,Number};vm.createContext(c);
 vm.runInContext(script.slice(script.indexOf('function ttNoiseRecordStep('),script.indexOf('// Injected within the existing noise widget closure.')),c);
 const phase=c.ttNoiseSchedulePhase;
 assert.equal(phase('lesson',550,540,730,780,510),'lesson');
 assert.equal(phase('break',580,540,730,780,510),'break');
 assert.equal(phase('lunch',745,540,730,780,510),'break');
 assert.equal(phase('off',745,540,730,780,510),'break');
 assert.equal(phase('off',520,540,730,780,510),'morning');
 assert.equal(phase('off',509,540,730,780,510),'off');
 assert.equal(phase('unknown',520,540,730,780,510),'off');
 assert.equal(phase('off',900,540,730,780,510),'off');
 let r={date:'',current:0,best:0,at:null,key:null};const step=(t,v=true,q=true,key='normal:48',date='2026-12-08')=>c.ttNoiseRecordStep(r,date,t,v,q,key);
 for(let i=0;i<=30;i++)step(i*100);
 assert.equal(r.current,3000);assert.equal(r.best,3000);
 step(3100,true,false);assert.equal(r.current,0);assert.equal(r.best,3000);
 step(3200);step(3300);assert.equal(r.current,100);
 step(3400,false);assert.equal(r.current,0);
 step(3500);step(4500);assert.equal(r.current,0);assert.equal(r.best,3000);
 step(4600);step(4700,true,true,'group:70');assert.equal(r.current,0);assert.equal(r.best,3000);
 step(4800,true,true,'group:70','2026-12-09');assert.equal(r.current,0);assert.equal(r.best,0);
 assert(script.includes('if(!micWatch(raw,t)){noiseRecordSample(t,false,false);'));
 assert(script.includes('noiseRecordSample(t,true,level<=+threshold.value)'));
 assert(d.includes('id="ttNoiseCurrent"')&&d.includes('id="ttNoiseBest"'));
 console.log('PASS class/break/lunch/morning selection, contiguous quiet time, stop/no-signal/gap/preset/day resets and best retained within day');
}

{
 let state=c.ttNoiseState(),r;
 for(let i=0;i<19;i++){r=c.ttNoisePolicy(state,i%2?56:51,48,100,i*100,6);assert.equal(r.action,'')}
 r=c.ttNoisePolicy(state,51,48,100,2000,6);assert.equal(r.action,'one');
 for(let i=1;i<20;i++){r=c.ttNoisePolicy(state,51,48,100,2000+i*100,5);assert.equal(r.action,'')}
 r=c.ttNoisePolicy(state,51,48,100,4000,5);assert.equal(r.action,'one');
 for(let i=1;i<=12;i++)r=c.ttNoisePolicy(state,90,48,100,4000+i*100,4);assert.equal(r.action,'all');
 state=c.ttNoiseState();for(let i=0;i<15;i++)c.ttNoisePolicy(state,51,48,100,i*100,6);
 for(let i=0;i<4;i++)c.ttNoisePolicy(state,20,48,100,2000+i*100,6);
 assert.equal(state.over,0);
 assert(d.includes('#ttNoiseRecords{grid-area:2/1/3/3;justify-self:center;align-self:center;z-index:1;pointer-events:none'));
 assert(d.includes('#ttNoisePresets button{background:var(--pb,var(--control));color:var(--pf,'));
 assert(d.includes('#ttNoisePresets button[aria-pressed="true"]{background:var(--pb,var(--control));color:var(--pf,'));
 assert(d.includes('#ttNoiseCurrent{font-size:2.6em;line-height:1;font-weight:800'));
 assert(d.includes('#ttNoiseBest{color:var(--text-secondary)}'));
 for(const tone of ['green','blue','yellow','orange','red'])assert(d.includes('button[data-tone="'+tone+'"]{--pb:var(--tt-badge-'+tone+'-bg);--pf:var(--tt-badge-'+tone+'-fg)}'));
 assert(script.includes("tones=['green','blue','yellow','orange','red']"));
 assert(script.includes('b.dataset.tone=tones[i]'));
 assert(script.includes("if(res.action==='all'){quietBand=false;feedGroup=null;queueFlee(present,t)}"));
 console.log('PASS yellow grace and repeated single departure, red flock escape, reset after quiet, centered record and shared theme');
}

{
 const weather={Uint8ClampedArray};vm.createContext(weather);
 vm.runInContext(d.slice(d.indexOf('function wxRepairRainArt('),d.indexOf(' const wxIcons={};')),weather);
 const px=(x,y)=>(y*32+x)*4,blue=[74,168,255,255],outline=[38,51,85,255],edge=[41,33,56,255];
 const make=()=>{let a=new Uint8ClampedArray(4096);return{a,getContext(){return {getImageData(){return {data:new Uint8ClampedArray(a)}},putImageData(p){a.set(p.data)}}}}};
 for(const [name,centers,speed] of [['drizzle',[16],.6],['light_rain',[13,19],1.2],['heavy_rain',[10,16,22],2.4]]){
  const top=make(),fall=make(),o={top,fall};
  const heavy=name==='heavy_rain',band=heavy?20:24,sourceX=heavy?17:15,end=heavy?27:29;
  if(!heavy)for(const x of [9,15,21])top.a.set(blue,px(x,23));
  top.a.set([58,51,71,255],px(12,19));
  for(let y=band;y<=end;y++){
   const x=sourceX-(y>=(heavy?23:26)?1:0);
   fall.a.set(y===end?outline:blue,px(x,y));
   if(y<end&&(!heavy||y>=22))for(const side of [-1,1])fall.a.set(outline,px(x+side,y));
  }
  fall.a.set(blue,px(2,band)); // unrelated source lane must be removed
  weather.wxRepairRainArt(o,name);
  assert.equal(o.speed,speed);
  assert.deepEqual([...top.a.slice(px(12,heavy?21:19),px(12,heavy?21:19)+4)],[58,51,71,255]);
  if(!heavy)for(const x of [9,15,21])assert.deepEqual([...top.a.slice(px(x,23),px(x,23)+4)],edge);
  for(let y=band;y<=end+1;y++){
   const actual=[];for(let x=0;x<32;x++)if(fall.a[px(x,y)]===74&&fall.a[px(x,y)+1]===168&&fall.a[px(x,y)+2]===255)actual.push(x);
   const expected=y===band||y===end+1?[]:centers.map(x=>x-(y-1>=(heavy?23:26)?1:0));
   assert.deepEqual(actual,expected,name+' row '+y);
  }
  for(const x of centers)assert.deepEqual([...fall.a.slice(px(x,band),px(x,band)+4)],outline);
  assert.equal(fall.a[px(2,band)+3],0);
  assert.equal(centers.reduce((a,b)=>a+b,0)/centers.length,16);
 }
 assert(d.includes('wxRepairRainArt(o,name);'));
 assert(d.includes('g.drawImage(o.fall,0,s);g.drawImage(o.fall,0,s-h)'));
 assert(!d.includes('function wxRainParticles'));
 console.log('PASS centered 1/2/3 original diagonal streaks, restored outline, precise .6/1.2/2.4 speeds');
}

{
 const v=d.indexOf("const vertical=()=>wrap.closest('[data-tools-direction]')"); const a=d.lastIndexOf('let drag=null;',v),b=d.indexOf('// Switching speakers gives',v);
 assert(a>=0&&b>a);
 const listeners={},calls=[],mute={},track={contains:e=>e===track||e===fill,getBoundingClientRect:()=>({left:100,width:200,bottom:300,height:200})},fill={};
 let orientation='horizontal',editing=false;
 const env={vol:{addEventListener:(n,f)=>listeners[n]=f,setPointerCapture(){},classList:{add(){},remove(){}}},wrap:{closest:()=>({dataset:{toolsDirection:orientation}})},track,mute,level:50,muted:false,ok:true,document:{body:{classList:{contains:()=>editing}}},draw(){},send:o=>calls.push({...o})};
 vm.createContext(env);vm.runInContext(d.slice(a,b),env);
 const evt=(target,x,y)=>({target,clientX:x,clientY:y,pointerId:1,button:0,isPrimary:true,stopPropagation(){},preventDefault(){}});
 listeners.pointerdown(evt(track,250,150));listeners.pointerup(evt(track,250,150));assert.equal(env.level,75);assert.equal(calls.at(-1).level,75);
 listeners.pointerdown(evt(fill,200,150));listeners.pointermove(evt(fill,280,150));listeners.pointerup(evt(fill,280,150));assert.equal(env.level,90);
 orientation='vertical';listeners.pointerdown(evt(track,200,150));listeners.pointerup(evt(track,200,150));assert.equal(env.level,75);
 listeners.pointerdown(evt(track,200,200));listeners.pointermove(evt(track,200,120));listeners.pointercancel(evt(track,200,120));assert.equal(env.level,90);
 const n=calls.length;listeners.pointerdown(evt(mute,200,150));assert.equal(calls.length,n);listeners.click(evt(mute,200,150));assert.equal(env.muted,true);
 editing=true;listeners.pointerdown(evt(track,200,150));assert.equal(env.level,90);editing=false;
 env.ok=false;listeners.pointerdown(evt(track,200,150));assert.equal(env.level,90);
 console.log('PASS speaker track click 50 to 75, horizontal and vertical drag, mute, edit and unavailable guards');
}

{
 const css=d.slice(d.indexOf('/* 1.66.71: horizontal noise widget'),d.indexOf('/* V1.66.71: gauge and record stack'));
 assert(css.length>500);
 const grid='main.grid>.tt-noise-card[data-shape="bar"]';
 assert(css.includes('grid-template-rows:minmax(0,1fr) minmax(0,.8fr) minmax(0,1fr)'));
 for(const [name,area] of [['.tt-noise-title','1/1'],['#ttNoiseRecords','1/2'],['#ttNoiseState','1/3'],['#ttNoiseSettings','1/5'],['.tt-noise-meter','2/1/3/6'],['#ttNoiseStart','1/4'],['#ttNoisePresets','3/1/4/6']]){
  assert(css.includes(grid+' '+name+'{grid-area:'+area+';'),name);
 }
 assert(css.includes('.tt-noise-meter{grid-area:2/1/3/6;width:100%;justify-self:stretch;'));
 assert(!css.includes('[data-shape="round"]'));
 assert(d.includes("noise:'megaphone'"));
 assert(d.includes("megaphone:'<path"));
 assert(d.includes("card.querySelector(':scope > h2 > .tt-noise-title')"));
 assert(css.includes('.tt-noise-title>.tt-icon{width:1.1em;height:1.1em;'));
 console.log('PASS shared noise megaphone registry and title selector for both shapes and widget menus');
 assert(css.includes('#ttNoiseInfo{display:none}'));
 assert(css.includes('#ttNoisePresets{grid-area:3/1/4/6;width:100%;'));
 console.log('PASS horizontal three-row grid, header record/status/settings, full-width gauge and presets, header start and round layout untouched');
}


{
 const registry=d.slice(d.indexOf('window.ttIcon=(name)=>'),d.indexOf('window.ttIcon=(name)=>')+18000);
 const map=d.match(/const cardIcons=\{([^}]+)\};/)[1];
 for(const [id,name] of [['week','book'],['meal','utensils'],['calendar','calendar'],['tools','game'],['memo','memo'],['weather','weather'],['photos','image'],['house','home'],['noise','megaphone'],['timer','timer'],['dday','calendarClock'],['podo','grapes'],['checklist','listCheck'],['qr','qrCode']]){
  assert(map.includes(id+":'"+name+"'"),id);assert(registry.includes(name+":'"),name);
 }
 const a=d.indexOf(' function removePrefix(element,glyphs)'),b=d.indexOf(' function normalizeCard(card)',a);
 const helper=d.match(/window\.ttSetWidgetLabel=\(element,name,value\)=>\{[^\n]+?\};/)[0];
 const env={Node:{TEXT_NODE:3},window:{},icon:n=>'<svg class="tt-icon" aria-hidden="true" data-test="'+n+'"></svg>'};
 vm.createContext(env);vm.runInContext(d.slice(a,b)+helper,env);
 const make=()=>{
  let value='',icons=[];
  const el={get textContent(){return value},set textContent(v){value=v;icons=[]},get childNodes(){return[{nodeType:3,get textContent(){return value},set textContent(v){value=v}}]},querySelectorAll(){return icons},insertAdjacentHTML(pos,html){assert.equal(pos,'afterbegin');const v={html,remove(){icons=icons.filter(x=>x!==v)}};icons.unshift(v)}};
  return el;
 };
 const e=make();env.window.ttSetWidgetLabel(e,'timer','타이머');const first=e.querySelectorAll()[0];
 env.window.ttSetWidgetLabel(e,'timer','타이머');assert.equal(e.querySelectorAll().length,1);assert.equal(e.querySelectorAll()[0],first);
 env.window.ttSetWidgetLabel(e,'timer','스톱워치');assert.equal(e.textContent,'스톱워치');assert.equal(e.querySelectorAll().length,1);
 const qr=make();env.window.ttSetWidgetLabel(qr,'qrCode','<img src=x onerror=alert(1)>');assert.equal(qr.textContent,'<img src=x onerror=alert(1)>');assert.equal(qr.querySelectorAll().length,1);
 const dy=make();dy.textContent='📅 D-day';env.putIcon(dy,'calendarClock',['📅']);assert.equal(dy.textContent,'D-day');assert.equal(dy.querySelectorAll().length,1);
 for(const token of [':scope > .tt-tw-head > span',':scope > .podo-sheet > .podo-head > h2',':scope > .tt-dash-head > h2',"id?.startsWith('qr-')?'qr'","id?.startsWith('checklist-')?'checklist'","window.ttSetWidgetLabel(name,'listCheck',l.title)","window.ttSetWidgetLabel(label,'qrCode',item.title||'QR 링크')","window.ttIcon(item.kind==='check'?'listCheck':'qrCode')","button.hasAttribute('data-add-qr-extra')?'qrCode'","button.hasAttribute('data-add-checklist-extra')?'listCheck'"])assert(d.includes(token),token);
 assert(up.includes('교육활동 날짜 편집창 제목 영역의 흰색 박스 제거'));assert(up.includes('저장·취소 글자 확대 및 D-day 복사 버튼 확대'));assert(!notes[1].includes('<h4>V1.66.68</h4>')); // history intentionally retains only three releases
 console.log('PASS all 14 widget icon mappings, dynamic QR and checklist, timer/stopwatch stable title, safe literal labels and deduplication');
}


{
 const src=d.slice(d.indexOf('function ttWidgetWiggleAngle('),d.indexOf('// Cards know their own size'));
 const env={Math};vm.createContext(env);vm.runInContext(src,env);
 for(const width of [200,320,480,800,1200,1800,2400,3840]){
  const angle=env.ttWidgetWiggleAngle(width);
  assert(Math.abs(Math.sin(angle*Math.PI/180)*width/2-.8)<1e-9,'vertical edge travel at '+width);
 }
 assert(env.ttWidgetWiggleAngle(1200)<env.ttWidgetWiggleAngle(320));
 assert(env.ttWidgetWiggleAngle(10)<=.5);
 assert(!d.includes('.layout-editing .card:has(>.tt-widget-manage){animation:none'));
 assert(!d.includes('body.layout-editing .photo-card.tt-photo-rail-open{animation:none'));
 assert(d.includes('rotate:calc(-1 * var(--tt-wiggle-angle,.18deg))'));
 assert(d.includes('body.layout-editing .grid>.card.dragging{z-index:3;animation:none'));
 assert(d.includes('prefers-reduced-motion:reduce){body.layout-editing .grid>.card{animation:none}'));
 const node=()=>({style:{gridArea:'1 / 1 / span 4 / span 6'},classList:{add(){},remove(){},toggle(){}},remove(){},hidden:false});
 let capt=0,released=0;
 const capture={setPointerCapture(){capt++},hasPointerCapture(){return true},releasePointerCapture(){released++}};
 const event=(x,y,id=1)=>({button:0,isPrimary:true,pointerId:id,clientX:x,clientY:y,preventDefault(){}});
 const events={},gridEvents={},cards={},items={},WIDGETS={};
 for(const id of ['week','meal','calendar','tools','memo','photos','weather','house','noise','timer','dday','podo','checklist','qr','qr-x','checklist-x','memo-x','draw-x']){
  cards[id]=node();items[id]={x:2,y:2,w:6,h:4,z:0};WIDGETS[id]={min:[2,2]};
 }
 const E={layoutDrag:null,layout:{items},WIDGETS,GRID_CELL:20,GRID_COLS:48,GRID_ROWS:27,GRID_SIDE:0,
  document:{body:{classList:{contains:()=>true,add(){},remove(){}}},createElement:node},
  gridBox:{append(){},addEventListener:(n,f)=>gridEvents[n]=f},
  window:{addEventListener:(n,f)=>events[n]=f,ttEditRailSync(){}},
  widgetCard:id=>cards[id],getComputedStyle:()=>({columnGap:'0',rowGap:'0'}),
  ttVisibleRect:r=>({...r}),ttQrId:id=>id.startsWith('qr'),ttQrResize:(s,dx,dy,cx,cy)=>({...s,w:s.w+cx,h:s.h+cx}),
  layoutMessage(){},layoutApply(){}};
 vm.createContext(E);
 vm.runInContext(d.slice(d.indexOf('function layoutDragEnd(){'),d.indexOf("gridBox.addEventListener('click',e=>{",d.indexOf('function layoutDragEnd(){'))),E);
 vm.runInContext(d.slice(d.indexOf('function ttBeginWidgetDrag('),d.indexOf('// Photo album: the local server reads')),E);
 for(const id of Object.keys(cards)){
  const over={dataset:{w:id}};
  assert(E.ttBeginWidgetDrag(event(0,0),over,capture));
  events.pointermove(event(40,20));events.pointerup(event(40,20));
  assert.equal(items[id].x,4,id);assert.equal(items[id].y,3,id);assert.equal(E.layoutDrag,null);
  assert(E.ttBeginWidgetDrag(event(0,0),over,capture));
  events.pointermove(event(60,60));events.pointercancel(event(60,60));
  assert.equal(items[id].x,4,id);assert.equal(E.layoutDrag,null);
 }
 assert.equal(capt,released);
 assert(d.includes('ttBeginWidgetDrag(e,overlay,label)'));
 assert(d.includes("window.addEventListener('lostpointercapture'"));
 console.log('PASS equal vertical wiggle for narrow/wide cards, management-card animation, reduced motion, and move/cancel across 18 widget IDs');
}

assert(!d.includes('시작 버튼을 누르면 마이크를 사용합니다.'));
assert(d.includes('WIDGETS.noise.min=[9,8]'));
assert(d.includes('grid-template-rows:minmax(0,1fr) max-content;'));
assert(d.includes('width:var(--tt-noise-diameter);height:var(--tt-noise-diameter)'));
assert(d.includes('display:flex;flex-direction:column;position:absolute;grid-area:auto'));
assert(d.includes('order:1;pointer-events:auto'));
assert(d.includes('info.textContent=reason===\'꺼짐\'?\'\':reason'));
console.log('PASS round gauge shared upper area, larger record stack, start below records, no idle instruction, minimum grid');

for(const [w,h] of [[140,140],[180,150],[220,240],[290,320],[400,270],[600,600],[900,760]]){
 for(const [sw,sh] of [[70,90],[180,100],[400,220]]){
  const top=8,bottom=h-32,boxes=[{left:8,right:w*.43,bottom:34},{left:w*.64,right:w-8,bottom:40}];
  const g=c.ttNoiseRoundGeometry(w,top,bottom,boxes,sw,sh);
  assert(g.diameter>1);assert(g.top+g.diameter<=bottom+1e-8);
  const cx=w/2,r=g.diameter/2;
  for(const b of boxes){
   const dx=Math.max(0,b.left-cx,cx-b.right),dy=Math.max(0,g.center-b.bottom);
   assert(Math.hypot(dx,dy)>=r+4-1e-8,'header clearance '+w+'x'+h);
  }
  assert(Math.hypot(sw/2,sh/2)*g.scale<=g.diameter*.35-2+1e-8,'record clearance');
 }
}
assert(d.includes('data-limit-adjusting="1"] #ttNoiseState::after'));
console.log('PASS 21 geometry cases: header-to-arc separation, record/button stack clearance, preset separation and threshold feedback');

for(let rank=1;rank<=5;rank++){const svg=c.ttNoisePresetIcon(rank);assert.equal((svg.match(/<path /g)||[]).length,rank+1);assert(svg.includes('aria-hidden="true"'))}
assert(d.includes('small||needed>available'));
assert(d.includes('inset:auto clamp(5px,2.8cqw,15px) clamp(5px,2.8cqw,15px)'));
assert(!d.includes('id="ttWeekNeis"')&&!d.includes('id="ttWeekSheet"'));
assert(d.includes('id="ttWeekRefresh"'));
assert(d.includes("if(only==='week')jobs=jobs.filter(([name])=>name==='week')"));
assert(d.includes("loadData('week')"));
assert(d.includes("button.style.visibility=sheetMode?'visible':'hidden'"));
assert(d.includes("transform:'rotate(360deg)'"));
assert(d.includes("if(!sheetMode||refreshing||"));
console.log('PASS vector presets 1-5, responsive fit, bottom alignment, timetable refresh only, NEIS blank slot, single turn and duplicate guard');

assert(d.includes('class="tt-noise-stage"'));
assert(d.includes('grid-area:2/1/3/4;display:grid'));
assert(!script.includes('roundContentObserver'));
assert(!script.includes('roundRow.offsetWidth'));
assert(script.includes('function fitRoundNoise(){roundFitQueued=false;fitNoisePresets()}'));
console.log('PASS fixed independent gauge stage; no status or record width observer');

for(const k of ['idle','idle2','idle3']){assert.equal(c.ttNoiseBirdFrame(k,199,0,8),0);assert.equal(c.ttNoiseBirdFrame(k,200,0,8),1);assert.equal(c.ttNoiseBirdFrame(k,399,0,8),1);}
for(const k of ['walk','hop','eat','peck','fly','takeoff','jump']){assert.equal(c.ttNoiseBirdFrame(k,99,0,8),0);assert.equal(c.ttNoiseBirdFrame(k,100,0,8),1);}
console.log('PASS sparrow idle variants 5 FPS, all other actions unchanged at 10 FPS');

{
 let bottom=77,down=false;
 const header={hidden:false,getClientRects:()=>[{}],getBoundingClientRect:()=>({bottom})};
 const e={Math,document:{body:{classList:{contains:k=>k==='hud-bottom'&&down}},querySelector:()=>header},innerHeight:1080,innerWidth:1920,S:3,REACH:.34,hojaHudHeight:()=>120};
 vm.createContext(e);
 vm.runInContext(d.slice(d.indexOf('function ttTopHudBottom()'),d.indexOf('// V1.26 Hoja:')),e);
 vm.runInContext(d.slice(d.indexOf(' function cardPath(c,all=false)'),d.indexOf(' function paths(all)')),e);
 const card=top=>({isConnected:true,hidden:false,offsetParent:{},getBoundingClientRect:()=>({top,left:0,right:400,width:400})});
 assert.equal(e.cardPath(card(93),true),null);
 assert.equal(e.cardPath(card(230),true).y,232);
 assert.equal(e.cardPath(card(230),false),null);
 assert.equal(e.cardPath(card(400),false).y,402);
 assert.equal(e.ttHudJumpFeet(85,120),198);
 assert.equal(e.ttHudJumpFeet(240,120),240);
 assert.equal(e.ttHudSafeFeet(95,62),false);
 assert.equal(e.ttHudSafeFeet(160,62),true);
 bottom=95;assert.equal(e.ttHudJumpFeet(100,120),216);
 down=true;assert.equal(e.ttHudJumpFeet(85,120),85);
 assert(e.cardPath(card(93),true));assert.equal(e.ttHudSafeFeet(95,62),true);
 assert(d.includes('ttHudSafeFeet(s.feet,hojaHudHeight())'));
 assert(d.includes('ttHudSafeFeet(r.top+2,31*scale)'));
 assert(d.includes('ttHudSafeFeet(p.y,hojaHudHeight())'));
 assert(d.includes('st.feet=ttHudJumpFeet(j.y1,hojaHudHeight())'));
 assert(d.includes('M21 3v5h-5')&&d.includes('M8 16H3v5'));
 console.log('PASS top HUD boundary, dynamic resizing, allowed lower HUD, Hoja routes and jump, sparrow clearance, balanced refresh SVG');
}

{
 assert(d.includes('title="교과시간 · 1분 일찍 준비" aria-label="교과시간">교</small>'));
 assert(!d.includes('title="교과시간 · 1분 일찍 준비">교과</small>'));
 const rules=[...d.matchAll(/#week \.schedule \.tt-special-tag\{([^}]+)\}/g)].map(m=>m[1]);
 assert(rules.some(x=>x.includes('font-size:.42em')));
 assert(rules.some(x=>x.includes('width:1.4em;height:1.4em;display:grid;place-items:center')&&x.includes('padding:0')&&!x.includes('font-size:')));
 assert(d.includes('td:has(>.tt-special-tag){position:relative;padding-inline:.76em!important}'));
 console.log('PASS compact square subject tag, original font size, preserved tooltip and no subject overlap');
}

assert(d.includes('width:min(100%,var(--tt-noise-icon-side));height:auto;aspect-ratio:1'));
assert(d.includes('padding:3px;border-radius:8px!important'));
assert(d.includes('width:min(100%,36px);height:auto;max-height:100%;aspect-ratio:3/2'));
console.log('PASS square icon-only preset rule; original text preset unchanged');

{
 const ctx={WIDGETS:{noise:{min:[9,8]},tools:{min:[8,2]},week:{min:[5,6]}},GRID_ROWS:27,GRID_BASE_COLS:48,ttToolMin:()=>[8,2],ttQrId:()=>false,window:{},localStorage:{getItem:()=>JSON.stringify(ctx.saved)},layoutDefault:()=>({items:{noise:{x:0,y:0,w:12,h:8,off:true},tools:{x:0,y:22,w:48,h:5},week:{x:0,y:0,w:12,h:20}}})};
 vm.createContext(ctx);
 vm.runInContext(d.slice(d.indexOf('function layoutLoad(){'),d.indexOf('let layout=layoutLoad();')),ctx);
 for(const [old,want] of [
  [{x:12,y:22,w:8,h:5,off:false,z:4},{x:12,y:19,w:9,h:8,off:false,z:4}],
  [{x:3,y:5,w:12,h:7,off:true,z:6},{x:3,y:5,w:12,h:8,off:true,z:6}],
  [{x:3,y:5,w:15,h:10,off:false,z:9},{x:3,y:5,w:15,h:10,off:false,z:9}]
 ]){
  ctx.saved={items:{noise:old,week:{x:2,y:2,w:12,h:20,z:3}}};
  const got=JSON.parse(JSON.stringify(ctx.layoutLoad()));
  assert.deepEqual(got.items.noise,want);
  assert.deepEqual(got.items.week,{x:2,y:2,w:12,h:20,off:false,z:3});
 }
 const ev={};const dr={WIDGETS:{noise:{min:[9,8]}},GRID_COLS:48,GRID_ROWS:27,ttQrId:()=>false,window:{addEventListener:(n,f)=>ev[n]=f}};
 vm.createContext(dr);
 const start=d.indexOf("window.addEventListener('pointermove',e=>{",d.indexOf('function ttBeginWidgetDrag('));
 assert(start>=0);
 vm.runInContext(d.slice(start,d.indexOf('function layoutDrop(',start)),dr);
 for(const [dx,dy] of [[1,1],[-1,-1],[1,-1],[-1,1]]){
  dr.layoutDrag={id:'noise',pointer:1,startX:0,startY:0,stepX:1,stepY:1,start:{x:10,y:10,w:12,h:10},resize:true,dx,dy,target:{classList:{toggle(){}},style:{}}};
  ev.pointermove({pointerId:1,clientX:-dx*20,clientY:-dy*20});
  assert.equal(dr.layoutDrag.next.w,9);assert.equal(dr.layoutDrag.next.h,8);assert(dr.layoutDrag.ok);
 }
 console.log('PASS noise 9x8 minimum: saved layouts repaired in place, larger sizes unchanged, other widgets unchanged, four drag corners clamped');
}

{
 assert(d.includes('id="tt-day-editor-16671"'));
 assert(d.includes('#dayEditor>.row:first-child{position:static;top:auto;z-index:auto;background:transparent;border:0;padding:0}'));
 assert(d.includes('min-height:64px;margin:0;padding:8px 4px;font-size:24px'));
 assert(d.includes('#dayEditor #ttDayToDday{margin-left:0;font-size:20px}'));
 assert(d.includes('id="dayEditorTitle"')&&d.includes('id="saveDay"')&&d.includes('id="cancelDay"'));
 assert(d.includes("b.id='ttDayToDday'")&&d.includes('window.ttDdayAdd(name,'));
 console.log('PASS day editor styling scoped; date title, close, save, cancel and D-day copy retained');
}
