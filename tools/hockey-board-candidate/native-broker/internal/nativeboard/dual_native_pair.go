package nativeboard

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/netip"
 "os"
 "path/filepath"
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
//   3. the board profile is committed with DPAPI: a fresh 256-bit key and a
//      fresh random cloud topic (session) for the wireless fallback; no
//      relay material is typed, placed or handed over as a file,
//   4. (2026-12-19) the cloud credentials are issued automatically right
//      after the commit and P5 receives its share over the same
//      authenticated USB link. Registration never depends on it: offline,
//      the broker finishes it in the background (relay_auto_issue.go).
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
 // USB request only: the shell attestation of the request ID to the phone
 // app (PO 2026-12-20). Set by the caller, never from input; required.
 attest func(ctx context.Context,requestID string)error
}
var errDualNativePair=errors.New("native dual pairing unavailable")

// Teacher UX (2026-12-18): every pairing failure used to surface as one
// PROFILE_OPEN. The existing typed failures are now kept as fixed stage
// names (no detail, no path, no secret) so the launcher can show an
// action-focused message. The checks themselves are unchanged.
const(
 PairStageInput="PAIR_INPUT"                 // malformed launcher input
 PairStageAlready="PAIR_ALREADY_PAIRED"      // profile is not fresh; nothing is overwritten
 PairStageADBStopped="PAIR_ADB_STOPPED"      // no approved ADB server listening
 PairStageADBNotApproved="PAIR_ADB_NOT_APPROVED" // digest outside the approved inventory
 PairStageADBForeign="PAIR_ADB_FOREIGN"      // ADB port owned by an unapproved process
 PairStageUSBDevice="PAIR_USB_DEVICE"        // not exactly one authorized USB phone
 PairStageP5="PAIR_P5_UNREACHABLE"           // classroom server not answering over USB
 PairStageCode="PAIR_CODE_REJECTED"          // P5 refused the one-time code (wrong/expired/used)
 PairStageApproval="PAIR_APPROVAL_TIMEOUT"   // no approval on the phone within the window
 PairStageClass="PAIR_CLASS_MISMATCH"        // claimed class differs from this board's class
 PairStageUSBLost="PAIR_USB_LOST"            // live USB check after the claim failed
 PairStageSave="PAIR_SAVE"                   // protected profile commit failed
 PairStageFailed="PAIR_FAILED"               // anything else
 // USB auto-pairing (PO 2026-12-20): no code is typed; the phone approves
 // the request that arrived over the approved USB link.
 PairStageRejected="PAIR_REJECTED"           // the teacher refused the request on the phone
 PairStageExpired="PAIR_EXPIRED"             // P5 dropped the request (time limit, phone app restarted)
 PairStagePhoneBusy="PAIR_PHONE_BUSY"        // another registration is open on the phone
 PairStagePhoneCheck="PAIR_PHONE_CHECK"      // the phone app did not take the request (two attempts)
 PairStagePhoneUpdate="PAIR_PHONE_UPDATE"    // the phone app does not offer USB registration yet
)
type pairStageError struct{stage string}
func(e pairStageError)Error()string{return "native dual pairing unavailable: "+e.stage}
func pairStage(stage string)error{return pairStageError{stage}}
// PairStage returns the fixed stage name of a pairing failure.
func PairStage(e error)string{
 var s pairStageError
 if errors.As(e,&s){return s.stage}
 return PairStageFailed
}
// Typed ADB/USB/P5 errors to their stage; never a raw upstream message.
func pairStageOf(e error,fallback string)error{
 var s pairStageError
 switch{
 case e==nil:return nil
 case errors.As(e,&s):return e
 case errors.Is(e,errADBNotApproved):return pairStage(PairStageADBNotApproved)
 case errors.Is(e,errADBForeignOwner):return pairStage(PairStageADBForeign)
 case errors.Is(e,errApprovedADBStopped):return pairStage(PairStageADBStopped)
 case errors.Is(e,errP5Reachability):return pairStage(PairStageP5)
 }
 return pairStage(fallback)
}
// The pairing request answers 403 for a wrong, expired, used or locked-out code.
func pairRequestStage(e error)error{
 var h HTTPError
 if errors.As(e,&h)&&(h.Status==403||h.Status==400){return pairStage(PairStageCode)}
 return pairStage(PairStageP5)
}
// Endpoint and pin are not typed by the teacher: when both are empty they are
// read from P5's own certificate over the approved USB board link (the same
// fixed same-device stream every later request uses), after the approved ADB
// owner, the single authorized USB device and the input shape were verified.
// The one-time code and the on-phone approval still gate the pairing.
const dualNativeProbeEndpoint="10.0.0.1:28864"
var dualNativeProbePin=strings.Repeat("0",64)

