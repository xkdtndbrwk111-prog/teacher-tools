package nativeboard

import("errors";"io";"os";"time")

// Disconnect handling (PO 2026-12-18): initial field-trial values are a
// 10 s / at most 5 observation window for transient device states and two
// consecutive verified-loss observations before a loss is acted on. Commands
// are blocked from the FIRST unverified observation. The values may be tuned
// after school measurement through an optional protected-profile file; an
// invalid file fails closed. Security failures are never subject to tuning:
// trust/identity failures remain an immediate terminal hold.
type transportTuning struct{
 Version int `json:"version"`
 LossConfirm int `json:"lossConfirm"`
 TransientWindowMS int `json:"transientWindowMs"`
 TransientMaxObservations int `json:"transientMaxObservations"`
}
var defaultTransportTuning=transportTuning{1,2,10000,5}
var errTransportTuning=errors.New("transport tuning invalid")
func(t transportTuning)valid()bool{
 return t.Version==1&&t.LossConfirm>=1&&t.LossConfirm<=5&&t.TransientWindowMS>=2000&&t.TransientWindowMS<=60000&&t.TransientMaxObservations>=1&&t.TransientMaxObservations<=10
}
func parseTransportTuning(raw []byte)(transportTuning,error){
 var t transportTuning
 if len(raw)>1024||!strictObject(raw,[]string{"version","lossConfirm","transientWindowMs","transientMaxObservations"},&t)||!t.valid(){return transportTuning{},errTransportTuning}
 return t,nil
}
// Plain JSON beside the protected profile files; contains no secret. Missing
// means defaults. Any read or parse failure refuses to start.
func loadTransportTuning(path string)(transportTuning,error){
 f,e:=os.Open(path);if errors.Is(e,os.ErrNotExist){return defaultTransportTuning,nil};if e!=nil{return transportTuning{},errTransportTuning};defer f.Close()
 raw,e:=io.ReadAll(io.LimitReader(f,1025));if e!=nil{return transportTuning{},errTransportTuning}
 return parseTransportTuning(raw)
}
type healthDecision uint8
const(
 decHold healthDecision=iota // terminal for this broker instance
 decAvailable
 decSuspend // block commands now; no epoch, cloud or fence change
 decLost    // confirmed ordinary loss
)
type healthFilter struct{
 t transportTuning
 now func()time.Time
 lostStreak int
 transientCount int
 transientSince time.Time
}
func newHealthFilter(t transportTuning)*healthFilter{
 if !t.valid(){t=defaultTransportTuning}
 return &healthFilter{t:t,now:time.Now}
}
func(f *healthFilter)reset(){f.lostStreak=0;f.transientCount=0;f.transientSince=time.Time{}}
func(f *healthFilter)classify(o usbHealth)healthDecision{
 switch o.kind{
 case usbAvailable:f.reset();return decAvailable
 case usbUnavailable:
  f.transientCount=0;f.transientSince=time.Time{}
  f.lostStreak++;if f.lostStreak>=f.t.LossConfirm{return decLost};return decSuspend
 case usbTransient:
  now:=f.now()
  if f.transientCount==0{f.transientSince=now}
  f.transientCount++
  if f.transientCount<f.t.TransientMaxObservations&&now.Sub(f.transientSince)<time.Duration(f.t.TransientWindowMS)*time.Millisecond{return decSuspend}
  // Window exhausted without a verified return: apply the fallback.
  if o.fallback==usbUnavailable{f.lostStreak=f.t.LossConfirm;return decLost}
  return decHold
 default:return decHold
 }
}
