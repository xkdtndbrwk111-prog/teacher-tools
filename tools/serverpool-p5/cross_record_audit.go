package main
import("bytes";"encoding/json";"errors";"io";"os";"path/filepath";"regexp";"strings")
// Compare only P5-visible Bubble results and Hockey class aggregates.
// Constituent Hockey duels, receipt semantics and unknown non-result files
// are validated by the independent host retention audits. No authorization.
type crossRecordCounts struct{
 Expected int `json:"expected"`
 Matched int `json:"matched"`
 Missing int `json:"missing"`
 Mismatched int `json:"mismatched"`
 Unexpected int `json:"unexpected"`
}
type crossRecordReport struct{
 Kind string `json:"kind"`
 ReadOnly bool `json:"readOnly"`
 P5LocalReviewReady bool `json:"p5LocalReviewReady"`
 Bubble crossRecordCounts `json:"bubble"`
 Hockey crossRecordCounts `json:"hockey"`
 Unsupported int `json:"unsupported"`
 RecordsMatch bool `json:"recordsMatch"`
 RebindAuthorized bool `json:"rebindAuthorized"`
 DeletionAuthorized bool `json:"deletionAuthorized"`
}
var crossID=regexp.MustCompile("^[a-f0-9]{48}-[1-9][0-9]{0,2}$")
func crossFiles(dir string)(map[string]bool,error){
 fail:=errors.New("invalid local result directory")
 real,e:=filepath.EvalSymlinks(dir);if e!=nil||!filepath.IsAbs(dir)||filepath.Clean(dir)!=dir||real!=dir{return nil,fail}
 st,e:=os.Lstat(dir);if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return nil,fail}
 files,e:=os.ReadDir(dir);if e!=nil||len(files)>40000{return nil,fail}
 out:=map[string]bool{}
 for _,f:=range files{st,e:=f.Info();if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>4<<20{return nil,fail};out[f.Name()]=true}
 return out,nil
}
func crossRead(dir,name string)([]byte,error){
 f,e:=os.Open(filepath.Join(dir,name));if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,(4<<20)+1));if e!=nil||len(b)>4<<20{return nil,errors.New("invalid record")};return b,nil
}
func compareLocalRecords(d persisted,bubble,hockey string,ready bool)(crossRecordReport,error){
 out:=crossRecordReport{Kind:"p5-cross-record-v1",ReadOnly:true,P5LocalReviewReady:ready}
 bn,e:=crossFiles(bubble);if e!=nil{return out,e};hn,e:=crossFiles(hockey);if e!=nil{return out,e}
 if bubble==hockey{return out,errors.New("duplicate result directory")}
 usedB,usedH:=map[string]bool{},map[string]bool{}
 for _,res:=range d.Results{
  room,ok:=d.Rooms[res.Room];if !ok||!crossID.MatchString(res.ID){out.Unsupported++;continue}
  var c *crossRecordCounts;var names,used map[string]bool;var dir,record,ack string
  switch room.Game{
  case "puzzle-bubble":c=&out.Bubble;names=bn;used=usedB;dir=bubble;record=res.ID+".json";ack=res.ID+".ack"
  case "air-hockey":
   if !strings.HasSuffix(res.ID,"-1"){out.Unsupported++;continue}
   c=&out.Hockey;names=hn;used=usedH;dir=hockey;id:=strings.TrimSuffix(res.ID,"-1");record=id+".class-result.json";ack=id+".class-ack.json"
  default:out.Unsupported++;continue
  }
  c.Expected++;used[record]=true;used[ack]=true
  if !names[record]||!names[ack]{c.Missing++;continue}
  var payload struct{RecordJSON string `json:"recordJson"`}
  raw,e:=crossRead(dir,record);if e!=nil{return out,e};a,e:=crossRead(dir,ack);if e!=nil{return out,e}
  if !res.Acked||!hex64(res.GameDigest)||json.Unmarshal(res.Payload,&payload)!=nil||payload.RecordJSON==""||!bytes.Equal(raw,[]byte(payload.RecordJSON))||string(a)!=res.GameDigest{c.Mismatched++;continue}
  c.Matched++
 }
 for n:=range bn{if (strings.HasSuffix(n,".json")&&crossID.MatchString(strings.TrimSuffix(n,".json"))||strings.HasSuffix(n,".ack")&&crossID.MatchString(strings.TrimSuffix(n,".ack")))&&!usedB[n]{out.Bubble.Unexpected++}}
 for n:=range hn{if (strings.HasSuffix(n,".class-result.json")||strings.HasSuffix(n,".class-ack.json"))&&!usedH[n]{out.Hockey.Unexpected++}}
 out.RecordsMatch=ready&&out.Unsupported==0&&out.Bubble.Expected==out.Bubble.Matched&&out.Hockey.Expected==out.Hockey.Matched&&out.Bubble.Unexpected==0&&out.Hockey.Unexpected==0
 return out,nil
}
// Fixed combined-phone layout; no remote path or arbitrary directory inputs.
func offlineCrossRecordAudit(config,state string)(crossRecordReport,error){
 fail:=errors.New("cross record audit unavailable")
 root:=filepath.Dir(config)
 if !filepath.IsAbs(root)||filepath.Base(root)!="pool-config"||config!=filepath.Join(root,"main.json")||state!=filepath.Join(root,"state.json"){return crossRecordReport{},fail}
 m,e:=loadOfflineMain(config,state);if e!=nil{return crossRecordReport{},e}
 if len(m.cfg.Servers)!=2{return crossRecordReport{},fail}
 b,bok:=m.cfg.Servers["field-game"];h,hok:=m.cfg.Servers["field-hockey"];if !bok||!hok||b.Games["puzzle-bubble"]<2||h.Games["air-hockey"]<2{return crossRecordReport{},fail}
 for _,room:=range m.data.Rooms{if room.Game=="puzzle-bubble"&&room.Server!="field-game"||room.Game=="air-hockey"&&room.Server!="field-hockey"{return crossRecordReport{},fail}}
 return compareLocalRecords(m.data,filepath.Join(root,"bubble-results"),filepath.Join(root,"hockey-results"),m.retentionAudit().LocalReviewReady)
}
