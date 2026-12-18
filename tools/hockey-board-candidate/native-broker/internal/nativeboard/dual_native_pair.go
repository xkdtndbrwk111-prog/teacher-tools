package nativeboard

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "strings"
 "time"
 "unicode/utf8"
)

// P4 native dual pairing (R2). One launcher-owned step replaces the loose
// hoja-board-dual-provision.exe + provision_pair_local.py path:
//   1. the one-time code is redeemed with P5 over the approved ADB link
//      (same request/claim as the USB-only candidate; the teacher compares
//      the board ID on the phone and approves there),
//   2. the live P5 boot is read over the same approved USB identity,
//   3. both peers' relay material is generated (fresh 256-bit key) and the
//      board profile is committed with DPAPI; the phone handoff file is
//      written once with an owner-only ACL for the in-app import.
// No caller-supplied token, boot or key; no ADB process ID (the owner is
// found from the approved port and verified by path, inventory digest and
// listener ownership). The output carries fixed stage markers and the board
// ID only: never the token, code, pin, JWT or key.
type dualNativePairInput struct{
 Endpoint string
 Pin string
 BoardID string
 ClassID string
 ClassLabel string
 Code string
 ADB pairADB
 Relay pairRelay
}
var errDualNativePair=errors.New("native dual pairing unavailable")
// The claim window is spent before the relay material is used: require that
// the Auth sessions outlive it, so a successful claim is never wasted.
const dualNativeRelayMargin=usbOnlyClaimWindow+30*time.Second
const dualNativePlaceholderToken="0000000000000000000000000000000000000000000000000000000000000000"

func parseDualNativePair(in io.Reader,now time.Time)(dualNativePairInput,error){
 var q dualNativePairInput
 raw,e:=io.ReadAll(io.LimitReader(in,32769));if e!=nil||len(raw)>32768{return q,errDualNativePair};defer clear(raw)
 var v struct{
  Endpoint string `json:"endpoint"`;Pin string `json:"pin"`;BoardID string `json:"boardId"`
  ClassID string `json:"classId"`;ClassLabel string `json:"classLabel"`;Code string `json:"code"`
  ADB json.RawMessage `json:"adb"`;Relay json.RawMessage `json:"relay"`
 }
 var a struct{
  Port int `json:"adbPort"`;Path string `json:"adbPath"`;Pin string `json:"adbPin"`;Serial string `json:"serial"`
 }
 if !strictObject(raw,[]string{"endpoint","pin","boardId","classId","classLabel","code","adb","relay"},&v)||!strictObject(v.ADB,[]string{"adbPort","adbPath","adbPin","serial"},&a)||!strictObject(v.Relay,[]string{"endpoint","publishable","session","boardJwt","p5Jwt"},&q.Relay){return dualNativePairInput{},errDualNativePair}
 q.Endpoint,q.Pin,q.BoardID,q.ClassID,q.ClassLabel,q.Code=v.Endpoint,v.Pin,v.BoardID,v.ClassID,v.ClassLabel,v.Code
 q.ADB=pairADB{0,a.Port,a.Path,a.Pin,a.Serial}
 // An empty serial is resolved by the Windows entry point from the single
 // authorized USB device of the approved ADB server, never guessed here.
 if !q.shapeValid(now.Add(dualNativeRelayMargin),false){return dualNativePairInput{},errDualNativePair}
 return q,nil
}
func(q dualNativePairInput)credential(token,label string)Credential{
 return Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID,Token:token,ClassID:q.ClassID,ClassLabel:label}
}
// Shape check before the code is redeemed; the placeholder token is never
// sent or stored. pairProvision.valid re-checks Auth claims and expiry.
func(q dualNativePairInput)valid(now time.Time)bool{return q.shapeValid(now,true)}
func(q dualNativePairInput)shapeValid(now time.Time,requireSerial bool)bool{
 if !requireSerial&&q.ADB.Serial==""{q.ADB.Serial="SERIAL-RESOLVED-LATER"}
 _,port,_:=strings.Cut(q.Endpoint,":")
 if port!="28864"||!validClassID(q.ClassID)||!validNativeClassLabel(q.ClassLabel)||len(q.Code)!=8||strings.Trim(q.Code,"0123456789")!=""||!validADBLocation(q.ADB){return false}
 return pairProvision{q.credential(dualNativePlaceholderToken,q.ClassLabel),q.ADB,q.Relay}.valid(now)
}

type dualNativeCommit func(Credential,dualProfile,p5PairCredentials)error

// Platform-neutral core (Windows supplies the approved ADB link, observer
// and DPAPI commit). The observer's client is owned by the caller.
func pairDualNative(ctx context.Context,q dualNativePairInput,link boardLink,observe func(context.Context,Credential)usbHealth,commit dualNativeCommit,out io.Writer,onRequested func(string),now func()time.Time)(Credential,error){
 if !q.valid(now().Add(dualNativeRelayMargin)){return Credential{},errDualNativePair}
 c:=Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID}
 client,e:=newBoardLinkClient(c,link);if e!=nil{return Credential{},errDualNativePair}
 req,e:=client.RequestPair(ctx,q.Code);if e!=nil{client.Close();return Credential{},errDualNativePair}
 fmt.Fprintln(out,"DUAL_NATIVE_PAIR_REQUESTED boardId="+c.BoardID+" compare on phone, then approve")
 if onRequested!=nil{onRequested(req.RequestID)}
 window,cancel:=context.WithTimeout(ctx,usbOnlyClaimWindow)
 var claimed Credential
 for{
  // Before approval P5 refuses the claim without consuming the window.
  claimed,e=client.ClaimPair(window,req)
  if e==nil{break}
  // A reply that P5 issued but the board rejects is final, never retried.
  if strings.Contains(e.Error(),"claimed board identity"){cancel();client.Close();return Credential{},errDualNativePair}
  select{case <-window.Done():cancel();client.Close();return Credential{},errDualNativePair;case <-time.After(usbOnlyClaimPoll):}
 }
 cancel();client.Close()
 if claimed.BoardID!=q.BoardID||claimed.ClassID!=q.ClassID||claimed.Token==""{return Credential{},errDualNativePair}
 if claimed.ClassLabel==""{claimed.ClassLabel=q.ClassLabel}
 // Live boot over the approved USB identity with the claimed credential.
 health:=observe(ctx,claimed)
 if health.kind!=usbAvailable||health.client==nil{return Credential{},errDualNativePair}
 d,p,e:=pairProvision{claimed,q.ADB,q.Relay}.makePair(health.state,now())
 if e!=nil{return Credential{},errDualNativePair}
 if commit(claimed,d,p)!=nil{return Credential{},errDualNativePair}
 fmt.Fprintln(out,"DUAL_NATIVE_PAIR_COMMITTED classId="+claimed.ClassID)
 return claimed,nil
}
// Teacher-visible class label: printable UTF-8, 1..160 bytes, no controls.
func validNativeClassLabel(s string)bool{
 if strings.TrimSpace(s)==""||len(s)>160||!utf8.ValidString(s){return false}
 for _,r:=range s{if r<0x20||r==0x7f||r==utf8.RuneError{return false}}
 return true
}
