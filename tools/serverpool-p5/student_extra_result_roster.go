package main

import "encoding/json"

// Extra race/co-op outcome rows must equal the frozen scoped roster.
// The result's original digest and game-specific metrics are checked separately.
func exactExtraScopedResultRows(r Room, rows []json.RawMessage) bool {
 if r.StudentGate==nil||r.StudentGate.Admission==nil{return false}
 a:=r.StudentGate.Admission
 if len(a.Members)!=r.Seats||len(rows)!=r.Seats{return false}
 expected:=map[int]bool{}
 for _,p:=range a.Members{if p.Number<1||p.Number>150||expected[p.Number]{return false};expected[p.Number]=true}
 for _,raw:=range rows{
  var p struct{Number int;ClassID string}
  if json.Unmarshal(raw,&p)!=nil||p.ClassID!="A"||!expected[p.Number]{return false}
  delete(expected,p.Number)
 }
 return len(expected)==0
}
