"""Replace the two background script blocks in the already-staged native dashboard.
No production promotion, no rewrite of other dashboard modules."""
import base64, hashlib, json, pathlib, re, subprocess, sys, tempfile
dash=pathlib.Path(sys.argv[1])
data=json.loads(pathlib.Path(__file__).with_name("hoja-bg-approved.json").read_text(encoding="utf-8"))
def sha(src): return hashlib.sha256(base64.b64decode(src.split(",",1)[1],validate=True)).hexdigest()
pins={
"spring":("b5cbe6da94d8a1ada1663cd6dd494b0e109d02e6aef47834934b70feac63223b","bad137fe00679fa38330c0a8deea785a2c048b1c324aa5a8494567beba05969b"),
"summer":("69629f49f6fc1512567a3ca2cc93324063aa4b20fd7911474e8567677760599c","63c78c0009cfc502dff1c2afe82157ea8957dd3afe2a10142deb27d4ee7c6590"),
"autumn":("b22a9b49a9034d7009c39a51a0fb77a7361b927996c09bd276c262e1a5e2c87","93e10ce87332c1c62bf6ab017e1fa1d6f5f9ea17debf608c1e12db7ca55109db"),
"winter":("6c4dca7afb8972d827a6432e78911786c331b3f70cc3a3325b41d1e8d80dc5cc","5d3fcac41ca543f0b477d0b1ccd2f5c6d1309c365d1711b15d881c5450ad70c6")}
assert set(data["seasons"])==set(pins)
for season,p in pins.items():
    a=data["seasons"][season]
    assert len(a["parts"])==1 and a["parts"][0]["cols"]==4
    assert (sha(a["bg"]),sha(a["parts"][0]["src"]))==p,season
for key,pin in {"sky":"0d4d4026e66975e2422eea39e64bc46335859379e10d46cd9838b4f70dbf07e9","far":"2c2200ead11123c51aa4ecba5ffc0927a70ba4cc2955758067546df048b3da83","near":"a592b34a353bc10be1ece2f7caa81dd8cf8bf29f84e818ec9a50bc775fdad6da"}.items():
    assert sha(data["common"][key])==pin,key
assert sha(data["env"]["winter"]["unlit"])=="31f9752cc4314fab247c764cd652fd8f9bae7a7dbf739f50a937ce694a305656"
assert len(data["env"]["winter"]["lights"])==8
original=dash.read_bytes().decode("utf-8")
scripts=list(re.finditer(r"(<script(?:\s[^>]*)?>)([\s\S]*?)(</script>)",original))
scene_match=[m for m in scripts if " // A single sky and the same two transparent cloud sheets" in m[2]]
sky_match=[m for m in scripts if "window.ttSkyLook={ready:true" in m[2]]
assert len(scene_match)==len(sky_match)==1,"background script anchor mismatch"
scene=scene_match[0][2]
def once(s,a,b):
    assert s.count(a)==1,("anchor mismatch",a[:80],s.count(a))
    return s.replace(a,b,1)
def between(s,a,b,repl):
    assert s.count(a)==s.count(b)==1,("block anchor",a,b)
    start=s.index(a);end=s.index(b,start)
    return s[:start]+repl+s[end:]
