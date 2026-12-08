 // Three equally enabled rain lanes. Density, pixel length and fall speed vary, not lane count.
 // Actual current precipitation is normalized to mm/h when the provider supplies its interval.
 function wxRainRate(current,source){
  const p=current?.precipitation;
  if(p==null||p===''||!Number.isFinite(Number(p))||Number(p)<=0)return null;
  const interval=Number(current.interval);
  if(Number.isFinite(interval)&&interval>=60&&interval<=86400)return Number(p)*3600/interval;
  if(source==='MET Norway')return Number(p);
  return null;
 }
 function wxRainProfile(name,rate){
  const fallback=name==='drizzle'?0:name==='heavy_rain'?2:1;
  const tier=typeof rate==='number'&&Number.isFinite(rate)&&rate>0?(rate<1?0:rate<4?1:2):fallback;
  return [
   {tier:0,count:1,length:1,speed:0.5,cycle:11},
   {tier:1,count:2,length:2,speed:1,cycle:12},
   {tier:2,count:3,length:4,speed:1.8,cycle:15}
  ][tier];
 }
 function wxRainParticles(g,top,f,profile){
  const bottom=32,height=bottom-top,period=Math.max(height,profile.cycle);
  const lanes=[9,15,21];
  g.save();g.beginPath();g.rect(0,top,32,height);g.clip();
  // Offset each lane and its particles independently; the right lane is never disabled.
  for(let lane=0;lane<lanes.length;lane++){
   for(let n=0;n<profile.count;n++){
    const y=top+((Math.floor(f*profile.speed)+[1,5,9][lane]+Math.floor(n*period/profile.count))%period+period)%period;
    const x=lanes[lane];
    // Pixel-art streak, no subpixel smoothing or new sprite. Draw the visible wrap tail.
    for(const yy of [y,y-period]){
     if(yy+profile.length<=top||yy>=bottom)continue;
     g.fillStyle='#4aa8ff';g.fillRect(x,yy,1,profile.length);
     if(profile.tier>0){g.fillStyle='#263355';g.fillRect(x+1,yy,1,profile.length)}
     if(profile.tier===2){g.fillStyle='#81c5ff';g.fillRect(x,yy,1,1)}
    }
   }
  }
  g.restore();
 }

 // Original light-rain sprite has exactly three bright blue embedded pixels
 // on its cloud's lower outline (row 23). Replace them with the adjacent
 // original outline color, not transparency, to preserve the silhouette.
 function wxCleanCloudEdge(pixels){
  let repaired=0;
  for(const x of [9,15,21]){
   const i=(23*32+x)*4;
   if(pixels[i]===74&&pixels[i+1]===168&&pixels[i+2]===255&&pixels[i+3]===255){
    pixels.set([41,33,56,255],i);repaired++;
   }
  }
  return repaired;
 }
