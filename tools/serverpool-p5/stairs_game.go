package main
import("encoding/json";"sort";"math")
type stairsRow struct{ID,ClassID string;Number,Score,Rank int;CompletedAt *float64;Outcome string}
type stairsOutcome struct{Schema int;GameID string;Round int;Mode,Reason string;Rows []stairsRow}
func parseStairsOutcome(raw json.RawMessage,seats int,numbers ...int)(stairsOutcome,bool){
 var v stairsOutcome
 if !validExtraSeatSet(seats,numbers)||json.Unmarshal(raw,&v)!=nil||v.Schema!=2||v.GameID!=stairsGame||v.Round!=1||v.Mode!="race"||v.Reason!="race-complete"||len(v.Rows)<2||len(v.Rows)>seats||seats>30{return v,false}
 // Verify ranking and preserve ties. The original race engine ranks score first,
 // then completion time. Stairs uses timeup; do not invent completion times.
 ids:=map[string]bool{};nums:=map[int]bool{};lastScore:=2001;lastTime:=math.Inf(-1);rank:=0
 for i,p:=range v.Rows{
  if p.ID==""||p.ClassID!="A"||ids[p.ID]||!extraSeatAllowed(p.Number,seats,numbers)||nums[p.Number]||p.Score<0||p.Score>2000||p.Score>lastScore||p.Outcome!="timeup"||p.CompletedAt!=nil{return v,false}
  ids[p.ID]=true;nums[p.Number]=true
  t:=math.Inf(1)
  if i==0||p.Score!=lastScore||t!=lastTime{rank=i+1}
  if p.Rank!=rank{return v,false};lastScore=p.Score;lastTime=t
 }
 return v,true
}
func stairsFinal(record []byte,seats int,numbers ...int)*boardFinal{
 var rec struct{Result json.RawMessage};if json.Unmarshal(record,&rec)!=nil{return nil};v,ok:=parseStairsOutcome(rec.Result,seats,numbers...);if !ok{return nil}
 f:=&boardFinal{Reason:"race-complete",Students:[]boardFinalStudent{}}
 for _,p:=range v.Rows{score,rank:=p.Score,p.Rank;f.Students=append(f.Students,boardFinalStudent{Number:p.Number,Status:"finished",Score:&score,Rank:&rank})}
 sort.Slice(f.Students,func(i,j int)bool{return f.Students[i].Number<f.Students[j].Number});return f
}
func validRaceDisplay(g gameDisplay,r Room)bool{
 if len(g.Classes)!=1||g.RemainingMS!=nil&&(*g.RemainingMS<0||*g.RemainingMS>40000)||g.Phase=="playing"&&g.RemainingMS==nil{return false}
 c:=g.Classes[0];if c.Slot!=1||c.Capacity!=r.Seats||c.Joined<0||c.Joined>c.Capacity||c.Connected<0||c.Connected>c.Joined||len(c.Students)!=c.Joined||c.Alive!=0||c.Support!=0||c.Out!=0{return false}
 numbers:=extraRosterNumbers(r);if !validExtraSeatSet(r.Seats,numbers){return false}
 last,total,connected:=0,0,0
 status:="racing";if g.Phase=="waiting"{status="waiting"}else if g.Phase=="finished"{status="finished"}
 for _,p:=range c.Students{if p.Number<=last||!extraSeatAllowed(p.Number,r.Seats,numbers)||p.Status!=status||p.Score<0||p.Score>2000||status=="waiting"&&p.Score!=0{return false};last=p.Number;total+=p.Score;if p.Connected{connected++}}
 return connected==c.Connected&&total==c.Score
}
