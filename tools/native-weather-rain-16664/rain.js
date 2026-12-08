 // Original light/heavy streak pixels, cropped to one complete streak and
 // repeated at centred positions. Keep the existing integer-pixel scrolling.
 function wxRepairRainArt(o,name){
  if(!['drizzle','light_rain','heavy_rain'].includes(name))return;
  const top=o.top.getContext('2d'),fall=o.fall.getContext('2d');
  const edge=top.getImageData(0,0,32,32),drops=fall.getImageData(0,0,32,32);
  const blue=(p,i)=>p[i]===74&&p[i+1]===168&&p[i+2]===255&&p[i+3]===255;
  const idx=(x,y)=>(y*32+x)*4;
  const heavy=name==='heavy_rain',band=heavy?20:24,sourceX=heavy?17:15;
  if(!heavy)for(const x of [9,15,21]){
   const i=idx(x,23);if(blue(edge.data,i))edge.data.set([41,33,56,255],i);
  }
  const src=new Uint8ClampedArray(drops.data),outline=[38,51,85,255];
  drops.data.fill(0);
  // The existing drizzle crop leaves its centre source streak intact.
  const centers=name==='drizzle'?[16]:name==='light_rain'?[13,19]:[10,16,22];
  for(const center of centers){
   const dx=center-sourceX;
   // Preserve the original visible highlight, slant, and bottom cap.
   for(let y=band;y<=(heavy?27:29);y++){
    const rowX=sourceX-(y>=(heavy?23:26)?1:0);
    for(let x=rowX-1;x<=rowX+1;x++){
     const i=idx(x,y);
     if(src[i+3]&&(blue(src,i)||(src[i]===38&&src[i+1]===51&&src[i+2]===85)))
      drops.data.set(src.subarray(i,i+4),idx(x+dx,y+1));
    }
    // Heavy rain's top two source rows intersect the cloud; close the missing sides.
    if(heavy&&y<22){for(const side of [-1,1])drops.data.set(outline,idx(center+side,y+1))}
   }
   drops.data.set(outline,idx(center,band));
  }
  if(heavy){
   // The old cloud repair filled two consecutive dark rows. Use the
   // original cloud's shadow palette for the penultimate row, and a
   // single continuous one-pixel outline at the bottom.
   const rim=[33,26,47,255],shade=[55,55,83,255],body=[90,95,129,255];
   for(let x=6;x<=27;x++)edge.data.set(x===6||x===27?rim:x===7||x===26?shade:body,idx(x,20));
   for(let x=6;x<=27;x++)edge.data.set(x===6||x===27?[0,0,0,0]:rim,idx(x,21));
   // Match the light-rain cloud's y=4..23 bounds, preserving every cloud pixel.
   edge.data.copyWithin(idx(0,2),0,idx(0,30));
   edge.data.fill(0,0,idx(0,2));
  }
  top.putImageData(edge,0,0);fall.putImageData(drops,0,0);
  o.speed=name==='drizzle'?.6:name==='light_rain'?1.2:2.4;
 }
