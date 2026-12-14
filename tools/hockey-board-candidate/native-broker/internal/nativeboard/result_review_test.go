package nativeboard
import("testing";"strings";"encoding/json";"context";"net/http";"net/http/httptest";"crypto/sha256";"encoding/hex")
func TestConfirmResultReviewScope(t *testing.T){
 id,room,boot,session:=strings.Repeat("a",48),strings.Repeat("b",48),strings.Repeat("c",48),strings.Repeat("d",48)
 rid:=session+"-1";digest:=strings.Repeat("e",64);token:=strings.Repeat("f",64);final:=json.RawMessage(`{"reason":"time-limit","winnerNumber":null,"students":[{"number":1,"status":"alive","score":3},{"number":2,"status":"alive","score":5}]}`);roster:=json.RawMessage(`{"classId":"A","students":[{"number":1,"name":"가상가"},{"number":2,"name":"가상나"}]}`)
 raw,_:=json.Marshal(map[string]any{"final":final,"roster":roster});s:=SafeState{P5Boot:boot,ControlReady:true,Room:&SafeRoom{RoomID:room,Game:"puzzle-bubble",ResultID:rid,ReviewAvailable:true,Phase:"results",Available:true,Final:&SafeFinal{}}}
 count:=0;mode:="";srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer "+token||r.Header.Get("X-Hoja-Board-ID")!=id{http.Error(w,"forbidden",403);return}
  if r.URL.Path=="/board/v1/result/review"{
   v:=map[string]any{"roomId":room,"resultId":rid,"game":"puzzle-bubble","boardId":id,"classId":"A","classLabel":"시험반","resultDigest":digest,"final":final,"roster":roster}
   if mode=="wrong"{v["classId"]="B"};if mode=="changed"{v["roster"]=json.RawMessage(`{"classId":"A","students":[]}`)}
   _=json.NewEncoder(w).Encode(map[string]any{"review":v,"reviewDigest":digest,"p5Boot":boot,"reviewed":mode=="already","deletionAuthorized":false});return
  }
  if r.URL.Path=="/board/v1/result/confirm"{count++;var q map[string]string;_ = json.NewDecoder(r.Body).Decode(&q);if q["roomId"]!=room||q["resultId"]!=rid||q["p5Boot"]!=boot||q["reviewDigest"]!=digest{http.Error(w,"bad",400);return};_=json.NewEncoder(w).Encode(map[string]bool{"reviewed":true,"deletionAuthorized":false});return}
  http.NotFound(w,r)
 }));defer srv.Close();h:=sha256.Sum256(srv.Certificate().Raw)
 c,e:=newClient(Credential{strings.TrimPrefix(srv.URL,"https://"),hex.EncodeToString(h[:]),id,token,"A","시험반"},true);if e!=nil{t.Fatal(e)};defer c.Close()
 if e=c.ConfirmReview(context.Background(),s,raw);e!=nil||count!=1{t.Fatal(e,count)}
 for _,m:=range []string{"wrong","changed"}{mode=m;if e=c.ConfirmReview(context.Background(),s,raw);e==nil||count!=1{t.Fatal("invalid evidence accepted",m,e)}}
 mode="already";if e=c.ConfirmReview(context.Background(),s,raw);e!=nil||count!=1{t.Fatal("duplicate submitted",e)}
}
