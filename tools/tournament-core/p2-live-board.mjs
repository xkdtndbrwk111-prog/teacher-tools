// Test-only live-S25-to-local-board-bridge check; never prints the ephemeral key.
import {execFileSync} from 'node:child_process';import {randomBytes} from 'node:crypto';import http from 'node:http';
import {ServerRegistry} from './server-registry.mjs';import {CapacityPool} from './capacity-pool.mjs';import {connectServer} from './lan-client.mjs';import {boardStatusHandler} from './p2-board-bridge.mjs';
const [adb,serial,ip,path]=process.argv.slice(2);if(!adb||!serial||!ip||!/^\/data\/local\/tmp\/hoja-p2-[a-f0-9]{16}\/pool\.json$/.test(path||''))throw Error('invalid test path');
const cfg=JSON.parse(execFileSync(adb,['-s',serial,'shell','cat',path],{encoding:'utf8',stdio:['ignore','pipe','pipe']}));const registry=new ServerRegistry();registry.enroll({id:cfg.id,secret:Buffer.from(cfg.secret,'base64'),capacityLimit:30});
await connectServer(registry,{ip,port:28772},{expectedNetwork:cfg.network,expectedId:cfg.id});
const pool=new CapacityPool({profiles:()=>registry.inventory(),gameProfiles:g=>registry.profiles(g)});const token=Buffer.from(randomBytes(24).toString('hex'));
let handler;const server=http.createServer((req,res)=>handler(req,res));await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(0,'127.0.0.1',resolve);});
try{const port=server.address().port;handler=boardStatusHandler({registry,pool,game:'test-game',token,port});const res=await fetch(`http://127.0.0.1:${port}/p2/pool/status`,{headers:{'X-Hoja-Pool-Token':token.toString()}});if(res.status!==200)throw Error('bridge request failed');const data=await res.json();if(data.servers.length!==1||data.servers[0].status!=='authenticated'||data.servers[0].available!==null)throw Error('unexpected candidate state');console.log(JSON.stringify({result:'pass',kind:'local candidate bridge from S25 authenticated registry',servers:data.servers}));}
finally{server.closeAllConnections();await new Promise(resolve=>server.close(resolve));}
