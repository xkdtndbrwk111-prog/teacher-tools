package modefence_test

import (
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"

 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/coordinator"
 mf "hoja.local/game-center-student-auth-candidate/modefence"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
 "hoja.local/game-center-student-auth-candidate/policy"
)

var schoolClass=auth.Scope{School:"school",Class:"class"}
func request(op,mode string,nums ...int)mf.Request{
 q:=mf.Request{OperationID:op,Mode:mode}
 for _,n:=range nums {q.Members=append(q.Members,mf.Member{Principal:auth.Principal{Scope:schoolClass,StudentID:fmt.Sprintf("student%d",n)},AttemptID:fmt.Sprintf("%s-seat%d",op,n)})}
 return q
}
func open(t *testing.T,path string,init bool)*mf.Fence{
 t.Helper();f,e:=mf.Open(path,init);if e!=nil{t.Fatal(e)};t.Cleanup(f.Close);return f
}
func reserve(t *testing.T,f *mf.Fence,q mf.Request,fresh bool){
 t.Helper();v,e:=f.Reserve(q);if e!=nil||v.Fresh!=fresh{t.Fatal(v,e)}
}
func evidence(q mf.Request,status string)mf.Evidence{
 e:=mf.Evidence{OperationID:q.OperationID,Mode:q.Mode}
 for _,m:=range q.Members{e.Receipts=append(e.Receipts,mf.Receipt{Principal:m.Principal,AttemptID:m.AttemptID,ReceiptID:"receipt-"+m.AttemptID,Status:status})}
 return e
}
func resolve(t *testing.T,f *mf.Fence,q mf.Request,status string){
 t.Helper();if e:=f.Resolve(q,func(q mf.Request)(mf.Evidence,error){return evidence(q,status),nil});e!=nil{t.Fatal(e)}
}
func blocked(t *testing.T,f *mf.Fence,q mf.Request){
 t.Helper();if _,e:=f.Reserve(q);!errors.Is(e,mf.ErrBusy){t.Fatal("overlapping operation allowed",e)}
}
func TestConcurrentThreeModesExactlyOneReservation(t *testing.T){
 f:=open(t,filepath.Join(t.TempDir(),"fence.json"),true)
 var fresh atomic.Int32;var wg sync.WaitGroup
 for i,mode:=range []string{"solo","friends","teacher"}{
  q:=request(fmt.Sprintf("op%d",i),mode,1);if mode!="solo"{q=request(fmt.Sprintf("op%d",i),mode,1,2)}
  wg.Add(1);go func(){defer wg.Done();a,e:=f.Reserve(q);if e==nil&&a.Fresh{fresh.Add(1)}else if !errors.Is(e,mf.ErrBusy){t.Errorf("%v %v",a,e)}}()
 }
 wg.Wait();if fresh.Load()!=1{t.Fatal("duplicate dispatch rights",fresh.Load())}
}
func TestAtomic21And22RosterNoPartialHold(t *testing.T){
 for _,count:=range []int{21,22}{
  t.Run(fmt.Sprint(count),func(t *testing.T){
   f:=open(t,filepath.Join(t.TempDir(),"fence.json"),true)
   solo:=request("solo","solo",count);reserve(t,f,solo,true)
   nums:=[]int{};for i:=1;i<=count;i++{nums=append(nums,i)}
   teacher:=request("teacher","teacher",nums...)
   blocked(t,f,teacher)
   // If a failed batch retained even the first member, this fails.
   probe:=request("probe","solo",1);reserve(t,f,probe,true);resolve(t,f,probe,"not-charged")
   resolve(t,f,solo,"settled")
   reserve(t,f,teacher,true)
   // All participants share exactly one teacher reservation; no fake student
   // or 22nd bot enters the ownership/coin ledger for a 21-human roster.
   for _,n:=range nums{blocked(t,f,request(fmt.Sprintf("competing-%d",n),"solo",n))}
   resolve(t,f,teacher,"free")
   reserve(t,f,request("after","friends",1,count),true)
  })
 }
}
func TestRestartAndExactRetryAreReadOnly(t *testing.T){
 path:=filepath.Join(t.TempDir(),"fence.json")
 f:=open(t,path,true);q:=request("room","friends",4,2);reserve(t,f,q,true)
 reverse:=request("room","friends",2,4);reserve(t,f,reverse,false)
 if _,e:=mf.Open(path,false);!errors.Is(e,mf.ErrStore){t.Fatal("second writer",e)}
 f.Close();g:=open(t,path,false);reserve(t,g,reverse,false)
 blocked(t,g,request("teacher","teacher",2,3))
 blocked(t,g,request("room","friends",2,3))
 resolve(t,g,q,"settled");g.Close()
 h:=open(t,path,false)
 if _,e:=h.Reserve(q);!errors.Is(e,mf.ErrClosed){t.Fatal(e)}
 // A different operation cannot reuse a terminal attempt ID.
 bad:=request("reuse","solo",4);bad.Members[0].AttemptID=q.Members[0].AttemptID;blocked(t,h,bad)
 reserve(t,h,request("new","solo",4),true)
}
func TestIncompleteAndWrongEvidenceRemainHeld(t *testing.T){
 f:=open(t,filepath.Join(t.TempDir(),"fence.json"),true);q:=request("group","friends",1,2);reserve(t,f,q,true)
 cases:=[]func(mf.Request)(mf.Evidence,error){
  func(q mf.Request)(mf.Evidence,error){return mf.Evidence{},errors.New("unknown")},
  func(q mf.Request)(mf.Evidence,error){v:=evidence(q,"settled");v.Receipts=v.Receipts[:1];return v,nil},
  func(q mf.Request)(mf.Evidence,error){v:=evidence(q,"settled");v.Receipts[0].AttemptID="other";return v,nil},
  func(q mf.Request)(mf.Evidence,error){v:=evidence(q,"settled");v.Receipts[0].Principal.StudentID="other";return v,nil},
  func(q mf.Request)(mf.Evidence,error){return evidence(q,"free"),nil},
  func(q mf.Request)(mf.Evidence,error){v:=evidence(q,"settled");v.Mode="teacher";return v,nil},
 }
 for _,verify:=range cases{
  if e:=f.Resolve(q,verify);!errors.Is(e,mf.ErrHold){t.Fatal("bad proof",e)}
  blocked(t,f,request("blocked","teacher",2,3))
 }
 resolve(t,f,q,"refunded");reserve(t,f,request("after","teacher",1,2),true)
}
func TestUnrelatedOperationsProgressDuringVerification(t *testing.T){
 f:=open(t,filepath.Join(t.TempDir(),"fence.json"),true);q:=request("solo","solo",1);reserve(t,f,q,true)
 entered,release,done:=make(chan struct{}),make(chan struct{}),make(chan error,1)
 go func(){done<-f.Resolve(q,func(q mf.Request)(mf.Evidence,error){close(entered);<-release;return evidence(q,"settled"),nil})}()
 <-entered
 var once sync.Once;unblock:=func(){once.Do(func(){close(release)})};defer unblock()
 other:=make(chan error,1)
 go func(){v,e:=f.Reserve(request("unrelated","solo",2));if e==nil&&!v.Fresh{e=errors.New("not fresh")};other<-e}()
 select{case e:=<-other:if e!=nil{t.Fatal(e)};case <-time.After(2*time.Second):t.Fatal("verification held global lock")}
 blocked(t,f,request("overlap","teacher",1,3))
 unblock();if e:=<-done;e!=nil{t.Fatal(e)}
}
func TestMissingOrMalformedStoreNeverReinitialized(t *testing.T){
 path:=filepath.Join(t.TempDir(),"fence.json")
 if _,e:=mf.Open(path,false);!errors.Is(e,mf.ErrStore){t.Fatal(e)}
 for _,invalid:=range []string{"{broken",`{"Version":1,"Records":[],"Records":[]}`}{
  if e:=os.WriteFile(path,[]byte(invalid),0600);e!=nil{t.Fatal(e)}
  if _,e:=mf.Open(path,true);!errors.Is(e,mf.ErrStore){t.Fatal(e)}
  raw,e:=os.ReadFile(path);if e!=nil||string(raw)!=invalid{t.Fatal("malformed store overwritten",e)}
 }
}
func TestWriteFailurePoisonStopsDispatch(t *testing.T){
 dir:=t.TempDir();path:=filepath.Join(dir,"fence.json");f:=open(t,path,true)
 if e:=os.Remove(path);e!=nil{t.Fatal(e)}
 if e:=os.Mkdir(path,0700);e!=nil{t.Fatal(e)}
 if _,e:=f.Reserve(request("one","solo",1));!errors.Is(e,mf.ErrStore){t.Fatal(e)}
 if e:=os.Remove(path);e!=nil{t.Fatal(e)}
 if _,e:=f.Reserve(request("two","solo",2));!errors.Is(e,mf.ErrStore){t.Fatal("poison lifted",e)}
}
func TestInvalidRosterAndSameNameIndependentScopes(t *testing.T){
 f:=open(t,filepath.Join(t.TempDir(),"fence.json"),true)
 q:=request("dup","friends",1,1)
 if _,e:=f.Reserve(q);!errors.Is(e,mf.ErrInvalid){t.Fatal(e)}
 q=request("mixed","friends",1,2);q.Members[1].Principal.Scope.Class="other"
 if _,e:=f.Reserve(q);!errors.Is(e,mf.ErrInvalid){t.Fatal(e)}
 reserve(t,f,request("one","solo",1),true)
 q=request("other-class","solo",1);q.Members[0].Principal.Scope.Class="other"
 reserve(t,f,q,true)
}

