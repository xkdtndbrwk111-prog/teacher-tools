// Independent QR decode of the actual vendored encoder's offline bundle.
const assert=require("node:assert/strict"),fs=require("node:fs"),vm=require("node:vm"),jsQR=require("jsqr");
const ctx={URL};vm.createContext(ctx);vm.runInContext(fs.readFileSync(process.argv[2],"utf8"),ctx);
const urls=["http://192.168.1.2:28862/#entry="+"ab".repeat(24),"http://10.255.255.254:65535/#entry="+"01".repeat(24),"http://172.31.255.254:28862/#entry="+"ef".repeat(24)];
for(const url of urls){
 const matrix=ctx.HojaRoomQR(url),n=matrix.length;
 assert.ok(n>=21&&n<=177&&matrix.every(r=>r.length===n&&r.every(v=>typeof v==="boolean")));
 const scale=8,width=(n+8)*scale,data=new Uint8ClampedArray(width*width*4).fill(255);
 for(let y=0;y<n;y++)for(let x=0;x<n;x++)if(matrix[y][x])for(let j=0;j<scale;j++)for(let i=0;i<scale;i++){
 const k=4*((y+4)*scale*width+j*width+(x+4)*scale+i);data[k]=data[k+1]=data[k+2]=0;
 }
 const decoded=jsQR(data,width,width,{inversionAttempts:"dontInvert"});assert.equal(decoded?.data,url);
}
for(const url of ["https://192.168.1.2:28862/#entry="+"ab".repeat(24),"http://8.8.8.8:28862/#entry="+"ab".repeat(24),"http://127.0.0.1:28862/#entry="+"ab".repeat(24),"http://192.168.1.2:28862/#entry=bad"])assert.throws(()=>ctx.HojaRoomQR(url));
console.log("PASS independent decoder of exact private class QR payload, including hash fragment");
