import {execFileSync} from 'node:child_process';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {join} from 'node:path';
import {tmpdir} from 'node:os';
import {createHash,X509Certificate,createPrivateKey,createPublicKey} from 'node:crypto';
import assert from 'node:assert/strict';
import {runInNewContext} from 'node:vm';
import {fileURLToPath} from 'node:url';
import {dirname} from 'node:path';
const temp=mkdtempSync(join(tmpdir(),'hoja-cert-check-'));
const argv={pwsh:process.env.PWSH_EXE||'pwsh'};
const sha=b=>createHash('sha256').update(b).digest('hex');
const source=readFileSync(join(dirname(fileURLToPath(import.meta.url)),'field-lan-setup.mjs'),'utf8');
const start=source.indexOf('function cert(role,ip){'),end=source.indexOf('\nfunction push(',start);
assert.ok(start>=0 && end>start,'certificate generator missing');
const cert=runInNewContext('('+source.slice(start,end)+')',{process,assert,join,temp,writeFileSync,execFileSync,argv,X509Certificate,readFileSync,createPrivateKey,createPublicKey,sha});

try {const a=cert('main','192.168.1.50'),b=cert('game','192.168.1.2'); const ac=new X509Certificate(readFileSync(a.crt)),bc=new X509Certificate(readFileSync(b.crt)); assert.equal(ac.checkIP('192.168.1.50'),'192.168.1.50');assert.equal(bc.checkIP('192.168.1.2'),'192.168.1.2');assert.notEqual(a.pin,b.pin);assert.equal(a.pin,sha(ac.raw));assert.ok(Date.parse(ac.validFrom)<=Date.now()&&Date.parse(ac.validTo)>Date.now());console.log('PASS: two self-signed P-256 certs, IP SANs, matching private keys, signature and SHA-256 pins');}finally{rmSync(temp,{recursive:true,force:true})}

