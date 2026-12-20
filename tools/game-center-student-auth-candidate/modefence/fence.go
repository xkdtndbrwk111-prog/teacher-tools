// Package modefence is an isolated ownership-arbitration candidate, not an
// authenticated API or a payment/host authority. One P5 process must own the
// file and obtain a reservation before every solo or multiplayer dispatch.
// Never mount a release route. Unknown outcomes retain ownership indefinitely.
package modefence

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "regexp"
 "sort"
 "sync"

 auth "hoja.local/game-center-student-auth-candidate"
)

var (
 ErrInvalid = errors.New("invalid reservation")
 ErrBusy = errors.New("student or attempt already reserved")
 ErrClosed = errors.New("reservation terminal")
 ErrHold = errors.New("reservation evidence unavailable")
 ErrStore = errors.New("reservation storage unavailable")
)

const maxRecords = 4096
const maxBytes = 8 << 20
var id = regexp.MustCompile("^[A-Za-z0-9_-]{1,96}$")
var principalID = regexp.MustCompile("^[A-Za-z0-9_-]{1,160}$")
var owners = struct {
 sync.Mutex
 paths map[string]bool
}{paths: map[string]bool{}}

type Member struct {
 Principal auth.Principal
 AttemptID string
}

type Request struct {
 OperationID string
 Mode string
 Members []Member
}

type Receipt struct {
 Principal auth.Principal
 AttemptID string
 ReceiptID string
 Status string
}

type Evidence struct {
 OperationID string
 Mode string
 Receipts []Receipt
}

type Admission struct {
 // Fresh is true ONLY for the first successful durable reservation. Exact
 // retries must read/reconcile old operations; never dispatch again.
 Fresh bool
}

type record struct {
 Request Request
 Evidence *Evidence
}

type disk struct {
 Version int
 Records []record
}

type Fence struct {
 mu sync.Mutex
 path string
 data disk
 fault, closed bool
}

func memberLess(a,b Member) bool {
 x,y:=a.Principal,b.Principal
 if x.Scope.School!=y.Scope.School{return x.Scope.School<y.Scope.School}
 if x.Scope.Class!=y.Scope.Class{return x.Scope.Class<y.Scope.Class}
 return x.StudentID<y.StudentID
}

func canonical(q Request) (Request,error) {
 if !id.MatchString(q.OperationID)||(q.Mode!="solo"&&q.Mode!="friends"&&q.Mode!="teacher")||len(q.Members)<1||len(q.Members)>22||q.Mode=="solo"&&len(q.Members)!=1{return Request{},ErrInvalid}
 q.Members=append([]Member(nil),q.Members...)
 students:=map[auth.Principal]bool{}; attempts:=map[string]bool{}
 scope:=q.Members[0].Principal.Scope
 for _,m:=range q.Members {
  p:=m.Principal
  if p.Scope!=scope||!principalID.MatchString(p.Scope.School)||!principalID.MatchString(p.Scope.Class)||!principalID.MatchString(p.StudentID)||!id.MatchString(m.AttemptID)||students[p]||attempts[m.AttemptID]{return Request{},ErrInvalid}
  students[p]=true; attempts[m.AttemptID]=true
 }
 sort.Slice(q.Members,func(i,j int)bool{return memberLess(q.Members[i],q.Members[j])})
 return q,nil
}

func terminalEvidence(q Request,e Evidence)(Evidence,error){
 if q.OperationID!=e.OperationID||q.Mode!=e.Mode||len(q.Members)!=len(e.Receipts){return Evidence{},ErrHold}
 e.Receipts=append([]Receipt(nil),e.Receipts...)
 sort.Slice(e.Receipts,func(i,j int)bool{return memberLess(Member{Principal:e.Receipts[i].Principal},Member{Principal:e.Receipts[j].Principal})})
 for i,r:=range e.Receipts{
  m:=q.Members[i]
  if r.Principal!=m.Principal||r.AttemptID!=m.AttemptID||!id.MatchString(r.ReceiptID){return Evidence{},ErrHold}
  if q.Mode=="teacher" {
   if r.Status!="free"&&r.Status!="not-charged"{return Evidence{},ErrHold}
  } else if r.Status!="settled"&&r.Status!="refunded"&&r.Status!="not-charged"{return Evidence{},ErrHold}
 }
 return e,nil
}

