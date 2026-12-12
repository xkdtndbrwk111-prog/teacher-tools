// Inherit the neighboring tool's style, without cloning its actions.
(function(){'use strict';const a=document.getElementById('openMiniGames'),b=document.getElementById('hojaMultiOpen');if(!a||!b)return;
b.className=a.className;const ref=a.querySelector('svg'),ns='http://www.w3.org/2000/svg',s=document.createElementNS(ns,'svg');
for(const k of ['class','width','height','style','stroke-width']){const v=ref?.getAttribute(k);if(v!=null)s.setAttribute(k,v);}
for(const [k,v] of Object.entries({viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-linecap':'round','stroke-linejoin':'round','stroke-width':ref?.getAttribute('stroke-width')||'1.8','aria-hidden':'true',focusable:'false'}))s.setAttribute(k,v);
if(!ref){s.setAttribute('width','18');s.setAttribute('height','18');}
for(const d of ['M7 7h10c2 0 3 1.5 3.7 3.7l1 3.6c.7 2.5-1.6 4.3-3.5 2.5L15 14H9l-3.2 2.8c-1.9 1.8-4.2 0-3.5-2.5l1-3.6C4 8.5 5 7 7 7Z','M7 9.5v4M5 11.5h4','M16 10h.01M18 12h.01']){const p=document.createElementNS(ns,'path');p.setAttribute('d',d);s.append(p);}
const label=document.createElement('span'),refLabel=[...a.children].find(x=>x.tagName==='SPAN'&&x.textContent.trim());if(refLabel)label.className=refLabel.className;label.textContent='멀티게임';b.replaceChildren(s,label);
const css=getComputedStyle(a);for(const k of ['fontFamily','fontSize','fontWeight','lineHeight','letterSpacing','borderRadius','padding','gap','display','alignItems','justifyContent'])b.style[k]=css[k];b.setAttribute('aria-label','멀티게임');b.title='멀티게임';
})();