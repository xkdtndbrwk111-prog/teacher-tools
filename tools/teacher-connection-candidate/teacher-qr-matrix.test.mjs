import assert from 'node:assert/strict';
import { writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { prefix, teacherQRMatrix } from './teacher-qr-matrix.mjs';
const require=createRequire(import.meta.url);
const jsQR=require('jsqr');
const offers=['0'.repeat(64),'0123456789abcdef'.repeat(4),'f'.repeat(64)].map(n=>prefix+n);
for(const offer of offers){
  const rows=teacherQRMatrix(offer),n=rows.length;
  assert.ok(n>=21&&n<=177&&(n-21)%4===0&&rows.every(r=>r.length===n&&/^[01]+$/.test(r)));
  for(const scale of [4,8]){
    const width=(n+8)*scale,data=new Uint8ClampedArray(width*width*4).fill(255);
    for(let y=0;y<n;y++)for(let x=0;x<n;x++)if(rows[y][x]==='1')
      for(let j=0;j<scale;j++)for(let i=0;i<scale;i++){
        const k=4*((y+4)*scale*width+j*width+(x+4)*scale+i);
        data[k]=data[k+1]=data[k+2]=0;
      }
    assert.equal(jsQR(data,width,width,{inversionAttempts:'dontInvert'})?.data,offer);
  }
}
for(const bad of [null,{},'',offers[0]+'\n',' '+offers[0],prefix+'A'.repeat(64),prefix+'0'.repeat(63),prefix+'g'.repeat(64),'HJ1-'+'a'.repeat(43),'https://example.invalid/'])assert.throws(()=>teacherQRMatrix(bad));
if(process.argv[2])writeFileSync(process.argv[2],teacherQRMatrix(offers[1]).join('\n')+'\n');
console.log('PASS teacher QR independent decode at two scales, strict syntax, no legacy QR');