func validDisk(d disk)bool{
 if d.Version!=1||d.Records==nil||len(d.Records)>maxRecords{return false}
 active:=map[auth.Principal]bool{};ops:=map[string]bool{};attempts:=map[string]bool{}
 for _,r:=range d.Records{
  q,e:=canonical(r.Request);if e!=nil||!reflect.DeepEqual(q,r.Request)||ops[q.OperationID]{return false};ops[q.OperationID]=true
  for _,m:=range q.Members {
   if attempts[m.AttemptID]||r.Evidence==nil&&active[m.Principal]{return false};attempts[m.AttemptID]=true
   if r.Evidence==nil{active[m.Principal]=true}
  }
  if r.Evidence!=nil{v,e:=terminalEvidence(q,*r.Evidence);if e!=nil||!reflect.DeepEqual(v,*r.Evidence){return false}}
 }
 return true
}

// Detect duplicate keys rather than allowing encoding/json's last-key wins
// behavior to hide durable reservations in a malformed store.
func uniqueJSON(raw []byte) bool {
 d:=json.NewDecoder(bytes.NewReader(raw))
 var walk func(int) bool
 walk=func(depth int)bool{
  if depth>32{return false}
  v,e:=d.Token();if e!=nil{return false}
  switch v {
  case json.Delim('{'):
   keys:=map[string]bool{}
   for d.More(){k,e:=d.Token();name,ok:=k.(string);if e!=nil||!ok||keys[name]{return false};keys[name]=true;if !walk(depth+1){return false}}
   end,e:=d.Token();return e==nil&&end==json.Delim('}')
  case json.Delim('['):
   for d.More(){if !walk(depth+1){return false}}
   end,e:=d.Token();return e==nil&&end==json.Delim(']')
  case json.Delim('}'),json.Delim(']'):return false
  default:return true
  }
 }
 if !walk(0){return false}
 _,e:=d.Token();return e==io.EOF
}

// Open requires a single process owner across restarts, like the existing
// candidate coordinator store. The path registry prevents duplicate writers
// in-process; it is NOT an interprocess file lock. Missing state only creates
// a new store when explicitly initializing a fresh isolated profile.
func Open(path string,init bool)(*Fence,error){
 absolute,e:=filepath.Abs(path);if e!=nil{return nil,ErrStore}
 parent,e:=filepath.EvalSymlinks(filepath.Dir(absolute));if e!=nil{return nil,ErrStore}
 path=filepath.Join(parent,filepath.Base(absolute))
 owners.Lock()
 if owners.paths[path]{owners.Unlock();return nil,ErrStore}
 owners.paths[path]=true;owners.Unlock()
 f:=&Fence{path:path}
 success:=false
 defer func(){if !success{f.Close()}}()
 // Reject symlink file aliases, even when the parent was canonicalized.
 st,e:=os.Lstat(path)
 if os.IsNotExist(e)&&init {
  if e=f.persist(disk{Version:1,Records:[]record{}});e!=nil{return nil,e}
 }else{
  if e!=nil||!st.Mode().IsRegular()||st.Size()>maxBytes{return nil,ErrStore}
  file,e:=os.Open(path);if e!=nil{return nil,ErrStore};defer file.Close()
  raw,e:=io.ReadAll(io.LimitReader(file,maxBytes+1));if e!=nil||len(raw)>maxBytes||!uniqueJSON(raw){return nil,ErrStore}
  dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
  if dec.Decode(&f.data)!=nil||dec.Decode(new(any))!=io.EOF||!validDisk(f.data){return nil,ErrStore}
 }
 success=true;return f,nil
}

func(f *Fence)Close(){
 f.mu.Lock();defer f.mu.Unlock()
 if f.closed{return}
 f.closed=true
 owners.Lock();delete(owners.paths,f.path);owners.Unlock()
}

