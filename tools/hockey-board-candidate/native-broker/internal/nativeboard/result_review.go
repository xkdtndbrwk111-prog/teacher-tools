package nativeboard
import("context";"encoding/json";"errors";"reflect";"strings")
func validReviewResultID(id string)bool{return len(id)==50&&strings.HasSuffix(id,"-1")&&hexN(id[:48],48)}
type resultReviewEnvelope struct{
 Review struct{
  RoomID string `json:"roomId"`
  ResultID string `json:"resultId"`
  Game string `json:"game"`
  BoardID string `json:"boardId"`
  ClassID string `json:"classId"`
  ClassLabel string `json:"classLabel"`
  ResultDigest string `json:"resultDigest"`
  Final json.RawMessage `json:"final"`
  Roster json.RawMessage `json:"roster"`
 } `json:"review"`
 ReviewDigest string `json:"reviewDigest"`
 P5Boot string `json:"p5Boot"`
 Reviewed *bool `json:"reviewed"`
 DeletionAuthorized *bool `json:"deletionAuthorized"`
}
func equalReviewJSON(a,b json.RawMessage)bool{
 if len(a)==0{a=json.RawMessage("null")};if len(b)==0{b=json.RawMessage("null")}
 var x,y any
 return json.Unmarshal(a,&x)==nil&&json.Unmarshal(b,&y)==nil&&reflect.DeepEqual(x,y)
}
func validateReviewEnvelope(e resultReviewEnvelope,s SafeState,raw json.RawMessage,c Credential)bool{
 r:=s.Room;if r==nil||!r.ReviewAvailable||r.Final==nil||!s.ControlReady||s.Unresolved||r.Phase!="results"||!r.Available||!validReviewResultID(r.ResultID){return false}
 v:=e.Review
 if e.P5Boot!=s.P5Boot||!hexN(e.ReviewDigest,64)||e.Reviewed==nil||e.DeletionAuthorized==nil||*e.DeletionAuthorized||v.RoomID!=r.RoomID||v.ResultID!=r.ResultID||v.Game!=r.Game||v.BoardID!=c.BoardID||v.ClassID!=c.ClassID||v.ClassLabel!=c.ClassLabel||!hexN(v.ResultDigest,64){return false}
 var projection struct{Final json.RawMessage `json:"final"`;Roster json.RawMessage `json:"roster"`}
 return json.Unmarshal(raw,&projection)==nil&&len(projection.Final)>0&&equalReviewJSON(v.Final,projection.Final)&&equalReviewJSON(v.Roster,projection.Roster)
}
// Read the exact final evidence first; commit only that digest. A lost response
// is recovered by the next current projection, never by automatic replay.
func(c *Client)ConfirmReview(ctx context.Context,s SafeState,raw json.RawMessage)error{
 if s.Room==nil{return errors.New("review unavailable")}
 var e resultReviewEnvelope
 if err:=c.call(ctx,"result/review",map[string]string{"roomId":s.Room.RoomID},true,&e);err!=nil{return err}
 if !validateReviewEnvelope(e,s,raw,c.credential){return errors.New("review scope mismatch")}
 if *e.Reviewed{return nil}
 var out struct{Reviewed bool `json:"reviewed"`;DeletionAuthorized *bool `json:"deletionAuthorized"`}
 if err:=c.call(ctx,"result/confirm",map[string]string{"roomId":s.Room.RoomID,"resultId":s.Room.ResultID,"p5Boot":s.P5Boot,"reviewDigest":e.ReviewDigest},true,&out);err!=nil{return err}
 if !out.Reviewed||out.DeletionAuthorized==nil||*out.DeletionAuthorized{return errors.New("review unconfirmed")}
 return nil
}
