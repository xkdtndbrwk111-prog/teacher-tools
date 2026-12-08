const fs=require('fs'),vm=require('vm'),assert=require('assert');const d=fs.readFileSync(process.argv[2],'utf8');for(const m of d.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi))if(!/\bsrc\s*=/.test(m[1])&&(!/\btype\s*=/.test(m[1])||/javascript/.test(m[1])))new vm.Script(m[2]);const script=d.match(/<script id="tt-noise-script">([\s\S]*?)<\/script>/)[1];const c={};vm.createContext(c);vm.runInContext(script.split('(()=>{')[0],c);let s=c.ttNoiseState(),t=0,count=0;function step(level,n){let r;for(let i=0;i<n;i++){t+=100;r=c.ttNoisePolicy(s,level,48,100,t,count);if(r.action==='add')count++;if(r.action==='all')count=0;if(r.action==='one')count--}return r}step(10,21);assert.equal(count,0);step(10,120);assert.equal(count,6);step(90,5);assert.equal(count,6);step(52,19);assert.equal(count,6);step(52,1);assert.equal(count,5);step(90,12);assert.equal(count,0);step(10,20);assert.equal(count,0);step(10,30);assert(count>0);assert(d.includes("noise:{x:0,y:0,w:12,h:7,off:true}"));assert(script.includes("getTracks().forEach(t=>t.stop())"));assert(!script.includes("MediaRecorder"));console.log("PASS noise policy quiet arrival, brief spike tolerance, partial departure, loud flight, return, hidden default and local-only microphone cleanup");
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

assert(d.includes('WIDGETS.noise.min=[6,4]'));
assert(d.indexOf('WIDGETS.noise.min=[6,4]')>d.indexOf('widget.min=ttSquareMin(widget.min)'));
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
console.log('PASS actual minimum 6x4 after grid conversion, compact gauge rules, popup outside touch, inside controls, Escape and settings toggle');

assert(d.includes('id="ttNoisePresets"')&&d.includes('id="ttNoiseHandle"')&&d.includes('id="ttNoisePresetName"'));
assert(d.includes('#week .schedule .tt-special-tag{background:var(--tt-badge-blue-bg)'));
assert(script.includes("detachMicGraph();resetMicWatch();"));
assert(script.includes("if(!micLive())"));
assert(script.includes("window.addEventListener('pagehide',releaseMic)"));
assert(script.includes("modeConfig[selectedMode].limit=+threshold.value"));
assert(script.includes("limitValue.hidden=true;renderModes();saveModes()"));
assert(script.includes("limitValue.hidden=false"));
const e={Math,policy:{},ttNoiseState:()=>({}),threshold:{value:'48'},card:{dataset:{shape:'bar'},style:{setProperty(){}}},handle:{style:{setProperty(){}},setAttribute(){}},limitValue:{},modeConfig:{normal:{limit:48},read:{limit:30}},selectedMode:'normal',meter:{getBoundingClientRect:()=>({left:0,top:0,width:100,height:100})}};
vm.createContext(e);
vm.runInContext(script.slice(script.indexOf('function clampLimit('),script.indexOf('function finishDrag(')),e);
e.setLimit(90);assert.equal(e.modeConfig.normal.limit,85);assert.equal(e.modeConfig.read.limit,30);e.setLimit(12);assert.equal(e.modeConfig.normal.limit,15);
assert.equal(e.pointerLimit({clientX:70,clientY:20}),70);e.card.dataset.shape='round';assert.equal(e.pointerLimit({clientX:50,clientY:0}),50);
const up=fs.readFileSync(require('path').join(require('path').dirname(process.argv[2]),'update-ui.js'),'utf8');const notes=up.match(/<div id="ttRecentChanges" data-retention="3">([\s\S]*?)<\/div>/);assert(notes);assert.deepEqual([...notes[1].matchAll(/<h4>V(.*?)<\/h4>/g)].map(m=>m[1]),['1.66.64','1.66.63','1.66.62']);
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
const h={st:hst,S:2,cv:{hidden:false},window:{},document:{querySelector:()=>null},dashboardSpeakerAvailable:()=>true,performance:{now:()=>10000},Date,rnd:(a,b)=>a,pickOne:a=>a[0],noiseReactionUntil:0,noiseSpeech:false,walkTo:(dest,run,flee)=>{hst.to={x:dest,run,flee};hst.act='run'},say:(l,o)=>{h.spoken={l,o}},cancelSpeech(){},paths:()=>[]};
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
 assert(d.includes('#ttNoisePresets button{background:var(--control);color:var(--tt-ink-control-fill'));
 assert(d.includes('#ttNoisePresets button[aria-pressed="true"]{background:var(--accent)'));
 assert(script.includes("if(res.action==='all'){quietBand=false;feedGroup=null;queueFlee(present,t)}"));
 console.log('PASS yellow grace and repeated single departure, red flock escape, reset after quiet, centered record and shared theme');
}

