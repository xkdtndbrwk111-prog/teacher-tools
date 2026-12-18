package nativeboard

// P4 native dual pairing (R2): launcher-owned pairing replaces the loose
// provisioning executable and the Python helper. Findings are HOJA_RESULT
// lines (p2Result) for the candidate workflow annotations.

import (
 "bytes"
 "context"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)

func nativePairFixture(t *testing.T,now time.Time)map[string]any{
 t.Helper()
 q:=trialPairFixture(t,now)
 return map[string]any{
  "endpoint":"192.168.1.2:28864","pin":strings.Repeat("a",64),"boardId":strings.Repeat("b",48),"classId":"class-a","classLabel":"Synthetic","code":"01234567",
  "adb":map[string]any{"adbPort":5037,"adbPath":q.ADB.Path,"adbPin":strings.Repeat("d",64),"serial":"TEST"},
  "relay":map[string]any{"endpoint":q.Relay.Endpoint,"publishable":q.Relay.Publishable,"session":q.Relay.Session,"boardJwt":q.Relay.BoardJWT,"p5Jwt":q.Relay.P5JWT},
 }
}

func TestP4NativePairInputStrict(t *testing.T){
 now:=time.Now()
 enc:=func(v map[string]any)*bytes.Reader{b,_:=json.Marshal(v);return bytes.NewReader(b)}
 q,e:=parseDualNativePair(enc(nativePairFixture(t,now)),now)
 if e!=nil||q.ADB.PID!=0||q.ADB.Serial!="TEST"||q.Code!="01234567"||q.ClassLabel!="Synthetic"{p2Result(t,"P4-NATIVE-PAIR-INPUT","FAIL","valid input denied");t.Fatal(e)}
 bad:=map[string]func(map[string]any){
  "token":func(v map[string]any){v["token"]=strings.Repeat("c",64)},
  "boot":func(v map[string]any){v["boot"]=strings.Repeat("f",48)},
  "adbPid":func(v map[string]any){v["adb"].(map[string]any)["adbPid"]=4242},
  "short-code":func(v map[string]any){v["code"]="1234567"},
  "alpha-code":func(v map[string]any){v["code"]="1234567a"},
  "port":func(v map[string]any){v["endpoint"]="192.168.1.2:28866"},
  "public":func(v map[string]any){v["endpoint"]="8.8.8.8:28864"},
  "pin-case":func(v map[string]any){v["pin"]=strings.Repeat("A",64)},
  "class":func(v map[string]any){v["classId"]="class a"},
  "label-empty":func(v map[string]any){v["classLabel"]=" "},
  "label-control":func(v map[string]any){v["classLabel"]="a\u0007b"},
  "adb-relative":func(v map[string]any){v["adb"].(map[string]any)["adbPath"]="adb.exe"},
  "adb-name":func(v map[string]any){v["adb"].(map[string]any)["adbPath"]=filepath.Join(os.TempDir(),"other.exe")},
  "serial":func(v map[string]any){v["adb"].(map[string]any)["serial"]="emulator-5554"},
  "serial-space":func(v map[string]any){v["adb"].(map[string]any)["serial"]="A B"},
  "relay-extra":func(v map[string]any){v["relay"].(map[string]any)["outsiderJwt"]="x.y.z"},
  "same-auth":func(v map[string]any){r:=v["relay"].(map[string]any);r["p5Jwt"]=r["boardJwt"]},
  "foreign-project":func(v map[string]any){v["relay"].(map[string]any)["endpoint"]="https://abcdefghijklmnopqrst.supabase.co"},
  "missing-relay":func(v map[string]any){delete(v,"relay")},
 }
 for name,f:=range bad{v:=nativePairFixture(t,now);f(v);if _,e:=parseDualNativePair(enc(v),now);e==nil{p2Result(t,"P4-NATIVE-PAIR-INPUT","FAIL","accepted "+name);t.Fatal("accepted",name)}}
 // Empty serial: accepted for parsing (resolved later on Windows), refused by the core.
 es:=nativePairFixture(t,now);es["adb"].(map[string]any)["serial"]=""
 if qe,e:=parseDualNativePair(enc(es),now);e!=nil||qe.ADB.Serial!=""||qe.valid(now){p2Result(t,"P4-NATIVE-PAIR-INPUT","FAIL","empty serial handling");t.Fatal("empty serial")}
 // Auth sessions must outlive the claim window, or a claim would be wasted.
 v:=nativePairFixture(t,now)
 if _,e:=parseDualNativePair(enc(v),now.Add(8*time.Minute));e==nil{p2Result(t,"P4-NATIVE-PAIR-INPUT","FAIL","near-expiry Auth accepted");t.Fatal("near expiry")}
 if _,e:=parseDualNativePair(strings.NewReader(strings.Repeat(" ",33000)),now);e==nil{t.Fatal("oversize accepted")}
 p2Result(t,"P4-NATIVE-PAIR-INPUT","PASS","strict_keys_no_token_boot_or_pid_relay_margin")
}

