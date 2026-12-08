const fs=require('fs'),vm=require('vm'),assert=require('assert');const d=fs.readFileSync(process.argv[2],'utf8');for(const m of d.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi))if(!/\bsrc\s*=/.test(m[1])&&(!/\btype\s*=/.test(m[1])||/javascript/.test(m[1])))new vm.Script(m[2]);const script=d.match(/<script id="tt-noise-script">([\s\S]*?)<\/script>/)[1];const c={};vm.createContext(c);vm.runInContext(script.split('(()=>{')[0],c);let s=c.ttNoiseState(),t=0,count=0;function step(level,n){let r;for(let i=0;i<n;i++){t+=100;r=c.ttNoisePolicy(s,level,48,100,t,count);if(r.action==='add')count++;if(r.action==='all')count=0;if(r.action==='one')count--}return r}step(10,21);assert.equal(count,0);step(10,120);assert.equal(count,6);step(90,5);assert.equal(count,6);step(52,20);assert.equal(count,5);step(90,12);assert.equal(count,0);step(10,20);assert.equal(count,0);step(10,30);assert(count>0);assert(d.includes("noise:{x:0,y:0,w:12,h:7,off:true}"));assert(script.includes("getTracks().forEach(t=>t.stop())"));assert(!script.includes("MediaRecorder"));console.log("PASS noise policy quiet arrival, brief spike tolerance, partial departure, loud flight, return, hidden default and local-only microphone cleanup");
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
const ui={options:popup,settings:gear,card,innerWidth:600,innerHeight:400,document:{body:{classList:{contains:()=>false}},addEventListener:(k,v)=>callbacks[k]=v}};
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
