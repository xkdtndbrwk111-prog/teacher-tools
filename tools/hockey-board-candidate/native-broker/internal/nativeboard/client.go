// Package nativeboard is the isolated native-only direct LAN client candidate.
// Never expose Credential, pairing secrets, or raw transport responses to WebView JS.
package nativeboard

import (
 "bytes"
 "context"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "crypto/tls"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/http"
 "net/netip"
 "strconv"
 "strings"
 "time"
 "unicode/utf8"
)
type Credential struct {
 Endpoint string `json:"endpoint"`
 Pin string `json:"pin"`
 BoardID string `json:"boardId"`
 Token string `json:"token,omitempty"`
 ClassID string `json:"classId,omitempty"`
 ClassLabel string `json:"classLabel,omitempty"`
}
func hexN(s string,n int)bool{if len(s)!=n||strings.ToLower(s)!=s{return false};_,e:=hex.DecodeString(s);return e==nil}
func ID()(string,error){b:=make([]byte,24);if _,e:=rand.Read(b);e!=nil{return "",e};return hex.EncodeToString(b),nil}
func validEndpoint(s string,loopback bool)bool{
 host,port,e:=net.SplitHostPort(s);if e!=nil{return false};ip,e:=netip.ParseAddr(host);n,ne:=strconv.Atoi(port)
 return e==nil&&ip.Is4()&&(ip.IsPrivate()||loopback&&ip.IsLoopback())&&ne==nil&&n>=1024&&n<=65535&&strconv.Itoa(n)==port
}
func validCredential(c Credential,loopback bool)bool{
 if !validEndpoint(c.Endpoint,loopback)||!hexN(c.Pin,64)||!hexN(c.BoardID,48){return false}
 if c.Token==""{return c.ClassID==""&&c.ClassLabel==""}
 return hexN(c.Token,64)&&c.ClassID!=""&&c.ClassLabel!=""&&len(c.ClassID)<=64&&len(c.ClassLabel)<=160
}
type Client struct{credential Credential;http *http.Client;transport *http.Transport}
func New(c Credential)(*Client,error){return newClient(c,false)}
func newClient(c Credential,loopback bool)(*Client,error){return newClientTransport(c,loopback,nil)}
// dial is supplied only by trusted native code, never by WebView or a remote request.
func newClientTransport(c Credential,loopback bool,dial func(context.Context,string,string)(net.Conn,error))(*Client,error){
 if !validCredential(c,loopback){return nil,errors.New("invalid native board credential")}
 host,_,_:=net.SplitHostPort(c.Endpoint);pin,_:=hex.DecodeString(c.Pin)
 t:=&http.Transport{Proxy:nil,DisableKeepAlives:false,MaxIdleConnsPerHost:2,IdleConnTimeout:15*time.Second,TLSHandshakeTimeout:3*time.Second,ResponseHeaderTimeout:12*time.Second,
 TLSClientConfig:&tls.Config{MinVersion:tls.VersionTLS12,ServerName:host,InsecureSkipVerify:true,VerifyConnection:func(cs tls.ConnectionState)error{
  if len(cs.PeerCertificates)==0{return errors.New("missing P5 certificate")}
  leaf:=cs.PeerCertificates[0];now:=time.Now()
  if leaf.VerifyHostname(host)!=nil||now.Before(leaf.NotBefore)||!now.Before(leaf.NotAfter){return errors.New("P5 certificate identity invalid")}
  digest:=sha256.Sum256(leaf.Raw);if subtle.ConstantTimeCompare(digest[:],pin)!=1{return errors.New("P5 certificate pin mismatch")}
  return nil
 }}}
 if dial!=nil{t.DialContext=dial;t.MaxConnsPerHost=1;t.DisableKeepAlives=true}
 return &Client{credential:c,transport:t,http:&http.Client{Transport:t,Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("redirect denied")}}},nil
}
func(c *Client)Close(){c.transport.CloseIdleConnections()}
type bootContextKey struct{}
type transportEpochContextKey struct{}
var errP5Reachability=errors.New("P5 connection unavailable")
type HTTPError struct{Status int}
func(e HTTPError)Error()string{return "P5 HTTP "+strconv.Itoa(e.Status)}
func(c *Client)call(ctx context.Context,path string,body any,auth bool,out any)error{
 method:="GET";var data []byte;var e error
 if body!=nil{method="POST";data,e=json.Marshal(body);limit:=4096;if path=="rooms/open"{limit=49152};if e!=nil||len(data)>limit{return errors.New("invalid request body")}}
 q,e:=http.NewRequestWithContext(ctx,method,"https://"+c.credential.Endpoint+"/board/v1/"+path,bytes.NewReader(data));if e!=nil{return errors.New("invalid request")}
 if body!=nil{q.Header.Set("Content-Type","application/json")}
 if boot,ok:=ctx.Value(bootContextKey{}).(string);ok{if !hexN(boot,48){return errors.New("invalid boot fence")};q.Header.Set("X-Hoja-P5-Boot",boot)}
 if epoch,ok:=ctx.Value(transportEpochContextKey{}).(uint64);ok{if epoch==0{return errors.New("invalid transport epoch")};q.Header.Set("X-Hoja-Transport-Epoch",strconv.FormatUint(epoch,10))}
 if auth{if !hexN(c.credential.Token,64){return errors.New("board is not paired")};q.Header.Set("Authorization","Bearer "+c.credential.Token);q.Header.Set("X-Hoja-Board-ID",c.credential.BoardID)}
 r,e:=c.http.Do(q);if e!=nil{if errors.Is(e,context.DeadlineExceeded)||errors.Is(e,io.EOF)||errors.Is(e,io.ErrUnexpectedEOF)||errors.Is(e,errP5Reachability){return errP5Reachability};return errors.New("P5 connection failed")};defer r.Body.Close()
 if r.StatusCode!=200{return HTTPError{r.StatusCode}}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,131073));if e!=nil||len(raw)>131072||!utf8.Valid(raw){return errors.New("invalid P5 response size or encoding")}
 d:=json.NewDecoder(bytes.NewReader(raw));if d.Decode(out)!=nil||d.Decode(new(any))!=io.EOF{return errors.New("invalid P5 response")};return nil
}
type PairRequest struct{RequestID string `json:"requestId"`;Claim string `json:"claim"`}
func(c *Client)RequestPair(ctx context.Context,code string)(PairRequest,error){
 var out PairRequest;if len(code)!=8||strings.Trim(code,"0123456789")!=""{return out,errors.New("invalid code")}
 e:=c.call(ctx,"pair/request",map[string]string{"code":code,"boardId":c.credential.BoardID},false,&out)
 if e==nil&&(!hexN(out.RequestID,48)||!hexN(out.Claim,64)){e=errors.New("invalid pair response")};return out,e
}
func(c *Client)ClaimPair(ctx context.Context,p PairRequest)(Credential,error){
 var out struct{Token string `json:"token"`;BoardID string `json:"boardId"`;ClassID string `json:"classId"`;ClassLabel string `json:"classLabel"`}
 if !hexN(p.RequestID,48)||!hexN(p.Claim,64){return Credential{},errors.New("invalid pairing claim")}
 if e:=c.call(ctx,"pair/claim",p,false,&out);e!=nil{return Credential{},e}
 next:=c.credential;next.Token=out.Token;next.ClassID=out.ClassID;next.ClassLabel=out.ClassLabel
 if out.BoardID!=next.BoardID||!validCredential(next,true)||next.Token==""{return Credential{},errors.New("invalid claimed board identity")};return next,nil
}
type Identity struct{BoardID string `json:"boardId"`;ClassID string `json:"classId"`;ClassLabel string `json:"classLabel"`}
func(c *Client)Me(ctx context.Context)(Identity,error){
 var v Identity;e:=c.call(ctx,"me",nil,true,&v)
 if e==nil&&(v.BoardID!=c.credential.BoardID||v.ClassID!=c.credential.ClassID||v.ClassLabel!=c.credential.ClassLabel){e=errors.New("board identity changed")}
 return v,e
}
type Current struct{
 Kind string `json:"kind"`
 P5Boot string `json:"p5Boot"`
 Revision uint64 `json:"revision"`
 ExpectedRevision uint64 `json:"expectedRevision"`
 ControlReady bool `json:"controlReady"`
 AdmissionOpen *bool `json:"admissionOpen,omitempty"`
 Room json.RawMessage `json:"room"`
 Rooms []json.RawMessage `json:"rooms"`
 Pending []struct{CommandID string `json:"commandId"`;Action string `json:"action"`} `json:"pending"`
}
func(c *Client)Current(ctx context.Context)(Current,error){
 var v Current;e:=c.call(ctx,"current",nil,true,&v)
 if e==nil&&(v.Kind!="board-current-v1"||!hexN(v.P5Boot,48)||v.Revision==0||v.Revision>9007199254740991||v.ExpectedRevision==0||v.ExpectedRevision>9007199254740991||len(v.Room)==0||v.Rooms==nil||v.Pending==nil){e=errors.New("invalid current envelope")}
 return v,e
}
type Open struct{CommandID string `json:"commandId"`;ExpectedRevision uint64 `json:"expectedRevision"`;Game string `json:"game"`;Mode string `json:"mode"`;Scope string `json:"scope"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`;Roster *RoomRoster `json:"roster,omitempty"`}
type Command struct{CommandID string `json:"commandId"`;ExpectedRevision uint64 `json:"expectedRevision"`;RoomID string `json:"roomId"`}
type Receipt struct{RoomID string `json:"roomId"`;CommandID string `json:"commandId"`;Action string `json:"action,omitempty"`}
// Candidate games use explicit rules; never infer eligibility from the UI.
func validOpenGame(game string,seats,duration int)bool{
 switch game{
 case "air-hockey":return seats>=2&&seats<=22&&seats%2==0&&duration==90000
 case "puzzle-bubble":return seats>=2&&seats<=150&&duration>=10000&&duration<=300000
 case "infinite-stairs":return seats>=2&&seats<=30&&duration==40000
 case "fish-bread":return (seats==2||seats==4)&&duration==120000
 case "dance":return seats==2&&duration==63000
 default:return false
 }
}
func(c *Client)Open(ctx context.Context,q Open)(Receipt,error){
 var v Receipt
 if !hexN(q.CommandID,48)||q.ExpectedRevision==0||!validOpenGame(q.Game,q.Seats,q.DurationMS)||q.Mode!="individual"||q.Scope!="private"{return v,errors.New("unsupported open")}
 if q.Roster!=nil{if (q.Game!="puzzle-bubble"&&q.Game!="air-hockey")||q.Roster.ClassID!=c.credential.ClassID||!validRoomRoster(q.Roster,q.Seats){return v,errors.New("invalid linked roster")}}
 e:=c.call(ctx,"rooms/open",q,true,&v);if e==nil&&(!hexN(v.RoomID,48)||v.CommandID!=q.CommandID||v.Action!=""){e=errors.New("receipt mismatch")};return v,e
}
func(c *Client)Command(ctx context.Context,action string,q Command)(Receipt,error){
 var v Receipt;switch action{case "setup","ready","start","cancel":default:return v,errors.New("unsupported command")}
 if !hexN(q.RoomID,48)||!hexN(q.CommandID,48)||q.ExpectedRevision==0{return v,errors.New("invalid command")}
 e:=c.call(ctx,"rooms/"+action,q,true,&v);if e==nil&&(v.RoomID!=q.RoomID||v.CommandID!=q.CommandID||v.Action!=action){e=errors.New("receipt mismatch")};return v,e
}
// Invitation is the only permitted student-link payload. It is not a board credential.
type Invitation struct{RoomID string `json:"roomId"`;ClassID string `json:"classId"`;P5Boot string `json:"p5Boot"`;SessionID string `json:"sessionId"`;StudentEndpoint string `json:"studentEndpoint"`;EntryToken string `json:"entryToken"`;URL string `json:"url"`;RejoinOnly bool `json:"rejoinOnly"`}
func(c *Client)Invitation(ctx context.Context,room,boot string)(Invitation,error){
 var v Invitation;if !hexN(room,48)||!hexN(boot,48){return v,errors.New("invalid invitation scope")}
 e:=c.call(ctx,"rooms/invitation",map[string]string{"roomId":room},true,&v)
 if e==nil&&(v.RoomID!=room||v.ClassID!=c.credential.ClassID||v.P5Boot!=boot||!hexN(v.SessionID,48)||!hexN(v.EntryToken,48)||!strings.HasPrefix(v.StudentEndpoint,"http://")||!validEndpoint(strings.TrimPrefix(v.StudentEndpoint,"http://"),false)||v.URL!=v.StudentEndpoint+"/#entry="+v.EntryToken){e=errors.New("invitation scope mismatch")}
 return v,e
}

