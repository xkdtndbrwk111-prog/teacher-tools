const assert=require('node:assert/strict');
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
(async()=>{
 let target;
 for(let i=0;i<90;i++){try{const list=await (await fetch('http://127.0.0.1:19222/json/list')).json();target=list.find(x=>x.type==='page'&&x.url.startsWith('http://127.0.0.1:17439'));if(target)break}catch{}await sleep(1000)}
 assert(target,'WebView2 CDP target not found');const ws=new WebSocket(target.webSocketDebuggerUrl);
 await new Promise((res,rej)=>{ws.addEventListener('open',res,{once:true});ws.addEventListener('error',rej,{once:true})});
 let seq=0;const pending=new Map(),requests=new Map();
 ws.addEventListener('message',e=>{const m=JSON.parse(e.data);if(m.id){const q=pending.get(m.id);if(q){pending.delete(m.id);m.error?q.reject(Error(m.error.message)):q.resolve(m.result)}}else if(m.method==='Network.requestWillBeSent'&&m.params.request.url.includes('/api/update/')){requests.set(m.params.requestId,m.params.request.method+' '+new URL(m.params.request.url).pathname);console.log('request',requests.get(m.params.requestId))}else if(m.method==='Network.responseReceived'&&requests.has(m.params.requestId)){console.log('response',requests.get(m.params.requestId),m.params.response.status)}else if(m.method==='Runtime.exceptionThrown'){console.log('JS exception',m.params.exceptionDetails.text)}});
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}));setTimeout(()=>{if(pending.delete(id))reject(Error('CDP timeout '+method))},10000).unref()});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(JSON.stringify(r.exceptionDetails));return r.result.value};
 try{
 await call('Runtime.enable');await call('Network.enable');
 for(let i=0;i<40;i++){if(await evaluate("!!document.querySelector('#ttUpdateNow')&&!document.querySelector('#ttUpdateNow').disabled"))break;await sleep(500)}
 const opened=await evaluate("(()=>{const b=document.querySelector('#ttUpdateNow');if(!b)return false;const d=b.closest('dialog');if(d&&!d.open)d.showModal();document.querySelector('[data-pane=updates]')?.click();return true})()");assert(opened,'button missing');await sleep(1500);
 const before=await evaluate("(()=>{const b=document.querySelector('#ttUpdateNow');const r=b.getBoundingClientRect();return {disabled:b.disabled,rect:{x:r.x+r.width/2,y:r.y+r.height/2,w:r.width,h:r.height},text:document.querySelector('#ttPilotStatus')?.textContent}})()");console.log('before',before);assert(!before.disabled&&before.rect.w>0&&before.rect.h>0,'button unavailable');
 const {x,y}=before.rect;await call('Input.dispatchMouseEvent',{type:'mousePressed',x,y,button:'left',clickCount:1});await call('Input.dispatchMouseEvent',{type:'mouseReleased',x,y,button:'left',clickCount:1});
 for(let i=0;i<30;i++){await sleep(300);if([...requests.values()].some(x=>x==='POST /api/update/apply')){console.log('PASS real WebView click issued POST');return}}
 console.log('after',await evaluate("document.querySelector('#ttPilotStatus')?.textContent"));throw Error('actual click never issued POST');
 }finally{ws.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
