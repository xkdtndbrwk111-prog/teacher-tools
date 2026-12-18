// Optional loopback-only candidate status endpoint. Caller owns listen lifecycle and token delivery.
import {timingSafeEqual} from 'node:crypto';
import {boardPoolView} from './p2-board-view.mjs';
const loopback=ip=>ip==='127.0.0.1'||ip==='::1'||ip==='::ffff:127.0.0.1';
export function boardStatusHandler({registry,pool,game,token,port,getOccupancyVerified=()=>false}){
 if(typeof getOccupancyVerified!=='function'||!Buffer.isBuffer(token)||token.length<32||!Number.isInteger(port)||port<1||port>65535)throw Error('invalid bridge configuration');
 const origin=`http://127.0.0.1:${port}`,host=`127.0.0.1:${port}`,secret=Buffer.from(token);
 return (req,res)=>{
  res.setHeader('Cache-Control','no-store');res.setHeader('X-Content-Type-Options','nosniff');
  const received=Buffer.from(String(req.headers['x-hoja-pool-token']||''),'utf8');
  if(!loopback(req.socket.remoteAddress)||req.headers.host!==host||(req.headers.origin&&req.headers.origin!==origin)||received.length!==secret.length||!timingSafeEqual(received,secret)){
   res.writeHead(403);res.end('forbidden');return;
  }
  if(req.method!=='GET'||req.url!=='/p2/pool/status'){res.writeHead(404);res.end('not found');return;}
  try{const servers=boardPoolView(registry,pool,game,{occupancyVerified:getOccupancyVerified()===true});res.writeHead(200,{'Content-Type':'application/json; charset=utf-8'});res.end(JSON.stringify({kind:'candidate-only',servers}));}
  catch{res.writeHead(503);res.end('unavailable');}
 };
}
