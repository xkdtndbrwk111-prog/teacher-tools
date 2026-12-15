package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "sort"
 "strings"
 "unicode"
 "unicode/utf16"
 "unicode/utf8"
)

// Immutable board-selected room roster. Class is derived from the authenticated
// board binding, never a student field. Names are scoped to the private room.
type boardRosterSeat struct {Number int `json:"number"`;Name string `json:"name"`}
type boardRosterSnapshot struct {ClassID string `json:"classId"`;Students []boardRosterSeat `json:"students"`}
func rosterGame(game string)bool{return game==boundGame||game==hockeyGameID||extraRosterTrial&&(game==stairsGame||isCoopGame(game))}
func freezeBoardRoster(q *boardRosterSnapshot,seats int)(*boardRosterSnapshot,error){
 if q==nil||!validID(q.ClassID)||seats<2||seats>150||len(q.Students)!=seats{return nil,errors.New("invalid roster capacity")}
 v:=&boardRosterSnapshot{ClassID:q.ClassID,Students:append([]boardRosterSeat(nil),q.Students...)}
 sort.Slice(v.Students,func(i,j int)bool{return v.Students[i].Number<v.Students[j].Number})
 last:=0
 for _,p:=range v.Students{
  if p.Number<=last||p.Number>150||p.Name==""||!utf8.ValidString(p.Name)||strings.TrimSpace(p.Name)!=p.Name||len(utf16.Encode([]rune(p.Name)))>64{return nil,errors.New("invalid roster seat")}
  for _,r:=range p.Name{if unicode.IsControl(r)||unicode.In(r,unicode.Cf,unicode.Co,unicode.Cs){return nil,errors.New("invalid roster name")}}
  last=p.Number
 }
 return v,nil
}
func validFrozenBoardRoster(q *boardRosterSnapshot,class string,seats int)bool{
 f,e:=freezeBoardRoster(q,seats);if e!=nil||f.ClassID!=class{return false};a,_:=json.Marshal(q);b,_:=json.Marshal(f);return bytes.Equal(a,b)
}
func boardRoomSetup(r Room)json.RawMessage{
 cls:=map[string]any{"label":r.BoardRoom.Classes[0].ClassLabel,"capacity":r.Seats}
 if r.BoardRoom.Roster!=nil{cls["roster"]=r.BoardRoom.Roster.Students}
 raw,_:=json.Marshal(map[string]any{"mode":"individual","classes":[]map[string]any{cls},"durationMs":r.BoardRoom.DurationMS,"expected":nil});return raw
}
// Legacy omission means unlinked; explicit null/empty/unknown fields fail.
// Larger body bound only on this authenticated open endpoint.
func decodeBoardOpen(w http.ResponseWriter,r *http.Request,q *boardOpen)bool{
 if r.Header.Get("Content-Type")!="application/json"{return false}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,49152));if e!=nil||!utf8.Valid(raw)||uniqueControlJSON(raw)!=nil{return false}
 var fields map[string]json.RawMessage;if json.Unmarshal(raw,&fields)!=nil{return false}
 for _,k:=range []string{"commandId","expectedRevision","game","mode","scope","seats","durationMs"}{v,ok:=fields[k];if !ok||bytes.Equal(v,[]byte("null")){return false}}
 if v,ok:=fields["roster"];ok{if bytes.Equal(v,[]byte("null")){return false};if len(fields)!=8{return false}}else if len(fields)!=7{return false}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(q)!=nil||d.Decode(new(any))!=io.EOF{return false}
 if _,ok:=fields["roster"];ok{return q.Roster!=nil&&q.Roster.Students!=nil}
 return true
}

// Return the authenticated frozen seat numbers, never inferred from capacity.
// Empty means the legacy unlinked room, which keeps its 1..capacity range.
func extraRosterNumbers(r Room) []int {
 if r.BoardRoom==nil||r.BoardRoom.Roster==nil{return nil}
 out:=make([]int,0,len(r.BoardRoom.Roster.Students))
 for _,p:=range r.BoardRoom.Roster.Students{out=append(out,p.Number)}
 return out
}
func validExtraSeatSet(seats int,numbers []int)bool{
 if len(numbers)==0{return true}
 if len(numbers)!=seats{return false}
 seen:=map[int]bool{}
 for _,n:=range numbers{if n<1||n>150||seen[n]{return false};seen[n]=true}
 return true
}
func extraSeatAllowed(number,seats int,numbers []int)bool{
 if len(numbers)==0{return number>=1&&number<=seats}
 for _,n:=range numbers{if n==number{return true}}
 return false
}
