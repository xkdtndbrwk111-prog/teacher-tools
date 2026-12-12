// Reuse archived board offline TTQR. No online QR service or credential logging.
(()=>{'use strict';
function draw(container,list,size=300){
 if(typeof window.TTQR!=='function'||!Array.isArray(list)||list.length<1||list.length>5)throw Error('QR 생성 정보를 확인하세요.');
 const frag=document.createDocumentFragment();
 for(const item of list){
  const u=new URL(item.url);if(!['http:','https:'].includes(u.protocol)||u.username||u.password||u.pathname!=='/'||u.search||!/^#entry=[a-f0-9]{48}$/.test(u.hash))throw Error('입장 주소 오류');
  const m=window.TTQR(u.href),n=m.length,unit=Math.max(1,Math.floor(size/(n+8))),cv=document.createElement('canvas'),plate=document.createElement('div'),name=document.createElement('strong');
  if(n<21||n>177||!m.every(row=>Array.isArray(row)&&row.length===n))throw Error('QR 생성 실패');
  cv.width=cv.height=unit*(n+8);cv.style.cssText='display:block;max-width:100%;height:auto;image-rendering:pixelated;background:#fff;margin:auto';cv.setAttribute('aria-label',item.classLabel+' 접속 QR');const ctx=cv.getContext('2d');ctx.fillStyle='#fff';ctx.fillRect(0,0,cv.width,cv.height);ctx.fillStyle='#000';for(let y=0;y<n;y++)for(let x=0;x<n;x++)if(m[y][x])ctx.fillRect((x+4)*unit,(y+4)*unit,unit,unit);
  name.textContent=item.classLabel;name.style.cssText='display:block;text-align:center;margin:8px 0';plate.style.cssText='min-width:0;padding:8px;border-radius:8px;background:white;color:#18252e';plate.append(name,cv);frag.append(plate);
 }
 container.replaceChildren(frag);container.style.cssText='display:grid;grid-template-columns:repeat(auto-fit,minmax(min(220px,100%),1fr));gap:12px';
}
window.HojaBoardQR=Object.freeze({draw});
})();
