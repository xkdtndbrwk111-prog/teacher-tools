// Test-phone local provisioning CLI. Not a network listener or game controller.
package main
import("bytes";"context";"encoding/json";"errors";"flag";"fmt";"io";"net";"net/http";"net/netip";"os";"regexp";"strconv";"strings";"time")
var hex48=regexp.MustCompile("^[a-f0-9]{48}$")
var safeClass=regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
func request(op,endpoint,class,board,requestID string)(string,map[string]any,error){
 switch op{
 case "discover","discover-hockey":
  port,id:="28862","field-game";if op=="discover-hockey"{port,id="28865","field-hockey"}
  h,p,e:=net.SplitHostPort(endpoint);ip,ie:=netip.ParseAddr(h);if e!=nil||ie!=nil||!ip.Is4()||!ip.IsPrivate()||p!=port{return "",nil,errors.New("invalid game endpoint")}
  return "/v1/discover",map[string]any{"id":id,"endpoint":endpoint},nil
 case "pair-open":
  if !safeClass.MatchString(class){return "",nil,errors.New("invalid class")}
  return "/v1/board/pair/open",map[string]any{"classId":class,"classLabel":"시험 학급"},nil
 case "pair-pending":return "/v1/board/pair/pending",map[string]any{},nil
 case "pair-approve":
  if !safeClass.MatchString(class)||!hex48.MatchString(board)||!hex48.MatchString(requestID){return "",nil,errors.New("invalid approval")}
  return "/v1/board/pair/approve",map[string]any{"classId":class,"boardId":board,"requestId":requestID},nil
 case "status":return "/v1/snapshot",nil,nil
 case "results":return "/v1/results",nil,nil
 default:return "",nil,errors.New("unsupported operation")
 }
}
func call(ctx context.Context,base,token,path string,body map[string]any)(json.RawMessage,error){
 if len(token)<32||len(token)>128||strings.ContainsAny(token,"\r\n"){return nil,errors.New("invalid admin config")}
 var raw []byte;method:="GET";if body!=nil{method="POST";raw,_=json.Marshal(body)}
 q,e:=http.NewRequestWithContext(ctx,method,base+path,bytes.NewReader(raw));if e!=nil{return nil,e}
 q.Header.Set("Authorization","Bearer "+token);q.Header.Set("Content-Type","application/json")
 c:=http.Client{Timeout:8*time.Second,Transport:&http.Transport{Proxy:nil},CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("redirect denied")}}
 res,e:=c.Do(q);if e!=nil{return nil,errors.New("local admin unavailable")};defer res.Body.Close()
 if res.StatusCode!=200{return nil,errors.New("local admin HTTP "+strconv.Itoa(res.StatusCode))}
 b,e:=io.ReadAll(io.LimitReader(res.Body,1048577));if e!=nil||len(b)>1048576||!json.Valid(b){return nil,errors.New("invalid admin response")};return b,nil
}
// Project only safe test evidence; never return raw admin config or result records.
func project(op string,b json.RawMessage)(any,error){
 switch op{
 case "discover","discover-hockey","pair-approve":return map[string]bool{"ok":true},nil
 case "pair-open":
  var v struct{Code string};if json.Unmarshal(b,&v)!=nil||len(v.Code)!=8||strings.Trim(v.Code,"0123456789")!=""{return nil,errors.New("invalid code")};return map[string]string{"code":v.Code},nil
 case "pair-pending":
  var v struct{RequestID,BoardID,ClassID string;Approved bool};if json.Unmarshal(b,&v)!=nil||!hex48.MatchString(v.RequestID)||!hex48.MatchString(v.BoardID)||!safeClass.MatchString(v.ClassID){return nil,errors.New("invalid pending approval")};return map[string]any{"requestId":v.RequestID,"boardId":v.BoardID,"classId":v.ClassID,"approved":v.Approved},nil
 case "status":
  var v struct{Revision uint64;Servers []struct{ID string;Online,Eligible bool};Rooms []struct{Active,Complete,Quarantined bool;Seats int}}
  if json.Unmarshal(b,&v)!=nil{return nil,errors.New("invalid snapshot")}
  online,eligible,active,complete,quarantined:=0,0,0,0,0;hockeyOnline,hockeyEligible:=false,false;for _,s:=range v.Servers{if s.ID=="field-game"{if s.Online{online++};if s.Eligible{eligible++}};if s.ID=="field-hockey"{hockeyOnline=s.Online;hockeyEligible=s.Eligible}};for _,r:=range v.Rooms{if r.Active{active++};if r.Complete{complete++};if r.Quarantined{quarantined++}}
  return map[string]any{"revision":v.Revision,"gameOnline":online==1,"gameEligible":eligible==1,"hockeyOnline":hockeyOnline,"hockeyEligible":hockeyEligible,"active":active,"complete":complete,"quarantined":quarantined},nil
 case "results":
  var v []struct{Acked bool};if json.Unmarshal(b,&v)!=nil{return nil,errors.New("invalid result list")};acked:=0;for _,x:=range v{if x.Acked{acked++}};return map[string]int{"results":len(v),"acked":acked},nil
 }
 return nil,errors.New("unsupported projection")
}
func main(){
 cfg:=flag.String("config","","private config file");op:=flag.String("op","","local operation");endpoint:=flag.String("endpoint","","game endpoint");class:=flag.String("class","field-class","class id");board:=flag.String("board","","board id");rid:=flag.String("request","","request id");flag.Parse()
 fail:=func(e error){fmt.Fprintln(os.Stderr,"FIELD_ADMIN:",e);os.Exit(1)}
 path,body,e:=request(*op,*endpoint,*class,*board,*rid);if e!=nil{fail(e)}
 raw,e:=os.ReadFile(*cfg);if e!=nil||len(raw)>65536{fail(errors.New("config unavailable"))}
 var c struct{AdminToken string};if json.Unmarshal(raw,&c)!=nil{fail(errors.New("invalid config"))}
 b,e:=call(context.Background(),"http://127.0.0.1:28780",c.AdminToken,path,body);if e!=nil{fail(e)}
 v,e:=project(*op,b);if e!=nil{fail(e)};if e=json.NewEncoder(os.Stdout).Encode(v);e!=nil{fail(e)}
}
