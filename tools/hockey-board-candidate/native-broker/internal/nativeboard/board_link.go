package nativeboard

import("context";"errors";"net";"sync";"time")

// A rehearsal-only native seam. No production caller, UI operation, device
// implementation, TCP listener, proxy, fallback, or credential change.
// A future approved accessory adapter opens one fresh stream to its fixed
// same-device P5 board service. It never accepts a destination from callers.
// TLS still terminates in P5 and authenticates the original endpoint and pin.
type boardLink interface{OpenBoardStream(context.Context)(net.Conn,error)}

func newBoardLinkClient(c Credential,link boardLink)(*Client,error){
 fail:=errors.New("invalid fixed board link")
 _,port,e:=net.SplitHostPort(c.Endpoint)
 if link==nil||e!=nil||port!="28864"||!validCredential(c,false){return nil,fail}
 var mu sync.Mutex
 return newClientTransport(c,false,func(ctx context.Context,network,address string)(net.Conn,error){
  if network!="tcp"||address!=c.Endpoint{return nil,fail}
  if e:=ctx.Err();e!=nil{return nil,e}
  // No normal-network dial or auto fallback. Only one adapter open at a time.
  mu.Lock();defer mu.Unlock()
  if e:=ctx.Err();e!=nil{return nil,e}
  openCtx,cancel:=context.WithTimeout(ctx,3*time.Second);defer cancel()
  conn,e:=link.OpenBoardStream(openCtx)
  if e!=nil||conn==nil||openCtx.Err()!=nil{if conn!=nil{_ = conn.Close()};if errors.Is(e,errP5Reachability)||openCtx.Err()==context.DeadlineExceeded{return nil,errP5Reachability};return nil,errors.New("board link unavailable")}
  return conn,nil
 })
}