{
 const weather={Math,Number};vm.createContext(weather);
 vm.runInContext(d.slice(d.indexOf('function wxRainRate('),d.indexOf(' const wxIcons={};')),weather);
 const profile=weather.wxRainProfile,rate=weather.wxRainRate;
 assert.equal(rate({precipitation:.25,interval:900},'Open-Meteo'),1);
 assert.equal(rate({precipitation:5},'MET Norway'),5);
 assert.equal(rate({precipitation:null,interval:900},'Open-Meteo'),null);
 assert.equal(rate({precipitation:0,interval:900},'Open-Meteo'),null);
 assert.equal(rate({precipitation:2},'Open-Meteo'),null);
 assert.equal(profile('drizzle',null).tier,0);
 assert.equal(profile('light_rain',null).tier,1);
 assert.equal(profile('heavy_rain',null).tier,2);
 assert.equal(profile('heavy_rain',.5).tier,0);
 assert.equal(profile('drizzle',6).tier,2);
 const p=['drizzle','light_rain','heavy_rain'].map(n=>profile(n,null));
 for(const k of ['count','length','speed'])assert(p[0][k]<p[1][k]&&p[1][k]<p[2][k],k);
 const density=p.map((cfg,i)=>{
  let pixels=0;const seen=new Set();
  for(let f=0;f<180;f++){
   const top=i===2?22:24,frame=new Set();
   const g={save(){},restore(){},beginPath(){},rect(){},clip(){},fillRect(x,y,w,h){if(this.fillStyle==='#4aa8ff'||this.fillStyle==='#81c5ff'){assert.equal(w,1);assert.equal(h,1);const lane=x+Math.floor((y-top)/3);assert([9,15,21].includes(lane));seen.add(lane);frame.add(x+':'+y)}}};
   weather.wxRainParticles(g,top,f,cfg);pixels+=frame.size;
  }
  assert.deepEqual([...seen].sort((a,b)=>a-b),[9,15,21]);return pixels;
 });
 assert(density[0]<density[1]&&density[1]<density[2]);
 assert(d.includes('wxRainParticles(g,o.rainName'));
 assert(d.includes('data-rate="${Number.isFinite(s.cur.rainRate)?s.cur.rainRate:\'\'}"'));
 assert(d.includes('function wxStormRain')&&d.includes("o.kind==='snow'"));
 assert.equal(p[0].length,2);assert.equal(p[0].speed,.65);assert(d.includes('const px=x-Math.floor((py-top)/3)'));console.log('PASS all three diagonal rain lanes, stronger drizzle, monotonic count length speed density, provider fallback; other weather paths retained',density);
}

{
 const weather={Math,Number};vm.createContext(weather);
 vm.runInContext(d.slice(d.indexOf('function wxRainRate('),d.indexOf(' const wxIcons={};')),weather);
 const px=new Uint8ClampedArray(32*32*4);
 const coords=[9,15,21].map(x=>(23*32+x)*4);
 coords.forEach(i=>px.set([74,168,255,255],i));
 px.set([74,168,255,255],(24*32+9)*4);
 px.set([41,33,56,255],(23*32+12)*4);
 const before=Buffer.from(px);
 assert.equal(weather.wxCleanCloudEdge(px),3);
 coords.forEach(i=>assert.deepEqual([...px.slice(i,i+4)],[41,33,56,255]));
 for(let i=0;i<px.length;i++)if(!coords.some(j=>i>=j&&i<j+4))assert.equal(px[i],before[i]);
 assert.equal(weather.wxCleanCloudEdge(px),0);
 assert(d.includes('wxCleanCloudEdge(edge.data)'));
 console.log('PASS exactly three static blue cloud pixels replaced; all other pixels unchanged');
}