def compact(obj):return json.dumps(obj,separators=(",",":"),ensure_ascii=False)
new="""
 // HOJA 14차 승인 렌더러 — 운영 설정에 연결, 테스트 UI 없음.
 const DATA={new:SEASONS,commonNew:COMMON};
 const ENV=ENVDEF;
 const mod=(x,n)=>((x%n)+n)%n;
 const cv=(w,h)=>{const c=document.createElement('canvas');c.width=w;c.height=h;return c};
 const treeLayer=cv(W,H),treeG=treeLayer.getContext('2d');treeG.imageSmoothingEnabled=false;
 const cloudAssets={sky:null,far:null,near:null,foreground:{}};
 const swayAssets=Object.create(null),swayFailed=Object.create(null);
 const images=new Map();let loadEpoch=0,assetSeason='',cloudsReady=false,cloudVisible=false,cloudFailure='',treeKey='';
 let previousTick=0,lastDraw=-Infinity,lastWeather=0,sceneClock=0,cloudClock=0,weatherClock=0,forcedFlash=-1e9,phase=0,frame=0,running=true;
 function sceneMinute(){const d=new Intl.DateTimeFormat('en-GB',{timeZone:'Asia/Seoul',hour:'numeric',minute:'numeric',hourCycle:'h23'}).formatToParts(new Date());const a=Object.fromEntries(d.map(p=>[p.type,p.value]));return +a.hour*60+ +a.minute}
 function getAsset(src){let i=images.get(src);if(!i){i=new Image();i.src=src;images.set(src,i)}return i}
 const ready=i=>!!(i&&i.complete&&i.naturalWidth);
 function loadSeason(s){
  if(assetSeason===s)return;assetSeason=s;const epoch=++loadEpoch;
  cloudFailure='';cloudsReady=false;treeKey='';
  const d=DATA.new[s],sources=[...Object.values(DATA.commonNew),d.bg,...d.parts.map(p=>p.src),...(ENV[s]?.unlit?[ENV[s].unlit]:[])];
  const allowed=new Set(sources);for(const k of images.keys())if(!allowed.has(k))images.delete(k);
  for(const k of Object.keys(cloudAssets.foreground))delete cloudAssets.foreground[k];
  for(const k of Object.keys(swayAssets))delete swayAssets[k];
  window.ttSkyLook?.clearTreeCache?.();
  const all=sources.map(getAsset);Promise.all(all.map(i=>ready(i)?Promise.resolve():i.decode())).then(()=>{
   if(epoch!==loadEpoch)return;
   const c=DATA.commonNew;cloudAssets.sky=getAsset(c.sky);cloudAssets.far=getAsset(c.far);cloudAssets.near=getAsset(c.near);cloudAssets.foreground[s]=getAsset(d.bg);swayAssets[s]=d.parts;
   if(!ready(cloudAssets.foreground[s]))throw Error('계절 배경 파일 오류');cloudsReady=true;syncBackground();
  }).catch(e=>{if(epoch===loadEpoch){cloudFailure=String(e.message||e);cloudsReady=false;refreshSettings()}});
 }
 function treeFrame(s,f){const key=s+':'+f;if(treeKey!==key){treeG.clearRect(0,0,W,H);for(const p of DATA.new[s].parts){const im=getAsset(p.src);if(ready(im))treeG.drawImage(im,(f%p.cols)*p.w,Math.floor(f/p.cols)*p.h,p.w,p.h,p.x,p.y,p.w,p.h)}treeKey=key}return treeLayer}
 function cloudStrip(g,a,x,y=0){x=-mod(Math.floor(x),1440);g.drawImage(a,x,y);g.drawImage(a,x+1440,y)}
 WEATHER
 PARTICLES
 FUNCTIONS
 LIGHTNING
 function realCode(){const raw=window.ttWeather?.cur?.code;return normalizedCode(raw==null?0:Number(raw)===48?45:Number(raw))}
 function composeCloudScene(){
  if(!cloudVisible||!cloudsReady)return;
  const s=activeSeason(),look=window.ttSkyLook,sc=sceneCtx,tint=S.skyLive!==false&&look?.ready,code=selected,w=active;
  const state=look?.state(s)||{night:0},useLights=tint&&!!ENV[s]?.lights,base=useLights?getAsset(ENV[s].unlit):cloudAssets.foreground[s];
  if(!ready(base))return;
  sc.clearRect(0,0,W,H);sc.drawImage(cloudAssets.sky,0,0);if(tint)look.sky(sc,s,S.sunMoon!==false,cloudAssets.sky);
  if(tint&&w.dark){sc.save();sc.fillStyle=w.dark>0?'#18202c':'#e6eef8';sc.globalAlpha=Math.abs(w.dark);sc.fillRect(0,0,W,H);sc.restore()}
  const cg=tint?look.cloudLayer():sc;
  if(S.clouds)for(const n of ['far','near']){if(n==='far'&&!S.farClouds||n==='near'&&!S.nearClouds)continue;const a=cloudAssets[n];cloudStrip(cg,a,cloudClock/(n==='far'?1000:800)+(n==='far'?300:0));if(w.extra){cg.save();cg.globalAlpha=w.extra;cloudStrip(cg,a,cloudClock/(n==='far'?1250:970)+(n==='far'?740:510),-12);cg.restore()}}
  if(tint)look.clouds(sc);
  if(S.particles&&!calm.matches)lightningSky(sc,weatherClock);
  sc.drawImage(tint?look.foreground(base,s,useLights?'unlit11:'+s:undefined):base,0,0);
  if(useLights)envLights(sc,s,state,code);
  const f=S.sway===false||calm.matches?0:frame,tr=treeFrame(s,f);sc.drawImage(tint?look.foreground(tr,s,'tree:'+s+':'+f):tr,0,0);
  const flash=S.particles&&!calm.matches?flashStrength(weatherClock):0;if(flash){sc.save();sc.fillStyle='#dce8ff';sc.globalAlpha=flash*.14;sc.fillRect(0,0,W,H);sc.restore()}
  if(black&&!black.hidden)blackSceneCtx.drawImage(sceneCanvas,0,0);
 }
 function syncCloudDisplay(desired){
  const museum=S.enabled&&desired!=='custom',s=activeSeason();
  if(museum)loadSeason(s);else if(assetSeason){assetSeason='';++loadEpoch;cloudsReady=false;images.clear();treeKey='';for(const k of Object.keys(cloudAssets.foreground))delete cloudAssets.foreground[k];for(const k of Object.keys(swayAssets))delete swayAssets[k];cloudAssets.sky=cloudAssets.far=cloudAssets.near=null;window.ttSkyLook?.clearTreeCache?.()}
  cloudVisible=!!(museum&&cloudsReady&&cloudAssets.foreground[s]);sceneCanvas.hidden=!cloudVisible;blackScene.hidden=!cloudVisible;img.hidden=museum||cloudVisible;
  const blackImage=document.getElementById('blackImage');if(blackImage)blackImage.hidden=cloudVisible;
  sceneCanvas.style.objectFit=S.fit;blackScene.style.objectFit=S.fit;if(cloudVisible)composeCloudScene();
 }
 """