// Existing solo coordinator's board remains the only debit/receipt authority.
// This test uses a deterministic fake Board port, not canonical TTCoins.
type board struct{charges int;spent bool;balance int;intent coordinator.Intent;revision string}
func(b *board)Read(_ auth.Principal)(coordinator.BoardRead,error){return coordinator.BoardRead{RosterRevision:b.revision,Balance:b.balance},nil}
func(b *board)Charge(i coordinator.Intent,allow bool)(coordinator.BoardResult,error){
 if allow{b.charges++;if b.spent{return coordinator.BoardResult{},errors.New("duplicate debit")};b.spent=true;b.balance-=3;b.intent=i;return coordinator.BoardResult{},errors.New("lost committed reply")}
 if !b.spent||i!=b.intent{return coordinator.BoardResult{},errors.New("unknown debit")}
 return coordinator.BoardResult{State:"committed",ReceiptID:"board-charge",TxID:i.TxID,MatchID:i.MatchID},nil
}
func(b *board)Settle(i coordinator.Intent,o string)(coordinator.BoardResult,error){
 if i!=b.intent||o!="normal"{return coordinator.BoardResult{},errors.New("unknown outcome")}
 return coordinator.BoardResult{State:"settled",ReceiptID:"board-settle",TxID:i.TxID,MatchID:i.MatchID},nil
}
func TestExistingSoloCoordinatorLostReplyBlocksBothMultiplayerModes(t *testing.T){
 dir:=t.TempDir();fpath:=filepath.Join(dir,"fence.json");spath:=filepath.Join(dir,"solo.json")
 f:=open(t,fpath,true);q:=request("solo-operation","solo",1);p:=q.Members[0].Principal;attempt:=q.Members[0].AttemptID
 var now int64=1000;clock:=func()int64{return now}
 rev:=strings.Repeat("a",64);b:=&board{balance:40,revision:rev}
 pol:=policy.New(clock)
 fence:=policy.Fence{Scope:schoolClass,BoardID:"board",PhoneBoot:"boot",Epoch:1}
 if e:=pol.Bind(fence,true);e!=nil{t.Fatal(e)}
 snap:=policy.Snapshot{Fence:fence,Sequence:1,IssuedAt:now,ValidUntil:20000,RosterRevision:rev,Available:true,Quotes:[]api.Quote{{GameID:"bubble",Mode:"solo",Coins:3}},WarningAt:60000,StopAt:90000}
 if e:=pol.Publish(snap,true);e!=nil{t.Fatal(e)}
 authority,e:=coordinator.Open(spath,true,clock,pol,b);if e!=nil{t.Fatal(e)}
 reserve(t,f,q,true)
 a,e:=authority.Start(p,api.Start{RequestID:"request",AttemptID:attempt,GameID:"bubble",Mode:"solo"})
 if e!=nil||a.State!="pending"||b.charges!=1||b.balance!=37{t.Fatal(a,e,b.charges,b.balance)}
 friends:=request("friends","friends",1,2);teacher:=request("teacher","teacher",1,2)
 blocked(t,f,friends);blocked(t,f,teacher)
 f.Close();f=open(t,fpath,false)
 authority,e=coordinator.Open(spath,false,clock,pol,b);if e!=nil{t.Fatal(e)}
 reserve(t,f,q,false)
 // Never new Start on an ambiguous operation. Read-only existing authority.
 a,e=authority.Lookup(p,attempt);if e!=nil||a.Grant==nil||b.charges!=1{t.Fatal(a,e,b.charges)}
 if e=authority.Started(p,attempt,a.Grant.GrantID);e!=nil{t.Fatal(e)}
 v,e:=authority.EndHint(p,attempt,a.Grant.MatchID,"normal");if e!=nil||v.State!="pending"{t.Fatal(v,e)}
 verifier:=func(q mf.Request)(mf.Evidence,error){
  v,e:=authority.Settlement(p,attempt)
  if e!=nil||v.Receipt==nil||v.Receipt.AttemptID!=attempt||v.Receipt.MatchID!=a.Grant.MatchID{return mf.Evidence{},mf.ErrHold}
  r:=v.Receipt
  return mf.Evidence{OperationID:q.OperationID,Mode:q.Mode,Receipts:[]mf.Receipt{{Principal:p,AttemptID:r.AttemptID,ReceiptID:r.ReceiptID,Status:r.Status}}},nil
 }
 if e=f.Resolve(q,verifier);!errors.Is(e,mf.ErrHold){t.Fatal("client end hint released fence",e)}
 blocked(t,f,teacher)
 // Existing candidate's trusted test-only outcome port finalizes the solo
 // record. This is explicitly synthetic server evidence, not a student hint.
 if v,e=authority.Finalize(p,attempt,a.Grant.MatchID,"normal",true);e!=nil||v.Receipt==nil{t.Fatal(v,e)}
 if e=f.Resolve(q,verifier);e!=nil{t.Fatal(e)}
 reserve(t,f,teacher,true);blocked(t,f,friends)
 resolve(t,f,teacher,"free")
 reserve(t,f,friends,true)
 if b.charges!=1||b.balance!=37{t.Fatal("unexpected further debit")}
}
