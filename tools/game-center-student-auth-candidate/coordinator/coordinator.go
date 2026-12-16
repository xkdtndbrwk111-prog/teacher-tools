// Single-writer isolated coordinator candidate. No deployed listener or real host.
package coordinator

import(
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "sync"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
 policy "hoja.local/game-center-student-auth-candidate/policy"
)
var ErrUnknown=errors.New("authority unknown")
type BoardRead struct{RosterRevision string; Balance int}
type Intent struct{Principal auth.Principal; RequestID,AttemptID,GameID,MatchID,TxID,GrantID string; Permit policy.Permit}
type BoardResult struct{State,ReceiptID,TxID,MatchID string}
type Board interface{
 Read(auth.Principal)(BoardRead,error)
 Charge(Intent,bool)(BoardResult,error)
 Settle(Intent,string)(BoardResult,error)
}
type Record struct{Intent Intent; State string; Grant *api.Grant; Receipt *api.Receipt; Started bool; EndHint string; Outcome string}
type disk struct{Version int; Records []Record}
type Service struct{mu sync.Mutex; path string; data disk; fault bool; clock func()int64; policy *policy.Store; board Board}
func randomID()(string,error){b:=make([]byte,16);if _,e:=rand.Read(b);e!=nil{return "",e};return hex.EncodeToString(b),nil}
func uuid()(string,error){x,e:=randomID();if e!=nil{return "",e};return x[:8]+"-"+x[8:12]+"-4"+x[13:16]+"-8"+x[17:20]+"-"+x[20:],nil}
func Open(path string,init bool,clock func()int64,p *policy.Store,b Board)(*Service,error){
 if clock==nil||p==nil||b==nil{return nil,ErrUnknown}
 s:=&Service{path:path,clock:clock,policy:p,board:b}
 raw,e:=os.ReadFile(path)
 if os.IsNotExist(e)&&init{s.data=disk{Version:1,Records:[]Record{}};if e=s.save(s.data);e!=nil{return nil,e};return s,nil}
 if e!=nil||len(raw)>4<<20||json.Unmarshal(raw,&s.data)!=nil||s.data.Version!=1{return nil,ErrUnknown}
 seen:=map[string]bool{};tx:=map[string]bool{}
 for _,r:=range s.data.Records{ i:=r.Intent;if i.AttemptID==""||i.TxID==""||i.MatchID==""||i.GrantID==""||seen[i.AttemptID]||tx[i.TxID]||!map[string]bool{"pending":true,"granted":true,"terminal":true}[r.State]||r.State=="granted"&&r.Grant==nil||r.State=="terminal"&&r.Receipt==nil{return nil,ErrUnknown};seen[i.AttemptID]=true;tx[i.TxID]=true }
 return s,nil
}
func(s *Service)save(d disk)error{
 raw,e:=json.Marshal(d);if e!=nil{return ErrUnknown}
 f,e:=os.CreateTemp(filepath.Dir(s.path),".attempt-");if e!=nil{return ErrUnknown}
 name:=f.Name();defer os.Remove(name)
 if _,e=f.Write(raw);e!=nil{f.Close();return ErrUnknown}
 if e=f.Sync();e!=nil{f.Close();return ErrUnknown};if e=f.Close();e!=nil{return ErrUnknown}
 if e=os.Rename(name,s.path);e!=nil{return ErrUnknown}
 dir,e:=os.Open(filepath.Dir(s.path));if e!=nil{s.fault=true;return ErrUnknown};e=dir.Sync();dir.Close();if e!=nil{s.fault=true;return ErrUnknown};s.data=d;return nil
}
func(s *Service)put(i int,r Record)error{d:=disk{Version:1,Records:append([]Record{},s.data.Records...)};if i<0{d.Records=append(d.Records,r)}else{d.Records[i]=r};return s.save(d)}
func(s *Service)find(p auth.Principal,id string)(int,Record,bool){for i,r:=range s.data.Records{if r.Intent.AttemptID==id&&r.Intent.Principal==p{return i,r,true}};return -1,Record{},false}
func pending(id string)api.Attempt{return api.Attempt{State:"pending",AttemptID:id}}
func denied(id,reason string)api.Attempt{return api.Attempt{State:"denied",AttemptID:id,Reason:reason}}
func(s *Service)result(r Record)api.Attempt{
 if r.State=="terminal"{v:=*r.Receipt;return api.Attempt{State:"terminal",Receipt:&v}}
 if r.State=="granted"&&r.Outcome==""&&r.EndHint==""&&r.Grant.StartBy>s.clock()&&!r.Started{v:=*r.Grant;return api.Attempt{State:"granted",Grant:&v}}
 return pending(r.Intent.AttemptID)
}
func(s *Service)Context(p auth.Principal)(api.Context,error){
 b,e:=s.board.Read(p);if e!=nil{return s.policy.Context(p,"",nil),nil};return s.policy.Context(p,b.RosterRevision,&b.Balance),nil
}
func(s *Service)fresh(i Intent)bool{
 b,e:=s.board.Read(i.Principal);if e!=nil{return false}
 v,e:=s.policy.Authorize(i.Principal,b.RosterRevision,i.Permit.Revision,i.GameID,"solo")
 return e==nil&&v==i.Permit&&s.clock()<v.WarningAt
}
func(s *Service)Start(p auth.Principal,q api.Start)(api.Attempt,error){
 s.mu.Lock();defer s.mu.Unlock();if s.fault{return pending(q.AttemptID),ErrUnknown}
 if i,r,ok:=s.find(p,q.AttemptID);ok{
  if r.Intent.RequestID!=q.RequestID||r.Intent.GameID!=q.GameID||q.Mode!="solo"{return denied(q.AttemptID,"ATTEMPT_CONFLICT"),nil}
  if r.State=="terminal"{return denied(q.AttemptID,"ATTEMPT_CLOSED"),nil}
  if r.State=="pending"{return s.advance(i,r,false)}
  if !s.fresh(r.Intent){return pending(q.AttemptID),nil}
  return s.result(r),nil
 }
 if q.Mode!="solo"{return denied(q.AttemptID,"MODE_UNAVAILABLE"),nil}
 for _,r:=range s.data.Records{
  if r.Intent.AttemptID==q.AttemptID{return denied(q.AttemptID,"ATTEMPT_CONFLICT"),nil}
  if r.Intent.Principal==p&&(r.Intent.RequestID==q.RequestID||r.State!="terminal"){return denied(q.AttemptID,"ATTEMPT_BUSY"),nil}
 }
 if len(s.data.Records)>=1024{return pending(q.AttemptID),ErrUnknown}
 b,e:=s.board.Read(p);if e!=nil{return pending(q.AttemptID),nil}
 c:=s.policy.Context(p,b.RosterRevision,&b.Balance);if !c.Available{return denied(q.AttemptID,"POLICY_LOCKED"),nil}
 permit,e:=s.policy.Authorize(p,b.RosterRevision,c.PolicyRevision,q.GameID,"solo");if e!=nil{return denied(q.AttemptID,"POLICY_LOCKED"),nil}
 match,e:=randomID();if e!=nil{return pending(q.AttemptID),e};tx,e:=uuid();if e!=nil{return pending(q.AttemptID),e};grant,e:=randomID();if e!=nil{return pending(q.AttemptID),e}
 r:=Record{Intent:Intent{p,q.RequestID,q.AttemptID,q.GameID,match,tx,grant,permit},State:"pending"}
 if e=s.put(-1,r);e!=nil{return pending(q.AttemptID),e}
 return s.advance(len(s.data.Records)-1,r,true)
}
func(s *Service)advance(n int,r Record,allowNew bool)(api.Attempt,error){
 i:=r.Intent
 if r.Outcome!=""||r.EndHint!=""{return pending(i.AttemptID),nil}
 // If policy is no longer fresh, port may only read/reconcile the SAME transaction;
 // false must never perform a new debit. No grant unless still fresh after commit.
 ok:=s.fresh(i);v,e:=s.board.Charge(i,ok&&allowNew)
 if e!=nil||v.State!="committed"||v.TxID!=i.TxID||v.MatchID!=i.MatchID||v.ReceiptID==""||!ok||!s.fresh(i){return pending(i.AttemptID),nil}
 now:=s.clock();startBy:=now+10000;if startBy>i.Permit.WarningAt{startBy=i.Permit.WarningAt};if startBy<=now{return pending(i.AttemptID),nil}
 r.State="granted";r.Grant=&api.Grant{GrantID:i.GrantID,MatchID:i.MatchID,AttemptID:i.AttemptID,GameID:i.GameID,Mode:"solo",StartBy:startBy,WarningAt:i.Permit.WarningAt,StopAt:i.Permit.StopAt,Payment:"committed"}
 if e=s.put(n,r);e!=nil{return pending(i.AttemptID),e};return s.result(r),nil
}
func(s *Service)Lookup(p auth.Principal,id string)(api.Attempt,error){
 s.mu.Lock();defer s.mu.Unlock();if s.fault{return pending(id),ErrUnknown};n,r,ok:=s.find(p,id);if !ok{return pending(id),nil}
 if r.State=="pending"&&r.Outcome==""{return s.advance(n,r,false)}
 if r.State=="granted"&&!s.fresh(r.Intent){return pending(id),nil};return s.result(r),nil
}
func(s *Service)Started(p auth.Principal,id,g string)error{
 s.mu.Lock();defer s.mu.Unlock();n,r,ok:=s.find(p,id);if s.fault||!ok||r.State!="granted"||r.Outcome!=""||r.EndHint!=""||r.Grant.GrantID!=g{return ErrUnknown}
 if r.Started{return nil};if s.clock()>=r.Grant.StartBy||!s.fresh(r.Intent){return ErrUnknown};r.Started=true;return s.put(n,r)
}
func(s *Service)EndHint(p auth.Principal,id,match,reason string)(api.Attempt,error){
 s.mu.Lock();defer s.mu.Unlock();n,r,ok:=s.find(p,id);if s.fault||!ok||r.Intent.MatchID!=match{return pending(id),nil}
 if r.State=="terminal"{return s.result(r),nil}
 if r.EndHint==""{r.EndHint=reason;if e:=s.put(n,r);e!=nil{return pending(id),e}}
 return pending(id),nil
}
func(s *Service)Settlement(p auth.Principal,id string)(api.Attempt,error){
 s.mu.Lock();defer s.mu.Unlock();_,r,ok:=s.find(p,id);if s.fault||!ok||r.State!="terminal"{return pending(id),nil};return s.result(r),nil
}
// Test-only trusted evidence port. No student route. Persist intended outcome BEFORE
// board mutation; repeated evidence cannot change the outcome after partial failure.
func(s *Service)Finalize(p auth.Principal,id,match,outcome string,verified bool)(api.Attempt,error){
 s.mu.Lock();defer s.mu.Unlock();n,r,ok:=s.find(p,id);if s.fault||!ok||!verified||r.Intent.MatchID!=match{return pending(id),ErrUnknown}
 if r.State=="terminal"{return s.result(r),nil}
 if !map[string]bool{"normal":true,"confirmed-fault":true,"confirmed-not-started":true}[outcome]||outcome=="normal"&&!r.Started||outcome=="confirmed-not-started"&&r.Started{return pending(id),ErrUnknown}
 if r.Outcome!=""&&r.Outcome!=outcome{return pending(id),ErrUnknown}
 if r.Outcome==""{r.Outcome=outcome;if e:=s.put(n,r);e!=nil{return pending(id),e}}
 v,e:=s.board.Settle(r.Intent,outcome);if e!=nil||v.TxID!=r.Intent.TxID||v.MatchID!=match||v.ReceiptID==""||!map[string]bool{"settled":true,"refunded":true,"not-charged":true}[v.State]{return pending(id),nil}
 if outcome=="normal"&&v.State!="settled"||outcome!="normal"&&v.State=="settled"{return pending(id),nil}
 r.State="terminal";r.Receipt=&api.Receipt{ReceiptID:v.ReceiptID,MatchID:match,AttemptID:id,Status:v.State}
 if e=s.put(n,r);e!=nil{return pending(id),e};return s.result(r),nil
}
