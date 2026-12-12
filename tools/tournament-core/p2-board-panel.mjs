// Candidate display adapter. The board host supplies an authenticated local readStatus function.
// Never interprets a configured limit as verified available capacity.
const labels={authenticated:'인증됨',offline:'연결 끊김',enrolled:'등록됨',revoked:'사용 중지'};
export function renderPoolPanel(root,view){
 if(!root||typeof root.replaceChildren!=='function'||!view||!Array.isArray(view.servers))throw Error('invalid view');
 const doc=root.ownerDocument,heading=doc.createElement('h3');heading.textContent='서버풀 상태 (시험판)';
 const list=doc.createElement('ul');
 for(const s of view.servers){const item=doc.createElement('li');const state=labels[s.status]||'상태 미확인';const availability=Number.isInteger(s.available)?`가용 ${s.available}석`:'가용 인원 미검증';item.textContent=`${s.id} · ${state} · ${availability}`;list.append(item);}
 if(!view.servers.length){const item=doc.createElement('li');item.textContent='등록된 시험 서버가 없습니다.';list.append(item);}
 root.replaceChildren(heading,list);
}
export async function refreshPoolPanel(root,readStatus){
 try{const view=await readStatus();renderPoolPanel(root,view);}
 catch{const p=root.ownerDocument.createElement('p');p.textContent='서버풀 상태를 불러올 수 없습니다.';root.replaceChildren(p);}
}
