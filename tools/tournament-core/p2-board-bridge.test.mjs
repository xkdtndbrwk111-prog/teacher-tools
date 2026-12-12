import test from 'node:test';import assert from 'node:assert/strict';import http from 'node:http';import {boardStatusHandler} from './p2-board-bridge.mjs';
const secret=Buffer.from('0123456789abcdef0123456789abcdef');
test('loopback bridge rejects untrusted requests and exposes no unqualified capacity',async()=>{
 const registry={status:()=>[{id:'phone',status:'authenticated'}],profiles:()=>[]};const pool={snapshot:()=>[{id:'phone',capacity:30,reserved:0,external:0}]};
 let handler;const server=http.createServer((req,res)=>handler(req,res));await new Promise(r=>server.listen(0,'127.0.0.1',r));
 try{const port=server.address().port;handler=boardStatusHandler({registry,pool,game:'test',token:secret,port});
  const get=(headers={})=>fetch(`http://127.0.0.1:${port}/p2/pool/status`,{headers});
  assert.equal((await get()).status,403);assert.equal((await get({'X-Hoja-Pool-Token':secret.toString(),'Origin':'https://elsewhere.test'})).status,403);
  const good=await get({'X-Hoja-Pool-Token':secret.toString()});assert.equal(good.status,200);const x=await good.json();assert.equal(x.servers[0].available,null);assert.equal(x.servers[0].reason,'unqualified');
 }finally{server.closeAllConnections();await new Promise(r=>server.close(r));}
});
