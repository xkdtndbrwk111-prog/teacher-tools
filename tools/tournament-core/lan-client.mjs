// Direct private IPv4 LAN authentication transport; trusted controller only.
// No broadcast scan, proxy, redirects, or cloud relay.
import http from 'node:http';
import {isIPv4} from 'node:net';
function endpointOK(e){if(!e||!isIPv4(e.ip)||!Number.isInteger(e.port)||e.port<1||e.port>65535)return false;const [a,b]=e.ip.split('.').map(Number);return a===10||(a===172&&b>=16&&b<=31)||(a===192&&b===168);}
function request(endpoint,path,body){
 return new Promise((resolve,reject)=>{
  const data=body===undefined?null:JSON.stringify(body);
  const req=http.request({hostname:endpoint.ip,port:endpoint.port,path,method:data===null?'GET':'POST',agent:false,headers:data===null?{}:{'Content-Type':'application/json','Content-Length':Buffer.byteLength(data)}},res=>{
   if(res.statusCode!==200||res.socket.remoteAddress!==endpoint.ip){res.resume();reject(Error('LAN response refused'));return;}
   let n=0;const chunks=[];
   res.on('data',b=>{n+=b.length;if(n>4096){req.destroy(Error('response too large'));return;}chunks.push(b);});
   res.on('error',reject);res.on('end',()=>{if(n>4096)return;try{resolve(JSON.parse(Buffer.concat(chunks).toString('utf8')));}catch(e){reject(e);}});
  });
  const timer=setTimeout(()=>req.destroy(Error('LAN timeout')),3000);
  req.once('close',()=>clearTimeout(timer));req.on('error',reject);req.end(data??undefined);
 });
}
export async function connectServer(registry,endpoint,{expectedNetwork,expectedId}){
 if(!endpointOK(endpoint)||typeof expectedNetwork!=='string'||!expectedNetwork||typeof expectedId!=='string'||!expectedId)throw Error('invalid LAN target');
 const hello=await request(endpoint,'/pool/v1/hello');
 if(hello.id!==expectedId||hello.network!==expectedNetwork||hello.endpoint?.ip!==endpoint.ip||hello.endpoint?.port!==endpoint.port)throw Error('server identity mismatch');
 const challenge=registry.challenge({id:hello.id,endpoint,boot:hello.boot,build:hello.build,network:hello.network});
 const proof=await request(endpoint,'/pool/v1/prove',challenge);
 if(proof.id!==expectedId)throw Error('server identity mismatch');
 return registry.authenticate(proof,endpoint);
}