type ReceiptState struct{
 P5Boot string `json:"p5Boot"`
 CommandID string `json:"commandId"`
 State string `json:"state"`
 RoomID string `json:"roomId,omitempty"`
 Action string `json:"action,omitempty"`
}
// A timeout is not failure. Use Current plus ReceiptState before any subsequent
// mutation; never manufacture a new command ID to retry an uncertain mutation.
func(c *Client)ReceiptState(ctx context.Context,command string)(ReceiptState,error){
 var v ReceiptState;if !hexN(command,48){return v,errors.New("invalid command")}
 e:=c.call(ctx,"receipt",map[string]string{"commandId":command},true,&v)
 if e!=nil{return v,e}
 if !hexN(v.P5Boot,48)||v.CommandID!=command{return v,errors.New("receipt scope mismatch")}
 switch v.State{case "missing","abandoned":if v.RoomID!=""||v.Action!=""{return v,errors.New("invalid missing receipt")};case "pending","committed":if !hexN(v.RoomID,48){return v,errors.New("invalid receipt room")};switch v.Action{case "open","setup","ready","start","cancel":default:return v,errors.New("invalid receipt action")};default:return v,errors.New("invalid receipt state")}
 return v,nil
}

func(c *Client) AbandonMissing(ctx context.Context,boot,command string)error{
 if !hexN(boot,48)||!hexN(command,48){return errors.New("invalid recovery scope")}
 var v struct{OK bool `json:"ok"`}
 if e:=c.call(ctx,"receipt/abandon",map[string]string{"p5Boot":boot,"commandId":command},true,&v);e!=nil{return e}
 if !v.OK{return errors.New("retirement unconfirmed")};return nil
}
