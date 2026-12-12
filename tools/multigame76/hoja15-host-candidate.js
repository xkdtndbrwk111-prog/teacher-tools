/* HOJA15 LIVE v0.7-beta2 host: arcade patch + LAN bridge. Lab/beta only. */
(function(){'use strict';
const payload="/* Fixed-size progress HUD, no gameplay/physics dependency. */\n(function(g){'use strict';\nconst clamp=(n,a,b)=>Math.max(a,Math.min(b,n));\n// Native HOJA 1.5 indices: surface 0,1,2,3; cave 4. Display order only.\nfunction displayPosition(stage,progress,count=5){\n if(!Number.isInteger(stage)||stage<0||stage>=count)return null;\n const cave=count===5&&stage===4;\n const slot=count===5?[0,1,3,4,2][stage]:stage;\n if(!cave&&!Number.isFinite(progress))return null;\n return {slot,progress:cave?.5:clamp(progress,0,1),cave};\n}\n// The strip shows class numbers only (never names).\n// Keep 22px height. Pack neighboring slots inside their own stage, and use a\n// count marker if the stage is too narrow for every two-digit label. Own slot\n// always stays visible; cave remains fixed at its center before packing.\nfunction packMarkers(state,self,count,left,seg){\n const gap=19,out=[];for(let i=0;i<count;i++){\n  const lo=left+i*seg+9,hi=left+(i+1)*seg-9;\n  const entries=state.map(p=>({p,pos:displayPosition(p.stage,p.progress,count)})).filter(e=>e.pos?.slot===i)\n    .map(e=>({...e.p,x:clamp(left+(i+e.pos.progress)*seg,Math.min(lo,hi),Math.max(lo,hi))})).sort((a,b)=>a.x-b.x||a.id-b.id);\n  if(!entries.length)continue;\n  const cap=Math.max(1,Math.floor(Math.max(0,hi-lo)/gap)+1);\n  let items=entries;\n  if(entries.length>cap){\n   const mine=entries.find(p=>p.id===self),others=entries.filter(p=>p.id!==self);\n   if(mine&&cap>=2){items=[mine,{id:0,count:others.length,x:others.reduce((sum,p)=>sum+p.x,0)/others.length}].sort((a,b)=>a.x-b.x||a.id-b.id)}\n   else if(mine){items=[{...mine,hiddenCount:others.length,x:(lo+hi)/2}]}\n   else items=[{id:0,count:entries.length,x:entries.reduce((sum,p)=>sum+p.x,0)/entries.length}];\n  }\n  const l=Math.min(lo,hi),h=Math.max(lo,hi);\n  for(let j=0;j<items.length;j++)items[j]={...items[j],x:Math.max(l+j*gap,items[j].x,j?items[j-1].x+gap:l)};\n  for(let j=items.length-1;j>=0;j--)items[j].x=Math.min(h-(items.length-1-j)*gap,items[j].x,j<items.length-1?items[j+1].x-gap:h);\n  out.push(...items);\n }return out;\n}\nfunction mount(score,opts={}){\n if(!score||!score.parentElement)throw Error('SCORE_HUD_NOT_FOUND');\n const doc=score.ownerDocument, host=score.parentElement;\n const canvas=doc.createElement('canvas');canvas.id='hojaClassProgress';canvas.setAttribute('role','img');canvas.setAttribute('aria-label','친구들의 실시간 맵 위치');\n Object.assign(canvas.style,{position:'absolute',height:'22px',pointerEvents:'none',zIndex:String(Math.max(0,(Number.parseInt(g.getComputedStyle(score).zIndex)||10)-1)),display:'block',borderRadius:'6px',boxSizing:'border-box'});score.insertAdjacentElement('afterend',canvas);\n let last='',state=[],self=0,count=5,drawn=0,watch=0,picker=null,hits=[];const ctx=canvas.getContext('2d');\n function layout(){const r=score.getBoundingClientRect(),p=host.getBoundingClientRect();const sx=host.offsetWidth?p.width/host.offsetWidth:1,sy=host.offsetHeight?p.height/host.offsetHeight:1;const w=Math.max(1,Math.round(r.width/sx-12));canvas.style.left=`${(r.left-p.left)/sx+6}px`;canvas.style.top=`${(r.bottom-p.top)/sy+1}px`;canvas.style.width=w+'px';const dpr=Math.min(2,g.devicePixelRatio||1),cw=Math.round(w*dpr),ch=Math.round(22*dpr);if(canvas.width!==cw||canvas.height!==ch){canvas.width=cw;canvas.height=ch;last=''}ctx.setTransform(dpr,0,0,dpr,0,0);return w}\n function render(){if(!canvas.isConnected)return;const w=layout();const key=JSON.stringify([w,count,self,state,watch]);if(key===last)return;last=key;drawn++;\n ctx.clearRect(0,0,w,22);ctx.fillStyle='rgba(22,31,40,.87)';ctx.beginPath();ctx.roundRect(0,0,w,22,4);ctx.fill();const left=15,right=w-15,span=Math.max(1,right-left),seg=span/count;\n ctx.font='bold 9px system-ui,sans-serif';ctx.textAlign='center';ctx.fillStyle='#d6e5eb';for(let i=0;i<count;i++){ctx.fillStyle=count===5&&i===2?'#75839a':'#98ad9c';ctx.fillRect(left+i*seg+1,13,Math.max(0,seg-2),3);ctx.fillStyle='#d9e5e5';ctx.fillText(count===5?['1','2','동굴','3','4'][i]:String(i+1),left+(i+.5)*seg,7)}\n const ordered=packMarkers(state,self,count,left,seg).sort((a,b)=>Number(a.id===self)-Number(b.id===self));hits=ordered.filter(p=>p.id&&p.id!==self&&!p.count).map(p=>({id:p.id,x:p.x}));\n canvas.setAttribute('aria-label','친구들의 실시간 맵 위치: '+state.map(p=>String(p.id)+'번 '+(displayPosition(p.stage,p.progress,count)?.cave?'동굴':String(p.stage+1)+'구간')).join(', '));\n for(const p of ordered){const mine=p.id===self,x=p.x;ctx.globalAlpha=mine?1:p.offline?.22:.8;ctx.fillStyle=mine?'#ffe08b':p.done?'#b9b9b9':'#9ed8ea';ctx.strokeStyle=mine?'#fff6d1':'#173642';ctx.lineWidth=mine?2:1;ctx.beginPath();ctx.roundRect(x-9,7,18,14,3);ctx.fill();ctx.stroke();ctx.font='bold 9px system-ui,sans-serif';ctx.fillStyle='#112a36';ctx.fillText(p.count?'+'+p.count:String(p.id),x,17);if(watch&&p.id===watch){ctx.globalAlpha=1;ctx.strokeStyle='#ffffff';ctx.lineWidth=2;ctx.beginPath();ctx.roundRect(x-11,5,22,18,4);ctx.stroke()}if(p.hiddenCount)ctx.fillText('+'+p.hiddenCount,x,6);if(p.event==='O'||p.event==='X'){ctx.font='bold 8px system-ui';ctx.fillStyle=p.event==='O'?'#83f2a8':'#ff9996';ctx.fillText(p.event,x,6)}ctx.globalAlpha=1}\n\n }\n const obs=typeof ResizeObserver==='function'?new ResizeObserver(()=>{last='';render()}):null;obs?.observe(score);g.addEventListener('resize',render);render();\n // Spectating: a tap picks the nearest classmate marker (generous radius for\n // small touch targets). Off otherwise, so the strip never blocks the game.\n function onDown(e){if(!picker)return;const r=canvas.getBoundingClientRect();const x=(e.clientX-r.left)*(r.width?(canvas.width/Math.min(2,g.devicePixelRatio||1))/r.width:1);let best=null,bd=28;for(const h of hits){const d=Math.abs(h.x-x);if(d<bd){bd=d;best=h}}if(best){e.preventDefault();e.stopPropagation();picker(best.id)}}\n canvas.addEventListener('pointerdown',onDown);\n return {pick(cb){picker=typeof cb==='function'?cb:null;canvas.style.pointerEvents=picker?'auto':'none';canvas.style.cursor=picker?'pointer':'';canvas.style.zIndex=picker?'2147483000':canvas.style.zIndex},watch(id){watch=id|0;last='';render()},set(peers,myId,stages=5){self=myId;count=clamp(Number(stages)||5,1,20);state=peers.slice(0,30).map(p=>({id:p.id,stage:p.stage,progress:count===5&&p.stage===4?.5:p.progress,offline:!!p.offline,done:!!p.done,event:p.event||''}));render()},destroy(){canvas.removeEventListener('pointerdown',onDown);obs?.disconnect();g.removeEventListener('resize',render);canvas.remove()},canvas,get draws(){return drawn}};\n}\ng.HojaProgressHUD={mount,displayPosition,packMarkers};\n})(window);\n\n/* HOJA15 LIVE v0.6 arcade hook. Injected right after `let ACTIVE_SCENE=null;`\n * inside the approved arcade (derived from v0.5 arcade.js). Reads state only\n * and drives the game's OWN pause (toggleManualPause) and OWN time-up flow\n * (startTimeUp); it adds no scoring, physics or question rule. */\n(function(){'use strict';\nlet hud=null,ghostScene=null,ghosts=new Map(),labels=new Map(),peerStates=[],myId=0,lastAnswerCount=0,event='',eventUntil=0,finalized=false,frame=0,lastHudAt=0,pausedScene=null;\nlet clock=Number(parent.HOJA_CLASSROOM_CONFIG?.remainingSec??600)*1000, teacherPhase=parent.HOJA_CLASSROOM_CONFIG?.phase||'running';\nfunction scene(){return ACTIVE_SCENE}\nfunction read(){const s=scene();if(!s?.hoja||!s.playerBody||!Number.isFinite(WORLD_W)||!RUN_STAGES?.length)return null;\n const correct=Number(s.correctQuizCount??RUN.correctQuiz??0),deaths=Number(RUN.deaths||0),now=performance.now();\n const answered=(RUN.step09History||[]).filter(q=>typeof q.correct==='boolean');\n if(answered.length<lastAnswerCount){lastAnswerCount=0;event='';eventUntil=0}\n if(answered.length>lastAnswerCount){event=answered[answered.length-1].correct?'O':'X';eventUntil=now+2500;lastAnswerCount=answered.length}\n const complete=!!(s.timeUp||(s.clear&&STAGE_INDEX===3&&s.clearTextShown&&s.timeBonusGiven));\n // The approved renderer has an independent review phase. Do not report a final score before it ends.\n const reviewDone=window.HOJA15_REVIEW_ALL_CORRECT_===true||window.HOJA15_REVIEW_ALL_CORRECT_===false;\n const quizAnswered=Math.max(correct,Number(RUN.quizAnswered||0),answered.length);\n return {seed:RUN.seed,stage:STAGE_INDEX,stages:RUN_STAGES.length,progress:Math.max(0,Math.min(1,s.playerBody.x/Math.max(1,WORLD_W))),x:Math.round(s.hoja.x),y:Math.round(s.hoja.y),flip:!!s.hoja.flipX,texture:String(s.hoja.texture?.key||'').slice(0,80),frame:String(s.hoja.frame?.name??'').slice(0,40),event:now<eventUntil?event:'',score:Number(s.score||0),correct,answered:quizAnswered,deaths,timeUp:!!s.timeUp,done:complete&&reviewDone};}\n// Teacher phase -> the game's own controls. Re-applied every tick so a new\n// stage scene inherits the teacher pause.\n// The server is authoritative even while a local quiz is open or a tab is throttled.\nfunction clockMs(){return Math.max(0,clock)}\nfunction shouldEnd(){return teacherPhase==='ending'||teacherPhase==='ended'}\nfunction control(phase,remainingSec){\n teacherPhase=phase;if(Number.isFinite(remainingSec))clock=Math.max(0,remainingSec*1000);\n const s=scene();if(!s||typeof s.toggleManualPause!=='function')return;\n if(!s.timeUp&&!(s.clear&&STAGE_INDEX===3&&s.timeBonusGiven)){\n  s.remainingMs=RUN.remainingMs=clockMs();\n  const t=document.getElementById('domTime');if(t)t.textContent=String(Math.ceil(clockMs()/1000)).padStart(3,'0');\n  document.getElementById('scoreHud')?.classList.toggle('timeLow',clockMs()<=30000);\n }\n const busy=s.clear||s.timeUp||s.dying||s.transitioning;\n if(phase==='paused'){if(!s.manualPaused&&!busy){s.toggleManualPause();pausedScene=s}return}\n if(pausedScene===s&&s.manualPaused&&!busy)s.toggleManualPause();pausedScene=null;\n if(shouldEnd()&&!busy&&typeof s.startTimeUp==='function'){\n  if(s.quizActive){s.closeQuizOverlay();s.scene.resume()}\n  if(s.manualPaused)s.toggleManualPause();s.startTimeUp();\n }\n}\nfunction clean(){for(const a of ghosts.values()){a.anims?.stop?.();a.destroy?.()}ghosts.clear();for(const a of labels.values())a.destroy?.();labels.clear()}\n// A classmate's name (or number when no name was set) floats above the\n// translucent ghost, translucent too.\nconst GHOST_ALPHA=.45,LABEL_ALPHA=.6;\nfunction labelText(p){const n=typeof p.name==='string'?p.name.slice(0,5):'';return n||String(p.id)+'번'}\nfunction placeLabel(s,id,sp,p){let t=labels.get(id);const txt=labelText(p),size=Math.max(8,Math.round((s.hoja.displayHeight||64)*.2));\n if(!t){t=s.add.text(sp.x,sp.y,txt,{fontFamily:'system-ui,-apple-system,\"Apple SD Gothic Neo\",\"Malgun Gothic\",sans-serif',fontSize:size+'px',fontStyle:'bold',color:'#ffffff',stroke:'#10253c',strokeThickness:3,resolution:2}).setOrigin(.5,1).setAlpha(LABEL_ALPHA).setDepth(sp.depth+.5);labels.set(id,t)}\n if(t.text!==txt)t.setText(txt);\n t.x=sp.x;t.y=sp.y-sp.displayHeight*(sp.originY-.2);}\n// ---- Smooth friends (client only) -------------------------------------------\n// Peer states arrive ~5x/s. Each friend is drawn DELAY ms in the past,\n// interpolated between the two received samples around that moment, so it\n// glides instead of jump-and-wait. Big jumps (respawn, pipe, new section) snap.\nconst DELAY=220,SNAP=480,tracks=new Map();\nfunction record(list){const now=performance.now();const seen=new Set();\n for(const p of list){const id=p.slot;if(!id||id===myId||!Number.isFinite(p.x)||!Number.isFinite(p.y))continue;seen.add(id);\n  let tr=tracks.get(id);const last=tr?.at(-1);\n  if(last&&last.x===p.x&&last.y===p.y&&last.texture===p.texture&&last.flip===!!p.flip&&last.stage===p.stage)continue;\n  const smp={t:now,x:p.x,y:p.y,stage:p.stage,flip:!!p.flip,texture:String(p.texture||''),frame:p.frame};\n  if(!tr||!last||last.stage!==p.stage||Math.hypot(p.x-last.x,p.y-last.y)>SNAP){tracks.set(id,[smp]);continue}\n  tr.push(smp);while(tr.length>2&&tr[1].t<now-DELAY-1200)tr.shift();}\n for(const id of tracks.keys())if(!seen.has(id))tracks.delete(id);}\nfunction sampleAt(id){const tr=tracks.get(id);if(!tr?.length)return null;const rt=performance.now()-DELAY;\n if(tr.length===1||rt<=tr[0].t)return tr[0];const last=tr.at(-1);if(rt>=last.t)return last;\n for(let i=tr.length-1;i>0;i--){const a=tr[i-1],b=tr[i];if(rt>=a.t){const k=(rt-a.t)/Math.max(1,b.t-a.t),n=k<.5?a:b;return {x:a.x+(b.x-a.x)*k,y:a.y+(b.y-a.y)*k,stage:b.stage,flip:n.flip,texture:n.texture,frame:n.frame}}}\n return last}\n// Walk/run/idle/sleep frames are played by this device from the game's own\n// animations instead of copying one frame per poll; other poses stay as sent.\nconst LOOPS={IDLE:'hoja-idle',WALK:'hoja-walk',RUN:'hoja-run',SLEEP:'hoja-sleep'};\nfunction poseAnim(tex){const m=/^hoja_([A-Z]+)_\\d+$/.exec(tex||'');return m&&LOOPS[m[1]]||null}\nfunction paint(){const s=scene(),own=read();if(!own||!s?.add||!myId)return; if(!hud){const score=document.getElementById('scoreHud');if(score)hud=window.HojaProgressHUD.mount(score)}\n if(ghostScene!==s||[...ghosts.values(),...labels.values()].some(v=>!v.scene)){clean();ghostScene=s}\n const friends=peerStates.filter(p=>p.slot!==myId&&p.seed===own.seed).map(p=>({...p,id:p.slot}));if(performance.now()-lastHudAt>=100){lastHudAt=performance.now();hud?.set([...friends,{...own,id:myId}],myId,own.stages);}\n const visible=new Set();for(const p0 of friends){const q=sampleAt(p0.id);if(!q||q.stage!==own.stage||p0.offline||p0.done)continue;const p={...p0,...q};visible.add(p.id);let sp=ghosts.get(p.id);let tex=s.textures.exists(p.texture)?p.texture:s.hoja.texture.key;\n // Cave stages darken Hoja textures in place; the followed friend uses the game's own lit (lantern) copy.\n const lit=spec.on&&spec.follow===p.id&&STAGE?.theme==='cave'&&typeof s.dayHojaTexture==='function';if(lit){try{tex=s.dayHojaTexture(tex)||tex}catch(_){}}\n if(!sp){sp=s.add.sprite(p.x,p.y,tex).setOrigin(s.hoja.originX,s.hoja.originY).setAlpha(GHOST_ALPHA).setDepth((s.hoja.depth||12)-1);ghosts.set(p.id,sp)}\n const anim=lit?null:poseAnim(tex);if(anim&&s.anims.exists(anim)){if(sp.anims.currentAnim?.key!==anim||!sp.anims.isPlaying)sp.play(anim,true)}else{if(sp.anims.isPlaying)sp.anims.stop();const f=s.textures.get(tex).has(p.frame)?p.frame:undefined;if(sp.texture.key!==tex||String(sp.frame?.name)!==String(f??sp.frame?.name))sp.setTexture(tex,f)}sp.setFlipX(!!p.flip);sp.setScale(s.hoja.scaleX,s.hoja.scaleY);sp.setAlpha(spec.on&&spec.follow===p.id?.95:GHOST_ALPHA);sp.setDepth(lit?12.2:(s.hoja.depth||12)-1);sp.x=p.x;sp.y=p.y;placeLabel(s,p.id,sp,p);\n }for(const [id,sp] of ghosts)if(!visible.has(id)){sp.destroy();ghosts.delete(id);labels.get(id)?.destroy();labels.delete(id)}\n}\n// ---- Spectating -----------------------------------------------------------\n// After this student's result is stored and the wrong-answer review is over,\n// the finished scene (which only updates camera/HUD while timeUp) follows a\n// classmate who is still playing. Uses the peer states every poll already\n// carries, so it adds no server traffic. Switching friends is local.\nconst spec={on:false,follow:0,readyAt:0,bar:null,label:null,mine:null,offY:null,hojaObj:null,stageWant:-1,stageSince:0,switchedAt:0,showResult:false,resultText:''};\nfunction playing(){const own=read();return peerStates.filter(p=>p.slot!==myId&&!p.done&&!p.offline&&(!own||p.seed===own.seed)&&Number.isFinite(p.x)&&Number.isFinite(p.y)).map(p=>({...p,id:p.slot})).sort((a,b)=>a.id-b.id)}\nfunction nameOf(p){return p?String(p.id)+'번'+(p.name?' '+String(p.name).slice(0,5):''):''}\nfunction specUi(){\n if(spec.bar)return;\n const d=document,mk=(t,css,txt)=>{const e=d.createElement(t);e.style.cssText=css;if(txt!=null)e.textContent=txt;return e};\n const btn='min-width:56px;min-height:52px;border:0;border-radius:14px;background:#ffd85e;color:#10253c;font:800 24px system-ui;cursor:pointer;touch-action:manipulation';\n spec.bar=mk('div','position:fixed;left:50%;bottom:14px;transform:translateX(-50%);z-index:2147483001;display:flex;align-items:center;gap:10px;padding:8px 10px;border-radius:18px;background:rgba(10,24,38,.86);color:#fff;font:700 18px system-ui;box-shadow:0 4px 18px rgba(0,0,0,.35);max-width:96vw');\n spec.bar.id='hojaSpectateBar';\n const prev=mk('button',btn,'◀'),next=mk('button',btn,'▶');prev.type=next.type='button';prev.setAttribute('aria-label','이전 친구');next.setAttribute('aria-label','다음 친구');\n spec.label=mk('div','min-width:9em;text-align:center;white-space:nowrap;overflow:hidden;text-overflow:ellipsis','');\n spec.mine=mk('button','min-height:52px;padding:0 14px;border:2px solid #ffd85e;border-radius:14px;background:transparent;color:#ffd85e;font:800 16px system-ui;cursor:pointer;touch-action:manipulation','내 결과');spec.mine.type='button';\n prev.addEventListener('click',()=>step(-1));next.addEventListener('click',()=>step(1));\n spec.mine.addEventListener('click',()=>{spec.showResult=!spec.showResult;applyResultPanel()});\n for(const t of ['pointerdown','keydown'])spec.bar.addEventListener(t,e=>e.stopPropagation());\n spec.bar.append(prev,spec.label,next,spec.mine);d.body.append(spec.bar);\n d.addEventListener('keydown',e=>{if(!spec.on)return;if(e.key==='ArrowLeft'){step(-1);e.preventDefault()}else if(e.key==='ArrowRight'){step(1);e.preventDefault()}},true);\n}\n// '내 결과' brings back the game's own end-of-run score card (kept from the\n// finished scene, since a section switch rebuilds the scene).\nfunction applyResultPanel(){const s=scene();if(s?.clearText){if(spec.showResult&&spec.resultText)s.clearText.setText(spec.resultText);s.clearText.setVisible?.(!!(spec.on&&spec.showResult))}if(spec.mine)spec.mine.textContent=spec.showResult?'결과 닫기':'내 결과'}\nfunction choose(id){if((id|0)!==spec.follow)spec.panUntil=performance.now()+700;spec.follow=id|0;hud?.watch(spec.follow);}\nfunction step(dir){const list=playing();if(!list.length)return;const i=list.findIndex(p=>p.id===spec.follow);choose(list[(i<0?0:(i+dir+list.length)%list.length)].id)}\nfunction finishedScene(s){return !!(s&&(s.timeUp||(s.clear&&STAGE_INDEX===3&&s.timeBonusGiven)))}\nfunction reviewOver(){return window.HOJA15_REVIEW_ALL_CORRECT_===true||window.HOJA15_REVIEW_ALL_CORRECT_===false}\nfunction spectate(){\n const s=scene();if(!s?.hoja||!s.playerBody)return;\n if(!spec.on){\n  if(!finalized||!finishedScene(s)||!reviewOver())return;\n  if(!spec.readyAt){spec.readyAt=performance.now()+2500;return}   // let the result show briefly\n  if(performance.now()<spec.readyAt)return;\n  spec.resultText=String(s.clearText?.text||'');spec.on=true;specUi();hud?.pick(id=>choose(id));applyResultPanel();\n  try{parent.HOJA_LIVE_BRIDGE_SPECTATING?.(true)}catch(_){}\n }\n // Keep the scene in its finished, input-free state (also after a stage switch).\n s.timeUp=true;s.quizActive&&s.closeQuizOverlay?.();\n const b=s.playerBody.body;if(b){b.setVelocity?.(0,0);b.setAcceleration?.(0,0);b.enable=false}\n s.hoja.setAlpha(0);s.nextText?.setVisible?.(false);if(s.clearText&&(s.clearText.visible!==spec.showResult||(spec.showResult&&s.clearText.text!==spec.resultText)))applyResultPanel();\n if(s.hoja!==spec.hojaObj){spec.hojaObj=s.hoja;spec.offY=s.hoja.y-s.playerBody.y}\n const list=playing();\n if(!list.some(p=>p.id===spec.follow))choose(list[0]?.id||0);\n const f=list.find(p=>p.id===spec.follow);\n spec.label.textContent=f?'관전 중 · '+nameOf(f):'지금 플레이 중인 친구가 없어요';\n if(!f)return;\n // A friend in another section: load that section's map (debounced so a\n // friend standing on a pipe does not flip maps back and forth).\n const now=performance.now();\n if(f.stage!==STAGE_INDEX){\n  if(spec.stageWant!==f.stage){spec.stageWant=f.stage;spec.stageSince=now}\n  if(now-spec.stageSince>600&&now-spec.switchedAt>1500&&typeof startStage==='function'){spec.switchedAt=now;spec.hojaObj=null;clean();startStage(f.stage,false,'start')}\n  return;\n }\n spec.stageWant=-1;\n const q=sampleAt(f.id)||f;if(q.stage!==STAGE_INDEX)return;\n const tx=q.x,ty=q.y-(spec.offY||0),k=now-spec.switchedAt<400?1:now<(spec.panUntil||0)?.15:1;\n const nx=s.playerBody.x+(tx-s.playerBody.x)*k,ny=s.playerBody.y+(ty-s.playerBody.y)*k;\n s.playerBody.setPosition(nx,ny);s.hoja.setPosition(nx,ny+(spec.offY||0));\n}\nfunction loop(){frame=requestAnimationFrame(loop);if(document.hidden)return;try{spectate()}catch(e){/* spectating is best-effort */}paint()}\nwindow.HOJA_CLASSROOM_ARCADE={read,control,clockMs,shouldEnd,apply(peers,id){myId=id;peerStates=Array.isArray(peers)?peers:[];record(peerStates);paint()},stop(){cancelAnimationFrame(frame);clean();hud?.destroy();hud=null},get finished(){return finalized},markFinal(){finalized=true},debugView(){const s=scene(),c=s?.cameras?.main;return {stage:STAGE_INDEX,theme:STAGE?.theme,cam:c?{x:Math.round(c.midPoint.x),y:Math.round(c.midPoint.y),zoom:c.zoom,bounds:[c._bounds?.x,c._bounds?.y,c._bounds?.width,c._bounds?.height]}:null,body:s?.playerBody?{x:Math.round(s.playerBody.x),y:Math.round(s.playerBody.y)}:null,ghosts:[...ghosts].map(([id,g])=>({id,x:Math.round(g.x*10)/10,y:Math.round(g.y),a:g.alpha,d:g.depth,tex:g.texture?.key,anim:g.anims?.isPlaying?g.anims.currentAnim?.key:null,vis:g.visible})),labels:[...labels].map(([id,t])=>({id,text:t.text,x:Math.round(t.x),y:Math.round(t.y)}))}},get spectating(){return spec.on?spec.follow:null},follow(id){choose(id)}};\nwindow.addEventListener('pagehide',()=>window.HOJA_CLASSROOM_ARCADE.stop(),{once:true});frame=requestAnimationFrame(loop);\n})();\n";
function once(s,a,b){const i=s.indexOf(a);if(i<0||s.indexOf(a,i+a.length)>=0)throw Error('HOJA15_LIVE_ANCHOR:'+a.slice(0,65));return s.slice(0,i)+b+s.slice(i+a.length)}
function onceAny(s,list,b){const hit=list.filter(a=>s.includes(a));if(hit.length!==1)throw Error('HOJA15_LIVE_ANCHOR:'+list[0].slice(0,65));return once(s,hit[0],b)}
const PHASER=new URL('vendor/phaser.min.js',location.href.replace(/[#?].*$/,'')).href;
window.HOJA_CLASSROOM_PATCH_ARCADE=function(raw){
 let s=once(raw,'let ACTIVE_SCENE=null;','let ACTIVE_SCENE=null;\n'+payload);
 s=once(s,'RUN.seed=PENDING_SEED??(1000+Math.floor(Math.random()*90000));','RUN.seed=Number(parent.HOJA_CLASSROOM_CONFIG?.seed)||PENDING_SEED||(1000+Math.floor(Math.random()*90000));');
 s=once(s,'function hojaRankShow_(scene, reason){',"function hojaRankShow_(scene, reason){\n  if(parent.HOJA_CLASSROOM_CONFIG){hojaStep09_3SetStatus_('교실 수업 회차 · 기존 GAS 랭킹 미등록');return;}");
 s=once(s,'const RUN_TIME_LIMIT_MS=600*1000;', 'const RUN_TIME_LIMIT_MS=Math.max(1000,Number(parent.HOJA_CLASSROOM_CONFIG?.remainingSec??600)*1000);');
 s=onceAny(s,['this.remainingMs=Math.max(0,this.remainingMs-hojaArcadeClockDelta(delta,this.game.loop,document.visibilityState));','this.remainingMs=Math.max(0,this.remainingMs-delta);'],'this.remainingMs=window.HOJA_CLASSROOM_ARCADE.clockMs();');
 s=once(s,'if(this.remainingMs<=0){\n      this.startTimeUp();','if(this.remainingMs<=0&&window.HOJA_CLASSROOM_ARCADE.shouldEnd()){\n      this.startTimeUp();');
 s=s.replaceAll('https://cdn.jsdelivr.net/npm/phaser@4.2.1/dist/phaser.min.js',PHASER);
 return s;
};
})();
/* HOJA15 LIVE v0.6 LAN bridge (parent page). Talks only to the classroom
 * server phone on the same origin (./live/*). No cloud transport, no Supabase,
 * no GAS ranking/statistics writes. Derived from the v0.5 host.js. */
(function(){'use strict';
const BASE=location.href.replace(/[#?].*$/,'').replace(/[^/]*$/,'');
const KEY='hoja-live-v06:'+location.pathname;
const POLL_MS=Math.max(150,Math.min(1000,Number(new URLSearchParams(location.search).get('poll'))||200));
let session=null,busy=false,final=null,finalStored=false,timer=0,lastArc=null,launched=false,phase='',remaining=0,failures=0,nextAt=0,launching=false,autoStarted=false,spectating=false,seatTimer=0,nameSupported=false,myName='';
const el=(t,css,txt)=>{const e=document.createElement(t);if(css)e.style.cssText=css;if(txt!=null)e.textContent=txt;return e};
let pill,veil,veilText,picker,go,nameRow,nameInput,nameSave,nameNote,editBtn,cancelBtn,launchedAt=0;
// BEGIN HOJA15_LOBBY_GEOMETRY
function lobbyGeometry(width,height,x=0,y=0){
 if(!Number.isFinite(width)||!Number.isFinite(height)||width<=0||height<=0)return null;
 const rotated=height>width,W=rotated?height:width,H=rotated?width:height;
 return {width:W,height:H,left:x,top:y,rotated,transform:rotated?'translateX('+width+'px) rotate(90deg)':'none',compact:H<440,columns:W>=1000?5:W>=700?4:3};
}
// END HOJA15_LOBBY_GEOMETRY
let lobbyLayout=null,lobbyFrame=0;
function fitLobby(){
 if(!veil)return;const vv=window.visualViewport,g=lobbyGeometry(vv?.width??window.innerWidth,vv?.height??window.innerHeight,vv?.offsetLeft??0,vv?.offsetTop??0);if(!g)return;
 lobbyLayout=g;Object.assign(veil.style,{inset:'auto',left:g.left+'px',top:g.top+'px',width:g.width+'px',height:g.height+'px',boxSizing:'border-box',transformOrigin:'0 0',transform:g.transform,gap:g.compact?'6px':'12px',padding:g.compact?'8px':'16px',fontSize:Math.max(16,Math.min(30,g.height*.058))+'px',overflowX:'hidden',overflowY:'auto',justifyContent:'safe center'});
 veil.dataset.rotated=String(g.rotated);veil.dataset.landscape='true';veilText.style.maxWidth='92%';nameInput.style.width='min(220px,60%)';go.style.minHeight=g.compact?'42px':'56px';go.style.fontSize=g.compact?'18px':'24px';editBtn.style.minHeight=cancelBtn.style.minHeight=g.compact?'36px':'48px';
 picker.style.gridTemplateColumns=linked?'repeat('+g.columns+',minmax(0,1fr))':'repeat(6,minmax(0,1fr))';picker.style.width=Math.min(g.width*.92,1000)+'px';picker.style.maxWidth='92%';picker.style.maxHeight=Math.max(70,g.height*.56)+'px';picker.style.gap=g.compact?'5px':'10px';
 for(const b of picker.children){b.style.minHeight=g.compact?'35px':'48px';b.style.fontSize=g.compact?'13px':'18px';}
}
function scheduleLobby(){if(!lobbyFrame)lobbyFrame=requestAnimationFrame(()=>{lobbyFrame=0;fitLobby();});}

function ui(){
 if(pill)return;
 pill=el('div','position:fixed;bottom:4px;right:6px;padding:4px 10px;background:#162c38;color:#fff;font:12px system-ui;z-index:2147483600;pointer-events:none;border-radius:6px','교실 서버 연결 중');pill.id='hojaLiveStatus';
 veil=el('div','position:fixed;inset:0;z-index:2147483500;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:18px;background:rgba(6,18,34,.9);color:#fff;font:700 clamp(20px,3vw,34px) system-ui;text-align:center;padding:16px');veil.id='hojaLiveVeil';
 veilText=el('div','max-width:90vw;word-break:keep-all','교실 서버에 연결하는 중…');
 picker=el('div','display:none;grid-template-columns:repeat(6,minmax(48px,1fr));gap:10px;max-width:min(92vw,560px)');
 go=el('button','display:none;min-height:64px;padding:0 40px;font:800 28px system-ui;border-radius:16px;border:0;background:#ffd85e;color:#10253c;cursor:pointer;touch-action:manipulation','게임 시작');go.type='button';go.id='hojaLiveGo';
 go.addEventListener('click',()=>{if(picker.style.display!=='none')void joinAs(selected);else launch();});
 // Lobby-only display name (Hangul, up to 5 syllables). Shown above this
 // student's character on classmates' screens; never in results or the board.
 nameRow=el('div','display:none;flex-direction:column;align-items:center;gap:10px;font:600 18px system-ui');
 const line=el('div','display:flex;gap:8px;align-items:center;flex-wrap:wrap;justify-content:center');
 nameInput=el('input','width:min(60vw,220px);min-height:52px;padding:0 14px;font:700 22px system-ui;border-radius:12px;border:2px solid #ffd85e;background:#fff;color:#10253c;text-align:center');
 nameInput.id='hojaLiveName';nameInput.type='text';nameInput.placeholder='내 이름';nameInput.autocomplete='off';nameInput.setAttribute('aria-label','내 이름 (한글 5글자까지)');
 nameSave=el('button','min-height:52px;padding:0 20px;font:800 20px system-ui;border-radius:12px;border:0;background:#ffd85e;color:#10253c;cursor:pointer;touch-action:manipulation','이름 정하기');nameSave.type='button';nameSave.id='hojaLiveNameSave';
 nameNote=el('div','font:600 16px system-ui;color:#cfe3ee','한글 5글자까지 쓸 수 있어요');
 nameSave.addEventListener('click',()=>saveName());nameInput.addEventListener('keydown',e=>{if(e.key==='Enter'&&!e.isComposing)saveName()});
 line.append(nameInput,nameSave);nameRow.append(line,nameNote);
 editBtn=el('button','display:none;min-height:48px;padding:0 20px;border-radius:12px;font:700 18px system-ui','이름 다시 선택하기');editBtn.type='button';editBtn.id='hojaLiveEditSeat';editBtn.onclick=()=>{if(busy||phase!=='lobby')return;editing=true;selected=0;choose();};
 cancelBtn=el('button','display:none;min-height:48px;padding:0 20px;border-radius:12px;font:700 18px system-ui','취소');cancelBtn.type='button';cancelBtn.onclick=()=>{editing=false;selected=0;stopSeats();void tick();};
 veil.style.overflowY='auto';veil.append(veilText,picker,nameRow,editBtn,cancelBtn,go);document.body.append(veil,pill);
 for(const t of ['resize','orientationchange','pageshow'])window.addEventListener(t,scheduleLobby);window.visualViewport?.addEventListener('resize',scheduleLobby);window.visualViewport?.addEventListener('scroll',scheduleLobby);fitLobby();
 for(const t of ['keydown','keyup','keypress'])veil.addEventListener(t,e=>e.stopPropagation());
}
function show(text,withPicker,withGo,withName){ui();const was=veil.style.display;veil.style.display='flex';fitLobby();veilText.textContent=text;picker.style.display=withPicker?'grid':'none';go.style.display=withGo?'inline-block':'none';nameRow.style.display=withName&&nameSupported&&!linked?'flex':'none';editBtn.style.display=session&&phase==='lobby'&&linked&&!editing?'inline-block':'none';cancelBtn.style.display=editing&&withPicker?'inline-block':'none';if(!withPicker)stopSeats();veil.tabIndex=-1;
 // Re-shown every poll: never pull focus away from the name field.
 if(was==='none'||!veil.contains(document.activeElement)){try{veil.focus({preventScroll:true})}catch(_){}}}
function hide(){if(veil){veil.style.display='none';stopSeats()}}
function status(t){ui();pill.textContent=t}
function mmss(s){s=Math.max(0,s|0);return String(Math.floor(s/60)).padStart(2,'0')+':'+String(s%60).padStart(2,'0')}
async function api(op,body){
 const c=new AbortController(),t=setTimeout(()=>c.abort(),4500);
 try{const res=await fetch(BASE+'live/'+op,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),cache:'no-store',signal:c.signal});
  const data=await res.json().catch(()=>({}));if(!res.ok){const e=Error(data.error||('HTTP_'+res.status));e.status=res.status;e.code=data.error;throw e}return data}
 finally{clearTimeout(t)}
}
const ERR={NAME_INVALID:'이름은 한글 5글자까지 쓸 수 있어요.',NUMBER_TAKEN:'이미 다른 친구가 고른 번호예요. 내 번호를 다시 확인해 주세요.',NUMBER_INVALID:'우리 반 번호 안에서 골라 주세요.',ADMISSION_CLOSED:'지금은 입장이 닫혀 있어요. 선생님께 말씀드려 주세요.',ROUND_ENDED:'이번 게임은 끝났어요.',ROUND_NOT_OPEN:'열린 게임이 없어요.'};
// Number picker: numbers someone already took are shaded and disabled, and
// the list refreshes every second while the picker is open.
let capacity=30,taken=new Set(),linked=false,rosterPending=false,rows=[],selected=0,editing=false,seatsReady=false,refreshing=false,seatEpoch=0;
function paintSeats(){
 if(!picker)return;
 const opts=linked?rows:Array.from({length:capacity},(_,i)=>({number:i+1,name:''}));
 const key=JSON.stringify([opts,linked]);picker.style.overflowY='auto';
 if(picker.dataset.key!==key){picker.dataset.key=key;picker.replaceChildren();for(const row of opts){const b=el('button','min-height:48px;padding:4px;font:700 18px system-ui;border-radius:12px;border:0;cursor:pointer;touch-action:manipulation',row.number+'번'+(linked?' '+row.name:''));b.type='button';b.dataset.n=String(row.number);b.onclick=()=>{selected=row.number;paintSeats();};picker.append(b)}}
 for(const b of picker.children){const n=Number(b.dataset.n),t=taken.has(n)&&!(editing&&session?.slot===n);b.disabled=t||busy||!seatsReady||rosterPending;b.style.background=t?'#3b4756':selected===n?'#fff1bd':'#ffd85e';b.style.color=t?'#9ba7b2':'#10253c';b.style.outline=selected===n?'3px solid white':'none';b.setAttribute('aria-pressed',String(selected===n));b.setAttribute('aria-disabled',String(b.disabled));}
 fitLobby();
 if(taken.has(selected)&&!(editing&&session?.slot===selected))selected=0;
 go.textContent=editing?'이름 변경 완료':'입장하기';go.disabled=busy||!selected||!seatsReady||rosterPending;
}
async function refreshSeats(){
 if(refreshing)return;refreshing=true;const epoch=seatEpoch;
 try{const s=await api('seats',{});if(epoch!==seatEpoch)return;nameSupported=true;linked=s.linked===true;rosterPending=s.rosterPending===true;
  if(Number.isInteger(s.capacity)&&s.capacity>=1&&s.capacity<=30)capacity=s.capacity;
  taken=new Set((Array.isArray(s.taken)?s.taken:[]).filter(Number.isInteger));
  rows=linked&&Array.isArray(s.students)?s.students.filter(p=>Number.isInteger(p.number)&&p.number>=1&&p.number<=capacity&&typeof p.name==='string'):[];
  seatsReady=!rosterPending&&(!linked||rows.length>0)&&s.admission===true;
  if(editing&&s.phase!=='lobby'){editing=false;selected=0;stopSeats();return;}
  veilText.textContent=rosterPending?'선생님이 학급 명단을 불러오는 중이에요':linked?'내 이름을 선택하세요':'내 번호를 선택하세요';paintSeats();
 }catch(_){if(epoch===seatEpoch){seatsReady=false;veilText.textContent='교실 서버에서 명단을 확인하는 중이에요';paintSeats()}}finally{refreshing=false}
}
function stopSeats(){seatEpoch++;if(seatTimer){clearInterval(seatTimer);seatTimer=0}}
function choose(){ui();seatsReady=false;show('학급 명단 확인 중…',true,true,false);paintSeats();void refreshSeats();if(!seatTimer)seatTimer=setInterval(()=>{if(!session||editing)void refreshSeats()},1000);}
async function joinAs(n){
 if(busy||!seatsReady||!n)return;busy=true;paintSeats();
 const wasEditing=editing;
 try{const s=await api(wasEditing?'correct':'join',wasEditing?{number:n,token:session.token}:{number:n});editing=false;selected=0;accept(s);}
 catch(e){veilText.textContent=ERR[e.code]||'입장 정보를 확인하지 못했어요. 다시 시도해 주세요.';selected=0;if(wasEditing){try{const s=await api('join',{number:0,token:session.token});session=s;phase=s.phase;myName=s.name||'';if(phase!=='lobby'){editing=false;stopSeats();}}catch(_){}}void refreshSeats();}
 finally{busy=false;paintSeats();if(session&&!editing)void tick()}
}
function accept(s){
 if(!s.token||!Number.isInteger(s.slot)||!Number.isInteger(s.seed))throw Error('INVALID_SESSION');
 session=s;finalStored=!!s.final;phase=s.phase;remaining=s.remainingSec|0;stopSeats();
 myName=typeof s.name==='string'?s.name:'';ui();if(myName&&!nameInput.value)nameInput.value=myName;
 try{sessionStorage.setItem(KEY,s.token)}catch(_){}
 void api('seats',{}).then(v=>{nameSupported=true;linked=v.linked===true;},()=>{});
 start();
}
async function resume(){
 let token='';try{token=sessionStorage.getItem(KEY)||''}catch(_){}
 if(!token){choose();return}
 try{accept(await api('join',{number:0,token}))}
 catch(e){if(e.status===403){try{sessionStorage.removeItem(KEY)}catch(_){}choose()}else if(e.status===404||e.status===410||e.code==='ROUND_ENDED'){closed()}else{show('교실 서버 재연결 중…');setTimeout(resume,1500)}}
}
const NAME_RE=/^[\uAC00-\uD7A3]{1,5}$/;
async function saveName(){
 if(!session||!nameInput)return;
 const v=nameInput.value.normalize('NFC').replace(/\s+/g,'');
 if(!NAME_RE.test(v)){nameNote.textContent='한글 5글자까지 쓸 수 있어요. (예: 김호자)';nameNote.style.color='#ffb4a8';return}
 nameSave.disabled=true;
 try{await api('name',{token:session.token,name:v});myName=v;nameInput.value=v;nameNote.textContent='친구들 화면에 "'+v+'"(으)로 보여요';nameNote.style.color='#a8f0c0';try{nameInput.blur()}catch(_){}}
 catch(e){nameNote.textContent=ERR[e.code]||'이름을 저장하지 못했어요. 다시 눌러 주세요.';nameNote.style.color='#ffb4a8'}
 finally{nameSave.disabled=false}
}
window.HOJA_CLASSROOM_LOCAL_RPC=async(method,payload)=>{
 if(!['LIST','GET','RANK_LIST','RANK_SAVE'].includes(method))throw Error('RPC_METHOD_DENIED');
 if(!session)throw Error('LIVE_NOT_JOINED');
 return api('rpc',{token:session.token,method,payload:payload??null});
};
// The game's own student join route resolves the teacher's unit set here
// instead of Apps Script; LIST/GET then run through the normal path.
window.HOJA_CLASSROOM_JOIN_RESOLVE=async()=>{
 if(!session)throw Error('LIVE_NOT_JOINED');
 return {mode:'arcade',names:session.cartridges.slice(),season:''};
};
window.HOJA_CLASSROOM_CONFIG={get seed(){return session?.seed||0},get slot(){return session?.slot||0},get remainingSec(){return remaining},get phase(){return phase}};
// Launch automatically when the teacher starts (and from the fallback button).
// Sound was already unlocked by the student's taps on the number picker; the
// LAN join path skips the first-play tutorial.
function launch(){
 if(launching||finalStored||phase!=='running')return false;
 const J=window.HOJA15_JOIN;if(!J||typeof J.join!=='function'){status('게임 준비 중…');return false}
 launching=true;hide();
 Promise.resolve(J.join('000000')).catch(()=>{status('게임을 다시 시작해 주세요.')}).finally(()=>{launching=false;launched=true;launchedAt=performance.now()});
 return true;
}
function frameArc(){const f=document.getElementById('hqArcadeFrame');return f?.contentWindow?.HOJA_CLASSROOM_ARCADE}
function tutorialRunning(){try{return !!window.HOJA_TUTORIAL_GATE?.state?.running}catch(_){return false}}
// A student who leaves the tutorial or the arcade before playing (e.g. the
// game's own back button) gets the start button again instead of a dead end.
function inGame(){
 if(launching||tutorialRunning())return true;
 const f=document.getElementById('hqArcadeFrame');
 if(frameArc()||(f&&f.offsetParent&&f.getAttribute('srcdoc')))return true;
 if(launched&&performance.now()-launchedAt>4000)launched=false;
 return launched;
}
async function tick(){
 if(busy||!session||performance.now()<nextAt)return;busy=true;
 try{
  const arc=frameArc();
  if(arc&&lastArc&&arc!==lastArc&&(final||finalStored)){show('이번 게임 결과는 저장됐어요. 선생님 안내를 기다려 주세요.');}
  if(arc&&!(lastArc&&arc!==lastArc&&(final||finalStored)))lastArc=arc;
  let s=null;
  if(arc&&arc===lastArc&&!finalStored){s=arc.read();if(s&&s.done)final=final||s}
  const body={token:session.token};if(final&&!finalStored)body.state=final;else if(s&&(phase==='running'||phase==='paused'||phase==='ending'))body.state=s;
  const t0=performance.now();
  const c=await api('state',body);
  failures=0;phase=c.phase;remaining=c.remainingSec|0;
  if(c.finalStored&&!finalStored){finalStored=true;arc?.markFinal?.()}
  if(arc&&arc===lastArc){arc.apply(c.peers,session.slot);arc.control(phase,remaining)}
  if(phase==='lobby'){autoStarted=false;if(!editing)show(session.slot+'번'+(myName?' '+myName:'')+' · 선생님이 시작하면 게임이 열려요',false,false,true)}
  else if(finalStored){status(session.slot+'번 · '+(spectating?'친구 관전 중':'결과 저장 완료'));if(!arc)show('이번 게임 결과는 저장됐어요.')}
  // The teacher's start opens every joined student's game at once; the button
  // is only a fallback if the automatic launch did not take.
  else if(phase==='running'){editing=false;selected=0;stopSeats();if(!autoStarted&&!inGame()&&launch())autoStarted=true;if(inGame())hide();else {go.textContent='게임 시작';go.disabled=false;show(session.slot+'번 · 게임이 시작됐어요!',false,true);}status(session.slot+'번 · 남은 시간 '+mmss(remaining))}
  else if(phase==='paused'){show('선생님이 잠시 멈췄어요');status(session.slot+'번 · 일시정지')}
  else if(phase==='ending'||phase==='ended'){if(!arc)show('이번 게임은 끝났어요.');else hide();status(session.slot+'번 · 마무리 중')}
  // Adaptive pacing: slow phones/servers get fewer requests.
  const rtt=performance.now()-t0;nextAt=performance.now()+(rtt>300?POLL_MS*2:0);
 }catch(e){
  failures++;nextAt=performance.now()+Math.min(5000,POLL_MS*2**Math.min(failures,5));
  if(e.status===403){try{sessionStorage.removeItem(KEY)}catch(_){}session=null;editing=false;selected=0;clearInterval(timer);timer=0;choose();}
  else if(e.status===404||e.status===410||e.code==='ROUND_ENDED')closed();
  else {status('교실 서버 재연결 중…');if(failures>=3&&!finalStored){frameArc()?.control('paused',remaining);show('교실 서버 재연결 중…');}}
 }finally{busy=false}
}
// The teacher closed this round (its address is single-use): stop polling.
function closed(){
 clearInterval(timer);timer=0;try{sessionStorage.removeItem(KEY)}catch(_){}
 show(finalStored?'이번 게임 결과는 저장됐어요. 수고했어요!':'이번 게임은 끝났어요. 선생님 안내를 기다려 주세요.');
 status((session?.slot?session.slot+'번 · ':'')+'게임 종료');
}
function start(){if(timer)return;timer=setInterval(tick,POLL_MS);void tick()}
window.addEventListener('pagehide',()=>{clearInterval(timer)},{once:true});
window.HOJA_LIVE_BRIDGE_SPECTATING=v=>{spectating=!!v};
window.HOJA_LIVE_BRIDGE={get state(){return {slot:session?.slot||0,phase,remaining,launched,finalStored,failures}}};
if(document.readyState==='loading')window.addEventListener('DOMContentLoaded',resume,{once:true});else resume();
})();