// The native core never sends anything before shape and Auth-lifetime checks.
func TestP4NativePairRefusesBeforeAnyRequest(t *testing.T){
 now:=time.Now()
 b,_:=json.Marshal(nativePairFixture(t,now));q,e:=parseDualNativePair(bytes.NewReader(b),now);if e!=nil{t.Fatal(e)}
 link:=&testBoardLink{server:"127.0.0.1:1"}
 late:=func()time.Time{return now.Add(9*time.Minute)}
 called:=0
 _,e=pairDualNative(context.Background(),q,link,func(context.Context,Credential)usbHealth{called++;return usbHealth{}},func(Credential,dualProfile,p5PairCredentials)error{called++;return nil},&bytes.Buffer{},nil,late)
 if e==nil||link.opens.Load()!=0||called!=0{p2Result(t,"P4-NATIVE-PAIR-PRECHECK","FAIL","request sent with expiring Auth");t.Fatal("precheck")}
 p2Result(t,"P4-NATIVE-PAIR-PRECHECK","PASS","no_board_stream_before_valid_input")
}

type nativePairCommit struct{mu sync.Mutex;n int;c Credential;d dualProfile;p p5PairCredentials}
func(m *nativePairCommit)commit(c Credential,d dualProfile,p p5PairCredentials)error{m.mu.Lock();defer m.mu.Unlock();m.n++;m.c=c;m.d=d;m.p=p;return nil}

