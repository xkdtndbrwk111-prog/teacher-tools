package main

type hockeyLiveMatch struct{
 Slot int `json:"slot"`
 State string `json:"state"`
 RemainingMS *int `json:"remainingMs"`
 Students []displayStudent `json:"students"`
}
func validHockeyDisplay(g gameDisplay,r Room)bool{
 if !hockeySeats(r.Seats)||len(g.Classes)!=1||len(g.HockeyMatches)!=r.Seats/2||g.Metrics!=nil{return false}
 nums:=hockeyRosterNumbers(r);if len(nums)!=r.Seats{return false}
 c:=g.Classes[0];if c.Slot!=1||c.Capacity!=r.Seats||c.Joined<0||c.Joined>r.Seats||c.Connected<0||c.Connected>c.Joined||len(c.Students)!=c.Joined||c.Alive!=0||c.Support!=0||c.Out!=0{return false}
 joined,connected,score,finished,started:=0,0,0,0,0;maxRemaining:=-1
 for i,m:=range g.HockeyMatches{
  if m.Slot!=i+1||len(m.Students)>2{return false}
  status:="waiting"
  switch m.State{
  case "waiting","countdown":if m.RemainingMS!=nil{return false}
  case "live","paused","resume","finished":
   started++;status="playing";if m.State=="finished"{status="finished";finished++}
   if len(m.Students)!=2||m.RemainingMS==nil||*m.RemainingMS<0||*m.RemainingMS>90000{return false}
   if *m.RemainingMS>maxRemaining{maxRemaining=*m.RemainingMS}
  default:return false
  }
  last:=0
  for _,p:=range m.Students{
   if p.Number<=last||(p.Number!=nums[2*i]&&p.Number!=nums[2*i+1])||p.Status!=status||p.Score<0||p.Score>5||status=="waiting"&&p.Score!=0{return false};last=p.Number
   if joined>=len(c.Students)||p!=c.Students[joined]{return false};joined++;score+=p.Score;if p.Connected{connected++}
  }
 }
 if joined!=c.Joined||connected!=c.Connected||score!=c.Score{return false}
 switch g.Phase{case "waiting":return started==0&&g.RemainingMS==nil;case "playing":return started>0&&finished<len(g.HockeyMatches)&&joined==r.Seats&&g.RemainingMS!=nil&&*g.RemainingMS==maxRemaining;case "finished":return finished==len(g.HockeyMatches)&&joined==r.Seats&&g.RemainingMS!=nil&&*g.RemainingMS==maxRemaining}
 return false
}

// Legacy unlinked rooms use sequential seats; linked rooms use immutable
// selected student numbers. Never infer the number mapping from live results.
func hockeyRosterNumbers(r Room)[]int{
 if r.BoardRoom!=nil&&r.BoardRoom.Roster!=nil{
  if !validFrozenBoardRoster(r.BoardRoom.Roster,r.BoardRoom.Classes[0].ClassID,r.Seats){return nil}
  out:=make([]int,0,r.Seats);for _,p:=range r.BoardRoom.Roster.Students{out=append(out,p.Number)};return out
 }
 if !hockeySeats(r.Seats){return nil};out:=make([]int,r.Seats);for i:=range out{out[i]=i+1};return out
}
