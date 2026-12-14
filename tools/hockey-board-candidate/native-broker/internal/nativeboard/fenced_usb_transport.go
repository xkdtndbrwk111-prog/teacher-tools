package nativeboard

import("context";"errors")

// Candidate only. The P5 logical TLS identity and native credential are
// unchanged. Epoch is immutable for a transport instance and never JS input.
type transportFence struct{
 Epoch uint64 `json:"epoch"`
 Path string `json:"path"`
 Boot string `json:"boot"`
 RequestID string `json:"requestId"`
}
type transportState struct{
 Boot string `json:"p5Boot"`
 Fence transportFence `json:"fence"`
}
func(c *Client)readTransportState(ctx context.Context)(transportState,error){
 var s transportState
 if _,e:=c.Me(ctx);e!=nil{return s,e}
 if e:=c.call(ctx,"transport/state",nil,true,&s);e!=nil{return s,e}
 if !hexN(s.Boot,48){return s,errors.New("invalid P5 boot")}
 f:=s.Fence
 if f.Epoch==0{if f!=(transportFence{}){return s,errors.New("invalid empty fence")}}else if (f.Path!="usb"&&f.Path!="supabase")||!hexN(f.Boot,48)||!hexN(f.RequestID,48){return s,errors.New("invalid fence")}
 return s,nil
}
type fencedUSBTransport struct{client *Client;fence transportFence}
func(c *Client)activateUSB(ctx context.Context,boot,requestID string,expected uint64)(*fencedUSBTransport,error){
 if !hexN(boot,48)||!hexN(requestID,48)||expected==^uint64(0){return nil,errors.New("invalid transition request")}
 var f transportFence
 q:=struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected uint64 `json:"expectedEpoch"`}{boot,requestID,expected}
 if e:=c.call(ctx,"transport/activate",q,true,&f);e!=nil{return nil,e}
 if f.Boot!=boot||f.RequestID!=requestID||f.Path!="usb"||f.Epoch!=expected+1{return nil,errors.New("invalid activation receipt")}
 return &fencedUSBTransport{client:c,fence:f},nil
}
func(t *fencedUSBTransport)context(ctx context.Context)(context.Context,error){
 if b,ok:=ctx.Value(bootContextKey{}).(string);ok&&b!=t.fence.Boot{return nil,errors.New("boot changed; separate recovery required")}
 return context.WithValue(context.WithValue(ctx,bootContextKey{},t.fence.Boot),transportEpochContextKey{},t.fence.Epoch),nil
}
func(t *fencedUSBTransport)Current(ctx context.Context)(Current,error){
 c,e:=t.context(ctx);if e!=nil{return Current{},e};v,e:=t.client.Current(c);if e==nil&&v.P5Boot!=t.fence.Boot{return Current{},errors.New("projection boot mismatch")};return v,e
}
func(t *fencedUSBTransport)ReceiptState(ctx context.Context,id string)(ReceiptState,error){
 c,e:=t.context(ctx);if e!=nil{return ReceiptState{},e};v,e:=t.client.ReceiptState(c,id);if e==nil&&v.P5Boot!=t.fence.Boot{return ReceiptState{},errors.New("receipt boot mismatch")};return v,e
}
func(t *fencedUSBTransport)AbandonMissing(ctx context.Context,boot,id string)error{
 if boot!=t.fence.Boot{return errors.New("boot mismatch")};c,e:=t.context(ctx);if e!=nil{return e};return t.client.AbandonMissing(c,boot,id)
}
func(t *fencedUSBTransport)Open(ctx context.Context,q Open)(Receipt,error){c,e:=t.context(ctx);if e!=nil{return Receipt{},e};return t.client.Open(c,q)}
func(t *fencedUSBTransport)Command(ctx context.Context,action string,q Command)(Receipt,error){c,e:=t.context(ctx);if e!=nil{return Receipt{},e};return t.client.Command(c,action,q)}
var _ transport=(*fencedUSBTransport)(nil)