for token,value in {"SEASONS":compact(data["seasons"]),"COMMON":compact(data["common"]),"ENVDEF":compact(data["env"]),"WEATHER":data["weather"],"PARTICLES":data["particle"],"FUNCTIONS":data["functions"],"LIGHTNING":data["lightning"]}.items():
    new=once(new,token,value)
scene=between(scene," // A single sky and the same two transparent cloud sheets"," const calm=matchMedia",new)
scene=between(scene," const rand=(a,b)"," function applyGlass()","")
scene=once(scene,"current=desired;failed='';loaded='';newDots();","current=desired;failed='';loaded='';")
scene=once(scene,"sceneCanvas.width=768;sceneCanvas.height=256","sceneCanvas.width=480;sceneCanvas.height=270")
scene=once(scene,"blackScene.width=768;blackScene.height=256","blackScene.width=480;blackScene.height=270")
paint=""" function paint(ts){
  const paused=document.hidden||!S.enabled||window.ttMediaFocusActive?.();
  if(paused){previousTick=ts;photoCanvas.hidden=true;canvas.hidden=true;if(particlePainted){ctx.clearRect(0,0,W,H);blackCtx?.clearRect(0,0,W,H);particlePainted=false}setTimeout(()=>requestAnimationFrame(paint),250);return}
  requestAnimationFrame(paint);if(ts-lastDraw<1000/30-1.2)return;lastDraw=ts;
  const dt=previousTick?Math.max(0,Math.min(100,ts-previousTick)):0;previousTick=ts;
  const code=realCode(),base=baseCode(code),w=updateLevel(code,calm.matches?0:dt),s=activeSeason();if(base!==lastWeather){lastWeather=base;weatherClock=0;forcedFlash=-1e9}
  if(!calm.matches){sceneClock+=dt;cloudClock+=dt*w.cloud;weatherClock+=dt;particleClock+=dt*w.speed;driftClock+=dt*w.speed*w.slope;phase+=dt*w.wind;frame=Math.floor(phase/190)%16;}
  if(cloudVisible)composeCloudScene();
  if(!S.particles||calm.matches||failed){photoCanvas.hidden=true;canvas.hidden=true;if(particlePainted){ctx.clearRect(0,0,W,H);blackCtx?.clearRect(0,0,W,H);particlePainted=false}return}
  canvas.hidden=false;ctx.clearRect(0,0,W,H);const state=window.ttSkyLook?.state(s)||{night:0};const mode=base===63?'rain':base===73?'snow':base===95?'thunder':s;
  canvas.dataset.particleKind=mode;blackCanvas.dataset.particleKind=mode;photoCanvas.dataset.particleKind=mode;
  const scale=S.particleScope==='all'?.78:1;
  precipLevel(ctx,code,false,state.night,scale);precipLevel(ctx,code,true,state.night,scale);envParticles(ctx,s,state,code,false,sceneClock,scale);envParticles(ctx,s,state,code,true,sceneClock,scale);
  particlePainted=true;paintPhotoParticles();if(black&&!black.hidden&&blackCtx){blackCtx.clearRect(0,0,W,H);blackCtx.drawImage(canvas,0,0)}
 }
 """
