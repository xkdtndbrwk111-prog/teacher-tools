package nativeboard
import("bytes";"encoding/json";"errors";"sort";"strings";"unicode";"unicode/utf8";"unicode/utf16")
type RosterSeat struct{Number int `json:"number"`;Name string `json:"name"`}
type RoomRoster struct{ClassID string `json:"classId"`;Students []RosterSeat `json:"students"`}
func freezeRoomRoster(r *RoomRoster,seats int)(*RoomRoster,error){
 if r==nil||len(r.ClassID)<1||len(r.ClassID)>64||seats<2||seats>150||len(r.Students)!=seats{return nil,errors.New("invalid linked roster")}
 for _,c:=range r.ClassID{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'){return nil,errors.New("invalid class identity")}}
 f:=&RoomRoster{ClassID:r.ClassID,Students:append([]RosterSeat(nil),r.Students...)};sort.Slice(f.Students,func(i,j int)bool{return f.Students[i].Number<f.Students[j].Number})
 last:=0;for _,p:=range f.Students{if p.Number<=last||p.Number>150||p.Name==""||strings.TrimSpace(p.Name)!=p.Name||!utf8.ValidString(p.Name)||len(utf16.Encode([]rune(p.Name)))>64{return nil,errors.New("invalid linked student")};for _,c:=range p.Name{if unicode.In(c,unicode.C){return nil,errors.New("invalid linked name")}};last=p.Number};return f,nil
}
func validRoomRoster(r *RoomRoster,seats int)bool{f,e:=freezeRoomRoster(r,seats);if e!=nil{return false};a,_:=json.Marshal(f);b,_:=json.Marshal(r);return bytes.Equal(a,b)}
func rosterContains(r *RoomRoster,n int)bool{if r==nil{return true};for _,p:=range r.Students{if p.Number==n{return true}};return false}
func decodeRoomRoster(raw []byte,seats int)(*RoomRoster,error){
 var in struct{ClassID string `json:"classId"`;Students []json.RawMessage `json:"students"`}
 if !strictObject(raw,[]string{"classId","students"},&in){return nil,errors.New("invalid roster schema")}
 r:=&RoomRoster{ClassID:in.ClassID};for _,b:=range in.Students{var p RosterSeat;if !strictObject(b,[]string{"number","name"},&p){return nil,errors.New("invalid seat schema")};r.Students=append(r.Students,p)};return freezeRoomRoster(r,seats)
}

func linkedGameAllowed(game string)bool{return game=="puzzle-bubble"||game=="air-hockey"||extraRosterTrial&&(game=="infinite-stairs"||isCoop(game))}
func extraSeatAllowed(r *RoomRoster,n,seats int)bool{if r==nil{return n>=1&&n<=seats};return rosterContains(r,n)}
