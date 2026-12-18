package nativeboard

import("encoding/json";"errors")

// F8 (P3): the teacher confirms the previous result before the next room.
// P5 enforces this at its API boundary (409 "result review required"); the
// broker additionally refuses locally, BEFORE journaling, so a refused open
// never becomes an unresolved intent. Review is not coin/payment approval.
var errResultReviewRequired=errors.New("result review required")
func resultReviewPending(s Current)bool{
 if len(s.Room)==0||string(s.Room)=="null"{return false}
 var r struct{Phase string `json:"phase"`;ReviewAvailable bool `json:"reviewAvailable"`;ResultReviewed bool `json:"resultReviewed"`}
 if json.Unmarshal(s.Room,&r)!=nil{return true} // unreadable projection: fail closed
 return r.ReviewAvailable&&!r.ResultReviewed
}
