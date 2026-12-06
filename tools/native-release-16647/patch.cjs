'use strict';
const assert=require('node:assert/strict');
function one(s,a,b){assert.equal(s.split(a).length,2,'anchor: '+a.slice(0,100));return s.replace(a,b)}
function patchDashboard(s){
 const m=s.match(/^ *const DATA=\{new:(.*),commonNew:(.*)\};$/m);
 assert.ok(m,'scene data');const data=JSON.parse(m[1]);const winter=data.winter;
 assert.equal(winter.parts.length,1);const p=winter.parts[0];
 assert.deepEqual([p.x,p.y,p.w,p.h,p.cols],[-75,0,250,176,4]);
 winter.parts=[];
 s=one(s,m[0],m[0].replace(m[1],JSON.stringify(data)));
 s=one(s,"const f=S.sway===false||calm.matches?0:frame,tr=treeFrame(s,f);sc.drawImage(tint?look.foreground(tr,s,'tree:'+s+':'+f):tr,0,0);","if(DATA.new[s].parts.length){const f=S.sway===false||calm.matches?0:frame,tr=treeFrame(s,f);sc.drawImage(tint?look.foreground(tr,s,'tree:'+s+':'+f):tr,0,0);}");
 s=one(s,"field('sceneSway').disabled=S.source==='custom';","field('sceneSway').disabled=S.source==='custom'||activeSeason()==='winter';");
 s=one(s,"if(S.sway!==false&&desired!=='custom')field('sceneStatus').textContent+=","if(S.sway!==false&&desired!=='custom'&&activeSeason()!=='winter')field('sceneStatus').textContent+=");
 assert.ok(s.includes('1.66.46'));return s.replaceAll('1.66.46','1.66.47');
}
function patchUpdate(s){return one(one(s,'V1.66.46','V1.66.47'),'<li>교과시간 후보를 주간 수업 횟수순으로 정렬</li><li>교과 태그를 시간표 칸 오른쪽에 작게 배치</li>','<li>겨울 배경의 잘린 소나무 장식 제거</li>')}
module.exports={patchDashboard,patchUpdate};