func parseDualNativePair(in io.Reader,now time.Time)(dualNativePairInput,error){
 var q dualNativePairInput
 raw,e:=io.ReadAll(io.LimitReader(in,32769));if e!=nil||len(raw)>32768{return q,pairStage(PairStageInput)};defer clear(raw)
 var v struct{
  Endpoint string `json:"endpoint"`;Pin string `json:"pin"`;BoardID string `json:"boardId"`
  ClassID string `json:"classId"`;ClassLabel string `json:"classLabel"`;Code string `json:"code"`
  ADB json.RawMessage `json:"adb"`
 }
 var a struct{
  Port int `json:"adbPort"`;Path string `json:"adbPath"`;Pin string `json:"adbPin"`;Serial string `json:"serial"`
 }
 if !strictObject(raw,[]string{"endpoint","pin","boardId","classId","classLabel","code","adb"},&v)||!strictObject(v.ADB,[]string{"adbPort","adbPath","adbPin","serial"},&a){return dualNativePairInput{},pairStage(PairStageInput)}
 q.Endpoint,q.Pin,q.BoardID,q.ClassID,q.ClassLabel,q.Code=v.Endpoint,v.Pin,v.BoardID,v.ClassID,v.ClassLabel,v.Code
 q.ADB=pairADB{0,a.Port,a.Path,a.Pin,a.Serial}
 // An empty serial is resolved by the Windows entry point from the single
 // authorized USB device of the approved ADB server, never guessed here.
 if !q.fieldsValid(false){return dualNativePairInput{},pairStage(PairStageInput)}
 return q,nil
}
// Automatic identity: both empty (read over USB) or both supplied.
func(q dualNativePairInput)autoIdentity()bool{return q.Endpoint==""&&q.Pin==""}
// Automatic ADB: path and digest both empty; the Windows entry point adopts
// the running ADB server only if its file digest is in the approved inventory.
func(q dualNativePairInput)autoADB()bool{return q.ADB.Path==""&&q.ADB.Pin==""}
func(q dualNativePairInput)probe()dualNativePairInput{
 if q.autoIdentity(){q.Endpoint,q.Pin=dualNativeProbeEndpoint,dualNativeProbePin}
 if q.autoADB(){q.ADB.Path,q.ADB.Pin=filepath.Join(os.TempDir(),"adb.exe"),dualNativeProbePin}
 return q
}
// USB auto-pairing: an empty code means "ask the phone over USB" (no code).
func(q dualNativePairInput)usbRequest()bool{return q.Code==""}
// Every launcher-supplied field (there is no relay input any more).
func(q dualNativePairInput)fieldsValid(requireSerial bool)bool{
 q=q.probe()
 if !requireSerial&&q.ADB.Serial==""{q.ADB.Serial="SERIAL-RESOLVED-LATER"}
 _,port,_:=strings.Cut(q.Endpoint,":")
 return port=="28864"&&validClassID(q.ClassID)&&validNativeClassLabel(q.ClassLabel)&&(q.usbRequest()||len(q.Code)==8&&strings.Trim(q.Code,"0123456789")=="")&&validADBLocation(q.ADB)&&validCredential(Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID},false)
}
func(q dualNativePairInput)credential(token,label string)Credential{
 return Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID,Token:token,ClassID:q.ClassID,ClassLabel:label}
}
// Shape check before the code is redeemed (serial resolved).
func(q dualNativePairInput)valid(time.Time)bool{return q.fieldsValid(true)}

type dualNativeCommit func(Credential,dualProfile,p5PairCredentials)error
// Runs after a successful commit, on the authenticated USB client of the
// pairing; the result is one non-secret line. Never undoes the registration.
type dualNativeCloud func(context.Context,Credential,dualProfile,*Client)