// Actual pinned P5 process (same harness as the USB-only pairing test): the
// one-time code is redeemed over the fixed board link, the teacher approves
// on P5, the live boot is read with the claimed credential, and both peers'
// relay material shares one fresh key. No device, ADB daemon or Supabase.
func TestPinnedP5ProcessDualNativePair(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_BIN")
 if bin==""{t.Skip("opt-in P5 process integration")}
 if !filepath.IsAbs(bin){t.Fatal("absolute pinned P5 binary required")}
 p:=startUSBOnlyP5(t,bin);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),150*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 board:=strings.Repeat("b",48);class:="field-class";label:="Synthetic"
 open:=func()string{t.Helper();var v struct{Code string `json:"code"`};if e:=p.local(ctx,"/v1/board/pair/open",map[string]string{"classId":class,"classLabel":label},&v);e!=nil{t.Fatal("pair open",e)};return v.Code}
 approveLater:=func(expectOK bool)func(string){
  return func(req string){go func(){
   time.Sleep(2500*time.Millisecond)
   e:=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req,"boardId":board,"classId":class},nil)
   if (e==nil)!=expectOK{t.Error("approval outcome",e)}
  }()}
 }
 now:=time.Now()
 base:=nativePairFixture(t,now)
 input:=func(code string)dualNativePairInput{
  b,_:=json.Marshal(base);q,e:=parseDualNativePair(bytes.NewReader(b),now);if e!=nil{t.Fatal(e)}
  q.Endpoint,q.Pin,q.BoardID,q.ClassID,q.ClassLabel,q.Code=p.logical,p.pin,board,class,label,code
  return q
 }
 var clients []*Client
 defer func(){for _,c:=range clients{c.Close()}}()
 observe:=func(ctx context.Context,c Credential)usbHealth{
  cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
  clients=append(clients,cl)
  s,e:=cl.readTransportState(ctx);if e!=nil{return usbHealth{kind:usbUnverified}}
  return usbHealth{kind:usbAvailable,client:cl,state:s}
 }

 // 1. Wrong TLS pin: refused before any pairing request reaches P5.
 bad:=input(open());bad.Pin=strings.Repeat("f",64);mc:=&nativePairCommit{}
 if _,e:=pairDualNative(ctx,bad,link,observe,mc.commit,&bytes.Buffer{},nil,time.Now);e==nil||mc.n!=0{p2Result(t,"P4-NATIVE-PAIR-WRONG-PIN","FAIL","paired");t.Fatal("wrong pin")}
 p2Result(t,"P4-NATIVE-PAIR-WRONG-PIN","PASS","no_commit")

 // 2. Approved pairing: commit carries the claimed token, live boot and one fresh key.
 code:=open();var out bytes.Buffer
 cred,e:=pairDualNative(ctx,input(code),link,observe,mc.commit,&out,approveLater(true),time.Now)
 if e!=nil||mc.n!=1||cred!=mc.c||cred.BoardID!=board||cred.ClassID!=class||!hexN(cred.Token,64)||cred.ClassLabel==""{p2Result(t,"P4-NATIVE-PAIR-COMMIT","FAIL","pairing");t.Fatal("pairing",e,mc.n)}
 h:=observe(ctx,cred);if h.client==nil{t.Fatal("observe after pairing")}
 st,e:=h.client.readTransportState(ctx);if e!=nil{t.Fatal(e)}
 if mc.p.Boot!=st.Boot||!hexN(mc.p.Boot,48)||mc.p.Token!=cred.Token||mc.p.Board!=board||mc.d.Key!=mc.p.Key||!hexN(mc.d.Key,64)||mc.d.Board!=board||mc.d.JWT==mc.p.JWT||!mc.d.valid(cred,time.Now()){p2Result(t,"P4-NATIVE-PAIR-COMMIT","FAIL","peer contract");t.Fatal("peer contract")}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n")
 if len(lines)!=2||!strings.HasPrefix(lines[0],"DUAL_NATIVE_PAIR_REQUESTED boardId="+board)||lines[1]!="DUAL_NATIVE_PAIR_COMMITTED classId="+class{p2Result(t,"P4-NATIVE-PAIR-COMMIT","FAIL","stage output");t.Fatal(out.String())}
 for _,secret:=range []string{cred.Token,cred.Pin,code,mc.d.Key,mc.d.JWT,mc.p.JWT}{if strings.Contains(out.String(),secret){p2Result(t,"P4-NATIVE-PAIR-NO-SECRET-OUTPUT","FAIL","secret in output");t.Fatal("secret in output")}}
 p2Result(t,"P4-NATIVE-PAIR-COMMIT","PASS","claimed_token_live_boot_fresh_shared_key")
 p2Result(t,"P4-NATIVE-PAIR-NO-SECRET-OUTPUT","PASS","stage_markers_and_board_id_only")

 // 3. Class mismatch: the issued token is refused and never committed.
 wrong:=input(open());wrong.ClassID="other-class";mc3:=&nativePairCommit{}
 short,c3:=context.WithTimeout(ctx,20*time.Second)
 if _,e=pairDualNative(short,wrong,link,observe,mc3.commit,&bytes.Buffer{},approveLater(true),time.Now);e==nil||mc3.n!=0{c3();p2Result(t,"P4-NATIVE-PAIR-CLASS-MISMATCH","FAIL","committed");t.Fatal("class mismatch")}
 c3();p2Result(t,"P4-NATIVE-PAIR-CLASS-MISMATCH","PASS","no_commit")

 // 4. USB identity unavailable after the claim: no commit (re-pair required).
 mc5:=&nativePairCommit{}
 down:=func(context.Context,Credential)usbHealth{return usbHealth{kind:usbUnavailable}}
 if _,e=pairDualNative(ctx,input(open()),link,down,mc5.commit,&bytes.Buffer{},approveLater(true),time.Now);e==nil||mc5.n!=0{p2Result(t,"P4-NATIVE-PAIR-USB-LOST","FAIL","committed");t.Fatal("usb lost")}
 p2Result(t,"P4-NATIVE-PAIR-USB-LOST","PASS","no_commit_without_live_boot")

 // 5. No approval within the window (last: leaves a pending request): nothing committed.
 mc4:=&nativePairCommit{}
 short,c4:=context.WithTimeout(ctx,6*time.Second)
 if _,e=pairDualNative(short,input(open()),link,observe,mc4.commit,&bytes.Buffer{},nil,time.Now);e==nil||mc4.n!=0{c4();p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED","FAIL","committed");t.Fatal("unapproved")}
 c4();p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED","PASS","no_commit_without_phone_approval")
}
