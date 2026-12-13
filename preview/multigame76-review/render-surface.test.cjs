'use strict';
const assert=require('node:assert/strict');
const {test}=require('node:test');
const A=require('./render-surface.js');
test('DPR, mobile and large-display allocation budgets',()=>{
  for(const [w,h,d] of [[680,1016,1],[680,1016,2],[340,508,2],[1920,1080,3],[3840,2160,2],[440,660,3]]){
    const p=A.plan(w,h,d);
    assert.ok(p.width*p.height<=3000000);
    assert.ok(Math.max(p.width,p.height)<=2560);
    assert.ok(p.density<=2);
  }
  assert.deepEqual(A.plan(680,1016,2),{width:1360,height:2032,density:2});
  assert.deepEqual(A.plan(340,508,2),{width:680,height:1016,density:2});
  assert.equal(A.plan(0,100,2),null);
});
test('logical coordinates, no redundant allocation, resize and cleanup',()=>{
  let n=0,cw=0,ch=0,transforms=[],listeners=new Map();
  const ctx={setTransform(...v){transforms.push(v)}};
  const canvas={clientWidth:340,clientHeight:508,get width(){return cw},set width(v){n++;cw=v},get height(){return ch},set height(v){n++;ch=v}};
  const win={devicePixelRatio:2,requestAnimationFrame(){return 1},cancelAnimationFrame(){},addEventListener(k,f){listeners.set(k,f)},removeEventListener(k){listeners.delete(k)}};
  const surface=A.attach(canvas,{logicalWidth:680,logicalHeight:1016,context:ctx,win});
  surface.begin();surface.resize();assert.equal(n,2);assert.deepEqual(transforms[0],[1,0,0,1,0,0]);
  canvas.clientWidth=680;canvas.clientHeight=1016;surface.resize();surface.begin();
  assert.equal(n,4);assert.deepEqual(transforms[1],[2,0,0,2,0,0]);
  win.devicePixelRatio=1;surface.resize();surface.begin();
  assert.equal(n,6);assert.deepEqual(transforms[2],[1,0,0,1,0,0]);
  surface.destroy();assert.equal(listeners.size,0);
});
