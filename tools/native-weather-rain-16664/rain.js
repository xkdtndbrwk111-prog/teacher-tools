 // Keep the shipping rain sprite, lane count, palette, and scrolling motion.
 function wxRepairRainArt(o,name){
  if(!['drizzle','light_rain','heavy_rain'].includes(name))return;
  const top=o.top.getContext('2d'),fall=o.fall.getContext('2d');
  const edge=top.getImageData(0,0,32,32),drops=fall.getImageData(0,0,32,32);
  const blue=(p,i)=>p[i]===74&&p[i+1]===168&&p[i+2]===255&&p[i+3]===255;
  const idx=(x,y)=>(y*32+x)*4;
  if(name!=='heavy_rain'){
   // Only the three fixed blue pixels on the original cloud edge.
   for(const x of [9,15,21]){
    const i=idx(x,23);if(blue(edge.data,i))edge.data.set([41,33,56,255],i);
   }
   // Original moving shape, including its slight left slope, moves down
   // one pixel to make room for the missing single-pixel top outline cap.
   const src=new Uint8ClampedArray(drops.data);
   drops.data.fill(0);
   for(let y=24;y<31;y++)drops.data.set(src.subarray(idx(0,y),idx(0,y+1)),idx(0,y+1));
   for(const x of [9,15,21])if(blue(src,idx(x,24)))drops.data.set([38,51,85,255],idx(x,24));
  }else{
   // The heavy sprite already occupies the full vertical band. Close the
   // clipped top outline in place; retain every lower rain pixel.
   for(let x=0;x<32;x++){
    const i=idx(x,20);if(blue(drops.data,i))drops.data.set([38,51,85,255],i);
   }
   for(let x=0;x<31;x++){
    const i=idx(x,21),right=idx(x+1,21);
    if(blue(drops.data,i)&&drops.data[right+3]===0)drops.data.set([38,51,85,255],right);
   }
  }
  top.putImageData(edge,0,0);fall.putImageData(drops,0,0);
  o.speed=(o.speed||1)*1.2;
 }