scene=between(scene," function paint(ts)"," function ensureSettings()",paint)
scene=once(scene,"if(cloudVisible&&!document.hidden&&S.skyLive!==false)composeCloudScene()","if(cloudVisible&&!document.hidden&&S.skyLive!==false&&!window.ttMediaFocusActive?.())composeCloudScene()")
scene=once(scene,"window.ttSceneRedraw=()=>{if(cloudVisible)composeCloudScene()};","window.ttSceneRedraw=()=>{if(cloudVisible&&!document.hidden&&!window.ttMediaFocusActive?.())composeCloudScene()};")
scene=once(scene,"평소에는 계절 효과를 표시하고, 현재 날씨가 비 또는 뇌우이면 빗방울·번개 효과가 대신 표시됩니다. 전체 위젯 위로 선택하면 같은 파티클이 화면 앞쪽을 지나갑니다.","평소에는 계절 효과를 표시하고, 현재 날씨가 비 또는 뇌우이면 빗방울이 표시됩니다. 전체 위젯 위로 선택하면 계절·날씨 파티클만 화면 앞쪽을 지나가며 번개와 배경 조명은 배경에만 표시됩니다.")
sky=data["sky"]
assert "window.ttSkyLook=" in sky and "window.labClock" not in sky
assert "lightningSky(sc" in scene and "lightningSky(ctx" not in scene
assert "flashStrength(weatherClock)" in scene and "function paint(ts)" in scene
assert "data:image/webp;base64," in scene and "phase/190" in scene
with tempfile.TemporaryDirectory() as td:
    for name,code in (("scene",scene),("sky",sky)):
        f=pathlib.Path(td)/(name+".js")
        f.write_text(code,encoding="utf-8")
        subprocess.run(["node","--check",str(f)],check=True)
out=original
for m,block in sorted([(scene_match[0],scene),(sky_match[0],sky)],key=lambda p:p[0].start(),reverse=True):
    out=out[:m.start(2)]+block+out[m.end(2):]
assert len(re.findall(r"<script(?:\s[^>]*)?>",out))==len(re.findall(r"<script(?:\s[^>]*)?>",original))
dash.write_bytes(out.encode("utf-8"))
print("PASS 12 approved WebP hashes, 480x270 scene, 2 replacement scripts, node syntax, no production promotion")