// Platform-neutral core (Windows supplies the approved ADB link, observer
// and DPAPI commit). The observer's client is owned by the caller.
func pairDualNative(ctx context.Context,q dualNativePairInput,link boardLink,observe func(context.Context,Credential)usbHealth,commit dualNativeCommit,out io.Writer,onRequested func(string),now func()time.Time)(Credential,error){
 return pairDualNativeWith(ctx,q,link,observe,commit,nil,out,onRequested,now)
}
func pairDualNativeWith(ctx context.Context,q dualNativePairInput,link boardLink,observe func(context.Context,Credential)usbHealth,commit dualNativeCommit,cloud dualNativeCloud,out io.Writer,onRequested func(string),now func()time.Time)(Credential,error){
 if q.autoADB(){return Credential{},pairStage(PairStageInput)}
 if !q.valid(now()){return Credential{},pairStage(PairStageInput)}
 if q.autoIdentity(){
  endpoint,pin,e:=discoverUSBIdentity(ctx,link);if e!=nil{return Credential{},e}
  q.Endpoint,q.Pin=endpoint,pin
  if !q.valid(now()){return Credential{},pairStage(PairStageP5)}
 }
 c:=Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID}
 client,e:=newBoardLinkClient(c,link);if e!=nil{return Credential{},pairStage(PairStageInput)}
 var claimed Credential
 if q.usbRequest(){
  printed:=false
  requested:=func(id string){
   if !printed{fmt.Fprintln(out,"DUAL_NATIVE_PAIR_REQUESTED boardId="+c.BoardID+" compare on phone, then approve");printed=true}
   if onRequested!=nil{onRequested(id)}
  }
  claimed,e=usbPairWithAttestation(ctx,client,q.attest,requested)
  client.Close()
  if e!=nil{return Credential{},e}
 }else{
 req,e:=client.RequestPair(ctx,q.Code);if e!=nil{client.Close();return Credential{},pairRequestStage(e)}
 fmt.Fprintln(out,"DUAL_NATIVE_PAIR_REQUESTED boardId="+c.BoardID+" compare on phone, then approve")
 if onRequested!=nil{onRequested(req.RequestID)}
 window,cancel:=context.WithTimeout(ctx,usbOnlyClaimWindow)
 for{
  // Before approval P5 refuses the claim without consuming the window.
  claimed,e=client.ClaimPair(window,req)
  if e==nil{break}
  // A reply that P5 issued but the board rejects is final, never retried.
  if strings.Contains(e.Error(),"claimed board identity"){cancel();client.Close();return Credential{},pairStage(PairStageFailed)}
  select{case <-window.Done():cancel();client.Close();return Credential{},pairStage(PairStageApproval);case <-time.After(usbOnlyClaimPoll):}
 }
 cancel();client.Close()}
 if claimed.BoardID!=q.BoardID||claimed.Token==""{return Credential{},pairStage(PairStageFailed)}
 if claimed.ClassID!=q.ClassID{return Credential{},pairStage(PairStageClass)}
 if claimed.ClassLabel==""{claimed.ClassLabel=q.ClassLabel}
 // Live boot over the approved USB identity with the claimed credential.
 health:=observe(ctx,claimed)
 if health.kind!=usbAvailable||health.client==nil{return Credential{},pairStage(PairStageUSBLost)}
 d,p,e:=makeAutoPair(claimed,q.ADB,health.state)
 if e!=nil{return Credential{},pairStage(PairStageUSBLost)}
 if commit(claimed,d,p)!=nil{return Credential{},pairStage(PairStageSave)}
 fmt.Fprintln(out,"DUAL_NATIVE_PAIR_COMMITTED classId="+claimed.ClassID)
 // Registered. Cloud setup is best effort and bounded by the caller.
 if cloud!=nil{cloud(ctx,claimed,d,health.client)}
 return claimed,nil
}
// Profile of a fresh registration, made only after live USB authentication.
// No caller-supplied boot, key or topic: a fresh 256-bit key and a fresh
// 192-bit cloud topic (session) shared by exactly these two peers; the
// cloud endpoint and its publishable key are the compiled-in public values;
// no token is stored here (relay.dat holds the issued grant).
func makeAutoPair(c Credential,a pairADB,s transportState)(dualProfile,p5PairCredentials,error){
 if !hexN(s.Boot,48)||s.Fence.Epoch!=0&&(s.Fence.Path!="usb"||s.Fence.Boot!=s.Boot){return dualProfile{},p5PairCredentials{},errDualProfile}
 var k [32]byte;var t [24]byte;defer clear(k[:])
 if _,e:=rand.Read(k[:]);e!=nil{return dualProfile{},p5PairCredentials{},errDualProfile}
 if _,e:=rand.Read(t[:]);e!=nil{return dualProfile{},p5PairCredentials{},errDualProfile}
 d:=dualProfile{Version:2,ADBPort:a.Port,ADBPath:a.Path,ADBPin:a.Pin,Serial:a.Serial,Endpoint:relayIssueEndpoint,Publishable:relayIssuePublishable,Session:hex.EncodeToString(t[:]),Board:c.BoardID,Key:hex.EncodeToString(k[:])}
 if !d.valid(c,time.Now())||!d.automaticRelay(){return dualProfile{},p5PairCredentials{},errDualProfile}
 return d,p5PairCredentials{Endpoint:d.Endpoint,Publishable:d.Publishable,Session:d.Session,Board:d.Board,Token:c.Token,Boot:s.Boot,Key:d.Key},nil
}
// Teacher-visible class label: printable UTF-8, 1..160 bytes, no controls.
func validNativeClassLabel(s string)bool{
 if strings.TrimSpace(s)==""||len(s)>160||!utf8.ValidString(s){return false}
 for _,r:=range s{if r<0x20||r==0x7f||r==utf8.RuneError{return false}}
 return true
}

