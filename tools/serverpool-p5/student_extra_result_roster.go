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

// Use the authoritative sparse seat set for scoped games; legacy anonymous
// rooms retain contiguous 1..capacity numbering. Never broaden to 1..150
// without a frozen roster.
func extraFrozenNumbers(r Room)[]int{
 if r.StudentGate==nil||r.StudentGate.Admission==nil{return nil}
 a:=r.StudentGate.Admission
 out:=make([]int,0,len(a.Members));for _,p:=range a.Members{out=append(out,p.Number)}
 return out
}
func extraNumberAllowed(n,seats int,numbers []int)bool{
 if len(numbers)==0{return n>=1&&n<=seats}
 if len(numbers)!=seats||n<1||n>150{return false}
 for _,v:=range numbers{if v==n{return true}}
 return false
}