// All writes are serialized and persisted before handing off dispatch rights.
// Any uncertain write poisons the current owner; no automatic retry/reset.
func(f *Fence)persist(d disk)(err error){
 defer func(){if err!=nil{f.fault=true}}()
 if !validDisk(d){return ErrStore}
 raw,e:=json.Marshal(d);if e!=nil||len(raw)>maxBytes{return ErrStore}
 tmp,e:=os.CreateTemp(filepath.Dir(f.path),".mode-fence-");if e!=nil{return ErrStore}
 name:=tmp.Name();defer os.Remove(name);defer tmp.Close()
 if _,e=tmp.Write(raw);e!=nil{return ErrStore}
 if e=tmp.Sync();e!=nil{return ErrStore};if e=tmp.Close();e!=nil{return ErrStore}
 if e=os.Rename(name,f.path);e!=nil{return ErrStore}
 dir,e:=os.Open(filepath.Dir(f.path));if e!=nil{return ErrStore}
 e=dir.Sync();_ = dir.Close();if e!=nil{return ErrStore}
 f.data=d;return nil
}

func(f *Fence)Reserve(q Request)(Admission,error){
 q,e:=canonical(q);if e!=nil{return Admission{},e}
 f.mu.Lock();defer f.mu.Unlock()
 if f.fault||f.closed{return Admission{},ErrStore}
 for _,r:=range f.data.Records{
  if q.OperationID==r.Request.OperationID {
   if !reflect.DeepEqual(q,r.Request){return Admission{},ErrBusy}
   if r.Evidence!=nil{return Admission{},ErrClosed}
   return Admission{Fresh:false},nil
  }
  for _,x:=range q.Members{for _,y:=range r.Request.Members{
   if x.AttemptID==y.AttemptID||x.Principal==y.Principal&&r.Evidence==nil{return Admission{},ErrBusy}
  }}
 }
 if len(f.data.Records)>=maxRecords{return Admission{},ErrHold}
 next:=disk{Version:1,Records:append([]record(nil),f.data.Records...)}
 next.Records=append(next.Records,record{Request:q})
 if e=f.persist(next);e!=nil{return Admission{},e}
 return Admission{Fresh:true},nil
}

// Resolve calls only a trusted, read-only authority adapter, never a browser
// result. The adapter must verify the corresponding backend's durable exact
// terminal receipts. It runs outside the reservation lock; pending/partial/
// conflicting proof leaves every member held. A concurrent close/reopen
// cannot authorize stale writes by this old Fence instance.
func(f *Fence)Resolve(q Request,verify func(Request)(Evidence,error))error{
 q,e:=canonical(q);if e!=nil||verify==nil{return ErrInvalid}
 f.mu.Lock()
 if f.closed||f.fault{f.mu.Unlock();return ErrStore}
 found:=false
 for _,r:=range f.data.Records{if r.Request.OperationID==q.OperationID{if !reflect.DeepEqual(r.Request,q){f.mu.Unlock();return ErrBusy};if r.Evidence!=nil{f.mu.Unlock();return nil};found=true;break}}
 f.mu.Unlock()
 if !found{return ErrHold}
 // Don't hand backing slices to the adapter.
 copyQ:=q;copyQ.Members=append([]Member(nil),q.Members...)
 proof,e:=verify(copyQ);if e!=nil{return ErrHold}
 proof,e=terminalEvidence(q,proof);if e!=nil{return e}
 f.mu.Lock();defer f.mu.Unlock()
 if f.closed||f.fault{return ErrStore}
 for i,r:=range f.data.Records{
  if r.Request.OperationID!=q.OperationID{continue}
  if !reflect.DeepEqual(q,r.Request){return ErrBusy}
  if r.Evidence!=nil{if !reflect.DeepEqual(*r.Evidence,proof){return ErrHold};return nil}
  next:=disk{Version:1,Records:append([]record(nil),f.data.Records...)}
  next.Records[i].Evidence=&proof
  return f.persist(next)
 }
 return ErrHold
}