// Reads P5's logical endpoint and certificate pin over the approved USB
// board link. The stream is the fixed same-device P5 board service behind
// the verified ADB forward; nothing is sent. The certificate must be valid
// now and name exactly one private IPv4 address (the logical Host that P5
// itself enforces). Every later request is pinned to this exact leaf.
func discoverUSBIdentity(ctx context.Context,link boardLink)(string,string,error){
 if link==nil{return "","",pairStage(PairStageP5)}
 openCtx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 conn,e:=link.OpenBoardStream(openCtx)
 if e!=nil||conn==nil{if conn!=nil{_ = conn.Close()};return "","",pairStage(PairStageP5)}
 defer conn.Close()
 if d,ok:=openCtx.Deadline();ok{_ = conn.SetDeadline(d)}
 // Identity is read, not trusted by a CA: the pin below is what binds it.
 tc:=tls.Client(conn,&tls.Config{MinVersion:tls.VersionTLS12,InsecureSkipVerify:true})
 if tc.HandshakeContext(openCtx)!=nil{return "","",pairStage(PairStageP5)}
 defer tc.Close()
 cs:=tc.ConnectionState()
 if len(cs.PeerCertificates)==0{return "","",pairStage(PairStageP5)}
 leaf:=cs.PeerCertificates[0];now:=time.Now()
 if now.Before(leaf.NotBefore)||!now.Before(leaf.NotAfter)||len(leaf.IPAddresses)!=1{return "","",pairStage(PairStageP5)}
 ip,ok:=netip.AddrFromSlice(leaf.IPAddresses[0]);ip=ip.Unmap()
 if !ok||!ip.Is4()||!ip.IsPrivate(){return "","",pairStage(PairStageP5)}
 endpoint:=net.JoinHostPort(ip.String(),"28864")
 if leaf.VerifyHostname(ip.String())!=nil{return "","",pairStage(PairStageP5)}
 sum:=sha256.Sum256(leaf.Raw)
 return endpoint,hex.EncodeToString(sum[:]),nil
}

// DescribeProfile lists the non-secret technical fields of a paired dual
// profile for the launcher's admin diagnostics window (read-only, no lock,
// nothing written). Never the board token, relay key, JWT or session.
// Each value is re-validated; anything unexpected is shown as "invalid".
func DescribeProfile(profile string)[]string{
 out:=[]string{}
 field:=func(k,v string,ok bool){if !ok{v="invalid"};out=append(out,k+"="+v)}
 c,e:=LoadCredential(filepath.Join(profile,"board.dat"))
 if e!=nil{out=append(out,"board=unavailable")}else{
  field("boardId",c.BoardID,hexN(c.BoardID,48))
  field("endpoint",c.Endpoint,validEndpoint(c.Endpoint,false))
  field("pin",c.Pin,hexN(c.Pin,64))
  field("classId",c.ClassID,validClassID(c.ClassID))
  c=Credential{}
 }
 raw,e:=loadProtected(filepath.Join(profile,"dual.dat"))
 if e!=nil{out=append(out,"dual=unavailable");return out}
 defer clear(raw)
 var d struct{
  Version int `json:"version"`;ADBPort int `json:"adbPort"`;ADBPath string `json:"adbPath"`;ADBPin string `json:"adbPin"`;Serial string `json:"serial"`
 }
 if json.Unmarshal(raw,&d)!=nil{out=append(out,"dual=invalid");return out}
 field("profileVersion",fmt.Sprint(d.Version),d.Version>0&&d.Version<100)
 field("adbPort",fmt.Sprint(d.ADBPort),d.ADBPort>=1024&&d.ADBPort<=65535)
 field("adbPath",d.ADBPath,filepath.IsAbs(d.ADBPath)&&strings.EqualFold(filepath.Base(d.ADBPath),"adb.exe")&&!strings.ContainsAny(d.ADBPath,"\r\n"))
 field("adbSha256",d.ADBPin,hexN(d.ADBPin,64))
 field("adbApproved",fmt.Sprint(adbHashApproved(d.ADBPin)),true)
 field("usbSerial",d.Serial,adbSafeSerial(d.Serial))
 return out
}

// One-time USB-debugging auto ON/OFF setup (PO approval 2026-12-18): after
// the phone approved and the profile was committed, the fixed grant for the
// HOJA test package is sent once on the same verified single USB device.
// A failure never undoes the registration; the teacher sees one line.
func grantAutoUSBSetting(ctx context.Context,run adbRun,serial string)bool{
 if run==nil||!adbSafeSerial(serial){return false}
 s,_,e:=adbUSBIdentity(ctx,run,serial);if e!=nil||s!=serial{return false}
 out,e:=run(ctx,"-s",serial,"grant-auto-usb-setting");if e!=nil{return false}
 // pm grant prints nothing on success; any text is an error report.
 return strings.TrimSpace(out)==""
}
