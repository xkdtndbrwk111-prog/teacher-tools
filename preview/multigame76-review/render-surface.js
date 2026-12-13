/* HOJA shared 2D rendering surface. Logical game/input coordinates never depend on backing pixels. */
(function(root){
'use strict';
const DEFAULTS=Object.freeze({maxDpr:2,maxPixels:3000000,maxDimension:2560});
function plan(width,height,dpr=1,limits=DEFAULTS){
  if(!Number.isFinite(width)||!Number.isFinite(height)||width<=0||height<=0)return null;
  const {maxDpr=2,maxPixels=3000000,maxDimension=2560}=limits;
  const density=Math.min(Math.max(1,Number.isFinite(dpr)?dpr:1),maxDpr,Math.sqrt(maxPixels/(width*height)),maxDimension/Math.max(width,height));
  return {width:Math.max(1,Math.floor(width*density)),height:Math.max(1,Math.floor(height*density)),density};
}
function attach(canvas,{logicalWidth,logicalHeight,context,limits=DEFAULTS,win=root}={}){
  if(!canvas||!(logicalWidth>0)||!(logicalHeight>0))throw Error('invalid logical canvas');
  const g=context||canvas.getContext('2d');
  let disposed=false,observer=null,media=null,scheduled=0,current=null;
  function resize(){
    if(disposed)return false;
    const w=canvas.clientWidth,h=canvas.clientHeight;
    const p=plan(w,h,win.devicePixelRatio,limits);
    if(!p)return false;
    const changed=canvas.width!==p.width||canvas.height!==p.height;
    if(changed){canvas.width=p.width;canvas.height=p.height;}
    current=p;
    return changed;
  }
  function schedule(){
    if(disposed||scheduled)return;
    scheduled=win.requestAnimationFrame(()=>{scheduled=0;resize();});
  }
  function watchDpr(){
    media?.removeEventListener?.('change',dprChanged);
    media?.removeListener?.(dprChanged);
    media=win.matchMedia?.('(resolution: '+(win.devicePixelRatio||1)+'dppx)')||null;
    if(media?.addEventListener)media.addEventListener('change',dprChanged);
    else media?.addListener?.(dprChanged);
  }
  function dprChanged(){watchDpr();schedule();}
  if(win.ResizeObserver){observer=new win.ResizeObserver(schedule);observer.observe(canvas);}
  win.addEventListener?.('resize',schedule);
  win.visualViewport?.addEventListener?.('resize',schedule);
  watchDpr();resize();
  return {
    resize,
    begin(){g.setTransform(canvas.width/logicalWidth,0,0,canvas.height/logicalHeight,0,0);g.imageSmoothingEnabled=true;if('imageSmoothingQuality' in g)g.imageSmoothingQuality='medium';return g;},
    get metrics(){return current?{...current,logicalWidth,logicalHeight}:null;},
    destroy(){if(disposed)return;disposed=true;observer?.disconnect();if(scheduled)win.cancelAnimationFrame(scheduled);media?.removeEventListener?.('change',dprChanged);media?.removeListener?.(dprChanged);win.removeEventListener?.('resize',schedule);win.visualViewport?.removeEventListener?.('resize',schedule);}
  };
}
const api=Object.freeze({plan,attach,DEFAULTS});
if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaRenderSurface=api;
})(typeof window!=='undefined'?window:globalThis);
