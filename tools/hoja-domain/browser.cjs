'use strict';
// Isolated real browser smoke: deny non-local requests, use synthetic roster only.
const assert = require('node:assert/strict');
const http = require('node:http');
const fs = require('node:fs');
const path = require('node:path');
const {chromium} = require('playwright');
const root = path.resolve(process.env.HOJA_DOMAIN_OUTPUT);
const mime = {'.html':'text/html; charset=utf-8','.js':'application/javascript','.mjs':'application/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.webp':'image/webp','.ico':'image/x-icon','.json':'application/json','.md':'text/plain; charset=utf-8'};
const server = http.createServer((req,res)=>{
  const url = new URL(req.url,'http://localhost');
  let file = path.resolve(root, '.'+decodeURIComponent(url.pathname));
  if (!file.startsWith(root+path.sep) && file!==root) {res.writeHead(403).end();return;}
  if (fs.existsSync(file) && fs.statSync(file).isDirectory()) file=path.join(file,'index.html');
  if (!fs.existsSync(file)) {res.writeHead(404).end();return;}
  res.writeHead(200,{'Content-Type':mime[path.extname(file)]||'application/octet-stream'});
  fs.createReadStream(file).pipe(res);
});
(async()=>{
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
  const base='http://127.0.0.1:'+server.address().port;
  let browser;
  try {
    browser=await chromium.launch({channel:'chrome',headless:true,args:['--no-sandbox']});
    const context=await browser.newContext();
    const missing=[], external=[];
    await context.route('**/*',route=>{const url=route.request().url();if(url.startsWith(base+'/'))return route.continue();external.push(url);return route.abort();});
    context.on('response',response=>{if(response.url().startsWith(base+'/') && response.status()>=400) missing.push(response.url())});
    const page=await context.newPage();
    await page.goto(base+'/');
    await page.locator('a[href="'+base+'/seating/"]').waitFor();
    await page.locator('a[href="'+base+'/hanja/"]').waitFor();
    await page.goto(base+'/seating/');
    await page.waitForFunction(()=>window.__TT_MANAGER_HOME && window.__TT_STAGE031_CLASS &&
      !document.documentElement.classList.contains('tt-manager-starting') &&
      !document.querySelector('.tt-start-blocked'), {timeout:30000});
    assert.equal(await page.evaluate(()=>localStorage.getItem('tt.classroom.active-roster') ? JSON.parse(localStorage.getItem('tt.classroom.active-roster')).students.length : 0),0);
    // Actual new-class UI creates a single disposable student.
    await page.evaluate(()=>{if(!document.getElementById('initialRosterDialog').open)document.getElementById('openRosterOnboarding').click()});
    await page.locator('#studentInput').fill('가상학생');
    await page.locator('#applyStudents').click();
    await page.waitForFunction(()=>JSON.parse(localStorage.getItem('tt.classroom.active-roster')||'{"students":[]}').students.some(s=>s.name==='가상학생'));
    const studentId=await page.evaluate(()=>JSON.parse(localStorage.getItem('tt.classroom.active-roster')).students[0].id);
    const hanja=await context.newPage();
    await hanja.goto(base+'/hanja/');
    await hanja.locator('[data-student-id="'+studentId+'"]').waitFor({state:'attached'});
    assert.equal(await hanja.locator('[data-student-id="'+studentId+'"]').count(),1);
    assert.match(await hanja.locator('#rosterSummary').textContent(),/전체 1명/);
    await hanja.close();
    // Candidate class-life deliberately has no submission or QR.
    await page.evaluate(()=>document.getElementById('tt-life-tab').click());
    await page.locator('#life-phone-status').waitFor({state:'visible'});
    assert.equal(await page.evaluate(()=>window.__TT_MANAGER_HOME.page()),'life');
    assert.equal(await page.locator('#life-phone-send').isDisabled(),true);
    assert.equal(await page.locator('#life-qr').count(),0);
    await page.locator('#life-phone-preview').click();
    await page.locator('#life-phone-questions li').nth(7).waitFor();
    assert.equal(await page.locator('#life-phone-questions li').count(),8);
    await page.locator('#life-phone-month').selectOption('9');
    await page.locator('#life-phone-preview').click();
    await page.locator('#life-phone-questions li').nth(7).waitFor();
    assert.equal(await page.locator('#life-phone-questions li').count(),8);
    assert.deepEqual(external.filter(u=>/teacher-tools-class-life|tt-cloud-test-111-20261108|firebasejs|identitytoolkit/.test(u)),[]);
    assert.equal(await page.evaluate(()=>JSON.parse(localStorage.getItem('tt.classroom.active-roster')).students[0].id),studentId);
    // Check grade iframe / real module loading without Google login.
    await page.evaluate(()=>document.getElementById('tt-grade-tab').click());
    await page.waitForFunction(()=>[...document.querySelectorAll('iframe')].some(f=>f.src.includes('/classroom/grades/index.html')));
    const iframe=page.frameLocator('iframe[src*="classroom/grades/index.html"]');
    await iframe.locator('#app').waitFor({state:'attached'});
    await page.waitForTimeout(800);
    assert.equal(await page.evaluate(()=>document.body.classList.contains('tt-life-active')),false);
    assert.deepEqual(missing,[], 'No missing same-site requests during smoke');
    console.log('Browser smoke PASS: hub, fresh classroom, real store roster, Hanja card, read-only survey preview, grade iframe; blocked all external requests.');
    await context.close();
  } finally {
    if(browser)await browser.close();
    server.close();
  }
})().catch(error=>{console.error(error);process.exitCode=1;server.close()});
